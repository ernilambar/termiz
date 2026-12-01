# Termiz

A clean terminal for macOS, configured your way.

## Install

Requires macOS 15 (Sequoia) or later on Apple silicon.

```bash
brew tap ernilambar/tap
brew install --cask termiz
```

For the prebuilt app, building from source, Gatekeeper, and uninstall, see
[docs/install.md](docs/install.md).

## Usage

Open Termiz from Applications. The bundle also answers `--help`, `--version`,
and `themes` from a terminal. Everyday shortcuts: ⌘, opens the config, ⌘⇧,
reloads it, ⌘F searches, and ⌘⇧Space enters copy mode.

Configuration is optional and lives in `~/.config/termiz/config.toml`; see
[docs/usage.md](docs/usage.md) and [docs/config.md](docs/config.md).

## Documentation

- [Install](docs/install.md)
- [Usage](docs/usage.md)
- [Configuration](docs/config.md)

## Development

```bash
wails dev                          # dev server with live frontend reload
./scripts/gate.sh                  # quality gate
(cd frontend && pnpm run check)    # Svelte typecheck
(cd frontend && pnpm test)         # frontend unit tests
./scripts/bundle.sh                # quality gate + macOS bundle
```

`./scripts/dev.sh` builds, installs to `/Applications`, and relaunches. See
[CONTRIBUTING.md](CONTRIBUTING.md) for the full command list and release
process.

## License

[MIT](LICENSE) © [Nilambar Sharma](https://www.nilambar.net)
