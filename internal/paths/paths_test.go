package paths

import (
	"path/filepath"
	"testing"
)

func TestDirName(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"Termiz", "termiz"},
		{"My App", "my-app"},
		{"  Spaced  Out  ", "spaced-out"},
		{"Termiz 2!", "termiz-2"},
		{"termiz", "termiz"},
		{"", "app"},
		{"   ", "app"},
	}

	for _, c := range cases {
		if got := DirName(c.name); got != c.want {
			t.Errorf("DirName(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestConfigDirUsesXDG(t *testing.T) {
	home := t.TempDir()
	configHome := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", configHome)

	got, err := ConfigDir("Termiz")
	if err != nil {
		t.Fatalf("ConfigDir: %v", err)
	}
	if want := filepath.Join(configHome, "termiz"); got != want {
		t.Errorf("ConfigDir = %q, want %q", got, want)
	}
}

func TestConfigDirDefaultsToDotConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	got, err := ConfigDir("Termiz")
	if err != nil {
		t.Fatalf("ConfigDir: %v", err)
	}
	if want := filepath.Join(home, ".config", "termiz"); got != want {
		t.Errorf("ConfigDir = %q, want %q", got, want)
	}
}

func TestConfigDirIgnoresRelativeXDG(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "relative/config")

	got, err := ConfigDir("Termiz")
	if err != nil {
		t.Fatalf("ConfigDir: %v", err)
	}
	if want := filepath.Join(home, ".config", "termiz"); got != want {
		t.Errorf("ConfigDir = %q, want %q", got, want)
	}
}

func TestStateDirUsesXDG(t *testing.T) {
	home := t.TempDir()
	stateHome := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", stateHome)

	got, err := StateDir("Termiz")
	if err != nil {
		t.Fatalf("StateDir: %v", err)
	}
	if want := filepath.Join(stateHome, "termiz"); got != want {
		t.Errorf("StateDir = %q, want %q", got, want)
	}
}

func TestStateDirDefaultsToLocalState(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", "")

	got, err := StateDir("Termiz")
	if err != nil {
		t.Fatalf("StateDir: %v", err)
	}
	if want := filepath.Join(home, ".local", "state", "termiz"); got != want {
		t.Errorf("StateDir = %q, want %q", got, want)
	}
}

func TestLogFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	got, err := LogFile("Termiz")
	if err != nil {
		t.Fatalf("LogFile: %v", err)
	}
	if want := filepath.Join(home, "Library", "Logs", "termiz.log"); got != want {
		t.Errorf("LogFile = %q, want %q", got, want)
	}
}

func TestConfigFileAndStateFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_STATE_HOME", "")

	configPath, err := ConfigFile("Termiz")
	if err != nil {
		t.Fatalf("ConfigFile: %v", err)
	}
	if want := filepath.Join(home, ".config", "termiz", "config.toml"); configPath != want {
		t.Errorf("ConfigFile = %q, want %q", configPath, want)
	}

	statePath, err := StateFile("Termiz")
	if err != nil {
		t.Fatalf("StateFile: %v", err)
	}
	if want := filepath.Join(home, ".local", "state", "termiz", "state.toml"); statePath != want {
		t.Errorf("StateFile = %q, want %q", statePath, want)
	}
}
