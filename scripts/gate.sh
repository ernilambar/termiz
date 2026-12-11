#!/usr/bin/env bash
# Run the quality gate shared by CI, bundle.sh and local checks.
#
#   ./scripts/gate.sh
#
# Covers the Go half of the gate. The frontend half runs as part of
# `wails build` (its frontend:build hook is `pnpm run build`, which includes
# svelte-check) and directly via `(cd frontend && pnpm run check)`.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

printf '==> scripts\n'
bash -n scripts/*.sh

printf '==> gofmt\n'
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then
    printf 'error: not gofmt-formatted:\n%s\n' "$unformatted" >&2
    exit 1
fi

printf '==> go vet\n'
go vet ./...

printf '==> go test\n'
if [ -n "${COVERAGE_REPORT:-}" ]; then
    # CI points this at a scratch file so coverage.sh reuses this same run
    # instead of executing the suite a second time.
    go test -cover ./... | tee "$COVERAGE_REPORT"
else
    go test ./...
fi

printf 'gate passed\n'
