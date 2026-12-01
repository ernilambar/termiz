#!/usr/bin/env bash
# Build the app bundle, install it to /Applications and relaunch it.
#
#   ./scripts/dev.sh             debug build
#   ./scripts/dev.sh --release   release build, same flags as bundle.sh
#
# Installing the bundle is what makes bundle-only behaviour testable: the Dock
# icon, app menu and LaunchServices registration come from the bundle, not
# from a bare binary. The copy already in /Applications is killed first, so its
# running shell is lost.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

usage() {
    cat <<'EOF'
usage: scripts/dev.sh [--release]

  --release  build with the release flags and verify the arm64 arch
EOF
}

release=false
for arg in "$@"; do
    case "$arg" in
        --release) release=true ;;
        -h | --help)
            usage
            exit 0
            ;;
        *)
            printf 'unknown argument: %s\n\n' "$arg" >&2
            usage >&2
            exit 2
            ;;
    esac
done

if ! command -v wails >/dev/null; then
    printf 'error: the wails CLI is required: go install github.com/wailsapp/wails/v2/cmd/wails@latest\n' >&2
    exit 1
fi

if [ "$(uname -s)" != "Darwin" ]; then
    printf 'error: this app targets macOS only (this host is %s)\n' "$(uname -s)" >&2
    exit 1
fi

# hw.optional.arm64 stays 1 on Apple silicon even under Rosetta, where uname -m
# reports x86_64; checking the hardware keeps an Intel build from being tested
# as if it were a supported target.
if [ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" != "1" ]; then
    printf 'error: Apple silicon required; this is an Intel Mac\n' >&2
    exit 1
fi

binary_name="$(plutil -extract outputfilename raw wails.json)"
# The installed bundle carries the display name, matching bundle.sh.
product_name="$(plutil -extract info.productName raw wails.json)"
if [ -z "$binary_name" ] || [ -z "$product_name" ]; then
    printf 'error: wails.json is missing outputfilename or info.productName\n' >&2
    exit 1
fi

# Wails appends -mmacosx-version-min=10.13 to CGO_CFLAGS/CGO_LDFLAGS unless they
# already contain the flag; setting it here compiles every cgo object against
# the macOS 15 floor instead of only the final link.
export CGO_CFLAGS="-mmacosx-version-min=15.0 ${CGO_CFLAGS:-}"
export CGO_LDFLAGS="-mmacosx-version-min=15.0 ${CGO_LDFLAGS:-}"
export MACOSX_DEPLOYMENT_TARGET=15.0

profile="debug"
flags=(-debug)
if $release; then
    profile="release"
    flags=(-trimpath -ldflags "-s -w")
fi

printf '==> wails build (%s)\n' "$profile"
wails build -platform darwin/arm64 -clean "${flags[@]}"

app="$root/build/bin/$binary_name.app"

printf '==> macOS 15 minimum\n'
"$root/scripts/min-macos.sh" "$app"

dest="/Applications/$product_name.app"
lsregister="/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"

# -i also matches a copy installed under the old lowercase bundle name.
if pkill -if "$dest/Contents/MacOS/"; then
    while pgrep -if "$dest/Contents/MacOS/" >/dev/null; do
        sleep 0.1
    done
fi

rm -rf "$dest"
ditto "$app" "$dest"
# Finder only notices a replaced bundle once LaunchServices forgets the old one.
"$lsregister" -f "$dest"

printf 'Installed %s to %s\n' "$app" "$dest"
open "$dest"
