"""Exercise the real installers against local release fixtures, without network access."""
import hashlib
import os
from pathlib import Path
import shlex
import shutil
import stat
import subprocess
import sys
import tempfile
import unittest


ROOT = Path(__file__).resolve().parents[1]
TAG = "v1.2.3"
REPOSITORY = "https://github.com/A-PerfectStranger/dovctor"


class ReleaseFixture(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory(prefix="dovctor-installer-")
        self.addCleanup(self.temporary.cleanup)
        self.root = Path(self.temporary.name)
        self.assets = self.root / "assets"
        self.assets.mkdir()
        self.install_dir = self.root / "installed with spaces"
        self.log = self.root / "requests.txt"
        self.environment = os.environ.copy()
        for key in ("DOVCTOR_VERSION", "DOVCTOR_INSTALL_DIR", "PROCESSOR_ARCHITEW6432"):
            self.environment.pop(key, None)
        self.environment.update(
            FIXTURE_ASSETS=str(self.assets), FIXTURE_LOG=str(self.log),
            TMPDIR=str(self.root), TEMP=str(self.root), TMP=str(self.root),
        )
        for platform in ("linux", "darwin", "windows"):
            for arch in ("amd64", "arm64"):
                asset = f"doc-{platform}-{arch}" + (".exe" if platform == "windows" else "")
                (self.assets / asset).write_bytes(f"fixture binary: {asset}\n".encode())
        (self.assets / "version.txt").write_text(TAG + "\n", encoding="utf-8")
        self.checksums()

    def checksums(self):
        entries = []
        for file in sorted(self.assets.glob("doc-*")):
            entries.append(f"{hashlib.sha256(file.read_bytes()).hexdigest()}  {file.name}\n")
        (self.assets / "checksums.txt").write_text("".join(entries), encoding="utf-8")

    def requests(self):
        return self.log.read_text().splitlines() if self.log.exists() else []


@unittest.skipIf(os.name == "nt", "POSIX installer; Windows is covered separately")
class ShellInstallerTests(ReleaseFixture):
    def setUp(self):
        super().setUp()
        self.tools = self.root / "tools"
        self.tools.mkdir()
        # Restrict PATH to these tools so a missing mock cannot contact GitHub.
        for name in ("awk", "cat", "chmod", "cp", "grep", "mkdir", "mktemp", "mv", "rm"):
            os.symlink(shutil.which(name), self.tools / name)
        self.link_verifier("sha256sum" if shutil.which("sha256sum") else "shasum")
        mock = self.root / "mock.py"
        mock.write_text('''import os, pathlib, shutil, sys
kind, *args = sys.argv[1:]
if kind == "uname":
 print(os.environ.get("FIXTURE_OS", "Linux") if args == ["-s"] else os.environ.get("FIXTURE_ARCH", "x86_64"))
 sys.exit(0)
url = args[-1]
assert url.startswith("https://github.com/A-PerfectStranger/dovctor/releases/")
with open(os.environ["FIXTURE_LOG"], "a") as log: log.write(url + "\\n")
asset = url.rsplit("/", 1)[1]
if asset == os.environ.get("FIXTURE_FAIL"): sys.exit(22)
destination = args[args.index("--output") + 1] if kind == "curl" else next(a.split("=", 1)[1] for a in args if a.startswith("--output-document="))
shutil.copyfile(pathlib.Path(os.environ["FIXTURE_ASSETS"]) / asset, destination)
''', encoding="utf-8")
        for name in ("uname", "curl"):
            self.mock_tool(name, mock)
        self.mock = mock
        self.environment["PATH"] = str(self.tools)

    def link_verifier(self, name):
        actual = shutil.which(name)
        if not actual:
            self.skipTest(f"{name} unavailable")
        os.symlink(actual, self.tools / name)

    def mock_tool(self, name, script):
        path = self.tools / name
        path.write_text(f"#!/bin/sh\nexec {shlex.quote(sys.executable)} {shlex.quote(str(script))} {name} \"$@\"\n")
        path.chmod(0o755)

    def run_installer(self, *args):
        return subprocess.run(
            ["/bin/sh", str(ROOT / "install.sh"), "--install-dir", str(self.install_dir), *args],
            env=self.environment, text=True, capture_output=True, timeout=30,
        )

    def test_latest_platforms_resolve_then_pin_downloads(self):
        for system, machine, platform, arch in (
            ("Linux", "x86_64", "linux", "amd64"),
            ("Linux", "aarch64", "linux", "arm64"),
            ("Darwin", "x86_64", "darwin", "amd64"),
            ("Darwin", "arm64", "darwin", "arm64"),
        ):
            with self.subTest(system=system, machine=machine):
                self.environment.update(FIXTURE_OS=system, FIXTURE_ARCH=machine)
                self.log.unlink(missing_ok=True)
                result = self.run_installer()
                self.assertEqual(result.returncode, 0, result.stderr)
                target = self.install_dir / "doc"
                asset = f"doc-{platform}-{arch}"
                self.assertEqual(target.read_bytes(), (self.assets / asset).read_bytes())
                self.assertEqual(stat.S_IMODE(target.stat().st_mode), 0o755)
                self.assertEqual(self.requests(), [
                    f"{REPOSITORY}/releases/latest/download/version.txt",
                    f"{REPOSITORY}/releases/download/{TAG}/{asset}",
                    f"{REPOSITORY}/releases/download/{TAG}/checksums.txt",
                ])
                self.assertEqual(list(self.install_dir.glob(".doc.*")), [])

    def test_pinned_version_and_environment_options(self):
        self.environment.update(DOVCTOR_VERSION="v0.9.0", DOVCTOR_INSTALL_DIR="ignored")
        result = self.run_installer("--version", TAG)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(len(self.requests()), 2)
        self.assertTrue(all(f"/download/{TAG}/" in url for url in self.requests()))

    def test_invalid_inputs_do_not_download(self):
        for arguments in (("--version", "../../escape"), ("--unknown",), ("--version",)):
            with self.subTest(arguments=arguments):
                self.assertNotEqual(self.run_installer(*arguments).returncode, 0)
                self.assertEqual(self.requests(), [])
        for system, arch in (("FreeBSD", "amd64"), ("Linux", "i686")):
            self.environment.update(FIXTURE_OS=system, FIXTURE_ARCH=arch)
            self.assertNotEqual(self.run_installer().returncode, 0)
            self.assertEqual(self.requests(), [])

    def test_failed_verification_preserves_existing_binary(self):
        self.install_dir.mkdir()
        target = self.install_dir / "doc"
        target.write_bytes(b"existing installation")
        original = (self.assets / "checksums.txt").read_text()
        selected = next(line for line in original.splitlines() if line.endswith("  doc-linux-amd64"))
        for checksum_data in (
            original.replace(selected, "0" * 64 + "  doc-linux-amd64"),
            original.replace(selected, ""),
            original + selected + "\n",
            original.replace(selected, "invalid  doc-linux-amd64"),
        ):
            with self.subTest(checksums=checksum_data[:30]):
                (self.assets / "checksums.txt").write_text(checksum_data)
                result = self.run_installer()
                self.assertNotEqual(result.returncode, 0)
                self.assertEqual(target.read_bytes(), b"existing installation")
                self.assertEqual(list(self.root.glob("dovctor.*")), [])
        self.checksums()
        self.environment["FIXTURE_FAIL"] = "checksums.txt"
        self.assertNotEqual(self.run_installer().returncode, 0)
        self.assertEqual(target.read_bytes(), b"existing installation")

    def test_symlink_is_not_overwritten(self):
        self.install_dir.mkdir()
        other = self.root / "other"
        other.write_bytes(b"keep me")
        (self.install_dir / "doc").symlink_to(other)
        result = self.run_installer()
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual(other.read_bytes(), b"keep me")
        self.assertTrue((self.install_dir / "doc").is_symlink())

    def test_wget_and_macos_checksum_fallback(self):
        (self.tools / "curl").unlink()
        self.mock_tool("wget", self.mock)
        (self.tools / "sha256sum").unlink(missing_ok=True)
        if not (self.tools / "shasum").exists():
            self.link_verifier("shasum")
        result = self.run_installer()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertTrue((self.install_dir / "doc").exists())


@unittest.skipUnless(shutil.which("pwsh"), "PowerShell 7 not installed")
class PowerShellInstallerTests(ReleaseFixture):
    def setUp(self):
        super().setUp()
        self.environment.update(OS="Windows_NT", PROCESSOR_ARCHITECTURE="AMD64")
        self.harness = self.root / "harness.ps1"
        self.harness.write_text('''param([string]$Installer, [string]$Directory, [string]$Version)
$ErrorActionPreference = 'Stop'
function Invoke-WebRequest {
 [CmdletBinding()]
 param([switch]$UseBasicParsing, [string]$Uri, [string]$OutFile, [int]$TimeoutSec)
 if (-not $Uri.StartsWith('https://github.com/A-PerfectStranger/dovctor/releases/')) { throw 'Unexpected download URL' }
 Add-Content -LiteralPath $env:FIXTURE_LOG -Value $Uri
 $asset = $Uri.Split('/')[-1]
 if ($asset -eq $env:FIXTURE_FAIL) { throw 'fixture download failure' }
 Copy-Item -LiteralPath (Join-Path $env:FIXTURE_ASSETS $asset) -Destination $OutFile
}
& $Installer -InstallDir $Directory -Version $Version
''', encoding="utf-8")

    def run_installer(self, version="latest"):
        return subprocess.run(
            [shutil.which("pwsh"), "-NoProfile", "-NonInteractive", "-File", str(self.harness),
             "-Installer", str(ROOT / "install.ps1"), "-Directory", str(self.install_dir), "-Version", version],
            env=self.environment, text=True, capture_output=True, timeout=30,
        )

    def test_latest_architectures_and_upgrade(self):
        for machine, arch in (("AMD64", "amd64"), ("ARM64", "arm64")):
            with self.subTest(machine=machine):
                self.environment["PROCESSOR_ARCHITECTURE"] = machine
                result = self.run_installer()
                self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
                asset = f"doc-windows-{arch}.exe"
                self.assertEqual((self.install_dir / "doc.exe").read_bytes(), (self.assets / asset).read_bytes())
                self.assertIn(f"{REPOSITORY}/releases/download/{TAG}/{asset}", self.requests())
                self.assertEqual(list(self.install_dir.glob(".doc-*.tmp")), [])

    def test_invalid_input_and_unsupported_architecture(self):
        self.assertNotEqual(self.run_installer("../../escape").returncode, 0)
        self.environment["PROCESSOR_ARCHITECTURE"] = "x86"
        self.assertNotEqual(self.run_installer().returncode, 0)
        self.assertEqual(self.requests(), [])

    def test_pinned_version_uses_native_architecture(self):
        self.environment.update(PROCESSOR_ARCHITECTURE="x86", PROCESSOR_ARCHITEW6432="AMD64")
        result = self.run_installer(TAG)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(len(self.requests()), 2)
        self.assertTrue(all(f"/download/{TAG}/" in url for url in self.requests()))

    def test_failed_verification_and_download_preserve_installation(self):
        self.install_dir.mkdir()
        target = self.install_dir / "doc.exe"
        target.write_bytes(b"existing installation")
        (self.assets / "doc-windows-amd64.exe").write_bytes(b"corrupted download")
        result = self.run_installer()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Checksum mismatch", result.stderr)
        self.assertEqual(target.read_bytes(), b"existing installation")
        self.environment["FIXTURE_FAIL"] = "checksums.txt"
        self.assertNotEqual(self.run_installer().returncode, 0)
        self.assertEqual(target.read_bytes(), b"existing installation")


if __name__ == "__main__":
    unittest.main()
