package config

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

func TestDefaultMatchesDocumentedValues(t *testing.T) {
	got := Default()

	if !got.Window.Maximize {
		t.Error("window.maximize = false, want true")
	}
	if !got.Window.ConfirmOnQuit {
		t.Error("window.confirm_on_quit = false, want true")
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
	if got.Font.Weight != 400 || got.Font.BoldWeight != 700 || got.Font.LetterSpacing != 0 || !got.Font.Ligatures {
		t.Errorf("font rendering defaults = %+v, want 400/700, spacing 0, ligatures on", got.Font)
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
	if got.Terminal.CursorWidth != 1 || got.Terminal.CursorInactiveStyle != "outline" {
		t.Errorf("cursor rendering defaults = %+v, want width 1 and outline", got.Terminal)
	}
	if got.Terminal.OptionIsMeta || !got.Terminal.OptionClickForcesSelection {
		t.Errorf("Option defaults = %+v, want compose characters and Option-drag selection", got.Terminal)
	}
	if got.Terminal.CopyOnSelect || !got.Terminal.RightClickSelectsWord {
		t.Errorf("selection defaults = %+v, want copy-on-select off and right-click word on", got.Terminal)
	}
	if got.Terminal.Bell != "none" {
		t.Errorf("bell = %q, want none", got.Terminal.Bell)
	}
	if got.Terminal.AllowOSC52 || got.Terminal.DownloadDir != "" {
		t.Errorf("terminal security defaults = %+v, want clipboard and downloads off", got.Terminal)
	}
	if got.Keybindings == nil {
		t.Error("keybindings is nil, want an empty map")
	}
	if got := got.Bindings.Global["copy"]; !slices.Equal(got, []string{"cmd+c", "ctrl+shift+c"}) {
		t.Errorf("default copy binding = %v, want the shipped chords", got)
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
	if _, _, err := Load(t.TempDir()); err == nil {
		t.Fatal("Load(dir) error = nil, want a directory error")
	}
}

func TestLoadUnreadableFileIsAnError(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission checks do not apply to root")
	}
	path := writeConfig(t, t.TempDir(), "config.toml", "window.maximize = false\n")
	if err := os.Chmod(path, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}

	if _, _, err := Load(path); err == nil {
		t.Fatal("Load(unreadable) error = nil, want a permission error")
	}
}

func TestLoadAppliesEveryKey(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("TERMIZ_TEST_DOWNLOADS", filepath.Join(dir, "Downloads"))

	path := writeConfig(t, dir, "config.toml", `
config_file = ""

[window]
maximize = false
confirm_on_quit = false
width = 1200
height = 800
min_width = 500
min_height = 300
padding = 12

[font]
family = "JetBrainsMono Nerd Font Mono"
size = 14
line_height = 1.2
weight = "bold"
bold_weight = 800
letter_spacing = 2
ligatures = false

[theme]
name = "solarized darcula"

[terminal]
scrollback_rows = -1
cursor_style = "Underline"
cursor_blink = false
cursor_lock = true
cursor_width = 3
cursor_inactive_style = "bar"
option_is_meta = true
option_click_forces_selection = false
copy_on_select = true
right_click_selects_word = false
bell = "visual"
shell = "~/bin/zsh"
dir = "~/Code"
allow_osc52 = true
download_dir = "$TERMIZ_TEST_DOWNLOADS"

[keybindings]
copy = "Cmd+C"
jump-failure = "none"
`)

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none", warnings)
	}

	if cfg.Window.Maximize || cfg.Window.ConfirmOnQuit {
		t.Errorf("window booleans = %+v", cfg.Window)
	}
	if cfg.Window.Width != 1200 || cfg.Window.Height != 800 || cfg.Window.MinWidth != 500 || cfg.Window.MinHeight != 300 {
		t.Errorf("window geometry = %+v", cfg.Window)
	}
	if cfg.Window.Padding != 12 {
		t.Errorf("padding = %d, want 12", cfg.Window.Padding)
	}
	if cfg.Font.Family != "JetBrainsMono Nerd Font Mono" || cfg.Font.Size != 14 || cfg.Font.LineHeight != 1.2 {
		t.Errorf("font = %+v", cfg.Font)
	}
	if cfg.Font.Weight != 700 || cfg.Font.BoldWeight != 800 || cfg.Font.LetterSpacing != 2 || cfg.Font.Ligatures {
		t.Errorf("font rendering = %+v", cfg.Font)
	}
	if cfg.Theme.Name != "Solarized Darcula" {
		t.Errorf("theme = %q, want the canonical %q", cfg.Theme.Name, "Solarized Darcula")
	}
	if cfg.Terminal.ScrollbackRows != -1 {
		t.Errorf("scrollback = %d, want -1", cfg.Terminal.ScrollbackRows)
	}
	if cfg.Terminal.CursorStyle != "underline" || cfg.Terminal.CursorBlink || !cfg.Terminal.CursorLock {
		t.Errorf("cursor = %+v", cfg.Terminal)
	}
	if cfg.Terminal.CursorWidth != 3 || cfg.Terminal.CursorInactiveStyle != "bar" {
		t.Errorf("cursor rendering = %+v", cfg.Terminal)
	}
	if !cfg.Terminal.OptionIsMeta || cfg.Terminal.OptionClickForcesSelection {
		t.Errorf("Option settings = %+v", cfg.Terminal)
	}
	if !cfg.Terminal.CopyOnSelect || cfg.Terminal.RightClickSelectsWord {
		t.Errorf("selection settings = %+v", cfg.Terminal)
	}
	if cfg.Terminal.Bell != "visual" {
		t.Errorf("bell = %q, want visual", cfg.Terminal.Bell)
	}
	if want := filepath.Join(dir, "bin", "zsh"); cfg.Terminal.Shell != want {
		t.Errorf("shell = %q, want %q", cfg.Terminal.Shell, want)
	}
	if want := filepath.Join(dir, "Code"); cfg.Terminal.Dir != want {
		t.Errorf("dir = %q, want %q", cfg.Terminal.Dir, want)
	}
	if !cfg.Terminal.AllowOSC52 {
		t.Error("allow_osc52 = false, want true")
	}
	if want := filepath.Join(dir, "Downloads"); cfg.Terminal.DownloadDir != want {
		t.Errorf("download_dir = %q, want %q", cfg.Terminal.DownloadDir, want)
	}
	if cfg.Keybindings["copy"] != "Cmd+C" || cfg.Keybindings["jump-failure"] != "none" {
		t.Errorf("keybindings = %v", cfg.Keybindings)
	}
}

func TestLoadSyntaxErrorKeepsDefaults(t *testing.T) {
	path := writeConfig(t, t.TempDir(), "config.toml", "[window\nwidth = 1200\n")

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Window.Width != 1000 {
		t.Errorf("width = %d, want the default 1000", cfg.Window.Width)
	}
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v, want one syntax warning", warnings)
	}
	if !strings.Contains(warnings[0].String(), "syntax error") || !strings.Contains(warnings[0].String(), "defaults used") {
		t.Errorf("warning = %q", warnings[0])
	}
}

