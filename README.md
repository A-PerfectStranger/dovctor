<p align="center">
  <img src="assets/banner.png" alt="Dovctor — Find out why your development environment isn't ready" width="100%" />
</p>

<p align="center">
  <a href="https://github.com/A-PerfectStranger/dovctor/actions/workflows/ci.yml">
    <img src="https://github.com/A-PerfectStranger/dovctor/actions/workflows/ci.yml/badge.svg" alt="CI" />
  </a>
  <a href="https://github.com/A-PerfectStranger/dovctor/releases/latest">
    <img src="https://img.shields.io/github/v/release/A-PerfectStranger/dovctor?label=Release&color=F7D138" alt="Latest Release" />
  </a>
  <a href="https://go.dev/">
    <img src="https://img.shields.io/badge/Go-1.24%2B-1E4A7A?logo=go&logoColor=white" alt="Go 1.24+" />
  </a>
  <a href="https://github.com/A-PerfectStranger/dovctor/releases/latest">
    <img src="https://img.shields.io/badge/Platforms-Linux%20%7C%20macOS%20%7C%20Windows-8A92CA" alt="Platforms" />
  </a>
  <a href="LICENSE">
    <img src="https://img.shields.io/badge/License-MIT-D0342C" alt="MIT License" />
  </a>
</p>

<p align="center">
  <a href="#demo">Demo</a> •
  <a href="#installation">Install</a> •
  <a href="#quick-start">Quick Start</a> •
  <a href="#what-it-checks">Checks</a> •
  <a href="#architecture">Architecture</a> •
  <a href="#roadmap">Roadmap</a> •
  <a href="#license">License</a>
</p>

---

**Dovctor** (`doc`) is a fast, single-binary Go CLI that diagnoses your machine, development tools, project dependencies, environment files, and TCP ports in seconds. Run `doc scan` for a readable health report (or JSON for CI), and `doc fix` to review and apply safe, user-confirmed repairs.

## Demo

<p align="center">
  <img src="assets/demo.gif" alt="Dovctor CLI demo running doc scan and interactive doc fix" width="880" />
</p>

> Colors are automatically enabled in interactive terminals and disabled when piping output, passing `--no-color`, or setting `NO_COLOR`.

## Highlights

- **Single static binary** — Cross-compiled with `CGO_ENABLED=0` for Linux, macOS, and Windows (AMD64 & ARM64). No Go runtime or admin rights required.
- **Polyglot project checks** — Detects Node.js, Python, and Go manifests in the same repository and verifies installed dependencies without running untrusted project code.
- **Confirmed auto-repairs** — `doc fix` previews every change (including exact commands), asks for confirmation per action, and automatically re-scans afterward.
- **CI-ready reporting** — Export deterministic JSON (`--json`, `-o health.json`) with atomic file writes and configurable `--fail-on` exit codes.
- **Cross-platform TCP port probes** — Uses exclusive socket probes on Unix and Windows (`SO_EXCLUSIVEADDRUSE`) to catch port conflicts reliably without killing processes.
- **Security-first defaults** — Symlink-safe `.env` creation (`os.OpenRoot`, mode `0600`), isolated Python inspection (`-I`), bounded subprocess timeouts, and SHA-256 verified installers.

---

## Installation

### One-command install (recommended)

Standalone installers detect your OS and architecture, fetch the latest stable release from GitHub Releases, and verify the binary's **SHA-256 checksum** before replacing any existing installation. Administrator access is not required.

**Linux & macOS:**

```sh
curl -fsSL https://github.com/A-PerfectStranger/dovctor/releases/latest/download/install.sh | sh
```

Installs to `~/.local/bin/doc`. Add `~/.local/bin` to your shell `PATH` if it isn't already:

```sh
export PATH="$HOME/.local/bin:$PATH"
doc --version
```

<details>
<summary>Pin a version, choose a custom directory, or inspect before running</summary>

```sh
# Pin a release version and custom install directory
curl -fsSL https://github.com/A-PerfectStranger/dovctor/releases/latest/download/install.sh | sh -s -- --version v0.1.0 --install-dir "$HOME/bin"

# Or download and inspect the script first
curl -fsSL https://github.com/A-PerfectStranger/dovctor/releases/latest/download/install.sh -o install-dovctor.sh
sh install-dovctor.sh
```

</details>

**Windows (PowerShell):**

```powershell
irm https://github.com/A-PerfectStranger/dovctor/releases/latest/download/install.ps1 -OutFile install-dovctor.ps1; .\install-dovctor.ps1
```

