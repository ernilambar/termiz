// Package paths resolves the directories Termiz reads and writes: the XDG
// configuration and state directories and the macOS log directory.
//
// Every function takes the product name and derives a lowercase directory
// name from it, so the app name stays owned by wails.json.
package paths

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	configFile = "config.toml"
	stateFile  = "state.toml"
)

// DirName normalises a display name into a directory name: "Termiz" becomes
// "termiz" and "My App" becomes "my-app". An empty result falls back to "app".
func DirName(name string) string {
	var b strings.Builder
	dashed := false
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
			dashed = false
		default:
			if !dashed && b.Len() > 0 {
				b.WriteByte('-')
				dashed = true
			}
		}
	}

	dir := strings.Trim(b.String(), "-.")
	if dir == "" {
		return "app"
	}
	return dir
}

// Home returns the user's home directory.
func Home() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("home directory: %w", err)
	}
	return home, nil
}

// ConfigDir returns $XDG_CONFIG_HOME/<name>, defaulting to
// ~/.config/<name>. A relative XDG_CONFIG_HOME is ignored as the XDG base
// directory specification requires.
func ConfigDir(name string) (string, error) {
	return xdgDir("XDG_CONFIG_HOME", ".config", name)
}

// StateDir returns $XDG_STATE_HOME/<name>, defaulting to
// ~/.local/state/<name>.
func StateDir(name string) (string, error) {
	return xdgDir("XDG_STATE_HOME", filepath.Join(".local", "state"), name)
}

// LogDir returns the console-visible macOS log directory, ~/Library/Logs.
func LogDir() (string, error) {
	home, err := Home()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "Logs"), nil
}

// ConfigFile returns <config dir>/config.toml for the product.
func ConfigFile(name string) (string, error) {
	dir, err := ConfigDir(name)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configFile), nil
}

// StateFile returns <state dir>/state.toml for the product.
func StateFile(name string) (string, error) {
	dir, err := StateDir(name)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, stateFile), nil
}

// LogFile returns ~/Library/Logs/<name>.log for the product.
func LogFile(name string) (string, error) {
	dir, err := LogDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, DirName(name)+".log"), nil
}

func xdgDir(env, fallback, name string) (string, error) {
	base := os.Getenv(env)
	if !filepath.IsAbs(base) {
		home, err := Home()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, fallback)
	}
	return filepath.Join(base, DirName(name)), nil
}
