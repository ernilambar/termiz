# Termiz

A macOS terminal emulator built with Go and xterm.js.

## Install

Requires macOS 15 (Sequoia) or later on Apple silicon.

### Prebuilt app

Download `termiz-macos-arm64.zip` and `SHA256SUMS` from the
[latest release](https://github.com/ernilambar/termiz/releases/latest):

```bash
shasum -a 256 -c SHA256SUMS
unzip termiz-macos-arm64.zip
mv termiz.app /Applications/
```

The build is ad-hoc signed, so macOS blocks the first launch: right-click the
app and choose **Open**. Full details, including Gatekeeper and uninstall
notes, are in [docs/install.md](docs/install.md).

Homebrew users can install the same release:

```bash
brew tap ernilambar/tap
brew install --cask termiz
```

### From source

Requires Go 1.27.4+, Node.js 20.19+ or 22.12+, pnpm 12, the Wails CLI v2, and
Xcode Command Line Tools.

```bash
git clone git@github.com:ernilambar/termiz.git
cd termiz
go mod download
(cd frontend && pnpm install)
wails dev
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for setup and packaging details.

## Usage

Open Termiz from Applications; it starts a login shell in a single window. The
bundle also answers informational flags from a terminal:

```bash
/Applications/termiz.app/Contents/MacOS/termiz --help
/Applications/termiz.app/Contents/MacOS/termiz --version
/Applications/termiz.app/Contents/MacOS/termiz themes
```

| Argument | Description |
| --- | --- |
| `-h`, `--help`, `help` | Show usage and the configuration path |
| `-V`, `--version`, `version` | Print the version |
| `themes` | List theme names, `Default` first, one per line |
| _(none)_ | Open the terminal window |

Everyday shortcuts: ⌘, opens `~/.config/termiz/config.toml` in your editor,
⌘⇧, reloads it, ⌘F searches, ⌘⇧Space enters vi-style copy mode, ⌘⇧U labels
links and paths, ⌘↑/⌘↓ jump between prompts, and ⌘⇧E shows the last failed
command. The window starts maximized, and the last shell directory is restored
on the next launch.

Configuration is optional and never written by the app. The clipboard is
writable by programs only with `terminal.allow_osc52 = true`; OSC 1337 file
downloads require `terminal.download_dir`. Both are off by default, and the app
makes no network requests.

## Documentation

- [Install](docs/install.md) — release, Gatekeeper, uninstall
- [Usage](docs/usage.md) — menus, shortcuts, copy mode, hints, protocols
- [Configuration](docs/config.md) — every key, defaults, ranges, keybindings, reload, security

## Development

```bash
wails dev                          # dev server with live frontend reload
./scripts/gate.sh                  # quality gate: scripts, gofmt, vet, tests
(cd frontend && pnpm run check)    # Svelte typecheck
(cd frontend && pnpm test)         # frontend unit tests
./scripts/bundle.sh                # quality gate + macOS bundle
```

`./scripts/dev.sh` builds, installs to `/Applications`, and relaunches the
bundle. See [CONTRIBUTING.md](CONTRIBUTING.md) for the full command list and
release process.

The app logs to `~/Library/Logs/termiz.log` (visible in Console.app) and
mirrors every line to stderr when launched from a terminal. The log is
truncated at launch once it passes 1 MiB.

## License

[MIT](LICENSE) © [Nilambar Sharma](https://www.nilambar.net)
