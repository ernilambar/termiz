package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultMatchesDocumentedValues(t *testing.T) {
	got := Default()

	if !got.Window.Maximize {
		t.Error("window.maximize = false, want true")
	}
	if got.Window.ConfirmOnQuit {
		t.Error("window.confirm_on_quit = true, want false")
	}
	if got.Window.Width != 1000 || got.Window.Height != 640 {
		t.Errorf("window size = %dx%d, want 1000x640", got.Window.Width, got.Window.Height)
	}
	if got.Window.MinWidth != 400 || got.Window.MinHeight != 240 {
		t.Errorf("window minimum = %dx%d, want 400x240", got.Window.MinWidth, got.Window.MinHeight)
	}
	if got.Window.Padding != 8 {
		t.Errorf("window.padding = %d, want 8", got.Window.Padding)
	}
	if got.Font.Family != "Menlo" || got.Font.Size != 12 || got.Font.LineHeight != 1.0 {
		t.Errorf("font = %+v, want Menlo 12 at 1.0", got.Font)
	}
	if got.Theme.Name != "" {
		t.Errorf("theme.name = %q, want the empty default", got.Theme.Name)
	}
	if got.Terminal.ScrollbackRows != 10000 {
		t.Errorf("terminal.scrollback_rows = %d, want 10000", got.Terminal.ScrollbackRows)
	}
	if got.Terminal.CursorStyle != "block" || !got.Terminal.CursorBlink || got.Terminal.CursorLock {
		t.Errorf("cursor defaults = %+v, want block, blinking, unlocked", got.Terminal)
	}
	if got.Terminal.AllowOSC52 || got.Terminal.DownloadDir != "" {
		t.Errorf("terminal security defaults = %+v, want clipboard and downloads off", got.Terminal)
	}
	if got.Keybindings == nil {
		t.Error("keybindings is nil, want an empty map")
	}
}

func TestLoadMissingFileReturnsDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none", warnings)
	}
	if cfg.Window.Width != Default().Window.Width {
		t.Errorf("width = %d, want the default %d", cfg.Window.Width, Default().Window.Width)
	}
}

func TestLoadEmptyPathReturnsDefaults(t *testing.T) {
	cfg, warnings, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none", warnings)
	}
	if cfg.Terminal.CursorStyle != "block" {
		t.Errorf("cursor style = %q, want block", cfg.Terminal.CursorStyle)
	}
}

func TestLoadDirectoryIsAnError(t *testing.T) {
	dir := t.TempDir()

	if _, _, err := Load(dir); err == nil {
		t.Fatal("Load(dir) error = nil, want a directory error")
	}
}

func TestLoadUnreadableFileIsAnError(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission checks do not apply to root")
	}
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("window.maximize = false\n"), 0o000); err != nil {
		t.Fatalf("write: %v", err)
	}

	if _, _, err := Load(path); err == nil {
		t.Fatal("Load(unreadable) error = nil, want a permission error")
	}
}

func TestWarningString(t *testing.T) {
	cases := []struct {
		warning Warning
		want    string
	}{
		{Warning{Key: "theme.name", Message: `unknown theme "nope"`}, `theme.name: unknown theme "nope"`},
		{Warning{Message: "syntax error"}, "syntax error"},
	}

	for _, c := range cases {
		if got := c.warning.String(); got != c.want {
			t.Errorf("String() = %q, want %q", got, c.want)
		}
	}
}
