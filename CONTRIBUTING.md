# Contributing

Bug reports, fixes, documentation, and feature work from anyone are welcome.
The project is maintained by
[Nilambar Sharma](https://nilambar.net/) ([@ernilambar](https://github.com/ernilambar)).

## Install

### Requirements

- Go 1.27.4 or later (see `go.mod`)
- Node.js 20.19+ or 22.12+ (Vite's engine range; `frontend/` currently pins
  Vite 8) and pnpm 12 — `corepack enable` provisions the version pinned in
  `frontend/package.json`
- The Wails CLI v2 (see `go.mod` for the matching library version):
  `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- macOS 15 (Sequoia) or later on Apple silicon, plus Xcode Command Line
  Tools — `xcode-select --install`. Wails uses cgo on macOS. Termiz targets
  darwin/arm64 only; Intel Macs, older macOS versions, and universal binaries
  are not supported.

### Set up

```sh
git clone git@github.com:ernilambar/termiz.git
cd termiz
go mod download
(cd frontend && pnpm install)
```

## Develop

```sh
wails dev
```

This starts the Vite dev server and opens the app with live frontend reload.
`wails dev` is the inner loop; the scripts below are for testing the packaged
bundle.

To build, install, and relaunch the app bundle — Dock icon, app menu, and
LaunchServices registration come from the bundle, not from a bare binary:

```sh
./scripts/dev.sh             # debug build
./scripts/dev.sh --release   # release build, same flags as bundle.sh
```

This replaces `/Applications/<Name>.app` and kills the running copy, so any
running session is lost.

`./scripts/bundle.sh` runs the quality gate and builds the publishable
artifacts without installing anything:

```sh
./scripts/bundle.sh          # dist/termiz.app, dist/termiz-macos-arm64.zip, dist/SHA256SUMS
```

`scripts/min-macos.sh` is the shared floor check. Wails appends
`-mmacosx-version-min=10.13` to cgo flags unless one is already present, and
neither script relies on the plist alone: they export
`-mmacosx-version-min=15.0` for every cgo object, then the helper fixes
`LSMinimumSystemVersion`, rejects a non-arm64 or pre-15 binary, and re-signs
the bundle because editing `Info.plist` invalidates Wails' ad-hoc signature.
Both plist templates in `build/darwin/` also declare `15.0` for the plain
`wails build` path.

## Code layout

`main.go` boots Wails, binds the app and embeds `frontend/dist`; it is the
only Go file in the repository root because Wails v2 builds the package at
the project root. `internal/app` holds `App` and the methods bound to the
frontend; new Go features go in their own package under `internal/`. Shared
foundations live in `internal/paths` (XDG config/state and the macOS log
directory), `internal/logging` (the file logger mirrored to stderr),
`internal/config` (the TOML model, defaults, validation and the `config_file`
include chain), `internal/cli` (help, version and theme listing),
`internal/editor` (settings-editor resolution), `internal/dialog` (native
alerts usable off the main thread), `internal/shellpath` (login shell and PATH
probes), `internal/state` (the atomic session-state file and its sampler),
`internal/process` (libproc working-directory reads),
`internal/cursorlock` (DECSCUSR filtering for the cursor lock),
`internal/appearance` (live light/dark window chrome), `internal/keys` (the
action registry and chord parser), `internal/pipe` (output batching and
backpressure), `internal/downloads` (OSC 1337 file writes), `internal/notify`
(macOS notifications) and `internal/themes` (the embedded color corpus). The
app name and version are read from `wails.json` at startup, so its
`info.productName` and `info.productVersion` are the only places to change
them. The terminal UI is a Svelte 5 + Vite + xterm.js app in `frontend/`;
`src/App.svelte` is the root, the terminal lives in `src/lib/Terminal.svelte`,
and chord matching, actions, OSC protocols, copy mode, hints, the search bar
and prompt navigation sit in `src/lib/keys/`, `src/lib/terminal/`,
`src/lib/copymode/`, `src/lib/hints/` and `src/lib/find/`. Frontend unit tests
use vitest (`pnpm test`).
Build metadata lives in `wails.json` (`outputfilename`, `info.productName`,
`info.productVersion`), and the macOS bundle templates live in
`build/darwin/`. `build/appicon.png` is the 1024 px full-bleed, opaque icon
Wails turns into the bundle's `.icns`; macOS applies the rounded icon mask, so
the source stays square. The macOS 15 floor and the arm64-only check are
enforced by `scripts/min-macos.sh` after every bundle build. User documentation
lives in `docs/`: `install.md`, `usage.md` and `config.md`.

The color corpus in `internal/themes/themes.gen.json` is generated, not hand
edited: `./scripts/themes.sh` fetches a pinned commit of
[mbadolato/iTerm2-Color-Schemes](https://github.com/mbadolato/iTerm2-Color-Schemes)
(MIT) and rewrites the file with `internal/themes/gen`.

## Check locally before opening a pull request

Run this from the repository root and make sure it passes:

```sh
./scripts/gate.sh
```

It parses every shell script and runs `gofmt -l`, `go vet ./...` and
`go test ./...`, failing on the first problem. For UI changes, also run:

```sh
(cd frontend && pnpm run check)
(cd frontend && pnpm test)
(cd frontend && pnpm run build)
./scripts/coverage.sh
```

- `scripts/gate.sh` — scripts parse, Go is formatted, vet is clean, tests pass.
- `pnpm run check` — Svelte and TypeScript typecheck.
- `pnpm test` — vitest unit tests for copy mode, hints and navigation.
- `pnpm run build` — production bundle.
- `scripts/coverage.sh` — prints per-package coverage and enforces an 80% floor
  for config, cli, keys, state and themes.

For UI changes, also run `wails dev` and confirm the window and terminal
behave. `./scripts/bundle.sh` runs the same gate and additionally
verifies the arm64/macOS 15 floor on a real build.

## Open a pull request

- Branch off `main`, push your branch, and open a pull request against `main`.
- Write a clear, concise commit message and pull request description explaining
  what changed and why.
- Make sure the checks above pass, and mention anything you could not verify
  locally.

## Release

Maintainers only. `info.productVersion` in `wails.json` is the single source of
truth; never add a version constant in code.

1. Bump `info.productVersion` in `wails.json`.
2. Record the changes in `CHANGELOG.md` and promote the placeholder:

   ```sh
   npx @nilambar/flatlog bullet "Added: …"
   npx @nilambar/flatlog release 0.2.0
   npx @nilambar/flatlog validate 0.2.0
   ```

3. Run the quality gate and build locally:

   ```sh
   ./scripts/gate.sh
   ./scripts/coverage.sh
   ./scripts/bundle.sh
   ./scripts/release-check.sh v0.2.0
   ```

4. Tag and push. The tag starts `.github/workflows/release.yml`, which
   re-checks that the tag matches `wails.json`, validates the changelog, builds
   the arm64/macOS 15 bundle, and publishes `dist/*.zip` with `SHA256SUMS` and
   the changelog notes:

   ```sh
   git tag v0.2.0
   git push origin v0.2.0
   ```

5. Update the Homebrew cask in `ernilambar/homebrew-tap` from
   `packaging/homebrew/termiz.rb`: set the version and the sha256 from
   `dist/SHA256SUMS`. Intel Macs and universal binaries are not supported.

`CI` (`.github/workflows/ci.yml`) runs the gate, frontend checks, coverage
floor, tag/version check and changelog validation on every push and pull
request. Release assets are ad-hoc signed; the install docs cover Gatekeeper.

## Resources

- [Wails documentation](https://wails.io/docs/introduction)
- [Vite documentation](https://vite.dev/guide/)
- [xterm.js documentation](https://xtermjs.org/docs/)
