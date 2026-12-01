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

Open Termiz from Applications; it starts a login shell in a terminal window.
The bundle also answers informational flags from a terminal:

```bash
/Applications/termiz.app/Contents/MacOS/termiz --help
/Applications/termiz.app/Contents/MacOS/termiz --version
```

| Argument | Description |
| --- | --- |
| `-h`, `--help`, `help` | Show usage and the configuration path |
| `-V`, `--version`, `version` | Print the version |
| `themes` | List theme names, `Default` first, one per line |
| _(none)_ | Open the terminal window |

Configuration is optional. Termiz reads `$XDG_CONFIG_HOME/termiz/config.toml`
(`~/.config/termiz/config.toml` by default) when it exists and never writes to
it; a missing file means the defaults.

The window starts maximized unless `window.maximize` is off. ⌘, opens the
configuration file in `$VISUAL`, then `$EDITOR`, then the system text editor,
creating it with a comment header on first use; ⌘⇧, re-reads it. ⌘W closes the
window, ⌘Q quits, and with `window.confirm_on_quit` enabled closing while the
shell is still running asks first. A shell that exits on its own closes the
window without a prompt.

The shell is `terminal.shell`, then `$SHELL`, then the macOS login shell, then
zsh — never `/bin/sh` — and gets `-l` only when it is a known shell, so
`~/.zprofile` runs. `TERM_PROGRAM=termiz`, `TERM_PROGRAM_VERSION`, and a
`COLORFGBG` matching the theme are exported. The last directory the shell was
in is stored in `$XDG_STATE_HOME/termiz/state.toml` (mode 0600) and restored on
the next launch unless `terminal.dir` pins one; a deleted directory falls back
to home.

`font.family`, `font.size`, `font.line_height`, `theme.name`,
`terminal.scrollback_rows`, and the cursor keys apply to the terminal, and
⌘⇧, re-applies only the keys that changed, along with the window chrome,
background and maximize state. Geometry, `terminal.shell`, `terminal.dir`,
OSC 52 and the download directory need a restart; the reload logs list what
was applied and what waits for the next launch. With `terminal.cursor_lock` on,
programs cannot change the cursor shape.

`[keybindings]` rebinds or unbinds the keyboard actions:

```toml
[keybindings]
copy = "Cmd+C, Ctrl+Shift+C"
"find.next-match" = "Cmd+Enter"   # namespaced names must be quoted in TOML
hints = "none"                     # none/off/empty lets the key reach the program
```

⌘F opens an in-window search bar with a regex toggle, a case-sensitivity
toggle, the match count, and next/previous navigation; ⌘= / ⌘- / ⌘0 zoom the
font, and PageUp/PageDown/Shift+Home/Shift+End scroll. Bindings are validated
at load and on reload: unknown actions, bad chords and collisions are logged
and dropped deterministically.

Links in output are Cmd-clickable — OSC 8 hyperlinks and detected URLs open in
the browser. Programs can raise macOS notifications (OSC 9 and OSC 777) and
report progress (OSC 9;4), which shows as a thin bar above the terminal. The
clipboard is writable by programs only when `terminal.allow_osc52 = true`, and
OSC 1337 file transfers are saved to `terminal.download_dir` when set, never
overwriting an existing file; both settings need a restart. Inline Sixel and
iTerm2 images render in place.

⌘⇧Space enters vi-style copy mode (h j k l, w/b, 0/$, g/G, Ctrl+U/D, v/V,
y yank, / and ? search, n/N for matches, Esc to exit). ⌘⇧U labels URLs and
paths on screen, ⌘⇧Y labels them for copying. With OSC 133 semantic prompts,
⌘↑/⌘↓ jump between prompts, ⌘⇧E jumps to the last failed command and shows its
exit code (Enter copies the command), and ⌘⇧O selects the last command's
output.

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
