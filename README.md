# Dovctor

**Find out why your development environment isn't ready.**

Dovctor is a Go CLI that checks your machine, installed tools, and project setup. Run `doc scan` to get a readable health report, export JSON for automation, or review available repairs with `doc fix`.

```text
 Dovctor v0.1.0

 SYSTEM
 ✓ Operating system        Windows 11 / amd64
 ✓ Memory                  16.0 GB RAM

 DEVELOPMENT TOOLS
 ✓ Git                     2.47.0
 ✓ Python                  3.13.0
 ✗ Docker                  Not installed
 ✓ Node.js                 22.0.0
 ✓ Go                      1.24.0

 PROJECT
 ✓ Node.js project         Detected
 ✓ Node.js dependencies    Dependencies installed
 ✗ .env                    Missing .env
 ⚠ Port 3000               Already in use (TCP)

 Health score: 77%          8 passed · 1 warnings · 2 failed · 0 skipped
```

The example is illustrative. Actual results come from your machine and project. Colors are enabled in interactive terminals and disabled when piping, with `--no-color`, or when `NO_COLOR` is set.

## Install without Go

Published releases include standalone Linux, macOS, and Windows binaries for AMD64 and ARM64. The installers select your platform, download the latest stable release, and verify its SHA-256 checksum before replacing an existing installation. Administrator access is not required.

**Linux and macOS:**

```sh
curl -fsSL https://github.com/A-PerfectStranger/dovctor/releases/latest/download/install.sh -o install-dovctor.sh && sh install-dovctor.sh
export PATH="$HOME/.local/bin:$PATH"
doc scan
```

The default location is `~/.local/bin/doc`. Keep that directory on your PATH in your shell profile. To pin a release or change the destination:

```sh
sh install-dovctor.sh --version v0.1.0 --install-dir "$HOME/bin"
```

**Windows (PowerShell):**

```powershell
$ErrorActionPreference = 'Stop'
Invoke-WebRequest https://github.com/A-PerfectStranger/dovctor/releases/latest/download/install.ps1 -OutFile install-dovctor.ps1
& .\install-dovctor.ps1
$env:Path = "$env:LOCALAPPDATA\Programs\Dovctor;$env:Path"
doc scan
```

The default location is `%LOCALAPPDATA%\Programs\Dovctor\doc.exe`. Add this directory to your user PATH to keep it available in new terminals. Use `-Version v0.1.0` or `-InstallDir 'C:\your\bin'` to customize installation. If your PowerShell policy requires signed scripts, follow your organization's policy or download and verify a binary manually.

Run the installer again to upgrade. Both installers also accept `DOVCTOR_VERSION` and `DOVCTOR_INSTALL_DIR`; explicit command arguments take priority. Linux/macOS require `curl` or `wget` and `sha256sum` or `shasum`; Windows requires PowerShell 5.1 or later. Installers do not edit shell profiles or user PATH settings.

Release downloads become available after the first version tag has been published successfully. Until then, build from source. See [publishing and manual installation](docs/releases.md) for release instructions, prerelease installation, checksums, and uninstalling.

## Build from source

Requires **Go 1.24 or later**. Linux, macOS, and Windows are supported.

```sh
go mod download
go build -o bin/doc .
./bin/doc scan
```

On Windows, build with `go build -o bin/doc.exe .` and run `./bin/doc.exe scan`. Put the binary on your `PATH` to use `doc` from any project.

```sh
doc scan                         # Scan the current directory
doc scan ./my-project            # Scan a different project
doc -C ./my-project scan         # Equivalent directory flag
doc scan --json                  # JSON to stdout
doc scan --format json -o health.json
doc scan --fail-on error         # CI: exit 2 when a check fails
doc scan --fail-on warning       # CI: exit 2 on warnings or failures
doc fix --dry-run                # Review proposed fixes
doc fix                          # Confirm each fix individually
doc fix --yes                    # Explicitly approve all proposed fixes
doc --help
```

`scan` does not install dependencies or edit project files. It runs version commands, reads manifests and installed package metadata, and briefly binds configured TCP ports to check availability. Tool subprocesses have a configurable timeout. The scan directory is the project root; scanning is not recursive.

## What it checks

| Area | Checks |
| --- | --- |
| System | OS, architecture, and total physical RAM |
| Tools | Git, Python, Docker, Node.js, and Go on `PATH`; parsed version output |
| Node.js | `package.json`, installed direct dependencies and dev dependencies under `node_modules` |
| Python | `requirements.txt` or PEP 621 dependencies in `pyproject.toml`, project virtual environment, installed distributions and version constraints |
| Go | `go.mod`, required modules in the module cache, local replacement paths |
| Configuration | Missing `.env` when an example/template exists, plus configured required files |
| Ports | TCP conflicts on configured ports, including IPv4 and IPv6 where available |

