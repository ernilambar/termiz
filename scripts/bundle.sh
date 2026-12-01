#!/usr/bin/env bash
# Run the quality gate and build the publishable macOS bundle.
#
#   ./scripts/bundle.sh
#
# Produces dist/Termiz.app, dist/Termiz-macos-arm64.zip and dist/SHA256SUMS.
# Only darwin/arm64 is supported: no Intel build, no universal binary.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

if ! command -v wails >/dev/null; then
    printf 'error: the wails CLI is required: go install github.com/wailsapp/wails/v2/cmd/wails@latest\n' >&2
    exit 1
fi

for tool in lipo vtool; do
    if ! command -v "$tool" >/dev/null; then
        printf 'error: %s is required\n' "$tool" >&2
        exit 1
    fi
done

if [ "$(uname -s)" != "Darwin" ]; then
    printf 'error: this app targets macOS only (this host is %s)\n' "$(uname -s)" >&2
    exit 1
fi

# hw.optional.arm64 stays 1 on Apple silicon even under Rosetta, where uname -m
# reports x86_64; checking the hardware keeps an Intel build from passing as
# the supported target.
if [ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" != "1" ]; then
    printf 'error: Apple silicon required; this is an Intel Mac\n' >&2
    exit 1
fi

# wails.json owns the name and version, so a rename or bump is one file.
binary_name="$(plutil -extract outputfilename raw wails.json)"
product_version="$(plutil -extract info.productVersion raw wails.json)"
# The bundle and archive carry the display name; the binary inside stays
# outputfilename.
product_name="$(plutil -extract info.productName raw wails.json)"
if [ -z "$binary_name" ] || [ -z "$product_version" ] || [ -z "$product_name" ]; then
    printf 'error: wails.json is missing outputfilename, info.productVersion or info.productName\n' >&2
    exit 1
fi

# Wails appends -mmacosx-version-min=10.13 to CGO_CFLAGS/CGO_LDFLAGS unless they
# already contain the flag; setting it here compiles every cgo object against
# the macOS 15 floor instead of only the final link.
export CGO_CFLAGS="-mmacosx-version-min=15.0 ${CGO_CFLAGS:-}"
export CGO_LDFLAGS="-mmacosx-version-min=15.0 ${CGO_LDFLAGS:-}"
export MACOSX_DEPLOYMENT_TARGET=15.0

# main.go embeds all:frontend/dist, so the assets must exist before the gate
# compiles the Go packages. wails build below reuses this build via -s.
printf '==> frontend build\n'
(cd frontend && pnpm install --frozen-lockfile && pnpm run build)

printf '==> gate\n'
"$root/scripts/gate.sh"

printf '==> wails build (release)\n'
wails build \
    -s \
    -platform darwin/arm64 \
    -clean \
    -trimpath \
    -ldflags "-s -w"

app="$root/build/bin/$binary_name.app"

printf '==> macOS 15 minimum\n'
"$root/scripts/min-macos.sh" "$app"

printf '==> package\n'
rm -rf dist
mkdir -p dist
ditto "$app" "dist/$product_name.app"
zip="dist/$product_name-macos-arm64.zip"
# --norsrc --noextattr keeps AppleDouble ._* entries out of the archive; the
# signature lives in the Mach-O and CodeResources, not in an xattr.
ditto -c -k --norsrc --noextattr --keepParent "dist/$product_name.app" "$zip"
(cd dist && shasum -a 256 "$product_name-macos-arm64.zip" >SHA256SUMS)

printf '\nbundle:  %s (%s)\narchive: %s\ndigest:  %s\n' \
    "dist/$product_name.app" "$product_version" "$zip" "$(cat dist/SHA256SUMS)"
