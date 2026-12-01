package app

import (
	"maps"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"termiz/internal/config"
	"termiz/internal/keys"
	"termiz/internal/paths"
)

// configAppliedEvent carries the view settings that changed on reload. The
// view applies only the listed keys, so a runtime font zoom or a program's
// cursor choice survives a reload that did not touch them.
const configAppliedEvent = "config:applied"

// ConfigApplied is the payload of configAppliedEvent.
type ConfigApplied struct {
	Settings TerminalSettings `json:"settings"`
	Changed  []string         `json:"changed"`
}

// liveKeys are the settings a reload applies to the running session, in the
// order they are reported.
var liveKeys = []string{
	"window.padding",
	"window.confirm_on_quit",
	"window.maximize",
	"font.family",
	"font.size",
	"font.line_height",
	"font.weight",
	"font.bold_weight",
	"font.letter_spacing",
	"font.ligatures",
	"theme.name",
	"terminal.scrollback_rows",
	"terminal.cursor_style",
	"terminal.cursor_blink",
	"terminal.cursor_lock",
	"terminal.cursor_width",
	"terminal.cursor_inactive_style",
	"terminal.option_is_meta",
	"terminal.option_click_forces_selection",
	"terminal.copy_on_select",
	"terminal.right_click_selects_word",
	"terminal.bell",
	"keybindings",
}

// restartKeys are settings that only take effect on the next launch, in the
// order they are reported.
var restartKeys = []string{
	"window.width",
	"window.height",
	"window.min_width",
	"window.min_height",
	"terminal.shell",
	"terminal.dir",
	"terminal.allow_osc52",
	"terminal.download_dir",
}

// reloadChanges is the outcome of comparing the running configuration with a
// freshly loaded one.
type reloadChanges struct {
	applied []string
	restart []string
}

// diffConfig reports which keys changed and how each is handled.
func diffConfig(old, fresh config.Config) reloadChanges {
	var changes reloadChanges
	applied := newKeySet()
	restart := newKeySet()

	if old.Window.Padding != fresh.Window.Padding {
		applied.add("window.padding")
	}
	if old.Window.ConfirmOnQuit != fresh.Window.ConfirmOnQuit {
		applied.add("window.confirm_on_quit")
	}
	if old.Window.Maximize != fresh.Window.Maximize {
		applied.add("window.maximize")
	}
	if old.Font.Family != fresh.Font.Family {
		applied.add("font.family")
	}
	if old.Font.Size != fresh.Font.Size {
		applied.add("font.size")
	}
	if old.Font.LineHeight != fresh.Font.LineHeight {
		applied.add("font.line_height")
	}
	if old.Font.Weight != fresh.Font.Weight {
		applied.add("font.weight")
	}
	if old.Font.BoldWeight != fresh.Font.BoldWeight {
		applied.add("font.bold_weight")
	}
	if old.Font.LetterSpacing != fresh.Font.LetterSpacing {
		applied.add("font.letter_spacing")
	}
	if old.Font.Ligatures != fresh.Font.Ligatures {
		applied.add("font.ligatures")
	}
	if old.Theme.Name != fresh.Theme.Name {
		applied.add("theme.name")
	}
	if old.Terminal.ScrollbackRows != fresh.Terminal.ScrollbackRows {
		applied.add("terminal.scrollback_rows")
	}
	if old.Terminal.CursorStyle != fresh.Terminal.CursorStyle {
		applied.add("terminal.cursor_style")
	}
	if old.Terminal.CursorBlink != fresh.Terminal.CursorBlink {
		applied.add("terminal.cursor_blink")
	}
	if old.Terminal.CursorLock != fresh.Terminal.CursorLock {
		applied.add("terminal.cursor_lock")
		if fresh.Terminal.CursorLock {
			// Locking must re-assert the configured shape immediately, even
			// if the style and blink values themselves did not change.
			applied.add("terminal.cursor_style")
			applied.add("terminal.cursor_blink")
		}
	}
	if old.Terminal.CursorWidth != fresh.Terminal.CursorWidth {
		applied.add("terminal.cursor_width")
	}
	if old.Terminal.CursorInactiveStyle != fresh.Terminal.CursorInactiveStyle {
		applied.add("terminal.cursor_inactive_style")
	}
	if old.Terminal.OptionIsMeta != fresh.Terminal.OptionIsMeta {
		applied.add("terminal.option_is_meta")
	}
	if old.Terminal.OptionClickForcesSelection != fresh.Terminal.OptionClickForcesSelection {
		applied.add("terminal.option_click_forces_selection")
	}
	if old.Terminal.CopyOnSelect != fresh.Terminal.CopyOnSelect {
		applied.add("terminal.copy_on_select")
	}
	if old.Terminal.RightClickSelectsWord != fresh.Terminal.RightClickSelectsWord {
		applied.add("terminal.right_click_selects_word")
	}
	if old.Terminal.Bell != fresh.Terminal.Bell {
		applied.add("terminal.bell")
	}
	if !bindingsEqual(old.Bindings, fresh.Bindings) {
		applied.add("keybindings")
	}

	if old.Window.Width != fresh.Window.Width {
		restart.add("window.width")
	}
	if old.Window.Height != fresh.Window.Height {
		restart.add("window.height")
	}
	if old.Window.MinWidth != fresh.Window.MinWidth {
		restart.add("window.min_width")
	}
	if old.Window.MinHeight != fresh.Window.MinHeight {
		restart.add("window.min_height")
	}
	if old.Terminal.Shell != fresh.Terminal.Shell {
		restart.add("terminal.shell")
	}
	if old.Terminal.Dir != fresh.Terminal.Dir {
		restart.add("terminal.dir")
	}
	if old.Terminal.AllowOSC52 != fresh.Terminal.AllowOSC52 {
		restart.add("terminal.allow_osc52")
	}
	if old.Terminal.DownloadDir != fresh.Terminal.DownloadDir {
		restart.add("terminal.download_dir")
	}

	changes.applied = applied.keys
	changes.restart = restart.keys
	return changes
}

