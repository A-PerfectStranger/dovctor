#!/bin/sh
# Install a published Dovctor binary without Go. Supports Linux and macOS.
set -eu

repository='https://github.com/A-PerfectStranger/dovctor'
version=${DOVCTOR_VERSION:-latest}
install_dir=${DOVCTOR_INSTALL_DIR:-"${HOME:?HOME must be set}/.local/bin"}
download_dir=''
staged=''

fail() { printf 'Dovctor installer: %s\n' "$*" >&2; exit 1; }
usage() {
    cat <<'EOF'
Install Dovctor from GitHub Releases (no Go or administrator access required).

Usage: sh install.sh [--version vX.Y.Z] [--install-dir DIRECTORY]

Defaults: latest stable release, installed as $HOME/.local/bin/doc.
Environment: DOVCTOR_VERSION, DOVCTOR_INSTALL_DIR.
Platforms: Linux and macOS, AMD64 and ARM64. Use install.ps1 on Windows.
EOF
}

while [ "$#" -gt 0 ]; do
    case "$1" in
        --version|--install-dir)
            [ "$#" -ge 2 ] && [ -n "$2" ] || fail "Missing value for $1"
            case "$1" in
                --version) version=$2 ;;
                --install-dir) install_dir=$2 ;;
            esac
            shift 2 ;;
        -h|--help) usage; exit 0 ;;
        *) fail "Unknown argument: $1 (use --help)" ;;
    esac
done

valid_version() {
    case "$1" in ''|*[!0-9A-Za-z.-]*) return 1 ;; esac
    printf '%s\n' "$1" | LC_ALL=C grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$'
}
if [ "$version" != latest ]; then valid_version "$version" || fail 'Version must be a tag such as v0.1.0 or v0.2.0-rc.1'; fi

case "$(uname -s)" in
    Linux) platform=linux ;;
    Darwin) platform=darwin ;;
    *) fail 'Unsupported operating system. Use install.ps1 on Windows.' ;;
esac
case "$(uname -m)" in
    x86_64|amd64) architecture=amd64 ;;
    aarch64|arm64) architecture=arm64 ;;
    *) fail 'Unsupported architecture; only AMD64 and ARM64 are available.' ;;
esac

if command -v curl >/dev/null 2>&1; then downloader=curl
elif command -v wget >/dev/null 2>&1; then downloader=wget
else fail 'Install curl or wget, then try again.'; fi
if command -v sha256sum >/dev/null 2>&1; then checksum=sha256sum
elif command -v shasum >/dev/null 2>&1; then checksum=shasum
else fail 'A SHA-256 verifier is required (sha256sum or shasum).'; fi

cleanup() {
    if [ -n "$staged" ]; then rm -f "$staged"; fi
    if [ -n "$download_dir" ]; then rm -rf "$download_dir"; fi
}
trap cleanup 0
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP
download_dir=$(mktemp -d "${TMPDIR:-/tmp}/dovctor.XXXXXXXX")

download() {
    if [ "$downloader" = curl ]; then
        curl --fail --location --silent --show-error --proto '=https' --tlsv1.2 \
            --retry 3 --connect-timeout 15 --max-time 180 --output "$2" "$1"
    else
        wget --quiet --https-only --timeout=30 --tries=3 --output-document="$2" "$1"
    fi
}

if [ "$version" = latest ]; then
    download "$repository/releases/latest/download/version.txt" "$download_dir/version.txt" || fail 'No published release found. Check the GitHub Releases page or retry later.'
    version=$(cat "$download_dir/version.txt")
    valid_version "$version" || fail 'The latest release returned an invalid version.'
fi

asset="doc-$platform-$architecture"
base="$repository/releases/download/$version"
printf 'Downloading Dovctor %s for %s/%s...\n' "$version" "$platform" "$architecture"
download "$base/$asset" "$download_dir/$asset" || fail "Could not download $asset for $version"
download "$base/checksums.txt" "$download_dir/checksums.txt" || fail 'Could not download release checksums.'
expected=$(awk -v asset="$asset" '$2 == asset { print $1; count++ } END { if (count != 1) exit 1 }' "$download_dir/checksums.txt") || fail 'Missing or duplicate binary checksum.'
printf '%s\n' "$expected" | LC_ALL=C grep -Eq '^[0-9a-fA-F]{64}$' || fail 'Invalid SHA-256 checksum.'
if [ "$checksum" = sha256sum ]; then
    actual=$(sha256sum "$download_dir/$asset" | awk '{print $1}')
else
    actual=$(shasum -a 256 "$download_dir/$asset" | awk '{print $1}')
fi
[ "$actual" = "$expected" ] || fail 'Checksum mismatch. The existing installation was left unchanged.'

case "$install_dir" in /*) ;; *) install_dir="$(pwd)/$install_dir" ;; esac
mkdir -p "$install_dir"
target="$install_dir/doc"
[ ! -d "$target" ] && [ ! -L "$target" ] || fail "Refusing to replace a directory or symlink: $target"
# Stage on the destination filesystem so replacement is a single rename.
staged=$(mktemp "$install_dir/.doc.XXXXXXXX")
cp "$download_dir/$asset" "$staged"
chmod 755 "$staged"
mv -f "$staged" "$target"
staged=''
printf 'Installed Dovctor %s at %s\n' "$version" "$target"
case ":${PATH:-}:" in
    *":$install_dir:"*) printf 'Run: doc scan\n' ;;
    *) printf 'Add this directory to your PATH, then run doc scan: %s\n' "$install_dir" ;;
esac
