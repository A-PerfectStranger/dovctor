# Check reference

## Execution model

Checks run in a stable order: system, development tools, then project checks. All supported project manifests in the scanned directory are recognized, so a repository with a Node.js frontend and Go backend manifests at its root can report both. Subdirectories are not recursively searched.

Every diagnostic subprocess has its own `timeout` (default `5s`; range greater than zero through `1m`). Diagnostic output is capped at 64 KiB. A failed version probe produces a warning for an installed executable. Cancellation stops the scan without writing a partial report. Go commands use `GOTOOLCHAIN=local` to avoid automatic toolchain downloads.

## Tools and versions

Defaults are Git, Python, Docker, Node.js, and Go, all required. Python tries `python3` before `python`. The first executable found is queried using its `version_args`; an empty argument list checks presence only. The version extractor recognizes common numeric versions such as `2.47.0`, `go1.25.5`, and `v22.0.0`. It does not impose minimum versions. A command that fails or returns unrecognized output is a warning rather than a passing version check.

Custom tools require `name` and `command`. Set `alternatives` for executable fallbacks and `required: false` for warnings on absence. The default YAML value for an omitted `required` on a custom tool is false.

## Node.js

`package.json` identifies a Node.js project. Every key in `dependencies` and `devDependencies` must have `node_modules/<name>/package.json`, including scoped packages. Optional and peer dependencies, transitive dependencies, version ranges, hoisted monorepo layouts, and lockfile integrity are outside this check. Yarn PnP layouts are skipped explicitly.

Fix selection uses `pnpm-lock.yaml`, then `yarn.lock`, then `package-lock.json`; otherwise it uses `npm install`. Multiple lockfiles should be resolved manually to keep package manager selection unambiguous. Package managers must already be on PATH.

## Python

Any of `pyproject.toml`, `requirements.txt`, `Pipfile`, `setup.py`, or `setup.cfg` identifies a Python project. Dependency inspection supports `requirements.txt` first, or `[project].dependencies` in `pyproject.toml` when no requirements file exists. Other formats and dynamic dependency declarations are explicitly skipped.

For nonempty supported declarations, the check locates `.venv`, `venv`, or the active `VIRTUAL_ENV`, in that order. It uses isolated Python mode and `importlib.metadata` without importing project packages. Parsing uses `packaging` or pip's bundled packaging library. If neither is available, the check warns. Missing distributions and unsatisfied version constraints fail. Environment markers are evaluated for the selected interpreter.

Requirements includes (`-r`), constraints (`-c`), editable paths, and other pip options are reported as unverified. Extras and direct URLs cannot be fully verified from distribution metadata and produce warnings when the base distribution exists. Transitive requirements, optional dependency groups, and Poetry/Pipenv lockfiles are not inspected. A project with no supported declared dependencies does not require a virtual environment for this check.

Repairs create a missing `.venv` using Python from PATH. A second run can then install requirements. With an existing virtual environment, repairs use `python -m pip install -r requirements.txt`, or `python -m pip install -e .` for a PEP 621 project.

## Go

`go.mod` identifies a Go project. Dovctor parses it without modifying it, obtains `GOMODCACHE` using the Go executable, and checks required module directories for their `go.mod` files. Module path/version escaping is respected. Local replacements must contain a `go.mod` file. Downloadable replacements are checked at the replacement version.

This checks local availability, not module checksums, the complete transitive build graph, toolchain compatibility, or whether the project compiles. A vendor directory is explicitly skipped. Workspace overrides in `go.work` are not interpreted. Run `go mod verify` and your normal build/tests for deeper validation. A missing cache entry offers `go mod download`; a broken local replacement still needs a manual path repair.

## Environment configuration

A `.env.example`, `.env.sample`, `.env.template`, or `.env.dist` automatically requires `.env`. Additional `project.env_files` must be relative paths within the scanned directory. Files are checked for presence and regular file type; contents and variable completeness are not inspected. The first matching suffix supplies a proposed copy fix. Copies use exclusive creation with Unix mode `0600`, reject templates over 1 MiB, and use a rooted filesystem handle to prevent escape through symlinks. Parent directories must already exist.

## TCP ports

Each distinct configured port is briefly bound on IPv4 and IPv6 wildcard addresses and immediately closed. Probes disable address reuse on Unix and request exclusive binding on Windows so a listener on a specific interface cannot be missed. An address-in-use error produces a warning. Permission errors produce an inconclusive warning. Unsupported address families are ignored. This is a point-in-time availability check; another process can claim the port afterward. UDP, process ownership, and the health of an existing service are not checked. Port checks never terminate processes.

## Using scans in CI

```sh
doc scan --format json --output health.json --fail-on warning
```

The complete report is written before exit code `2` is returned for findings. Use `--fail-on error` to allow warnings, or the default `--fail-on never` for informational diagnostics. File output uses a temporary file in the destination directory followed by a rename, so a partial report does not replace the requested report.
