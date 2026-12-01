// Package config defines the typed configuration model and loads it from
// config.toml.
//
// Loading never writes to the file and never refuses to start: a bad value is
// reported as a Warning, only that key falls back to its default, and a file
// with a syntax error is ignored as a whole. Callers decide how to surface
// warnings, so the parser stays free of logging.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"

	"termiz/internal/keys"
	"termiz/internal/themes"
)

const (
	// maxIncludeDepth caps how many config_file hops a load follows.
	maxIncludeDepth = 10

	minFontSize      = 6
	maxFontSize      = 72
	minLineHeight    = 1.0
	maxLineHeight    = 2.0
	minLetterSpacing = -5
	maxLetterSpacing = 10
	minCursorWidth   = 1
	maxCursorWidth   = 10
	maxPadding       = 64
	maxDimension     = 1 << 15
)

var (
	inactiveCursorStyles = []string{"outline", "block", "bar", "underline", "none"}
	bellModes            = []string{"none", "visual", "notification"}
)

// Config is the resolved configuration.
type Config struct {
	ConfigFile  string            `toml:"config_file"`
	Window      Window            `toml:"window"`
	Font        Font              `toml:"font"`
	Theme       Theme             `toml:"theme"`
	Terminal    Terminal          `toml:"terminal"`
	Keybindings map[string]string `toml:"keybindings"`
	// Bindings is Keybindings resolved against the action registry; it is not
	// read from the file.
	Bindings keys.Bindings `toml:"-"`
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
	Family        string  `toml:"family"`
	Size          int     `toml:"size"`
	LineHeight    float64 `toml:"line_height"`
	Weight        int     `toml:"weight"`
	BoldWeight    int     `toml:"bold_weight"`
	LetterSpacing int     `toml:"letter_spacing"`
	Ligatures     bool    `toml:"ligatures"`
}

// Theme holds the color theme key.
type Theme struct {
	Name string `toml:"name"`
}

