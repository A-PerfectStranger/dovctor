# Releases and terminal installation

## Publish a release

The release workflow runs when a tag matching `v*` is pushed. Tags must use `vMAJOR.MINOR.PATCH` with an optional prerelease suffix, such as `v0.2.0-rc.1`. Push the tag at a commit containing the release workflow and installers:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The workflow tests the CLI and installers, cross-compiles all six platform binaries with CGO disabled, and embeds the tag's version in `doc --version`. The publish job has `contents: write`; other jobs have read access. GitHub Actions must be enabled and repository/organization policy must permit the workflow's release permission.

Assets are uploaded to a draft release and published together once all uploads complete. Stable versions become the latest release. Tags with a prerelease suffix produce prereleases and do not change the latest stable release. A failed upload can be retried: the workflow replaces assets in its existing draft. It refuses to alter an already published release; use a new tag for corrections. No release is created just by pushing ordinary branch commits.

The release contains:

| Asset | Platform |
| --- | --- |
| `doc-linux-amd64` | Linux, Intel/AMD 64-bit |
| `doc-linux-arm64` | Linux, ARM64 |
| `doc-darwin-amd64` | macOS, Intel |
| `doc-darwin-arm64` | macOS, Apple Silicon |
| `doc-windows-amd64.exe` | Windows, Intel/AMD 64-bit |
| `doc-windows-arm64.exe` | Windows, ARM64 |
| `install.sh` | Linux/macOS installer |
| `install.ps1` | Windows PowerShell installer |
| `version.txt` | Exact version tag, including its `v` prefix |
| `checksums.txt` | SHA-256 checksums of the other nine assets |

For a local packaging check on Linux, with Go and `sha256sum` installed:

```sh
sh scripts/build-release.sh v0.1.0
(cd dist && sha256sum --check checksums.txt)
./dist/doc-linux-amd64 --version
```

The build script writes to `dist/`, which is ignored by Git. It never publishes anything.

## Install a specific version

The README's default download selects the latest stable installer. Once you have downloaded the installer, use its version argument to choose a binary release. Alternatively, download the installer from the same pinned release:

```sh
curl -fsSL https://github.com/A-PerfectStranger/dovctor/releases/download/v0.1.0/install.sh -o install-dovctor.sh && sh install-dovctor.sh --version v0.1.0
```

PowerShell:

```powershell
$ErrorActionPreference = 'Stop'
Invoke-WebRequest https://github.com/A-PerfectStranger/dovctor/releases/download/v0.1.0/install.ps1 -OutFile install-dovctor.ps1
& .\install-dovctor.ps1 -Version v0.1.0
```

For a prerelease, replace `v0.1.0` with its exact tag in both the download URL and version argument. The `latest` endpoint only resolves stable releases. These example versions must have been published before the commands can work.

## Verification and replacement

For `latest`, each installer first reads the release's `version.txt`, then downloads the binary and checksums from that exact tag. This avoids combining assets from different releases when a new version is published during installation. Missing, duplicate, invalid, or mismatched binary checksums stop installation. Downloads and checksum verification finish before the destination binary is changed. A verified binary is staged in the destination directory and renamed into place; a destination directory or symlink is rejected. Temporary files are removed when installation completes or fails. On Windows, close any running `doc.exe` before upgrading.

Checksums detect corrupted or mismatched downloads. They come from the same GitHub Release as the binary and are not an independent signature. The installer itself is downloaded over HTTPS; you can inspect the downloaded script before running it. Installation requires access to GitHub's release download hosts and redirects.

For a manual Linux/macOS installation, download your platform binary and `checksums.txt` from the same [release](https://github.com/A-PerfectStranger/dovctor/releases). For example, with the Linux AMD64 assets in the current directory:

```sh
grep '  doc-linux-amd64$' checksums.txt | sha256sum --check -
mkdir -p "$HOME/.local/bin"
install -m 755 doc-linux-amd64 "$HOME/.local/bin/doc"
```

Use `shasum -a 256 --check` on macOS if `sha256sum` is unavailable. Only install after verification succeeds. On Windows, compare `(Get-FileHash .\doc-windows-amd64.exe -Algorithm SHA256).Hash` with the matching entry in `checksums.txt`, then place the binary in your chosen directory as `doc.exe`.

## Tests and removal

Installer tests use local release fixtures and mocked download commands. They exercise platform selection, pinned/latest downloads, upgrades, failed downloads and checksums, invalid inputs, and destination paths with spaces. PowerShell cases run when `pwsh` is available; POSIX cases run on Linux/macOS. No release is required and tests never contact GitHub.

```sh
python3 -m unittest discover -s tests -p 'test_install*.py' -v
```

To uninstall, remove the installed `doc` or `doc.exe` file from the directory you chose. Remove any PATH entry you added if that directory is no longer needed. Dovctor's installer does not install a service or background process.
