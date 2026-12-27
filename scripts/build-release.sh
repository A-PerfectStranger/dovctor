#!/bin/sh
# Build the exact assets consumed by both installers. Run from the repository root.
set -eu

tag=${1:?Usage: scripts/build-release.sh vX.Y.Z}
case "$tag" in ''|*[!0-9A-Za-z.-]*) printf 'Invalid release tag\n' >&2; exit 1 ;; esac
printf '%s\n' "$tag" | LC_ALL=C grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$' || {
    printf 'Invalid release tag: %s\n' "$tag" >&2
    exit 1
}

mkdir -p dist
for platform in linux darwin windows; do
    for architecture in amd64 arm64; do
        extension=''
        if [ "$platform" = windows ]; then extension='.exe'; fi
        CGO_ENABLED=0 GOOS="$platform" GOARCH="$architecture" \
            go build -trimpath -ldflags="-s -w -X main.version=${tag#v}" \
                -o "dist/doc-$platform-$architecture$extension" .
    done
done
cp install.sh install.ps1 dist/
printf '%s\n' "$tag" > dist/version.txt
(
    cd dist
    # An explicit list prevents stale files from becoming part of a release.
    sha256sum doc-linux-amd64 doc-linux-arm64 doc-darwin-amd64 doc-darwin-arm64 \
        doc-windows-amd64.exe doc-windows-arm64.exe install.sh install.ps1 version.txt > checksums.txt
)