// Terminal holds the shell and terminal behaviour keys.
type Terminal struct {
	ScrollbackRows             int    `toml:"scrollback_rows"`
	CursorStyle                string `toml:"cursor_style"`
	CursorBlink                bool   `toml:"cursor_blink"`
	CursorLock                 bool   `toml:"cursor_lock"`
	CursorWidth                int    `toml:"cursor_width"`
	CursorInactiveStyle        string `toml:"cursor_inactive_style"`
	OptionIsMeta               bool   `toml:"option_is_meta"`
	OptionClickForcesSelection bool   `toml:"option_click_forces_selection"`
	CopyOnSelect               bool   `toml:"copy_on_select"`
	RightClickSelectsWord      bool   `toml:"right_click_selects_word"`
	Bell                       string `toml:"bell"`
	Shell                      string `toml:"shell"`
	Dir                        string `toml:"dir"`
	AllowOSC52                 bool   `toml:"allow_osc52"`
	DownloadDir                string `toml:"download_dir"`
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
// 400x240 minimum, 8px padding, Menlo 12 at 1.0 line height, normal and bold
// weights at 400/700, ligatures on, the default theme, 10000 scrollback rows,
// a blinking block cursor, Option-drag selection and right-click word
// selection on, copy-on-select off, a silent bell, and clipboard writes and
// downloads off.
func Default() Config {
	return Config{
		Window: Window{
			Maximize:      true,
			ConfirmOnQuit: true,
			Width:         1000,
			Height:        640,
			MinWidth:      400,
			MinHeight:     240,
			Padding:       8,
		},
		Font: Font{
			Family:        "Menlo",
			Size:          12,
			LineHeight:    1.0,
			Weight:        400,
			BoldWeight:    700,
			LetterSpacing: 0,
			Ligatures:     true,
		},
		Terminal: Terminal{
			ScrollbackRows:             10000,
			CursorStyle:                "block",
			CursorBlink:                true,
			CursorLock:                 false,
			CursorWidth:                1,
			CursorInactiveStyle:        "outline",
			OptionIsMeta:               false,
			OptionClickForcesSelection: true,
			CopyOnSelect:               false,
			RightClickSelectsWord:      true,
			Bell:                       "none",
		},
		Keybindings: map[string]string{},
		Bindings:    keys.DefaultBindings(),
	}
}

// Load reads the configuration file at path, following the config_file
// include chain. A missing file means all defaults and is not an error. The
// returned warnings describe every value that was ignored or replaced.
func Load(path string) (Config, []Warning, error) {
	cfg := Default()
	if path == "" {
		return cfg, nil, nil
	}

	tree, warnings, err := readChain(path, nil)
	if err != nil {
		return cfg, warnings, err
	}

	warnings = append(warnings, apply(tree, &cfg)...)
	warnings = append(warnings, resolveBindings(&cfg)...)
	return cfg, warnings, nil
}

// resolveBindings turns the raw [keybindings] values into the action map the
// view listens on, converting resolution warnings into configuration warnings.
func resolveBindings(cfg *Config) []Warning {
	bindings, warnings := keys.Resolve(cfg.Keybindings)
	cfg.Bindings = bindings

	out := make([]Warning, 0, len(warnings))
	for _, warning := range warnings {
		out = append(out, Warning{Key: warning.Key, Message: warning.Message})
	}
	return out
}

// readChain parses path and, recursively, the file it includes as its base.
// The including file wins for every key it sets, so the base is merged first.
func readChain(path string, stack []string) (map[string]any, []Warning, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read config: %w", err)
	}

	for _, seen := range stack {
		if seen == absolute {
			return nil, []Warning{{
				Key:     "config_file",
				Message: fmt.Sprintf("include cycle at %q; skipped", absolute),
			}}, nil
		}
	}
	if len(stack) >= maxIncludeDepth {
		return nil, []Warning{{
			Key:     "config_file",
			Message: fmt.Sprintf("include depth limit (%d) at %q; skipped", maxIncludeDepth, absolute),
		}}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			if len(stack) == 0 {
				// The config file is optional: no file means all defaults.
				return map[string]any{}, nil, nil
			}
			return nil, []Warning{{
				Key:     "config_file",
				Message: fmt.Sprintf("%q not found; skipped", path),
			}}, nil
		}
		if len(stack) > 0 {
			return nil, []Warning{{
				Key:     "config_file",
				Message: fmt.Sprintf("%q: %v; skipped", path, err),
			}}, nil
		}
		return nil, nil, fmt.Errorf("read config: %w", err)
	}

	tree := map[string]any{}
	if _, err := toml.Decode(string(data), &tree); err != nil {
		warnings := []Warning{{
			Message: fmt.Sprintf("syntax error in %q: %v; file ignored, defaults used", path, err),
		}}
		if len(stack) > 0 {
			warnings[0].Key = "config_file"
		}
		return map[string]any{}, warnings, nil
	}

	include, ok := tree["config_file"]
	if !ok {
		return tree, nil, nil
	}
	target, ok := include.(string)
	if !ok {
		return tree, []Warning{wrongType("config_file", include, "a string", "no include")}, nil
	}
	if target == "" {
		return tree, nil, nil
	}

	base, err := expandPath(target, filepath.Dir(absolute))
	if err != nil {
		return tree, []Warning{{
			Key:     "config_file",
			Message: fmt.Sprintf("%v; skipped", err),
		}}, nil
	}

	baseTree, baseWarnings, err := readChain(base, append(stack, absolute))
	if err != nil {
		return nil, nil, err
	}
	return mergeTree(baseTree, tree), baseWarnings, nil
}

