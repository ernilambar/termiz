package app

import (
	"slices"
	"testing"

	"termiz/internal/config"
)

func TestDiffIdenticalIsEmpty(t *testing.T) {
	settings := config.Default()
	changes := diffConfig(settings, settings)

	if len(changes.applied) != 0 || len(changes.restart) != 0 {
		t.Fatalf("changes = %+v, want none", changes)
	}
}

func TestDiffLiveKeys(t *testing.T) {
	cases := []struct {
		name  string
		apply func(*config.Config)
		want  string
	}{
		{"padding", func(c *config.Config) { c.Window.Padding = 20 }, "window.padding"},
		{"confirm", func(c *config.Config) { c.Window.ConfirmOnQuit = false }, "window.confirm_on_quit"},
		{"maximize", func(c *config.Config) { c.Window.Maximize = false }, "window.maximize"},
		{"font family", func(c *config.Config) { c.Font.Family = "SF Mono" }, "font.family"},
		{"font size", func(c *config.Config) { c.Font.Size = 16 }, "font.size"},
		{"line height", func(c *config.Config) { c.Font.LineHeight = 1.4 }, "font.line_height"},
		{"font weight", func(c *config.Config) { c.Font.Weight = 500 }, "font.weight"},
		{"font bold weight", func(c *config.Config) { c.Font.BoldWeight = 600 }, "font.bold_weight"},
		{"letter spacing", func(c *config.Config) { c.Font.LetterSpacing = 1 }, "font.letter_spacing"},
		{"ligatures", func(c *config.Config) { c.Font.Ligatures = false }, "font.ligatures"},
		{"theme", func(c *config.Config) { c.Theme.Name = "3024 Day" }, "theme.name"},
		{"scrollback", func(c *config.Config) { c.Terminal.ScrollbackRows = 500 }, "terminal.scrollback_rows"},
		{"cursor style", func(c *config.Config) { c.Terminal.CursorStyle = "bar" }, "terminal.cursor_style"},
		{"cursor blink", func(c *config.Config) { c.Terminal.CursorBlink = false }, "terminal.cursor_blink"},
		{"cursor width", func(c *config.Config) { c.Terminal.CursorWidth = 2 }, "terminal.cursor_width"},
		{"inactive cursor", func(c *config.Config) { c.Terminal.CursorInactiveStyle = "none" }, "terminal.cursor_inactive_style"},
		{"option meta", func(c *config.Config) { c.Terminal.OptionIsMeta = true }, "terminal.option_is_meta"},
		{"option click selection", func(c *config.Config) { c.Terminal.OptionClickForcesSelection = false }, "terminal.option_click_forces_selection"},
		{"copy on select", func(c *config.Config) { c.Terminal.CopyOnSelect = true }, "terminal.copy_on_select"},
		{"right click word", func(c *config.Config) { c.Terminal.RightClickSelectsWord = false }, "terminal.right_click_selects_word"},
		{"bell", func(c *config.Config) { c.Terminal.Bell = "visual" }, "terminal.bell"},
		{"keybindings", func(c *config.Config) { c.Bindings.Global["copy"] = []string{"cmd+x"} }, "keybindings"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			old := config.Default()
			fresh := config.Default()
			c.apply(&fresh)

			changes := diffConfig(old, fresh)
			if !slices.Equal(changes.applied, []string{c.want}) {
				t.Errorf("applied = %v, want [%s]", changes.applied, c.want)
			}
			if len(changes.restart) != 0 {
				t.Errorf("restart = %v, want none", changes.restart)
			}
		})
	}
}

