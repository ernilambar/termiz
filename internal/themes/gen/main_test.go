package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestNormalizeColor(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"#090300", "#090300", false},
		{"#ABC", "#aabbcc", false},
		{"#A0b1C2", "#a0b1c2", false},
		{"090300", "", true},
		{"#12345", "", true},
		{"#gggggg", "", true},
		{"", "", true},
	}

	for _, c := range cases {
		got, err := normalizeColor(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("normalizeColor(%q) error = nil, want an error", c.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("normalizeColor(%q): %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("normalizeColor(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestParseSlot(t *testing.T) {
	for _, c := range []struct {
		in      string
		want    int
		wantErr bool
	}{
		{"0", 0, false},
		{"15", 15, false},
		{" 7 ", 7, false},
		{"16", 0, true},
		{"-1", 0, true},
		{"x", 0, true},
	} {
		got, err := parseSlot(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("parseSlot(%q) error = nil, want an error", c.in)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("parseSlot(%q) = %d, %v; want %d", c.in, got, err, c.want)
		}
	}
}

func TestParseTheme(t *testing.T) {
	path := writeTheme(t, "Ghostty Theme", validTheme())

	theme, err := parseTheme(path, "Ghostty Theme")
	if err != nil {
		t.Fatalf("parseTheme: %v", err)
	}
	if theme.Name != "Ghostty Theme" {
		t.Errorf("name = %q", theme.Name)
	}
	if theme.Background != "#101112" || theme.Foreground != "#f0f1f2" {
		t.Errorf("colors = %+v", theme)
	}
	if theme.ANSI[0] != "#000102" || theme.ANSI[15] != "#0f0102" {
		t.Errorf("palette = %v", theme.ANSI)
	}
	if theme.Cursor != "#f0f1f2" || theme.SelectionBackground != "#202122" {
		t.Errorf("optional colors = %+v", theme)
	}
}

func TestParseThemeIsLenientAboutSpacingAndCase(t *testing.T) {
	content := strings.ReplaceAll(validTheme(), " = ", "=")
	content = strings.ReplaceAll(content, "background=#101112", "background= #AABBCC")
	path := writeTheme(t, "spacing", content)

	theme, err := parseTheme(path, "spacing")
	if err != nil {
		t.Fatalf("parseTheme: %v", err)
	}
	if theme.Background != "#aabbcc" {
		t.Errorf("background = %q, want #aabbcc", theme.Background)
	}
}

func TestParseThemeRejectsIncompleteFiles(t *testing.T) {
	cases := map[string]string{
		"missing slot": strings.Replace(validTheme(), "palette = 15=#0f0102\n", "", 1),
		"missing bg":   strings.Replace(validTheme(), "background = #101112\n", "", 1),
		"missing fg":   strings.Replace(validTheme(), "foreground = #f0f1f2\n", "", 1),
		"duplicate":    strings.Replace(validTheme(), "palette = 15=#0f0102\n", "palette = 0=#0f0102\n", 1),
		"bad color":    strings.Replace(validTheme(), "background = #101112", "background = red", 1),
		"bad line":     validTheme() + "not a key value pair\n",
	}

	for name, content := range cases {
		path := writeTheme(t, name, content)
		if _, err := parseTheme(path, name); err == nil {
			t.Errorf("%s: parseTheme error = nil, want an error", name)
		}
	}
}

func TestReadCorpusSortsAndSkipsHiddenFiles(t *testing.T) {
	dir := t.TempDir()
	writeThemeIn(t, dir, "b", validTheme())
	writeThemeIn(t, dir, "A", validTheme())
	if err := os.WriteFile(filepath.Join(dir, ".hidden"), []byte("ignored"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	list, err := readCorpus(dir)
	if err != nil {
		t.Fatalf("readCorpus: %v", err)
	}
	if len(list) != 2 || list[0].Name != "A" || list[1].Name != "b" {
		t.Fatalf("themes = %v, want A then b", list)
	}
}

// validTheme returns a minimal well-formed Ghostty theme file.
func validTheme() string {
	var out strings.Builder
	for i := 0; i < 16; i++ {
		out.WriteString("palette = " + strconv.Itoa(i) + "=#0" + string("0123456789abcdef"[i]) + "0102\n")
	}
	out.WriteString("background = #101112\n")
	out.WriteString("foreground = #f0f1f2\n")
	out.WriteString("cursor-color = #f0f1f2\n")
	out.WriteString("selection-background = #202122\n")
	return out.String()
}

func writeTheme(t *testing.T, name, content string) string {
	t.Helper()
	return writeThemeIn(t, t.TempDir(), name, content)
}

func writeThemeIn(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	return path
}