// expandPath expands $VAR and a leading ~, then makes a relative result
// relative to baseDir unless baseDir is empty.
func expandPath(value, baseDir string) (string, error) {
	expanded := os.ExpandEnv(strings.TrimSpace(value))
	if expanded == "~" || strings.HasPrefix(expanded, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("home directory: %w", err)
		}
		expanded = filepath.Join(home, strings.TrimPrefix(expanded, "~"))
	}
	if expanded != "" && baseDir != "" && !filepath.IsAbs(expanded) {
		expanded = filepath.Join(baseDir, expanded)
	}
	return expanded, nil
}

// mergeTree overlays the including file on its base, recursively for tables.
func mergeTree(base, overlay map[string]any) map[string]any {
	if base == nil {
		base = map[string]any{}
	}
	for key, value := range overlay {
		overlayTable, isTable := value.(map[string]any)
		baseTable, baseIsTable := base[key].(map[string]any)
		if isTable && baseIsTable {
			base[key] = mergeTree(baseTable, overlayTable)
			continue
		}
		base[key] = value
	}
	return base
}

var (
	topLevelKeys = set("config_file", "window", "font", "theme", "terminal", "keybindings")
	windowKeys   = set("maximize", "confirm_on_quit", "width", "height", "min_width", "min_height", "padding")
	fontKeys     = set("family", "size", "line_height", "weight", "bold_weight", "letter_spacing", "ligatures")
	themeKeys    = set("name")
	terminalKeys = set(
		"scrollback_rows", "cursor_style", "cursor_blink", "cursor_lock",
		"cursor_width", "cursor_inactive_style", "option_is_meta",
		"option_click_forces_selection", "copy_on_select", "right_click_selects_word",
		"bell", "shell", "dir", "allow_osc52", "download_dir",
	)
)

func set(keys ...string) map[string]bool {
	m := make(map[string]bool, len(keys))
	for _, key := range keys {
		m[key] = true
	}
	return m
}

