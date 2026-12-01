# Configuration

Termiz reads one optional TOML file and never writes setting values. A missing
file means every default applies.

```
$XDG_CONFIG_HOME/termiz/config.toml      # default ~/.config/termiz/config.toml
```

⌘, opens the file in `$VISUAL`, then `$EDITOR`, then the system text editor. If
it does not exist, Termiz creates the directory and seeds the file with a
comment header only. An existing file is never modified.

`termiz --help` prints the resolved path and whether the file exists.

## Loading

- A syntax error ignores the whole file and applies the defaults, with one
  `config:` warning in the log.
- A bad value (wrong type or out of range) falls back to that key's default and
  logs a `config:` warning naming the replacement; every other key still
  applies.
- Unknown keys are logged and ignored.
- `config_file` includes a base file. A relative path is resolved from the
  including file's directory; `~` and `$VAR` expand. The including file wins
  for every key it sets. Missing targets, include cycles and chains deeper than
  10 files are logged and skipped.
- The app never writes settings back.

## Keys

| Key | Default | Meaning |
| --- | --- | --- |
| `config_file` | `""` | Load this file first as the base |
| `window.maximize` | `true` | Zoom to the visible screen area on launch |
| `window.confirm_on_quit` | `true` | Ask before closing while a shell runs |
| `window.width` / `window.height` | `1000` / `640` | Size when not maximized |
| `window.min_width` / `window.min_height` | `400` / `240` | Minimum size |
| `window.padding` | `8` | Edge inset between window and terminal, 0–64 |
| `font.family` | `Menlo` | Font family; an unavailable family falls back through Menlo, Monaco, SF Mono, monospace |
| `font.size` | `12` | Points, 6–72 |
| `font.line_height` | `1.0` | Row height multiplier, 1.0–2.0 |
| `font.weight` | `400` | Normal text weight, 100–900 or `normal`/`bold` |
| `font.bold_weight` | `700` | Bold text weight, 100–900 or `normal`/`bold` |
| `font.letter_spacing` | `0` | Whole pixels between characters, -5–10 |
| `font.ligatures` | `true` | Use the font's own ligatures (`calt`, `liga`); needs a ligature font |
| `theme.name` | `""` (Default) | One of the bundled themes, case-insensitive; `termiz themes` lists them |
| `terminal.scrollback_rows` | `10000` | `0` = the terminal library default, negative = disabled |
| `terminal.cursor_style` | `block` | `block`, `underline`, or `bar` |
| `terminal.cursor_blink` | `true` | A default programs may change |
| `terminal.cursor_lock` | `false` | Ignore program cursor-shape requests (DECSCUSR) |
| `terminal.cursor_width` | `1` | Bar cursor width in pixels, 1–10 |
| `terminal.cursor_inactive_style` | `outline` | Cursor when unfocused: `outline`, `block`, `bar`, `underline`, `none` |
| `terminal.option_is_meta` | `false` | Option sends Meta instead of composing characters |
| `terminal.option_click_forces_selection` | `true` | Option-drag selects even when a program tracks the mouse |
| `terminal.copy_on_select` | `false` | Copy a mouse selection to the clipboard when released |
| `terminal.right_click_selects_word` | `true` | Right-click selects the word under the pointer |
| `terminal.bell` | `none` | Bell response: `none`, `visual`, or `notification` |
| `terminal.shell` | `""` | Program to run; `~`/`$VAR` expand; a bare name is looked up on the login PATH |
| `terminal.dir` | `""` | Pin the start directory (relative = from home); empty restores the last session's directory |
| `terminal.allow_osc52` | `false` | Let programs write the clipboard |
| `terminal.download_dir` | `""` | Directory for OSC 1337 file transfers; empty disables downloads |

The shell is chosen in this order: `terminal.shell`, `$SHELL`, the macOS login
shell from `dscl`, then zsh. `/bin/sh` is never substituted, and `-l` is passed
only to known shells (zsh, bash, fish, sh, ksh, csh, tcsh, …) so `~/.zprofile`
runs. Programs see `TERM_PROGRAM=termiz`, `TERM_PROGRAM_VERSION`, `TERM=xterm-256color`
and a `COLORFGBG` that matches the theme.

## Keybindings

```toml
[keybindings]
copy = "Cmd+C, Ctrl+Shift+C"
paste = "none"
"find.next-match" = "Cmd+Enter"
"copy-mode.yank" = "z"
```

