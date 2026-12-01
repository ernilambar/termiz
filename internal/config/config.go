// Package config defines the typed configuration model and its defaults.
//
// The model mirrors config.toml key for key. Loading reports problems as
// warnings instead of logging from inside the parser, so callers decide how to
// surface them.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Config is the resolved configuration.
type Config struct {
	ConfigFile  string            `toml:"config_file"`
	Window      Window            `toml:"window"`
	Font        Font              `toml:"font"`
	Theme       Theme             `toml:"theme"`
	Terminal    Terminal          `toml:"terminal"`
	Keybindings map[string]string `toml:"keybindings"`
}

// Window holds the window geometry and behaviour keys.
type Window struct {
	Maximize      bool `toml:"maximize"`
	ConfirmOnQuit bool `toml:"confirm_on_quit"`
	Width         int  `toml:"width"`
	Height        int  `toml:"height"`
	MinWidth      int  `toml:"min_width"`
	MinHeight     int  `toml:"min_height"`
	Padding       int  `toml:"padding"`
}

// Font holds the text rendering keys.
type Font struct {
	Family     string  `toml:"family"`
	Size       int     `toml:"size"`
	LineHeight float64 `toml:"line_height"`
}

// Theme holds the color theme key.
type Theme struct {
	Name string `toml:"name"`
}

// Terminal holds the shell and terminal behaviour keys.
type Terminal struct {
	ScrollbackRows int    `toml:"scrollback_rows"`
	CursorStyle    string `toml:"cursor_style"`
	CursorBlink    bool   `toml:"cursor_blink"`
	CursorLock     bool   `toml:"cursor_lock"`
	Shell          string `toml:"shell"`
	Dir            string `toml:"dir"`
	AllowOSC52     bool   `toml:"allow_osc52"`
	DownloadDir    string `toml:"download_dir"`
}

// Warning reports a setting that was ignored, replaced or left at its default.
type Warning struct {
	// Key is the dotted configuration key, empty when the whole file is at
	// fault.
	Key     string
	Message string
}

// String renders the warning as one log line.
func (w Warning) String() string {
	if w.Key == "" {
		return w.Message
	}
	return w.Key + ": " + w.Message
}

// Default returns the documented defaults: maximize on, 1000x640 with a
// 400x240 minimum, 8px padding, Menlo 12 at 1.0 line height, the default
// theme, 10000 scrollback rows, a blinking block cursor, and clipboard
// writes and downloads off.
func Default() Config {
	return Config{
		Window: Window{
			Maximize:      true,
			ConfirmOnQuit: false,
			Width:         1000,
			Height:        640,
			MinWidth:      400,
			MinHeight:     240,
			Padding:       8,
		},
		Font: Font{
			Family:     "Menlo",
			Size:       12,
			LineHeight: 1.0,
		},
		Terminal: Terminal{
			ScrollbackRows: 10000,
			CursorStyle:    "block",
			CursorBlink:    true,
			CursorLock:     false,
		},
		Keybindings: map[string]string{},
	}
}

// Load reads the configuration file at path. A missing file means all
// defaults and is not an error. The TOML parser, the config_file include chain
// and per-key fallback land with the configuration phase; until then an
// existing file is left unread and the defaults stand in.
func Load(path string) (Config, []Warning, error) {
	cfg := Default()
	if path == "" {
		return cfg, nil, nil
	}

	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, nil, nil
		}
		return cfg, nil, fmt.Errorf("read config: %w", err)
	}
	if info.IsDir() {
		return cfg, nil, fmt.Errorf("read config: %s is a directory", path)
	}

	// Open now so an unreadable file is reported instead of being silently
	// replaced by defaults once the parser lands.
	file, err := os.Open(path)
	if err != nil {
		return cfg, nil, fmt.Errorf("read config: %w", err)
	}
	_ = file.Close()

	return cfg, nil, nil
}
