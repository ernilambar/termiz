#!/usr/bin/env bash
# Print per-package coverage and enforce a floor for the packages that carry
# configuration, keybinding, state and theme behaviour.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

minimum=80
packages=(config cli keys state themes)
failed=0

# One test run supplies every package line; re-running go test per package
# would execute the suite once per package plus once more for the full output.
# CI sets COVERAGE_REPORT to the output gate.sh already produced, so the tests
# run once across both steps.
printf '==> coverage floor: %s%%\n' "$minimum"
if [ -n "${COVERAGE_REPORT:-}" ] && [ -f "$COVERAGE_REPORT" ]; then
    coverage="$(cat "$COVERAGE_REPORT")"
else
    coverage="$(go test -cover ./...)"
fi
printf '%s\n' "$coverage"

for name in "${packages[@]}"; do
    line="$(printf '%s\n' "$coverage" | sed -n "\#/internal/$name[[:space:]]#p" | tail -1)"
    printf '%s\n' "$line"

    percent="$(printf '%s' "$line" | sed -n 's/.*coverage: \([0-9.]*\)%.*/\1/p')"
    if [ -z "$percent" ]; then
        printf 'error: could not read coverage for %s\n' "$name" >&2
        failed=1
        continue
    fi
    if ! awk "BEGIN { exit !($percent >= $minimum) }"; then
        printf 'error: %s coverage %s%% is below %s%%\n' "$name" "$percent" "$minimum" >&2
        failed=1
    fi
done

exit "$failed"