func TestLoadWarnsAboutUnknownKeysAndKeepsKnownOnes(t *testing.T) {
	path := writeConfig(t, t.TempDir(), "config.toml", `
unknown = 1
[font]
family = "Menlo"
stretch = 600
[shell]
program = "zsh"
`)

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Font.Family != "Menlo" {
		t.Errorf("family = %q, want Menlo", cfg.Font.Family)
	}

	got := warningKeys(warnings)
	sort.Strings(got)
	want := []string{"font.stretch", "shell", "unknown"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("warning keys = %v, want %v", got, want)
	}
	for _, warning := range warnings {
		if !strings.Contains(warning.Message, "unknown key") {
			t.Errorf("warning %q does not say unknown key", warning)
		}
	}
}

func TestLoadBadValueOnlyFallsBackThatKey(t *testing.T) {
	path := writeConfig(t, t.TempDir(), "config.toml", `
[window]
padding = 3
width = "wide"
[font]
size = "big"
`)

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Window.Padding != 3 {
		t.Errorf("padding = %d, want 3", cfg.Window.Padding)
	}
	if cfg.Window.Width != 1000 {
		t.Errorf("width = %d, want the default 1000", cfg.Window.Width)
	}
	if cfg.Font.Size != 12 {
		t.Errorf("font size = %d, want the default 12", cfg.Font.Size)
	}

	byKey := warningsByKey(warnings)
	for key, want := range map[string]string{
		"window.width": `expected an integer, got "wide"`,
		"font.size":    `expected an integer, got "big"`,
	} {
		if !strings.Contains(byKey[key], want) {
			t.Errorf("warning for %s = %q, want it to contain %q", key, byKey[key], want)
		}
	}
}

