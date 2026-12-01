# Install

Termiz runs on macOS 15 (Sequoia) or later on Apple silicon. Intel Macs and
universal binaries are not supported, and the app does not run under Rosetta.

## Homebrew

```sh
brew tap ernilambar/tap
brew install --cask termiz
```

Upgrade with `brew upgrade --cask termiz`. The cask installs the same release
zip and requires macOS 15 on Apple silicon.

## From a release

Download `Termiz-macos-arm64.zip` and `SHA256SUMS` from the
[latest release](https://github.com/ernilambar/termiz/releases/latest).

Verify the archive before opening it:

```sh
shasum -a 256 -c SHA256SUMS
```

`SHA256SUMS` only contains the zip name, so run this in the folder holding both
files. It must print `OK`.

Unzip and move the app into `/Applications`:

```sh
unzip Termiz-macos-arm64.zip
mv Termiz.app /Applications/
```

Or double-click the zip in Finder and drag `Termiz.app` onto Applications.

### First launch and Gatekeeper

The released bundle is ad-hoc signed and not notarized. macOS therefore blocks
the first launch with a "cannot be opened because the developer cannot be
verified" warning.

- Right-click `Termiz.app` in Finder and choose **Open**, then confirm. This is
  enough once per installation.
- Or open System Settings → Privacy & Security, scroll down, and click
  **Open Anyway** for Termiz.

Removing the quarantine attribute also works, but skips the prompt entirely:

```sh
xattr -d com.apple.quarantine /Applications/Termiz.app
```

Only do this when the archive checksum above matched.

## From source

See [CONTRIBUTING.md](../CONTRIBUTING.md#setup) for requirements and setup.

## Command line

The bundle also answers informational flags when run from a terminal:

```sh
/Applications/Termiz.app/Contents/MacOS/termiz --help
/Applications/Termiz.app/Contents/MacOS/termiz --version
/Applications/Termiz.app/Contents/MacOS/termiz -h        # same as --help
/Applications/Termiz.app/Contents/MacOS/termiz -V        # same as --version
/Applications/Termiz.app/Contents/MacOS/termiz themes    # theme names, Default first
```

The words `help`, `version` and `themes` behave the same as the flags. `help`
also prints the configuration path and whether the file exists. Running without
arguments opens the terminal window.

## Uninstall

Quit Termiz, then drag `Termiz.app` from Applications to the Trash. To also
remove its configuration, saved state and log:

```sh
rm -rf ~/.config/termiz ~/.local/state/termiz
rm -f ~/Library/Logs/termiz.log
```

Terminal sessions exist only in memory and are lost when a shell exits or the
app quits.
