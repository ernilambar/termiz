<p align="center">
  <img src="build/appicon.svg" width="128" alt="Termiz app icon">
</p>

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

## License

[MIT](LICENSE) © [Nilambar Sharma](https://www.nilambar.net)
