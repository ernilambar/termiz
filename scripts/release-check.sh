#!/usr/bin/env bash
# Verify that a release tag matches wails.json, the single source of truth for
# the version. Usage:
#
#   ./scripts/release-check.sh v0.1.0
#
# GitHub Actions passes the pushed tag (GITHUB_REF_NAME) when no argument is
# given. A tag without the v prefix is accepted.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

tag="${1:-${GITHUB_REF_NAME:-}}"
if [ -z "$tag" ]; then
    printf 'usage: %s <tag>\n' "$(basename "$0")" >&2
    exit 2
fi

case "$tag" in
    v*) version="${tag#v}" ;;
    *) version="$tag" ;;
esac

if ! command -v plutil >/dev/null; then
    printf 'error: plutil is required (macOS)\n' >&2
    exit 1
fi

declared="$(plutil -extract info.productVersion raw wails.json)"
if [ -z "$declared" ]; then
    printf 'error: wails.json is missing info.productVersion\n' >&2
    exit 1
fi

if [ "$version" != "$declared" ]; then
    printf 'error: tag %s does not match wails.json version %s\n' "$tag" "$declared" >&2
    exit 1
fi

printf 'release tag %s matches wails.json %s\n' "$tag" "$declared"