func TestLoadOutOfRangeValues(t *testing.T) {
	path := writeConfig(t, t.TempDir(), "config.toml", `
[window]
padding = 128
[font]
size = 4
line_height = 2.5
weight = 1000
bold_weight = "heavy"
letter_spacing = 99
[terminal]
cursor_style = "beam"
cursor_width = 0
cursor_inactive_style = "beam"
bell = "loud"
theme = "ignored"
`)

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Window.Padding != 8 || cfg.Font.Size != 12 || cfg.Font.LineHeight != 1.0 {
		t.Errorf("bad values were applied: %+v %+v", cfg.Window, cfg.Font)
	}
	if cfg.Terminal.CursorStyle != "block" {
		t.Errorf("cursor style = %q, want block", cfg.Terminal.CursorStyle)
	}
	if cfg.Font.Weight != 400 || cfg.Font.BoldWeight != 700 || cfg.Font.LetterSpacing != 0 {
		t.Errorf("bad font rendering values were applied: %+v", cfg.Font)
	}
	if cfg.Terminal.CursorWidth != 1 || cfg.Terminal.CursorInactiveStyle != "outline" || cfg.Terminal.Bell != "none" {
		t.Errorf("bad terminal rendering values were applied: %+v", cfg.Terminal)
	}

	byKey := warningsByKey(warnings)
	for key, want := range map[string]string{
		"window.padding":                 "outside 0-64",
		"font.size":                      "outside 6-72",
		"font.line_height":               "outside 1-2",
		"font.weight":                    "outside 100-900",
		"font.bold_weight":               "expected a weight 100-900 or normal/bold",
		"font.letter_spacing":            "outside -5-10",
		"terminal.cursor_style":          `unknown style "beam"`,
		"terminal.cursor_width":          "outside 1-10",
		"terminal.cursor_inactive_style": `unknown value "beam"`,
		"terminal.bell":                  `unknown value "loud"`,
		"terminal.theme":                 "unknown key",
	} {
		if !strings.Contains(byKey[key], want) {
			t.Errorf("warning for %s = %q, want it to contain %q", key, byKey[key], want)
		}
	}
}

func TestLoadUnknownThemeFallsBackToDefault(t *testing.T) {
	path := writeConfig(t, t.TempDir(), "config.toml", "[theme]\nname = \"no such theme\"\n")

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Theme.Name != "" {
		t.Errorf("theme = %q, want the default", cfg.Theme.Name)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0].Message, `unknown theme "no such theme"`) {
		t.Fatalf("warnings = %v", warnings)
	}
}

func TestLoadThemeDefaultIsValid(t *testing.T) {
	path := writeConfig(t, t.TempDir(), "config.toml", "[theme]\nname = \"Default\"\n")

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none", warnings)
	}
	if cfg.Theme.Name != "Default" {
		t.Errorf("theme = %q, want Default", cfg.Theme.Name)
	}
}

func TestLoadMissingTableIsNotAWarning(t *testing.T) {
	path := writeConfig(t, t.TempDir(), "config.toml", "[window]\nwidth = 1200\n")

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none", warnings)
	}
	if cfg.Terminal.ScrollbackRows != 10000 {
		t.Errorf("scrollback = %d, want the default", cfg.Terminal.ScrollbackRows)
	}
}

func TestLoadTableTypeMismatch(t *testing.T) {
	path := writeConfig(t, t.TempDir(), "config.toml", "window = 1\n")

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Window.Width != 1000 {
		t.Errorf("width = %d, want the default", cfg.Window.Width)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0].String(), "expected a table") {
		t.Fatalf("warnings = %v", warnings)
	}
}