// apply copies the parsed tree onto cfg, warning for every unknown key and
// every value whose type or range is wrong. Each bad key leaves cfg's current
// value, which is its default.
func apply(tree map[string]any, cfg *Config) []Warning {
	var warnings []Warning

	for _, key := range sortedKeys(tree) {
		if !topLevelKeys[key] {
			warnings = append(warnings, Warning{Key: key, Message: "unknown key; ignored"})
		}
	}

	if value, ok := tree["config_file"].(string); ok {
		cfg.ConfigFile = value
	}

	for _, section := range []struct {
		name string
		keys map[string]bool
	}{
		{"window", windowKeys},
		{"font", fontKeys},
		{"theme", themeKeys},
		{"terminal", terminalKeys},
	} {
		raw, ok := tree[section.name]
		if !ok {
			continue
		}
		table, ok := raw.(map[string]any)
		if !ok {
			// tableValue below reports the wrong type once.
			continue
		}
		for _, key := range sortedKeys(table) {
			if !section.keys[key] {
				warnings = append(warnings, Warning{Key: section.name + "." + key, Message: "unknown key; ignored"})
			}
		}
	}

	if window, ok := tableValue(tree, "window", &warnings); ok {
		boolKey(window, "maximize", "window.maximize", &cfg.Window.Maximize, &warnings)
		boolKey(window, "confirm_on_quit", "window.confirm_on_quit", &cfg.Window.ConfirmOnQuit, &warnings)
		intKey(window, "width", "window.width", &cfg.Window.Width, 1, maxDimension, &warnings)
		intKey(window, "height", "window.height", &cfg.Window.Height, 1, maxDimension, &warnings)
		intKey(window, "min_width", "window.min_width", &cfg.Window.MinWidth, 1, maxDimension, &warnings)
		intKey(window, "min_height", "window.min_height", &cfg.Window.MinHeight, 1, maxDimension, &warnings)
		intKey(window, "padding", "window.padding", &cfg.Window.Padding, 0, maxPadding, &warnings)
	}

	if font, ok := tableValue(tree, "font", &warnings); ok {
		stringKey(font, "family", "font.family", &cfg.Font.Family, &warnings)
		if cfg.Font.Family == "" {
			warnings = append(warnings, Warning{Key: "font.family", Message: `empty value; using "Menlo"`})
			cfg.Font.Family = Default().Font.Family
		}
		intKey(font, "size", "font.size", &cfg.Font.Size, minFontSize, maxFontSize, &warnings)
		floatKey(font, "line_height", "font.line_height", &cfg.Font.LineHeight, minLineHeight, maxLineHeight, &warnings)
		fontWeightKey(font, "weight", "font.weight", &cfg.Font.Weight, &warnings)
		fontWeightKey(font, "bold_weight", "font.bold_weight", &cfg.Font.BoldWeight, &warnings)
		intKey(font, "letter_spacing", "font.letter_spacing", &cfg.Font.LetterSpacing, minLetterSpacing, maxLetterSpacing, &warnings)
		boolKey(font, "ligatures", "font.ligatures", &cfg.Font.Ligatures, &warnings)
	}

	if theme, ok := tableValue(tree, "theme", &warnings); ok {
		var name string
		if stringKey(theme, "name", "theme.name", &name, &warnings) {
			switch {
			case name == "":
				cfg.Theme.Name = ""
			default:
				if resolved, ok := themes.Lookup(name); ok {
					cfg.Theme.Name = resolved.Name
				} else {
					warnings = append(warnings, Warning{
						Key:     "theme.name",
						Message: fmt.Sprintf("unknown theme %q; using Default", name),
					})
				}
			}
		}
	}

	if terminal, ok := tableValue(tree, "terminal", &warnings); ok {
		intKey(terminal, "scrollback_rows", "terminal.scrollback_rows", &cfg.Terminal.ScrollbackRows, math.MinInt, math.MaxInt, &warnings)
		boolKey(terminal, "cursor_blink", "terminal.cursor_blink", &cfg.Terminal.CursorBlink, &warnings)
		boolKey(terminal, "cursor_lock", "terminal.cursor_lock", &cfg.Terminal.CursorLock, &warnings)
		boolKey(terminal, "option_is_meta", "terminal.option_is_meta", &cfg.Terminal.OptionIsMeta, &warnings)
		boolKey(terminal, "option_click_forces_selection", "terminal.option_click_forces_selection", &cfg.Terminal.OptionClickForcesSelection, &warnings)
		boolKey(terminal, "copy_on_select", "terminal.copy_on_select", &cfg.Terminal.CopyOnSelect, &warnings)
		boolKey(terminal, "right_click_selects_word", "terminal.right_click_selects_word", &cfg.Terminal.RightClickSelectsWord, &warnings)
		boolKey(terminal, "allow_osc52", "terminal.allow_osc52", &cfg.Terminal.AllowOSC52, &warnings)
		cursorStyleKey(terminal, "cursor_style", &cfg.Terminal.CursorStyle, &warnings)
		intKey(terminal, "cursor_width", "terminal.cursor_width", &cfg.Terminal.CursorWidth, minCursorWidth, maxCursorWidth, &warnings)
		choiceKey(terminal, "cursor_inactive_style", "terminal.cursor_inactive_style", &cfg.Terminal.CursorInactiveStyle, inactiveCursorStyles, &warnings)
		choiceKey(terminal, "bell", "terminal.bell", &cfg.Terminal.Bell, bellModes, &warnings)
		shellKey(terminal, "shell", &cfg.Terminal.Shell, &warnings)
		dirKey(terminal, "dir", &cfg.Terminal.Dir, &warnings)
		pathKey(terminal, "download_dir", "terminal.download_dir", &cfg.Terminal.DownloadDir, &warnings)
	}

	if raw, ok := tree["keybindings"]; ok {
		table, ok := raw.(map[string]any)
		if !ok {
			warnings = append(warnings, wrongType("keybindings", raw, "a table", "no bindings"))
		} else {
			for _, action := range sortedKeys(table) {
				value, ok := table[action].(string)
				if !ok {
					warnings = append(warnings, wrongType("keybindings."+action, table[action], "a string", "no binding"))
					continue
				}
				cfg.Keybindings[action] = value
			}
		}
	}

	return warnings
}