Tools are configurable, so a frontend project can omit Python or Go, or mark Docker optional. Optional missing tools produce warnings. Tool checks establish that the executable runs and returns a version; they do not test services such as the Docker daemon.

Dependency checks have defined limits: Node.js checks package presence, not version ranges or lockfile consistency. Yarn PnP and Go vendor layouts are marked as skipped. Python supports `.venv`, `venv`, and the active `VIRTUAL_ENV`; Poetry, Pipenv, dynamic dependencies, nested requirements files, extras, and direct URL integrity are not fully verified. See [the check reference](docs/checks.md).

## Configuration

Dovctor discovers `.dovctor.yaml` (or `.dovctor.yml`) in the scanned directory. Use `--config path/to/config.yaml` for an explicit file; that path is relative to your current working directory.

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

Omitted fields keep their defaults. Lists replace the defaults; `tools: []` or `project: {ports: []}` disables those checks. Unknown keys, invalid ports, unsafe configuration paths, and invalid timeouts fail with a useful error. The default port list is `[3000]`. The [complete example](configs/dovctor.example.yaml) lists the default tools.

Configuration contains executable tool commands. Inspect project configuration before scanning an unfamiliar repository. Arguments are passed directly to executables, without a shell.

## Repairs

`doc fix` scans first and explains each proposed action. It applies only actions you confirm, then scans again. Press Enter or answer `n` to skip. An absent response never approves a fix. `--dry-run` displays the plan without making changes; `--yes` explicitly opts into all proposed fixes.

Available actions:

- Copy an environment template to a missing configuration file, with private permissions on Unix. Existing files are never overwritten, and copies cannot escape the project through symlinks. Fill in your own values afterward.
- Install Node.js dependencies with npm, pnpm, or Yarn, chosen from the lockfile. npm uses `ci` when a package lock exists.
- Create a missing Python `.venv`. Run `doc fix` again afterward to install dependencies into it.
- Install Python requirements into the detected virtual environment.
- Download missing Go modules with `go mod download`.

Dependency installers can access the network, update project files or lockfiles, and execute package build or lifecycle scripts. Confirm these actions only in projects you trust. Installers run in the scanned directory, have a five-minute timeout, and are not rolled back on failure. Missing system tools and port conflicts receive manual suggestions.

## Reports and exit codes

The health score is the rounded percentage of passing checks, with warnings worth half credit. Failures earn zero; skipped checks are excluded. A scan with no scored checks receives 100%. This is a setup indicator, not a security or application correctness assessment.

JSON contains `version`, `scanned_at` (UTC), `directory`, `projects`, `results`, `summary`, and `health_score`. Each result includes an ID, category, name, status (`pass`, `warn`, `fail`, `skip`), detail, and optional suggestion/fix. Environment file contents are never read into reports. Reports can include local paths and dependency names.

| Exit code | Meaning |
| --- | --- |
| `0` | Command completed; findings alone do not fail a scan by default |
| `1` | Invalid input, execution error, cancellation, or a repair failed |
| `2` | A scan exceeded its explicit `--fail-on` threshold |

## Development

```sh
go test -race ./...
go vet ./...
go build ./...
```

GitHub Actions tests Go 1.24 and 1.25 on Linux, macOS, and Windows. Installer fixture tests run on all three systems. A separate build job produces standalone AMD64 and ARM64 binaries for all three systems as workflow artifacts. Version tags trigger the [release workflow](.github/workflows/release.yml), which publishes binaries, installers, and checksums to GitHub Releases after testing.

```text
dovctor/
├── cmd/                  # Cobra commands
├── internal/
│   ├── checks/           # Tool, project, environment, and port checks
│   ├── config/           # Strict YAML configuration
│   ├── fixer/            # Confirmed repair execution
│   ├── model/            # Shared report types and scoring
│   ├── reporter/         # Lip Gloss terminal and JSON output
│   ├── scanner/          # Scan orchestration
│   └── system/           # OS information and bounded subprocesses
├── configs/
├── docs/
├── .github/workflows/
├── main.go
└── go.mod
```

## Roadmap

The first implementation includes the requested phases. The product version remains `0.1.0` while these features receive real-world validation.

- [x] V0.1 — Detect installed programs.
- [x] V0.2 — Retrieve their versions.
- [x] V0.3 — Recognize Python, Node.js, and Go projects.
- [x] V0.4 — Detect missing dependencies and configurations within the documented check coverage.
- [x] V0.5 — Detect configured TCP port conflicts.
- [x] V0.6 — Generate JSON reports.
- [x] V1.0 scope — Offer supported automatic solutions with user confirmation.
