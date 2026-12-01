#!/usr/bin/env bash
# Print per-package coverage and enforce a floor for the packages that carry
# configuration, keybinding, state and theme behaviour.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

minimum=80
packages=(config cli keys state themes)
failed=0

printf '==> coverage floor: %s%%\n' "$minimum"
for name in "${packages[@]}"; do
    line="$(go test -cover "./internal/$name/" | tail -1)"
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

printf '==> full coverage\n'
go test -cover ./...

exit "$failed"