func TestDiffRestartKeys(t *testing.T) {
	cases := []struct {
		name  string
		apply func(*config.Config)
		want  string
	}{
		{"width", func(c *config.Config) { c.Window.Width = 1200 }, "window.width"},
		{"height", func(c *config.Config) { c.Window.Height = 800 }, "window.height"},
		{"min width", func(c *config.Config) { c.Window.MinWidth = 500 }, "window.min_width"},
		{"min height", func(c *config.Config) { c.Window.MinHeight = 300 }, "window.min_height"},
		{"shell", func(c *config.Config) { c.Terminal.Shell = "/bin/bash" }, "terminal.shell"},
		{"dir", func(c *config.Config) { c.Terminal.Dir = "/tmp" }, "terminal.dir"},
		{"osc52", func(c *config.Config) { c.Terminal.AllowOSC52 = true }, "terminal.allow_osc52"},
		{"downloads", func(c *config.Config) { c.Terminal.DownloadDir = "/tmp" }, "terminal.download_dir"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			old := config.Default()
			fresh := config.Default()
			c.apply(&fresh)

			changes := diffConfig(old, fresh)
			if !slices.Equal(changes.restart, []string{c.want}) {
				t.Errorf("restart = %v, want [%s]", changes.restart, c.want)
			}
			if len(changes.applied) != 0 {
				t.Errorf("applied = %v, want none", changes.applied)
			}
		})
	}
}

func TestDiffEnablingCursorLockReassertsShape(t *testing.T) {
	old := config.Default()
	fresh := config.Default()
	fresh.Terminal.CursorLock = true

	changes := diffConfig(old, fresh)
	want := []string{"terminal.cursor_lock", "terminal.cursor_style", "terminal.cursor_blink"}
	if !slices.Equal(changes.applied, want) {
		t.Errorf("applied = %v, want %v", changes.applied, want)
	}
}

func TestDiffDisablingCursorLockKeepsShape(t *testing.T) {
	old := config.Default()
	old.Terminal.CursorLock = true
	fresh := config.Default()

	changes := diffConfig(old, fresh)
	if want := []string{"terminal.cursor_lock"}; !slices.Equal(changes.applied, want) {
		t.Errorf("applied = %v, want %v", changes.applied, want)
	}
}

func TestDiffCursorLockDoesNotDuplicateKeys(t *testing.T) {
	old := config.Default()
	fresh := config.Default()
	fresh.Terminal.CursorLock = true
	fresh.Terminal.CursorStyle = "underline"

	changes := diffConfig(old, fresh)
	if len(changes.applied) != 3 {
		t.Fatalf("applied = %v, want three distinct keys", changes.applied)
	}
	counts := make(map[string]int, len(changes.applied))
	for _, key := range changes.applied {
		counts[key]++
	}
	for key, count := range counts {
		if count != 1 {
			t.Errorf("%s appears %d times", key, count)
		}
	}
}

func TestDiffReportingOrderIsStable(t *testing.T) {
	old := config.Default()
	fresh := config.Default()
	fresh.Window.Padding = 12
	fresh.Font.Size = 18
	fresh.Theme.Name = "3024 Day"
	fresh.Terminal.ScrollbackRows = 200

	want := []string{"window.padding", "font.size", "theme.name", "terminal.scrollback_rows"}
	if changes := diffConfig(old, fresh); !slices.Equal(changes.applied, want) {
		t.Errorf("applied = %v, want %v", changes.applied, want)
	}
}

func TestDiffKeybindings(t *testing.T) {
	old := config.Default()
	fresh := config.Default()
	fresh.Bindings.Global["copy"] = []string{"cmd+x"}

	if changes := diffConfig(old, fresh); !slices.Equal(changes.applied, []string{"keybindings"}) {
		t.Errorf("applied = %v, want keybindings", changes.applied)
	}

	// Map identity does not matter; only the resolved chords do.
	other := config.Default()
	other.Bindings.Global["copy"] = []string{"cmd+x"}
	if changes := diffConfig(fresh, other); len(changes.applied) != 0 {
		t.Errorf("applied = %v, want none for equal bindings", changes.applied)
	}
}

func TestDiffLiveAndRestartTogether(t *testing.T) {
	old := config.Default()
	fresh := config.Default()
	fresh.Window.Padding = 12
	fresh.Window.Width = 1200
	fresh.Theme.Name = "3024 Night"

	changes := diffConfig(old, fresh)
	if want := []string{"window.padding", "theme.name"}; !slices.Equal(changes.applied, want) {
		t.Errorf("applied = %v, want %v", changes.applied, want)
	}
	if want := []string{"window.width"}; !slices.Equal(changes.restart, want) {
		t.Errorf("restart = %v, want %v", changes.restart, want)
	}
}