func TestLoadKeybindingsRequireStrings(t *testing.T) {
	path := writeConfig(t, t.TempDir(), "config.toml", `
[keybindings]
copy = "Cmd+C"
paste = 1
`)

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Keybindings["copy"] != "Cmd+C" {
		t.Errorf("copy binding = %v", cfg.Keybindings)
	}
	if _, ok := cfg.Keybindings["paste"]; ok {
		t.Error("numeric paste binding was accepted")
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0].Key, "keybindings.paste") {
		t.Fatalf("warnings = %v", warnings)
	}
}

func TestLoadIncludeChain(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "base.toml", `
[window]
width = 1200
height = 720
[font]
size = 16
`)
	path := writeConfig(t, dir, "config.toml", `
config_file = "base.toml"
[font]
size = 20
`)

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none", warnings)
	}
	if cfg.Font.Size != 20 {
		t.Errorf("font size = %d, want 20 from the including file", cfg.Font.Size)
	}
	if cfg.Window.Width != 1200 || cfg.Window.Height != 720 {
		t.Errorf("window = %+v, want geometry from the base file", cfg.Window)
	}
	if cfg.ConfigFile != "base.toml" {
		t.Errorf("config_file = %q, want the written value", cfg.ConfigFile)
	}
}

func TestLoadIncludeIsRelativeToIncludingFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "shared"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeConfig(t, filepath.Join(dir, "shared"), "base.toml", "[window]\nwidth = 1440\n")
	path := writeConfig(t, dir, "config.toml", "config_file = \"shared/base.toml\"\n")

	cfg, _, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Window.Width != 1440 {
		t.Errorf("width = %d, want 1440", cfg.Window.Width)
	}
}

func TestLoadIncludeExpandsTildeAndEnv(t *testing.T) {
	home := t.TempDir()
	baseDir := filepath.Join(home, "dotfiles")
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	t.Setenv("HOME", home)
	t.Setenv("TERMIZ_TEST_CONFIG_DIR", baseDir)
	writeConfig(t, baseDir, "base.toml", "[font]\nsize = 18\n")

	path := writeConfig(t, t.TempDir(), "config.toml", "config_file = \"$TERMIZ_TEST_CONFIG_DIR/base.toml\"\n")
	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if cfg.Font.Size != 18 {
		t.Errorf("font size = %d, want 18", cfg.Font.Size)
	}

	tildePath := writeConfig(t, t.TempDir(), "config.toml", "config_file = \"~/dotfiles/base.toml\"\n")
	cfg, warnings, err = Load(tildePath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if cfg.Font.Size != 18 {
		t.Errorf("font size = %d, want 18", cfg.Font.Size)
	}
}

func TestLoadMissingIncludeWarnsAndKeepsFile(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, dir, "config.toml", `
config_file = "missing.toml"
[window]
width = 1200
`)

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Window.Width != 1200 {
		t.Errorf("width = %d, want the including file's 1200", cfg.Window.Width)
	}
	if len(warnings) != 1 || warnings[0].Key != "config_file" || !strings.Contains(warnings[0].Message, "not found") {
		t.Fatalf("warnings = %v", warnings)
	}
}

