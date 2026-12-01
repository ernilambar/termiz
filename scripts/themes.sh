#!/usr/bin/env bash
# Regenerate internal/themes/themes.gen.json from a pinned upstream snapshot.
#
#   ./scripts/themes.sh
#
# The iTerm2-Color-Schemes repository is MIT licensed, Copyright (c) 2011 to
# Present Mark Badolato. Only the generated JSON is committed; the upstream
# sources are not vendored.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

source="https://github.com/mbadolato/iTerm2-Color-Schemes"
# Pinned to the commit go-term 0.20.0 bundled its themes from, so the name
# list matches the previous app's ~600 themes.
commit="875a82f0fdc773ae45099ce683a11c56bb0f8b3d"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

printf '==> fetch %s@%s\n' "$source" "$commit"
git init -q "$tmp/repo"
git -C "$tmp/repo" remote add origin "$source"
git -C "$tmp/repo" fetch -q --depth 1 origin "$commit"
git -C "$tmp/repo" checkout -q FETCH_HEAD

printf '==> generate\n'
go run ./internal/themes/gen \
    -src "$tmp/repo/ghostty" \
    -out internal/themes/themes.gen.json \
    -source "$source" \
    -commit "$commit"

printf '==> verify\n'
go test ./internal/themes