func tableValue(tree map[string]any, key string, warnings *[]Warning) (map[string]any, bool) {
	raw, ok := tree[key]
	if !ok {
		return nil, false
	}
	table, ok := raw.(map[string]any)
	if !ok {
		*warnings = append(*warnings, wrongType(key, raw, "a table", "defaults"))
		return nil, false
	}
	return table, true
}

func boolKey(table map[string]any, key, path string, dst *bool, warnings *[]Warning) {
	raw, ok := table[key]
	if !ok {
		return
	}
	value, ok := raw.(bool)
	if !ok {
		*warnings = append(*warnings, wrongType(path, raw, "a boolean", strconv.FormatBool(*dst)))
		return
	}
	*dst = value
}

func intKey(table map[string]any, key, path string, dst *int, min, max int, warnings *[]Warning) {
	raw, ok := table[key]
	if !ok {
		return
	}
	value, ok := asInt(raw)
	if !ok {
		*warnings = append(*warnings, wrongType(path, raw, "an integer", strconv.Itoa(*dst)))
		return
	}
	if value < min || value > max {
		*warnings = append(*warnings, Warning{
			Key:     path,
			Message: fmt.Sprintf("%d is outside %d-%d; using %d", value, min, max, *dst),
		})
		return
	}
	*dst = value
}

func floatKey(table map[string]any, key, path string, dst *float64, min, max float64, warnings *[]Warning) {
	raw, ok := table[key]
	if !ok {
		return
	}
	value, ok := asFloat(raw)
	if !ok {
		*warnings = append(*warnings, wrongType(path, raw, "a number", strconv.FormatFloat(*dst, 'g', -1, 64)))
		return
	}
	if value < min || value > max {
		*warnings = append(*warnings, Warning{
			Key:     path,
			Message: fmt.Sprintf("%g is outside %g-%g; using %g", value, min, max, *dst),
		})
		return
	}
	*dst = value
}

// stringKey reports whether the key was present and valid.
func stringKey(table map[string]any, key, path string, dst *string, warnings *[]Warning) bool {
	raw, ok := table[key]
	if !ok {
		return false
	}
	value, ok := raw.(string)
	if !ok {
		*warnings = append(*warnings, wrongType(path, raw, "a string", strconv.Quote(*dst)))
		return false
	}
	*dst = value
	return true
}

func cursorStyleKey(table map[string]any, key string, dst *string, warnings *[]Warning) {
	var value string
	if !stringKey(table, key, "terminal."+key, &value, warnings) {
		return
	}
	switch style := strings.ToLower(value); style {
	case "block", "underline", "bar":
		*dst = style
	default:
		*warnings = append(*warnings, Warning{
			Key:     "terminal." + key,
			Message: fmt.Sprintf("unknown style %q; using %q", value, *dst),
		})
	}
}

// fontWeightKey accepts a weight number or the names normal and bold.
func fontWeightKey(table map[string]any, key, path string, dst *int, warnings *[]Warning) {
	raw, ok := table[key]
	if !ok {
		return
	}

	if value, ok := asInt(raw); ok {
		if value < 100 || value > 900 {
			*warnings = append(*warnings, Warning{
				Key:     path,
				Message: fmt.Sprintf("%d is outside 100-900; using %d", value, *dst),
			})
			return
		}
		*dst = value
		return
	}

	if value, ok := raw.(string); ok {
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "normal":
			*dst = 400
		case "bold":
			*dst = 700
		default:
			weight, err := strconv.Atoi(strings.TrimSpace(value))
			if err == nil && weight >= 100 && weight <= 900 {
				*dst = weight
				return
			}
			*warnings = append(*warnings, Warning{
				Key:     path,
				Message: fmt.Sprintf("expected a weight 100-900 or normal/bold, got %q; using %d", value, *dst),
			})
		}
		return
	}

	*warnings = append(*warnings, wrongType(path, raw, "an integer or weight name", strconv.Itoa(*dst)))
}

