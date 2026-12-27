# Architecture

Dovctor (`doc`) is a single-binary, zero-runtime-dependency Go CLI designed to inspect local development environments safely, produce deterministic human- and machine-readable reports, and optionally apply user-confirmed repairs.

This document explains how Dovctor is structured, how data flows through a scan or repair run, and the security and reliability invariants enforced across packages.

---

## High-Level Component Map

Dovctor follows a strict unidirectional dependency graph rooted at `main.go` and `cmd/`, delegating all domain logic to focused `internal/` packages that share a small value-only data model (`internal/model`).

```mermaid
flowchart TB
    Main["main.go<br/>Signal context & exit codes"] --> Cmd["cmd/<br/>Cobra CLI (doc, scan, fix)"]

    Cmd --> Config["internal/config<br/>Strict YAML loader & validator"]
    Cmd --> Scanner["internal/scanner<br/>Deterministic scan orchestrator"]
    Cmd --> Fixer["internal/fixer<br/>Confirmed repair executor"]
    Cmd --> Reporter["internal/reporter<br/>Lip Gloss terminal & JSON output"]

    Scanner --> System["internal/system<br/>Host info & bounded Runner"]
    Scanner --> Checks["internal/checks<br/>Tools, Node, Python, Go, Env, Ports"]

    Checks --> System
    Checks --> Config
    Checks --> Model["internal/model<br/>Report, Result, Fix, HealthScore"]
    System --> Model
    Scanner --> Model
    Fixer --> Model
    Reporter --> Model
```

### Design Principles

1. **Read-only by default**: `doc scan` never modifies project files, installs packages, or terminates running processes.
2. **Explicit opt-in for mutations**: `doc fix` previews each proposed action (including exact command arguments) and defaults to skip on empty input unless `--yes` is explicitly passed.
3. **Deterministic ordering**: Checks execute in a stable, predictable sequence (`SYSTEM` → `DEVELOPMENT TOOLS` → `PROJECT`) so terminal diffs and CI JSON snapshots remain consistent.
4. **No shell interpolation**: All external diagnostics and command repairs invoke `exec.CommandContext` directly with argument slices rather than passing strings through `/bin/sh` or `cmd.exe`.
5. **Cross-platform static binaries**: Compiled with `CGO_ENABLED=0` for Linux, macOS, and Windows across AMD64 and ARM64, using Go build tags where OS socket APIs diverge.

---

## Package Responsibilities

| Package | Path | Responsibility |
| --- | --- | --- |
| **Entrypoint** | `main.go` | Installs an `os.Interrupt` signal context, injects the build-time `version` variable via `-ldflags`, invokes Cobra, and maps typed `ExitCode() int` errors to process exit codes (`0`, `1`, `2`). |
| **CLI Layer** | `cmd/` | Defines the `doc` root command and `scan` / `fix` subcommands with Cobra. Handles global flags (`-C/--dir`, `--config`, `--no-color`), TTY / `NO_COLOR` detection, atomic `--output` report writes, `--fail-on` thresholds, and interactive confirmation prompts. |
| **Configuration** | `internal/config/` | Provides `Default()` settings and `Load()` discovery for `.dovctor.yaml` / `.dovctor.yml` (or an explicit `--config` file). Enforces strict YAML decoding (`KnownFields(true)`, single-document check), bounded timeouts (`(0, 1m]`), unique tool names, valid TCP ports (`1..65535`), and local-only `env_files` paths (`filepath.IsLocal`). |
| **Orchestrator** | `internal/scanner/` | Validates inputs, initializes the default `system.Executor`, executes check groups in deterministic order while respecting `context.Context` cancellation, and computes summary totals and the health score. |
| **System Layer** | `internal/system/` | Gathers host OS and physical memory metrics via `gopsutil/v4`, and exposes the `Runner` interface (`LookPath`, `Run`) implemented by `Executor` with per-command timeouts, 64 KiB output caps, and `GOTOOLCHAIN=local`. |
| **Diagnostics** | `internal/checks/` | Pure diagnostic modules: tool presence & version parsing (`tools.go`), manifest detection & `.env` checks (`project.go`), Node.js `node_modules` verification (`node.go`), isolated Python venv & `importlib.metadata` checks (`python.go`), Go module cache & local replacement inspection (`golang.go`), and cross-platform exclusive TCP port probes (`ports.go`, `ports_unix.go`, `ports_windows.go`). |
| **Repairs** | `internal/fixer/` | Applies structured `model.Fix` actions returned by diagnostics: `copy_env` (sandboxed via `os.OpenRoot`) and `command` (bounded to a 5-minute timeout with `GOTOOLCHAIN=local` for Go commands). |
| **Domain Model** | `internal/model/` | Defines `Status`, `Fix`, `Result`, `Summary`, and `Report` along with `Report.Summarize()` for health score calculation. Zero external dependencies. |
| **Presentation** | `internal/reporter/` | Renders styled terminal reports using Lip Gloss (or plain text when color is disabled) and indented JSON reports. Sanitizes all rendered strings with `Clean()` to strip control characters and prevent terminal escape injection. |

---

## Execution Lifecycles

### 1. Diagnostic Scan (`doc scan`)