func TestLoadIncludeCycleWarns(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "a.toml", "config_file = \"b.toml\"\n[window]\nwidth = 1100\n")
	writeConfig(t, dir, "b.toml", "config_file = \"a.toml\"\n[window]\nheight = 700\n")

	cfg, warnings, err := Load(filepath.Join(dir, "a.toml"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !strings.Contains(warningKeys(warnings)[0], "config_file") || len(warnings) != 1 {
		t.Fatalf("warnings = %v, want one cycle warning", warnings)
	}
	if !strings.Contains(warnings[0].Message, "cycle") {
		t.Errorf("warning = %q", warnings[0])
	}
	if cfg.Window.Width != 1100 || cfg.Window.Height != 700 {
		t.Errorf("window = %+v, want both files applied before the cycle", cfg.Window)
	}
}

func TestLoadIncludeDepthLimit(t *testing.T) {
	dir := t.TempDir()
	// f0..f9 are inside the limit; f10 is one hop past it.
	for i := 0; i < maxIncludeDepth+2; i++ {
		body := fmt.Sprintf("config_file = %q\n", fmt.Sprintf("f%d.toml", i+1))
		switch i {
		case maxIncludeDepth - 1:
			body += "terminal.scrollback_rows = 9009\n"
		case maxIncludeDepth:
			body += "window.padding = 40\n"
		}
		writeConfig(t, dir, fmt.Sprintf("f%d.toml", i), body)
	}

	cfg, warnings, err := Load(filepath.Join(dir, "f0.toml"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0].Message, "depth limit") {
		t.Fatalf("warnings = %v, want one depth warning", warnings)
	}
	if cfg.Terminal.ScrollbackRows != 9009 {
		t.Errorf("scrollback = %d, want the last file inside the limit", cfg.Terminal.ScrollbackRows)
	}
	if cfg.Window.Padding != 8 {
		t.Errorf("padding = %d, want the default; the file past the limit must not apply", cfg.Window.Padding)
	}
}

func TestLoadIncludeWrongTypeWarns(t *testing.T) {
	path := writeConfig(t, t.TempDir(), "config.toml", "config_file = 1\n[window]\nwidth = 1200\n")

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Window.Width != 1200 {
		t.Errorf("width = %d, want 1200", cfg.Window.Width)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0].Message, "expected a string") {
		t.Fatalf("warnings = %v", warnings)
	}
}

func TestLoadResolvesKeybindings(t *testing.T) {
	path := writeConfig(t, t.TempDir(), "config.toml", `
[keybindings]
copy = "Cmd+X"
"find.next-match" = "Ctrl+N"
"copy-mode.yank" = "z"
`)

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none", warnings)
	}

	if got := cfg.Bindings.Global["copy"]; !slices.Equal(got, []string{"cmd+x"}) {
		t.Errorf("copy = %v, want [cmd+x]", got)
	}
	if got := cfg.Bindings.Find["next-match"]; !slices.Equal(got, []string{"ctrl+n"}) {
		t.Errorf("next-match = %v, want [ctrl+n]", got)
	}
	if got := cfg.Bindings.CopyMode["copy-mode.yank"]; !slices.Equal(got, []string{"z"}) {
		t.Errorf("copy-mode.yank = %v, want [z]", got)
	}
}

func TestLoadWarnsUnknownKeybinding(t *testing.T) {
	path := writeConfig(t, t.TempDir(), "config.toml", "[keybindings]\nyank = \"y\"\n")

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, ok := cfg.Bindings.Global["yank"]; ok {
		t.Error("unknown action was bound")
	}
	if len(warnings) != 1 || warnings[0].Key != "keybindings.yank" {
		t.Fatalf("warnings = %v, want one for keybindings.yank", warnings)
	}
	if !strings.Contains(warnings[0].Message, "unknown action") {
		t.Errorf("warning = %q", warnings[0])
	}
}

func TestLoadUnbindsKeybinding(t *testing.T) {
	path := writeConfig(t, t.TempDir(), "config.toml", "[keybindings]\ncopy = \"none\"\n")

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none", warnings)
	}
	if _, ok := cfg.Bindings.Global["copy"]; ok {
		t.Error("copy is still bound after none")
	}
}

func TestLoadNeverWritesTheFile(t *testing.T) {
	content := "[font]\nsize = 16\n"
	path := writeConfig(t, t.TempDir(), "config.toml", content)

	if _, _, err := Load(path); err != nil {
		t.Fatalf("Load: %v", err)
	}

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(after) != content {
		t.Errorf("file changed to %q, want %q", after, content)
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

// writeConfig writes content to dir/name and returns the path.
func writeConfig(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(strings.TrimSpace(content)+"\n"), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func warningKeys(warnings []Warning) []string {
	keys := make([]string, len(warnings))
	for i, warning := range warnings {
		keys[i] = warning.Key
	}
	return keys
}

func warningsByKey(warnings []Warning) map[string]string {
	byKey := make(map[string]string, len(warnings))
	for _, warning := range warnings {
		byKey[warning.Key] = warning.String()
	}
	return byKey
}