// choiceKey accepts one of choices, case-insensitively.
func choiceKey(table map[string]any, key, path string, dst *string, choices []string, warnings *[]Warning) {
	var value string
	if !stringKey(table, key, path, &value, warnings) {
		return
	}
	normalized := strings.ToLower(strings.TrimSpace(value))
	for _, choice := range choices {
		if normalized == choice {
			*dst = choice
			return
		}
	}
	*warnings = append(*warnings, Warning{
		Key:     path,
		Message: fmt.Sprintf("unknown value %q; using %q", value, *dst),
	})
}

// shellKey expands $VAR and ~ but leaves a bare command name alone so PATH
// resolution still applies.
func shellKey(table map[string]any, key string, dst *string, warnings *[]Warning) {
	var value string
	if !stringKey(table, key, "terminal."+key, &value, warnings) || value == "" {
		return
	}
	expanded, err := expandPath(value, "")
	if err != nil {
		*warnings = append(*warnings, Warning{Key: "terminal." + key, Message: fmt.Sprintf("%v; using %q", err, *dst)})
		return
	}
	*dst = expanded
}

// dirKey expands $VAR and ~ and resolves a relative directory against home, as
// the key documents.
func dirKey(table map[string]any, key string, dst *string, warnings *[]Warning) {
	var value string
	if !stringKey(table, key, "terminal."+key, &value, warnings) || value == "" {
		return
	}
	expanded, err := expandPath(value, "")
	if err != nil {
		*warnings = append(*warnings, Warning{Key: "terminal." + key, Message: fmt.Sprintf("%v; using %q", err, *dst)})
		return
	}
	if !filepath.IsAbs(expanded) {
		home, err := os.UserHomeDir()
		if err != nil {
			*warnings = append(*warnings, Warning{Key: "terminal." + key, Message: fmt.Sprintf("%v; using %q", err, *dst)})
			return
		}
		expanded = filepath.Join(home, expanded)
	}
	*dst = expanded
}

func pathKey(table map[string]any, key, path string, dst *string, warnings *[]Warning) {
	var value string
	if !stringKey(table, key, path, &value, warnings) || value == "" {
		return
	}
	expanded, err := expandPath(value, "")
	if err != nil {
		*warnings = append(*warnings, Warning{Key: path, Message: fmt.Sprintf("%v; using %q", err, *dst)})
		return
	}
	*dst = expanded
}

func asInt(raw any) (int, bool) {
	switch value := raw.(type) {
	case int64:
		return int(value), true
	case float64:
		if value == math.Trunc(value) {
			return int(value), true
		}
	}
	return 0, false
}

func asFloat(raw any) (float64, bool) {
	switch value := raw.(type) {
	case float64:
		return value, true
	case int64:
		return float64(value), true
	}
	return 0, false
}

func wrongType(path string, raw any, expected, fallback string) Warning {
	return Warning{
		Key:     path,
		Message: fmt.Sprintf("expected %s, got %s; using %s", expected, describe(raw), fallback),
	}
}

func describe(raw any) string {
	switch value := raw.(type) {
	case string:
		return strconv.Quote(value)
	case int64:
		return strconv.FormatInt(value, 10)
	case float64:
		return strconv.FormatFloat(value, 'g', -1, 64)
	case bool:
		return strconv.FormatBool(value)
	case map[string]any:
		return "a table"
	case []any:
		return "an array"
	default:
		return fmt.Sprintf("%T", raw)
	}
}

func sortedKeys(table map[string]any) []string {
	keys := make([]string, 0, len(table))
	for key := range table {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