// reloadConfiguration re-reads the whole chain off the main thread and applies
// only what changed. An unreadable or unparseable file keeps the running
// settings, so a half-saved edit cannot break the session.
func (a *App) reloadConfiguration() {
	go func() {
		path, err := paths.ConfigFile(a.product.Name)
		if err != nil {
			a.logger.Configf("%v; keeping current settings", err)
			return
		}

		settings, warnings, err := config.Load(path)
		if err != nil {
			a.logger.Configf("%v; keeping current settings", err)
			return
		}
		for _, warning := range warnings {
			a.logger.Configf("%s", warning)
		}

		changes := diffConfig(a.currentSettings(), settings)
		if len(changes.applied) == 0 && len(changes.restart) == 0 {
			a.logger.Printf("reload: no changes")
			return
		}

		a.settingsMu.Lock()
		a.settings = settings
		a.settingsMu.Unlock()

		if len(changes.applied) > 0 {
			a.applyLiveChanges(settings, changes.applied)
			a.logger.Printf("reload: applied %s", strings.Join(changes.applied, ", "))
			runtime.EventsEmit(a.ctx, configAppliedEvent, ConfigApplied{
				Settings: terminalSettings(settings),
				Changed:  changes.applied,
			})
		}
		if len(changes.restart) > 0 {
			a.logger.Printf("reload: restart required: %s", strings.Join(changes.restart, ", "))
		}
	}()
}

// applyLiveChanges performs the backend half of a live reload: window chrome,
// maximize state and cursor locking. The view applies its own keys from the
// event.
func (a *App) applyLiveChanges(settings config.Config, applied []string) {
	for _, key := range applied {
		switch key {
		case "window.maximize":
			if settings.Window.Maximize {
				runtime.WindowMaximise(a.ctx)
			} else {
				runtime.WindowUnmaximise(a.ctx)
			}
		case "theme.name":
			a.applyWindowTheme(settings)
		case "terminal.cursor_lock":
			a.mu.Lock()
			filter := a.filter
			a.mu.Unlock()
			if filter != nil {
				filter.SetLocked(settings.Terminal.CursorLock)
			}
		}
	}
}

// bindingsEqual reports whether two resolved keymaps are identical.
func bindingsEqual(a, b keys.Bindings) bool {
	return maps.EqualFunc(a.Global, b.Global, slices.Equal) &&
		maps.EqualFunc(a.Find, b.Find, slices.Equal) &&
		maps.EqualFunc(a.Failure, b.Failure, slices.Equal) &&
		maps.EqualFunc(a.CopyMode, b.CopyMode, slices.Equal)
}

// keySet collects changed keys once, preserving first-seen order.
type keySet struct {
	seen map[string]bool
	keys []string
}

func newKeySet() *keySet {
	return &keySet{seen: make(map[string]bool, len(liveKeys)+len(restartKeys))}
}

func (s *keySet) add(key string) {
	if s.seen[key] {
		return
	}
	s.seen[key] = true
	s.keys = append(s.keys, key)
}
