# Usage

Termiz opens one window with one login shell. Closing the window stops the
shell; a shell that exits on its own closes the window. Closing while the
shell runs asks first; set `window.confirm_on_quit = false` to skip the prompt.

## Command line

| Invocation | Behavior |
| --- | --- |
| `termiz` | Open the terminal window |
| `-h`, `--help`, `help` | Usage, configuration path, whether it exists |
| `-V`, `--version`, `version` | Print the version |
| `themes` | List valid theme names, `Default` first, one per line |

Unknown arguments print the usage to stderr and exit 2.

## Menus

- **Termiz → Settings…** (⌘,) opens the configuration file, creating a header
  only if it is missing.
- **Termiz → Reload Configuration** (⌘⇧,) re-reads it and applies live settings.
- **Window → Close** (⌘W), **Minimize** (⌘M), **Zoom**.
- **Termiz → Quit** (⌘Q).
- The standard Edit menu keeps ⌘C/⌘V/⌘A working for the focused view.

## Shell and session

The shell is `terminal.shell`, else `$SHELL`, else the macOS login shell, else
zsh; known shells get `-l`. Programs see `TERM_PROGRAM=termiz` and a theme
matched `COLORFGBG`.

The last directory is saved in `$XDG_STATE_HOME/termiz/state.toml` (mode 0600)
and restored on the next launch. `terminal.dir` pins a directory instead, and a
saved directory that no longer exists falls back to home.

## Display

- `font.family`, `font.size`, `font.line_height` and `theme.name` shape the
  terminal; ⌘= / ⌘- / ⌘0 zoom the font without changing the config.
- ⌘⇧, applies font, theme, scrollback, cursor, padding, maximize and
  keybinding changes to the running session. Geometry and shell/download
  settings wait for the next launch.
- Window chrome and background follow the theme's light/dark character.
- ⌘F opens the search bar: regex toggle (Ctrl+R by default), match case, match
  count, Enter/Shift+Enter for next/previous, Escape to close.

## Keybindings

Every action can be rebound under `[keybindings]`; see
[docs/config.md](config.md#keybindings) for the syntax, scopes and default
tables. `none` sends a key back to the program.

## Copy mode

⌘⇧Space enters vi-style copy mode. The status bar shows mode and cursor
position.

| Key | Action |
| --- | --- |
| h j k l, arrows | Move |
| w / b | Next / previous word |
| 0, Home / $, End | Line start / end |
| g / G | Top / bottom |
| Ctrl+U / Ctrl+D | Half page |
| PageUp / PageDown | Full page |
| v / V | Character / line selection |
| y, Enter | Yank to the clipboard and exit |
| / and ? | Search forward / backward |
| n / N | Next / previous search match |
| [ / ] | Previous / next prompt mark |
| q, Esc | Exit |

Without a visual selection, yank copies the current line. Every key is
rebindable as `copy-mode.*`.

## Hints

- ⌘⇧U labels URLs and paths visible on screen; type a label to open a URL in
  the browser or copy a path.
- ⌘⇧Y labels them for copying only.
- Escape dismisses the labels; any unmatched letter cancels.

## Prompts and failures

When the shell emits OSC 133 semantic prompts:

- ⌘↑ / ⌘↓ jump to the previous / next prompt.
- ⌘⇧E jumps to the most recent failed command and shows its exit code and
  command text. Enter copies that command; Escape dismisses the box.
- ⌘Ctrl+E walks to older failures.
- ⌘⇧O selects the last command's output.

## Links, images and integrations

- Cmd-click OSC 8 hyperlinks and detected URLs to open them in the browser.
- Sixel and iTerm2 inline images render in place.
- Programs can post macOS notifications (OSC 9, OSC 777) and report progress
  (OSC 9;4), shown as a thin bar above the terminal. At most one notification
  is shown per second; extras are dropped.
- Desktop notifications also fire when a command that ran for 10 seconds or
  more finishes while the window is in the background.
- OSC 22 pointer shapes change the terminal cursor.
- Mouse: drag to select, double-click a word, triple-click a line; the trackpad
  and wheel scroll the scrollback with momentum.

## Clipboard and downloads (opt-in)

- `terminal.allow_osc52 = true` lets programs write the clipboard (OSC 52).
- `terminal.download_dir = "/path"` lets OSC 1337 file transfers save there.
  The directory is created on first use; files are mode 0600 and never
  overwrite an existing name.
- Both settings take effect on the next launch; the reload log says so.

## Files and logs

| Path | Purpose |
| --- | --- |
| `~/.config/termiz/config.toml` | Configuration (read-only to the app) |
| `~/.local/state/termiz/state.toml` | Last shell directory, mode 0600 |
| `~/Library/Logs/termiz.log` | Log, visible in Console.app, truncated past 1 MiB at launch |

The log mirrors stderr, prefixes configuration problems with `config:`, and
records reload results, downloads and notification errors. Startup failures are
logged and close the window rather than leaving a dead terminal.
