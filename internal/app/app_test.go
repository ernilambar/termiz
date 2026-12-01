package app

import (
	"os"
	"testing"

	"termiz/internal/config"
	"termiz/internal/themes"
)

func TestThemeViewDefault(t *testing.T) {
	view := themeView("")

	if view.Name != themes.DefaultName {
		t.Errorf("name = %q, want Default", view.Name)
	}
	if view.Background != "#141418" || view.Foreground != "#e5e5e5" {
		t.Errorf("default colors = %+v", view)
	}
	if len(view.ANSI) != 16 {
		t.Fatalf("ANSI = %d colors, want 16", len(view.ANSI))
	}
	if view.ANSI[1] != "#cd3131" || view.ANSI[15] != "#e5e5e5" {
		t.Errorf("default palette = %v", view.ANSI)
	}
	if view.Light {
		t.Error("default theme is light, want dark")
	}
}

func TestThemeViewBundledTheme(t *testing.T) {
	view := themeView("3024 Day")

	if view.Name != "3024 Day" {
		t.Errorf("name = %q, want 3024 Day", view.Name)
	}
	if view.Background != "#f7f7f7" || view.Foreground != "#4a4543" {
		t.Errorf("colors = %+v", view)
	}
	if len(view.ANSI) != 16 || view.ANSI[0] != "#090300" {
		t.Errorf("palette = %v", view.ANSI)
	}
	if !view.Light {
		t.Error("light theme reported as dark")
	}
	if view.Cursor == "" || view.SelectionBackground == "" || view.CursorAccent == "" {
		t.Errorf("derived colors incomplete: %+v", view)
	}
}

func TestThemeViewIsCaseInsensitiveAndFallsBack(t *testing.T) {
	if got := themeView("solarized darcula").Name; got != "Solarized Darcula" {
		t.Errorf("name = %q, want the canonical name", got)
	}
	if got := themeView("no such theme").Name; got != themes.DefaultName {
		t.Errorf("unknown theme = %q, want Default", got)
	}
}

func TestThemeViewDoesNotShareTheCorpus(t *testing.T) {
	first := themeView("3024 Day")
	first.ANSI[0] = "#ffffff"

	if second := themeView("3024 Day"); second.ANSI[0] != "#090300" {
		t.Errorf("palette was mutated: %q", second.ANSI[0])
	}
}

func TestTerminalSettingsIncludeThemeAndFont(t *testing.T) {
	settings := config.Default()
	settings.Window.Padding = 12
	settings.Font.Family = "Menlo"
	settings.Font.Size = 14
	settings.Font.LineHeight = 1.4
	settings.Font.Weight = 500
	settings.Font.BoldWeight = 800
	settings.Font.LetterSpacing = 2
	settings.Font.Ligatures = true
	settings.Terminal.ScrollbackRows = -1
	settings.Terminal.CursorStyle = "bar"
	settings.Terminal.CursorBlink = false
	settings.Terminal.CursorLock = true
	settings.Terminal.CursorWidth = 3
	settings.Terminal.CursorInactiveStyle = "underline"
	settings.Terminal.OptionIsMeta = true
	settings.Terminal.OptionClickForcesSelection = false
	settings.Terminal.CopyOnSelect = true
	settings.Terminal.RightClickSelectsWord = false
	settings.Terminal.Bell = "notification"
	settings.Theme.Name = "3024 Night"

	view := terminalSettings(settings)
	if view.Padding != 12 || view.FontFamily != "Menlo" || view.FontSize != 14 || view.LineHeight != 1.4 {
		t.Errorf("font/padding = %+v", view)
	}
	if view.FontWeight != 500 || view.FontBoldWeight != 800 || view.LetterSpacing != 2 || !view.Ligatures {
		t.Errorf("font rendering = %+v", view)
	}
	if view.Scrollback != -1 || view.CursorStyle != "bar" || view.CursorBlink || !view.CursorLock {
		t.Errorf("terminal = %+v", view)
	}
	if view.CursorWidth != 3 || view.CursorInactiveStyle != "underline" {
		t.Errorf("cursor rendering = %+v", view)
	}
	if !view.OptionIsMeta || view.OptionClickForcesSelection || !view.CopyOnSelect || view.RightClickSelectsWord {
		t.Errorf("input/selection = %+v", view)
	}
	if view.Bell != "notification" {
		t.Errorf("bell = %q, want notification", view.Bell)
	}
	if view.Theme.Name != "3024 Night" {
		t.Errorf("theme = %q", view.Theme.Name)
	}
	if got := view.Bindings.Global["copy"]; len(got) == 0 || got[0] != "cmd+c" {
		t.Errorf("copy binding = %v, want the shipped default", got)
	}
}

func TestLocalDirectory(t *testing.T) {
	hostname, err := os.Hostname()
	if err != nil {
		t.Fatalf("hostname: %v", err)
	}

	cases := []struct {
		in   string
		want string
	}{
		{"file://localhost/Users/example/Code", "/Users/example/Code"},
		{"file://" + hostname + "/tmp", "/tmp"},
		{"file:///tmp", "/tmp"},
		{"file://otherhost/etc", ""},
		{"http://localhost/tmp", ""},
		{"relative/path", ""},
		{"not a url", ""},
		{"", ""},
	}

	for _, c := range cases {
		if got := localDirectory(c.in); got != c.want {
			t.Errorf("localDirectory(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestColorFGBG(t *testing.T) {
	if got := colorFGBG(config.Default()); got != "15;0" {
		t.Errorf("default COLORFGBG = %q, want 15;0", got)
	}

	light := config.Default()
	light.Theme.Name = "3024 Day"
	if got := colorFGBG(light); got != "0;15" {
		t.Errorf("light COLORFGBG = %q, want 0;15", got)
	}

	dark := config.Default()
	dark.Theme.Name = "3024 Night"
	if got := colorFGBG(dark); got != "15;0" {
		t.Errorf("dark COLORFGBG = %q, want 15;0", got)
	}
}