Installs to `%LOCALAPPDATA%\Programs\Dovctor\doc.exe`. Add that directory to your user `PATH` (or run `$env:Path = "$env:LOCALAPPDATA\Programs\Dovctor;$env:Path"` for the current session), then run `doc --version`. Pass `-Version v0.1.0` or `-InstallDir 'C:\your\bin'` to customize.

> Both installers also honor `DOVCTOR_VERSION` and `DOVCTOR_INSTALL_DIR` environment variables, do not modify shell profiles or PATH settings automatically, and can be re-run at any time to upgrade.

### Downloadable binaries (GitHub Releases)

Every tagged release publishes standalone executables and SHA-256 checksums on the [GitHub Releases](https://github.com/A-PerfectStranger/dovctor/releases/latest) page:

| Platform | Architecture | Binary |
| --- | --- | --- |
| **Linux** | AMD64 (`x86_64`) | [`doc-linux-amd64`](https://github.com/A-PerfectStranger/dovctor/releases/latest/download/doc-linux-amd64) |
| **Linux** | ARM64 (`aarch64`) | [`doc-linux-arm64`](https://github.com/A-PerfectStranger/dovctor/releases/latest/download/doc-linux-arm64) |
| **macOS** | Intel (`amd64`) | [`doc-darwin-amd64`](https://github.com/A-PerfectStranger/dovctor/releases/latest/download/doc-darwin-amd64) |
| **macOS** | Apple Silicon (`arm64`) | [`doc-darwin-arm64`](https://github.com/A-PerfectStranger/dovctor/releases/latest/download/doc-darwin-arm64) |
| **Windows** | AMD64 (`x64`) | [`doc-windows-amd64.exe`](https://github.com/A-PerfectStranger/dovctor/releases/latest/download/doc-windows-amd64.exe) |
| **Windows** | ARM64 | [`doc-windows-arm64.exe`](https://github.com/A-PerfectStranger/dovctor/releases/latest/download/doc-windows-arm64.exe) |
| **Checksums** | All platforms | [`checksums.txt`](https://github.com/A-PerfectStranger/dovctor/releases/latest/download/checksums.txt) |

See [docs/releases.md](docs/releases.md) for manual SHA-256 verification, prerelease installs, publishing steps, and uninstalling.

### Build from source

Requires **Go 1.24 or later**:

```sh
git clone https://github.com/A-PerfectStranger/dovctor.git
cd dovctor
go build -o bin/doc .
./bin/doc scan
```

On Windows, build with `go build -o bin/doc.exe .` and run `.\bin\doc.exe scan`.

---

## Quick Start

```sh
doc scan                                  # Scan the current directory
doc scan ./my-project                     # Scan a specific project directory
doc -C ./my-project scan                  # Equivalent directory flag
doc scan --json                           # Output JSON report to stdout
doc scan --format json -o health.json     # Atomically write JSON report to disk
doc scan --fail-on error                  # CI gate: exit 2 if any check fails
doc scan --fail-on warning                # CI gate: exit 2 on warnings or failures
doc fix --dry-run                         # Preview proposed repairs without changes
doc fix                                   # Review and confirm each repair interactively
doc fix --yes                             # Explicitly approve all proposed repairs
doc --help                                # Full CLI reference
```

`doc scan` is strictly read-only: it never installs dependencies, edits files, or kills running processes.

---

## What It Checks

| Category | Diagnostics |
| --- | --- |
| **System** | Operating system, CPU architecture, and total physical RAM |
| **Development Tools** | Git, Python (`python3`/`python`), Docker, Node.js, and Go on `PATH` with parsed version output |
| **Node.js** | `package.json` detection and presence of direct `dependencies` / `devDependencies` under `node_modules` |
| **Python** | `requirements.txt` or PEP 621 `[project].dependencies` in `pyproject.toml`, `.venv`/`venv`/`VIRTUAL_ENV` discovery, and isolated `importlib.metadata` version constraint checks |
| **Go** | `go.mod` parsing, module presence in `GOMODCACHE`, and local `replace` path validation |
| **Configuration** | Missing `.env` when `.env.example`/`.sample`/`.template`/`.dist` exists, plus custom `env_files` |
| **TCP Ports** | Exclusive IPv4 & IPv6 bind probes on configured ports (default `[3000]`) |

For exact check behavior, edge cases, and documented boundaries (such as Yarn PnP, Go `vendor/`, and Poetry/Pipenv), see the **[Check Reference](docs/checks.md)**.

---

## Configuration

Dovctor automatically discovers `.dovctor.yaml` (or `.dovctor.yml`) in the scanned directory, or accepts an explicit `--config path/to/config.yaml`.

```yaml
timeout: 5s
tools:
  - name: Git
    command: git
    version_args: [--version]
    required: true
  - name: Node.js
    command: node
    version_args: [--version]
    required: true
  - name: Docker
    command: docker
    version_args: [--version]
    required: false
project:
  env_files: [.env]
  ports: [3000, 5432]
```

- Omitted fields keep their defaults; explicit empty lists (`tools: []`, `ports: []`) disable those checks.
- Strict schema validation rejects unknown keys, invalid ports, unsafe `env_files` paths, and invalid timeouts (`> 0s` and `<= 1m`).
- See [configs/dovctor.example.yaml](configs/dovctor.example.yaml) for the complete default configuration.

> **Security note:** Configuration specifies tool commands executed directly without a shell. Always inspect `.dovctor.yaml` before scanning an unfamiliar repository.

---

## Safe Repairs (`doc fix`)

`doc fix` scans your project, displays every proposed fix (including exact quoted command arguments), and waits for explicit confirmation (`[y/N]`, defaulting to skip). After applying approved fixes, it runs a follow-up scan automatically.

Supported repairs:
- **Environment files** — Copies `.env.example` (or `.sample`/`.template`/`.dist`) to `.env` using `os.OpenRoot`, exclusive creation (`O_EXCL`), `0600` permissions on Unix, and a 1 MiB template limit. Existing files are never overwritten.
- **Node.js dependencies** — Selects `pnpm install`, `yarn install`, `npm ci` (with `package-lock.json`), or `npm install` based on the lockfile.
- **Python virtual environment** — Creates a missing `.venv` with `python -m venv .venv`; a subsequent run installs dependencies.
- **Python packages** — Installs `requirements.txt` (`pip install -r requirements.txt`) or PEP 621 project dependencies (`pip install -e .`) into the detected virtual environment.
- **Go modules** — Downloads missing modules with `go mod download` (`GOTOOLCHAIN=local`).

Missing system tools and busy TCP ports provide actionable manual suggestions and are never auto-installed or killed.

---

## Reports, Health Score & CI Exit Codes

The **health score** is the rounded percentage of passing checks, where warnings receive half credit, failures receive zero, and skipped checks are excluded (`100%` when no scored checks exist).

| Exit Code | Meaning |
| --- | --- |
| `0` | Command completed normally (findings alone do not fail a scan by default) |
| `1` | Invalid flags or configuration, execution error, `Ctrl+C` cancellation, or a failed repair |
| `2` | Scan completed and wrote its report, but findings exceeded `--fail-on error` or `--fail-on warning` |

<details>
<summary>Sample JSON output (<code>doc scan --json</code>)</summary>

```json
{
  "version": "0.1.0",
  "scanned_at": "2026-12-27T21:15:00Z",
  "directory": "/home/dev/projects/acme-web",
  "projects": ["Node.js"],
  "results": [
    {
      "id": "dependencies.node",
      "category": "PROJECT",
      "name": "Node.js dependencies",
      "status": "fail",
      "detail": "2 missing: express, vitest",
      "suggestion": "Run npm install in the project directory.",
      "fix": {
        "kind": "command",
        "description": "npm install (may execute project lifecycle scripts)",
        "command": "npm",
        "args": ["install"]
      }
    }
  ],
  "summary": { "passed": 9, "warnings": 1, "failed": 2, "skipped": 0 },
  "health_score": 79
}
```

Environment file contents are never read into reports.

</details>

---

## Architecture

Dovctor separates CLI orchestration (`cmd/`), strict configuration (`internal/config/`), scan execution (`internal/scanner/`), OS/process abstractions (`internal/system/`), pure diagnostic checks (`internal/checks/`), sandboxed repairs (`internal/fixer/`), and rendering (`internal/reporter/`) around a zero-dependency shared domain model (`internal/model/`).

```mermaid
flowchart LR
    CLI["cmd/<br/>Cobra CLI"] --> Cfg["internal/config<br/>Strict YAML"]
    CLI --> Scan["internal/scanner<br/>Orchestrator"]
    CLI --> Fix["internal/fixer<br/>Confirmed Repairs"]
    CLI --> Rep["internal/reporter<br/>Lip Gloss & JSON"]
    Scan --> Sys["internal/system<br/>Host & Runner"]
    Scan --> Chk["internal/checks<br/>Tools · Deps · Env · Ports"]
    Chk --> Model["internal/model<br/>Report & HealthScore"]
    Sys --> Model
    Fix --> Model
    Rep --> Model
```

```text
dovctor/
├── main.go                    # Signal context, build version, exit code mapping
├── cmd/                       # Cobra commands (doc, scan, fix)
├── internal/
│   ├── checks/                # Tool, Node.js, Python, Go, env, and cross-platform port probes
│   ├── config/                # Strict YAML configuration loader & validator
│   ├── fixer/                 # Confirmed repair execution (os.OpenRoot + bounded commands)
│   ├── model/                 # Shared Report, Result, Fix types & health score calculation
│   ├── reporter/              # Lip Gloss terminal output, sanitization, and JSON encoder
│   ├── scanner/               # Deterministic scan pipeline orchestration
│   └── system/                # Host OS/RAM metrics and bounded subprocess Runner
├── configs/                   # Default configuration reference (.dovctor.example.yaml)
├── docs/                      # Architecture, check reference, and release guides
├── assets/                    # Hero banner and terminal demo GIF
├── scripts/                   # Cross-platform release packaging script
├── tests/                     # Cross-platform installer fixture tests (Python unittest)
├── install.sh / install.ps1   # Verified one-command installers
└── .github/workflows/         # CI matrix and tag-driven GitHub Releases
```

Read the full **[Architecture Guide](docs/architecture.md)** for sequence diagrams, package contracts, security invariants, and instructions for adding new checks.

---

## Automated Testing & CI

Every push and pull request runs automated verification on **GitHub Actions** ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)):

- **Go test matrix**: Linux, macOS, and Windows × Go `1.24.x` & `1.25.x` (`go vet`, `go test -race ./...`, and `gofmt` verification).
- **Installer test suite**: Cross-platform fixture tests on Linux, macOS, and Windows exercising platform selection, pinned/latest installs, upgrades, checksum failures, and paths with spaces.
- **Cross-compilation verification**: Builds all 6 static binaries (`linux`/`darwin`/`windows` × `amd64`/`arm64`) as CI artifacts.
- **Automated Releases**: Pushing a `v*` tag triggers [`.github/workflows/release.yml`](.github/workflows/release.yml), which runs the full test suite, cross-compiles all 6 binaries, generates and verifies `checksums.txt`, and publishes a complete GitHub Release atomically from a draft.

Run the full test suite locally:

```sh
go test -race ./...
go vet ./...
python3 -m unittest discover -s tests -p 'test_install*.py' -v
```

---

## Roadmap

### Shipped (`v0.1.0`)
- [x] Host system diagnostics (OS, architecture, physical RAM)
- [x] Tool detection and version parsing (`Git`, `Python`, `Docker`, `Node.js`, `Go`, plus custom tools)
- [x] Polyglot project detection and dependency checks (Node.js, Python, Go)
- [x] Environment template detection (`.env`) and cross-platform exclusive TCP port probes
- [x] JSON reports, health scoring, and CI `--fail-on` exit codes
- [x] Interactive confirmed repairs (`doc fix`, `--dry-run`, `--yes`)
- [x] Multi-platform GitHub Releases, SHA-256 checksums, and one-command installers

### Upcoming

#### `v0.2.0` — Deeper Diagnostics & Team Config
- [ ] **Minimum & semver tool version constraints** in `.dovctor.yaml` (e.g., `min_version: ">=20.0.0"`, `.nvmrc` / `.python-version` / `go.mod` toolchain alignment)
- [ ] **Service & daemon health probes** (Docker daemon reachability, PostgreSQL/Redis local service checks)
- [ ] **`.env` key diffing** — Detect missing keys declared in `.env.example` without ever printing secret values
- [ ] **Shell completions** (`doc completion bash|zsh|fish|powershell`)

#### `v0.3.0` — More Ecosystems & Monorepos
- [ ] **Additional language ecosystems** — Rust (`Cargo.toml`), Ruby (`Gemfile`), Java/Gradle/Maven, and Poetry/uv/Pipenv support
- [ ] **Monorepo & workspace scanning** — Configurable workspace roots (`pnpm-workspace.yaml`, npm workspaces, `go.work`)
- [ ] **Custom user checks** — Declarative command checks in `.dovctor.yaml` for project-specific prerequisites

#### `v1.0.0` — Distribution & Developer Experience
- [ ] **Package manager channels** — Homebrew tap, Scoop, and Winget manifests alongside one-command scripts
- [ ] **Signed releases & provenance** — Sigstore/Cosign build provenance attestations and SBOMs in GitHub Releases
- [ ] **Watch mode & `doc init`** — Interactive `.dovctor.yaml` scaffolding and live re-check mode during onboarding

Have an idea or want to help build one of these? Open an [issue](https://github.com/A-PerfectStranger/dovctor/issues) or pull request!

---

## Contributing

Contributions are welcome! Please run `go test -race ./...`, `go vet ./...`, and `gofmt` before opening a pull request. See [docs/architecture.md](docs/architecture.md#extending-dovctor) for a guide to adding new diagnostic checks.

## License

Dovctor is open-source software licensed under the **[MIT License](LICENSE)**.
