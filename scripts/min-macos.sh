#!/usr/bin/env bash
# Set the bundle's minimum macOS version to 15.0, verify the arm64-only
# target, and re-sign the bundle.
#
#   ./scripts/min-macos.sh build/bin/termiz.app
#
# Wails writes LSMinimumSystemVersion from build/darwin/Info.plist, and its
# build command appends -mmacosx-version-min=10.13 to cgo flags unless one is
# already present. This script enforces the floor after packaging: it corrects
# the plist, rejects a non-arm64 or pre-15 binary, and re-signs, because
# editing Info.plist invalidates Wails' ad-hoc signature.
set -euo pipefail

if [ "$#" -ne 1 ]; then
    printf 'usage: %s <App.app>\n' "$(basename "$0")" >&2
    exit 2
fi

app="$1"
plist="$app/Contents/Info.plist"
min_macos="15.0"

if [ ! -f "$plist" ]; then
    printf 'error: %s not found\n' "$plist" >&2
    exit 1
fi

/usr/libexec/PlistBuddy -c "Set :LSMinimumSystemVersion $min_macos" "$plist" 2>/dev/null ||
    /usr/libexec/PlistBuddy -c "Add :LSMinimumSystemVersion string $min_macos" "$plist"

exe="$(/usr/libexec/PlistBuddy -c 'Print :CFBundleExecutable' "$plist")"
bin="$app/Contents/MacOS/$exe"
if [ ! -f "$bin" ]; then
    printf 'error: %s not found\n' "$bin" >&2
    exit 1
fi

arch="$(lipo -archs "$bin")"
if [ "$arch" != "arm64" ]; then
    printf 'error: expected arm64 app binary, got: %s\n' "$arch" >&2
    exit 1
fi

minos="$(vtool -show-build "$bin" | awk '$1 == "minos" { print $2; exit }')"
if [ "$minos" != "$min_macos" ]; then
    printf 'error: binary minimum macOS is %s, expected %s\n' "${minos:-unknown}" "$min_macos" >&2
    exit 1
fi

# Wails self-signs ad hoc; CODESIGN_IDENTITY supplies a real identity when one
# is configured.
codesign --force --sign "${CODESIGN_IDENTITY:--}" "$app"
codesign --verify --strict "$app"

printf 'macOS %s minimum, %s only: %s\n' "$min_macos" "$arch" "$app"