```mermaid
sequenceDiagram
    actor User
    participant CLI as cmd/scan
    participant Cfg as internal/config
    participant Scan as internal/scanner
    participant Sys as internal/system
    participant Chk as internal/checks
    participant Rep as internal/reporter

    User->>CLI: doc scan [dir] [--json] [--fail-on ...]
    CLI->>Cfg: Load(dir, configPath) & Validate()
    Cfg-->>CLI: Config (defaults + overrides)
    CLI->>Scan: Scan(ctx, dir, version, cfg, nil)
    Scan->>Sys: Inspect(systemCtx) [OS, RAM]
    Scan->>Chk: Tools(ctx, cfg.Tools, runner, dir)
    Scan->>Chk: Projects(dir) [Node.js / Python / Go]
    loop Each detected ecosystem
        Scan->>Chk: Node / Python / Go dependency check
    end
    Scan->>Chk: Environment(dir, cfg.Project.EnvFiles)
    Scan->>Chk: Ports(cfg.Project.Ports)
    Scan->>Scan: report.Summarize() [HealthScore]
    Scan-->>CLI: model.Report
    CLI->>Rep: Text() or JSON() (stdout or atomic temp file)
    CLI-->>User: Exit 0 (ok) | 2 (threshold exceeded) | 1 (error)
```

### 2. Interactive Repair (`doc fix`)

1. Runs a full read-only `scanner.Scan` and prints the initial report.
2. Iterates over `report.Results` and inspects any result carrying a non-nil `Fix`.
3. Displays the human-readable fix description (and exact quoted command + arguments for `command` fixes).
4. In `--dry-run` mode, prints all proposed fixes and exits without changes.
5. Otherwise prompts `Apply this fix? [y/N]` (unless `--yes` is set), canceling cleanly on `Ctrl+C` (`readAnswer` selects on `ctx.Done()`).
6. Executes approved fixes through `fixer.Apply`.
7. If at least one fix succeeded, automatically runs a follow-up `scanner.Scan` and renders the updated report and health score.

---

## Security & Reliability Invariants

Dovctor is frequently run inside freshly cloned or unfamiliar repositories. Several concrete safeguards are built into the implementation:

| Risk | Mitigation in Code |
| --- | --- |
| **Symlink escape on `.env` copy** | `internal/fixer/fixer.go` validates `filepath.IsLocal` and opens the project via Go's `os.OpenRoot(directory)` so symlinks cannot redirect reads or writes outside the project root. |
| **Overwriting secrets or creating world-readable `.env`** | `copyEnv` opens the target with `os.O_WRONLY\|os.O_CREATE\|os.O_EXCL` and Unix mode `0600`, caps template size at `1 MiB`, and removes partial files on error. |
| **Untrusted Python project code execution** | `internal/checks/python.go` invokes the virtual environment interpreter in isolated mode (`-I`) using `importlib.metadata` so local `.py` files and `PYTHONPATH` cannot shadow standard imports. |
| **Runaway or noisy diagnostic commands** | `internal/system/runner.go` enforces per-command context timeouts (default `5s`, max `1m`), sets `WaitDelay`, caps combined stdout/stderr at `64 KiB` (`boundedOutput`), and forces `GOTOOLCHAIN=local` for Go invocations. |
| **Terminal escape injection** | `internal/reporter/reporter.go` passes every output string through `Clean()`, replacing Unicode control characters and line/paragraph separators (`U+2028`, `U+2029`) with spaces. |
| **Partial report files on failure** | `cmd/scan.go` writes `--output` reports to a temporary file in the destination directory and atomically renames it (`os.Rename`) only after encoding completes. |
| **False-negative TCP port probes** | `internal/checks/ports_unix.go` disables `SO_REUSEADDR` on Unix/BSD; `internal/checks/ports_windows.go` sets `SO_EXCLUSIVEADDRUSE` and checks native Winsock errors (`WSAEADDRINUSE`, `WSAEAFNOSUPPORT`, `WSAEADDRNOTAVAIL`). |
| **Supply-chain / partial release installs** | `.github/workflows/release.yml` publishes all 10 assets to a draft release and verifies `sha256sum --check checksums.txt` before publishing. `install.sh` and `install.ps1` pin the resolved version via `version.txt`, verify SHA-256 before staging, refuse to replace symlinks/directories, and swap binaries atomically. |

---

## Health Score & Exit Code Contract

### Health Score Formula

Calculated in `internal/model/report.go` (`Report.Summarize`):

```text
total = passed + warnings + failed
health_score = round((passed * 100 + warnings * 50) / total)
```

- **Pass**: 100% weight
- **Warning**: 50% weight
- **Fail**: 0% weight
- **Skip**: Excluded from denominator
- **Empty scan** (`total == 0`): `100%`

### Exit Codes

| Code | Meaning |
| --- | --- |
| `0` | Command succeeded (by default, diagnostic findings are informational and exit `0`). |
| `1` | Invalid flags/configuration, I/O or execution failure, `Ctrl+C` cancellation, or a repair failure during `doc fix`. |
| `2` | `doc scan` completed, wrote its full report, and findings exceeded `--fail-on error` or `--fail-on warning`. |

---

## Extending Dovctor

Because checks return plain `model.Result` structs and depend only on `system.Runner` for external invocations, adding a new ecosystem or diagnostic check requires minimal coupling:

1. **Add a check function** in `internal/checks/` (e.g., `rust.go`) returning a `model.Result` (and optional `*model.Fix`). Inject `system.Runner` for any subprocesses so unit tests can mock command output without touching the host machine.
2. **Register project detection** in `checks.Projects()` (`internal/checks/project.go`) and dispatch it inside `scanner.Scan()` (`internal/scanner/scanner.go`).
3. **Add unit tests** in `internal/checks/checks_test.go` using temporary directories and `fakeRunner`.
4. **Document check boundaries** in [docs/checks.md](checks.md).
