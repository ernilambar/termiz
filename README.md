<p align="center">
  <img src="build/appicon.svg" width="128" alt="Termiz app icon">
</p>

# Termiz

A clean terminal for macOS, configured your way.

[![Latest release](https://img.shields.io/github/v/release/ernilambar/termiz?label=release&color=blue)](https://github.com/ernilambar/termiz/releases/latest)
[![CI status](https://img.shields.io/github/actions/workflow/status/ernilambar/termiz/ci.yml?branch=main&label=CI)](https://github.com/ernilambar/termiz/actions/workflows/ci.yml)
[![Supported platforms](https://img.shields.io/badge/platform-macOS%2015%2B-blue?logo=apple)](#install)
[![License](https://img.shields.io/github/license/ernilambar/termiz?label=license&color=blue)](LICENSE)

[Install](#install) · [Usage](#usage) · [Configuration](#configuration) · [Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md) · [License](#license)

## Install

Requires macOS 15 (Sequoia) or later on Apple silicon. Intel Macs and universal
binaries are not supported, and the app does not run under Rosetta.

### Homebrew

```sh
brew tap ernilambar/tap
brew install --cask termiz
```

Upgrade with `brew upgrade --cask termiz`. The cask installs the same release
zip and requires macOS 15 on Apple silicon.

### From a release

Download `Termiz-macos-arm64.zip` and `SHA256SUMS` from the
[latest release](https://github.com/ernilambar/termiz/releases/latest), then
verify the archive (both files in the same folder; it must print `OK`):

```sh
shasum -a 256 -c SHA256SUMS
unzip Termiz-macos-arm64.zip
mv Termiz.app /Applications/
```

Or double-click the zip in Finder and drag `Termiz.app` onto Applications.

The released bundle is ad-hoc signed and not notarized, so macOS blocks the
first launch with a "cannot be opened because the developer cannot be verified"
warning.

- Right-click `Termiz.app` in Finder and choose **Open**, then confirm. Enough
  once per installation.
- Or open System Settings → Privacy & Security, scroll down, and click
  **Open Anyway** for Termiz.
- Or drop the quarantine attribute, skipping the prompt entirely (only when the
  checksum matched):

    ```sh
    xattr -d com.apple.quarantine /Applications/Termiz.app
    ```

### From source

See [CONTRIBUTING.md](CONTRIBUTING.md#setup) for requirements and setup.

### Uninstall

Quit Termiz, then drag `Termiz.app` from Applications to the Trash. To also
remove its configuration, saved state and log:

```sh
rm -rf ~/.config/termiz ~/.local/state/termiz
rm -f ~/Library/Logs/termiz.log
```

Terminal sessions exist only in memory and are lost when a shell exits or the
app quits.

## Usage

Termiz opens one window with one login shell. Closing the window stops the
shell; a shell that exits on its own closes the window. Closing while the shell
runs asks first; set `window.confirm_on_quit = false` to skip the prompt.

### Command line

The bundle answers informational flags from a terminal:

```sh
/Applications/Termiz.app/Contents/MacOS/termiz --help
/Applications/Termiz.app/Contents/MacOS/termiz --version
```

| Invocation                   | Behavior                                              |
| ---------------------------- | ----------------------------------------------------- |
| `termiz`                     | Open the terminal window                              |
| `-h`, `--help`, `help`       | Usage, configuration path, whether it exists          |
| `-V`, `--version`, `version` | Print the version                                     |
| `themes`                     | List valid theme names, `Default` first, one per line |

Unknown arguments print the usage to stderr and exit 2.

### Menus

- **Termiz → Settings…** (⌘,) opens the configuration file, creating a header
  only if it is missing.
- **Termiz → Reload Configuration** (⌘⇧,) re-reads it and applies live settings.
- **Window → Close** (⌘W), **Minimize** (⌘M), **Zoom**.
- **Termiz → Quit** (⌘Q).
- The standard Edit menu keeps ⌘C/⌘V/⌘A working for the focused view.

### Shell and session

The shell is `terminal.shell`, else `$SHELL`, else the macOS login shell, else
zsh; known shells get `-l`. Programs see `TERM_PROGRAM=termiz` and a theme
matched `COLORFGBG`.

The last directory is saved in `$XDG_STATE_HOME/termiz/state.toml` (mode 0600)
and restored on the next launch. `terminal.dir` pins a directory instead, and a
saved directory that no longer exists falls back to home.

### Display

- `font.family`, `font.size`, `font.line_height`, `font.weight`,
  `font.bold_weight`, `font.letter_spacing`, `font.ligatures` and `theme.name`
  shape the terminal; ⌘= / ⌘- / ⌘0 zoom the font without changing the config.
- `terminal.cursor_width` and `terminal.cursor_inactive_style` tune the cursor;
  `terminal.cursor_style` and `terminal.cursor_blink` set its shape.
- ⌘⇧, applies font, theme, scrollback, cursor, padding, maximize and keybinding
  changes to the running session. Geometry and shell/download settings wait for
  the next launch.
- Window chrome and background follow the theme's light/dark character.
- Programs can query the theme's colors (OSC 10/11) and hear about light/dark
  changes through DEC mode 2031; `COLORTERM=truecolor` invites 24-bit color.
- ⌘F opens the search bar: regex toggle (Ctrl+R by default), match case, match
  count, Enter/Shift+Enter for next/previous, Escape to close.

### Input and selection

- Option-drag selects text even in programs that track the mouse, such as tmux,
  vim and htop. Set `terminal.option_click_forces_selection = false` to send
  Option-dragging to the program.
- `terminal.option_is_meta = true` makes Option act as Meta instead of composing
  characters such as `å`.
- Right-click selects the word under the pointer; disable it with
  `terminal.right_click_selects_word = false`.
- `terminal.copy_on_select = true` copies a mouse selection when it is released.
  Copy mode and programmatic selections never trigger it.

The terminal bell is silent by default. Set `terminal.bell = "visual"` for a
brief screen flash or `"notification"` for a desktop notification; unsolicited
notification bursts still obey the one-per-second limit.

### Copy mode

⌘⇧Space enters vi-style copy mode. The status bar shows mode and cursor
position.

| Key               | Action                         |
| ----------------- | ------------------------------ |
| h j k l, arrows   | Move                           |
| w / b             | Next / previous word           |
| 0, Home / $, End  | Line start / end               |
| g / G             | Top / bottom                   |
| Ctrl+U / Ctrl+D   | Half page                      |
| PageUp / PageDown | Full page                      |
| v / V             | Character / line selection     |
| y, Enter          | Yank to the clipboard and exit |
| / and ?           | Search forward / backward      |
| n / N             | Next / previous search match   |
| [ / ]             | Previous / next prompt mark    |
| q, Esc            | Exit                           |

Without a visual selection, yank copies the current line. Every key is
rebindable as `copy-mode.*`.

### Hints

- ⌘⇧U labels URLs and paths visible on screen; type a label to open a URL in the
  browser or copy a path.
- ⌘⇧Y labels them for copying only.
- Escape dismisses the labels; any unmatched letter cancels.

### Prompts and failures

When the shell emits OSC 133 semantic prompts:

- ⌘↑ / ⌘↓ jump to the previous / next prompt.
- ⌘⇧E jumps to the most recent failed command and shows its exit code and
  command text. Enter copies that command; Escape dismisses the box.
- ⌘Ctrl+E walks to older failures.
- ⌘⇧O selects the last command's output.

### Links, images and integrations

- Cmd-click OSC 8 hyperlinks and detected URLs to open them in the browser.
- Sixel and iTerm2 inline images render in place.
- Programs can post macOS notifications (OSC 9, OSC 777) and report progress
  (OSC 9;4), shown as a thin bar above the terminal. At most one notification is
  shown per second; extras are dropped.
- Desktop notifications also fire when a command that ran for 10 seconds or more
  finishes while the window is in the background.
- OSC 22 pointer shapes change the terminal cursor.
- Mouse: drag to select, double-click a word, triple-click a line; the trackpad
  and wheel scroll the scrollback with momentum.

### Clipboard and downloads (opt-in)

- `terminal.allow_osc52 = true` lets programs write the clipboard (OSC 52).
- `terminal.copy_on_select = true` copies your own mouse selections; it does not
  require OSC 52 and never runs without a mouse release.
- `terminal.download_dir = "/path"` lets OSC 1337 file transfers save there. The
  directory is created on first use; files are mode 0600 and never overwrite an
  existing name.
- Both settings take effect on the next launch; the reload log says so.

### Files and logs

| Path                               | Purpose                                                     |
| ---------------------------------- | ----------------------------------------------------------- |
| `~/.config/termiz/config.toml`     | Configuration (read-only to the app)                        |
| `~/.local/state/termiz/state.toml` | Last shell directory, mode 0600                             |
| `~/Library/Logs/termiz.log`        | Log, visible in Console.app, truncated past 1 MiB at launch |

The log mirrors stderr, prefixes configuration problems with `config:`, and
records reload results, downloads and notification errors. Startup failures are
logged and close the window rather than leaving a dead terminal.

## Configuration

Termiz reads one optional TOML file and never writes setting values. A missing
file means every default applies.

```
$XDG_CONFIG_HOME/termiz/config.toml      # default ~/.config/termiz/config.toml
```

⌘, opens the file in `$VISUAL`, then `$EDITOR`, then the system text editor. If
it does not exist, Termiz creates the directory and seeds the file with a
comment header only. An existing file is never modified. `termiz --help` prints
the resolved path and whether the file exists.

### Loading

- A syntax error ignores the whole file and applies the defaults, with one
  `config:` warning in the log.
- A bad value (wrong type or out of range) falls back to that key's default and
  logs a `config:` warning naming the replacement; every other key still
  applies.
- Unknown keys are logged and ignored.
- `config_file` includes a base file. A relative path is resolved from the
  including file's directory; `~` and `$VAR` expand. The including file wins for
  every key it sets. Missing targets, include cycles and chains deeper than 10
  files are logged and skipped.
- The app never writes settings back.

### Keys

| Key                                      | Default        | Meaning                                                                                     |
| ---------------------------------------- | -------------- | ------------------------------------------------------------------------------------------- |
| `config_file`                            | `""`           | Load this file first as the base                                                            |
| `window.maximize`                        | `true`         | Zoom to the visible screen area on launch                                                   |
| `window.confirm_on_quit`                 | `true`         | Ask before closing while a shell runs                                                       |
| `window.width` / `window.height`         | `1000` / `640` | Size when not maximized                                                                     |
| `window.min_width` / `window.min_height` | `400` / `240`  | Minimum size                                                                                |
| `window.padding`                         | `8`            | Edge inset between window and terminal, 0–64                                                |
| `font.family`                            | `Menlo`        | Font family; an unavailable family falls back through Menlo, Monaco, SF Mono, monospace     |
| `font.size`                              | `12`           | Points, 6–72                                                                                |
| `font.line_height`                       | `1.0`          | Row height multiplier, 1.0–2.0                                                              |
| `font.weight`                            | `400`          | Normal text weight, 100–900 or `normal`/`bold`                                              |
| `font.bold_weight`                       | `700`          | Bold text weight, 100–900 or `normal`/`bold`                                                |
| `font.letter_spacing`                    | `0`            | Whole pixels between characters, -5–10                                                      |
| `font.ligatures`                         | `true`         | Use the font's own ligatures (`calt`, `liga`); needs a ligature font                        |
| `theme.name`                             | `""` (Default) | One of the bundled themes, case-insensitive; `termiz themes` lists them                     |
| `terminal.scrollback_rows`               | `10000`        | `0` = the terminal library default, negative = disabled                                     |
| `terminal.cursor_style`                  | `block`        | `block`, `underline`, or `bar`                                                              |
| `terminal.cursor_blink`                  | `true`         | A default programs may change                                                               |
| `terminal.cursor_lock`                   | `false`        | Ignore program cursor-shape requests (DECSCUSR)                                             |
| `terminal.cursor_width`                  | `1`            | Bar cursor width in pixels, 1–10                                                            |
| `terminal.cursor_inactive_style`         | `outline`      | Cursor when unfocused: `outline`, `block`, `bar`, `underline`, `none`                       |
| `terminal.option_is_meta`                | `false`        | Option sends Meta instead of composing characters                                           |
| `terminal.option_click_forces_selection` | `true`         | Option-drag selects even when a program tracks the mouse                                    |
| `terminal.copy_on_select`                | `false`        | Copy a mouse selection to the clipboard when released                                       |
| `terminal.right_click_selects_word`      | `true`         | Right-click selects the word under the pointer                                              |
| `terminal.bell`                          | `none`         | Bell response: `none`, `visual`, or `notification`                                          |
| `terminal.shell`                         | `""`           | Program to run; `~`/`$VAR` expand; a bare name is looked up on the login PATH               |
| `terminal.dir`                           | `""`           | Pin the start directory (relative = from home); empty restores the last session's directory |
| `terminal.allow_osc52`                   | `false`        | Let programs write the clipboard                                                            |
| `terminal.download_dir`                  | `""`           | Directory for OSC 1337 file transfers; empty disables downloads                             |

The shell is chosen in this order: `terminal.shell`, `$SHELL`, the macOS login
shell from `dscl`, then zsh. `/bin/sh` is never substituted, and `-l` is passed
only to known shells (zsh, bash, fish, sh, ksh, csh, tcsh, …) so `~/.zprofile`
runs. Programs see `TERM_PROGRAM=termiz`, `TERM_PROGRAM_VERSION`,
`TERM=xterm-256color`, `COLORTERM=truecolor` and a `COLORFGBG` that matches the
theme.

### Keybindings

Every action can be rebound under `[keybindings]`. `none` sends a key back to
the program.

```toml
[keybindings]
copy = "Cmd+C, Ctrl+Shift+C"
paste = "none"
"find.next-match" = "Cmd+Enter"
"copy-mode.yank" = "z"
```

- Chords join modifiers with `+`: `Cmd`/`Super`/`Meta`, `Ctrl`/`Control`,
  `Alt`/`Opt`/`Option`, `Shift`. Keys may be letters, digits, symbols, `F1`–`F25`,
  or named keys such as `Enter`, `Escape`, `Space`, `PageUp`, `Home`,
  `ArrowLeft`.
- Several chords for one action are comma separated. Matching is
  case-insensitive; the canonical form is `cmd+ctrl+alt+shift+key`.
- `none`, `off`, or an empty value unbinds the action so the key reaches the
  program.
- Action names may be bare (`copy`) or namespaced (`term.copy`,
  `find.next-match`). Namespaced names contain dots, so quote them in TOML.
- Invalid names, bad chords and duplicate chords are logged and dropped.

Defaults:

| Scope     | Action                                       | Chords                                |
| --------- | -------------------------------------------- | ------------------------------------- |
| global    | `copy`                                       | Cmd+C, Ctrl+Shift+C                   |
| global    | `paste`                                      | Cmd+V, Ctrl+Shift+V                   |
| global    | `select-all`                                 | Cmd+A                                 |
| global    | `find`                                       | Cmd+F                                 |
| global    | `prev-prompt` / `next-prompt`                | Cmd+Up / Cmd+Down                     |
| global    | `jump-failure` / `jump-failure-next`         | Cmd+Shift+E / Cmd+Ctrl+E              |
| global    | `select-output`                              | Cmd+Shift+O                           |
| global    | `scroll-page-up` / `scroll-page-down`        | PageUp / PageDown                     |
| global    | `scroll-top` / `scroll-bottom`               | Shift+Home / Shift+End                |
| global    | `font-inc` / `font-dec` / `font-reset`       | Cmd+= / Cmd+- / Cmd+0                 |
| global    | `copy-mode`                                  | Cmd+Shift+Space, Ctrl+Shift+Space     |
| global    | `hints` / `hints-copy`                       | Cmd+Shift+U / Cmd+Shift+Y             |
| find      | `toggle-regex` / `next-match` / `prev-match` | Ctrl+R / Enter / Shift+Enter          |
| failure   | `copy-failure`                               | Enter                                 |
| copy mode | `copy-mode.exit`                             | Escape, q                             |
| copy mode | `copy-mode.left/down/up/right`               | h/j/k/l, arrow keys                   |
| copy mode | `copy-mode.word-fwd/word-back`               | w / b                                 |
| copy mode | `copy-mode.line-start/line-end`              | 0 or Home / $ or End                  |
| copy mode | `copy-mode.top/bottom`                       | g / Shift+G                           |
| copy mode | `copy-mode.half-page-up/down`                | Ctrl+U / Ctrl+D                       |
| copy mode | `copy-mode.page-up/down`                     | PageUp or Ctrl+B / PageDown or Ctrl+F |
| copy mode | `copy-mode.select-char/select-line`          | v / Shift+V                           |
| copy mode | `copy-mode.yank`                             | y, Enter                              |
| copy mode | `copy-mode.search-fwd/search-back`           | / and ?                               |
| copy mode | `copy-mode.next-match/prev-match`            | n / Shift+N                           |
| copy mode | `copy-mode.prev-mark/next-mark`              | [ / ]                                 |

Scopes are separate, so Enter can navigate find results, copy a failed command
and yank in copy mode without colliding. Within a scope, an explicit binding
beats a default; between two explicit bindings the alphabetically first action
keeps the chord, deterministically.

### Live reload

⌘⇧, re-reads the whole chain off the main thread and applies only what changed:

- live: font family/size/line height/weight/bold weight/letter spacing and
  ligatures, theme, scrollback, cursor style/blink/lock/width/inactive style,
  Option-key and selection behaviour, bell mode, padding, quit confirmation,
  maximize, keybindings;
- next launch: window geometry, minimum sizes, `terminal.shell`, `terminal.dir`,
  `terminal.allow_osc52`, `terminal.download_dir`.

The log lists `reload: applied …`, `reload: restart required: …`, or
`reload: no changes`. A file that cannot be read keeps the running settings.

### Security defaults

- OSC 52 clipboard writes are off unless `terminal.allow_osc52 = true`.
- OSC 1337 downloads are off unless `terminal.download_dir` is set. Names are
  reduced to a base name, files are created mode 0600 and quarantined (Gatekeeper
  checks them before they open), and an existing file is never overwritten (a
  numeric suffix is added instead). One transfer holds at most 7.5 MB; a larger
  one is dropped.
- OSC 7 working-directory reports are accepted only from local `file://` URIs; a
  remote host is ignored.
- The session state file is written atomically with mode 0600.
- Termiz makes no network requests: no telemetry, update check, or remote fetch.
  Links open in the browser only when you Cmd-click them.

## License

[MIT](LICENSE) © [Nilambar Sharma](https://www.nilambar.net)
