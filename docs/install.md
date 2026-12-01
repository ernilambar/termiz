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

Download `termiz-macos-arm64.zip` and `SHA256SUMS` from the
[latest release](https://github.com/ernilambar/termiz/releases/latest).

Verify the archive before opening it:

```sh
shasum -a 256 -c SHA256SUMS
```

`SHA256SUMS` only contains the zip name, so run this in the folder holding both
files. It must print `OK`.

Unzip and move the app into `/Applications`:

```sh
unzip termiz-macos-arm64.zip
mv termiz.app /Applications/
```

Or double-click the zip in Finder and drag `termiz.app` onto Applications.

### First launch and Gatekeeper

The released bundle is ad-hoc signed and not notarized. macOS therefore blocks
the first launch with a "cannot be opened because the developer cannot be
verified" warning.

- Right-click `termiz.app` in Finder and choose **Open**, then confirm. This is
  enough once per installation.
- Or open System Settings → Privacy & Security, scroll down, and click
  **Open Anyway** for Termiz.

Removing the quarantine attribute also works, but skips the prompt entirely:

```sh
xattr -d com.apple.quarantine /Applications/termiz.app
```

Only do this when the archive checksum above matched.

## From source

Building requires Go, Node.js, pnpm, the Wails CLI, and Xcode Command Line
Tools. See [CONTRIBUTING.md](../CONTRIBUTING.md#install) for the full
requirements and setup.

## Command line

The bundle also answers informational flags when run from a terminal:

```sh
/Applications/termiz.app/Contents/MacOS/termiz --help
/Applications/termiz.app/Contents/MacOS/termiz --version
/Applications/termiz.app/Contents/MacOS/termiz -h        # same as --help
/Applications/termiz.app/Contents/MacOS/termiz -V        # same as --version
/Applications/termiz.app/Contents/MacOS/termiz themes    # theme names, Default first
```

The words `help`, `version` and `themes` behave the same as the flags. `help`
also prints the configuration path and whether the file exists. Running without
arguments opens the terminal window.

## Uninstall

Quit Termiz, then drag `termiz.app` from Applications to the Trash. The app
keeps no data outside its bundle: terminal sessions exist only in memory and
are lost when a shell exits or the app quits.