- Chords join modifiers with `+`: `Cmd`/`Super`/`Meta`, `Ctrl`/`Control`,
  `Alt`/`Opt`/`Option`, `Shift`. Keys may be letters, digits, symbols,
  `F1`–`F25`, or named keys such as `Enter`, `Escape`, `Space`, `PageUp`,
  `Home`, `ArrowLeft`.
- Several chords for one action are comma separated. Matching is
  case-insensitive; the canonical form is `cmd+ctrl+alt+shift+key`.
- `none`, `off`, or an empty value unbinds the action so the key reaches the
  program.
- Action names may be bare (`copy`) or namespaced (`term.copy`,
  `find.next-match`). Namespaced names contain dots, so quote them in TOML.
- Invalid names, bad chords and duplicate chords are logged and dropped.

Defaults:

| Scope | Action | Chords |
| --- | --- | --- |
| global | `copy` | Cmd+C, Ctrl+Shift+C |
| global | `paste` | Cmd+V, Ctrl+Shift+V |
| global | `select-all` | Cmd+A |
| global | `find` | Cmd+F |
| global | `prev-prompt` / `next-prompt` | Cmd+Up / Cmd+Down |
| global | `jump-failure` / `jump-failure-next` | Cmd+Shift+E / Cmd+Ctrl+E |
| global | `select-output` | Cmd+Shift+O |
| global | `scroll-page-up` / `scroll-page-down` | PageUp / PageDown |
| global | `scroll-top` / `scroll-bottom` | Shift+Home / Shift+End |
| global | `font-inc` / `font-dec` / `font-reset` | Cmd+= / Cmd+- / Cmd+0 |
| global | `copy-mode` | Cmd+Shift+Space, Ctrl+Shift+Space |
| global | `hints` / `hints-copy` | Cmd+Shift+U / Cmd+Shift+Y |
| find | `toggle-regex` / `next-match` / `prev-match` | Ctrl+R / Enter / Shift+Enter |
| failure | `copy-failure` | Enter |
| copy mode | `copy-mode.exit` | Escape, q |
| copy mode | `copy-mode.left/down/up/right` | h/j/k/l, arrow keys |
| copy mode | `copy-mode.word-fwd/word-back` | w / b |
| copy mode | `copy-mode.line-start/line-end` | 0 or Home / $ or End |
| copy mode | `copy-mode.top/bottom` | g / Shift+G |
| copy mode | `copy-mode.half-page-up/down` | Ctrl+U / Ctrl+D |
| copy mode | `copy-mode.page-up/down` | PageUp or Ctrl+B / PageDown or Ctrl+F |
| copy mode | `copy-mode.select-char/select-line` | v / Shift+V |
| copy mode | `copy-mode.yank` | y, Enter |
| copy mode | `copy-mode.search-fwd/search-back` | / and ? |
| copy mode | `copy-mode.next-match/prev-match` | n / Shift+N |
| copy mode | `copy-mode.prev-mark/next-mark` | [ / ] |

Scopes are separate, so Enter can navigate find results, copy a failed command
and yank in copy mode without colliding. Within a scope, an explicit binding
beats a default; between two explicit bindings the alphabetically first action
keeps the chord, deterministically.

## Live reload

⌘⇧, re-reads the whole chain off the main thread and applies only what changed:

- live: font family/size/line height/weight/bold weight/letter spacing and
  ligatures, theme, scrollback, cursor style/blink/lock/width/inactive style,
  Option-key and selection behaviour, bell mode, padding, quit confirmation,
  maximize, keybindings;
- next launch: window geometry, minimum sizes, `terminal.shell`,
  `terminal.dir`, `terminal.allow_osc52`, `terminal.download_dir`.

The log lists `reload: applied …`, `reload: restart required: …`, or
`reload: no changes`. A file that cannot be read keeps the running settings.

## Security defaults

- OSC 52 clipboard writes are off unless `terminal.allow_osc52 = true`.
- OSC 1337 downloads are off unless `terminal.download_dir` is set. Names are
  reduced to a base name, files are created mode 0600 and quarantined (Gatekeeper
  checks them before they open), and an existing file is never overwritten (a
  numeric suffix is added instead). One transfer holds at most 7.5 MB; a larger
  one is dropped.
- OSC 7 working-directory reports are accepted only from local `file://` URIs;
  a remote host is ignored.
- The session state file is written atomically with mode 0600.
- Termiz makes no network requests: no telemetry, update check, or remote
  fetch. Links open in the browser only when you Cmd-click them.
