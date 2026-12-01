package themes

import (
	"regexp"
	"sort"
	"strings"
	"testing"
)

var hexColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

func TestCorpusIsLoaded(t *testing.T) {
	all := All()
	if len(all) < 600 {
		t.Fatalf("themes = %d, want the ~600 bundled themes", len(all))
	}
}

func TestNamesStartWithDefault(t *testing.T) {
	names := Names()
	if len(names) == 0 || names[0] != DefaultName {
		t.Fatalf("names = %v, want Default first", names[:min(3, len(names))])
	}
	if want := len(All()) + 1; len(names) != want {
		t.Errorf("names = %d, want %d", len(names), want)
	}
}

func TestNamesAreSortedCaseInsensitively(t *testing.T) {
	names := Names()[1:]
	if !sort.SliceIsSorted(names, func(i, j int) bool {
		a, b := strings.ToLower(names[i]), strings.ToLower(names[j])
		if a == b {
			return names[i] < names[j]
		}
		return a < b
	}) {
		t.Error("theme names are not sorted case-insensitively")
	}
}

func TestNamesAreUnique(t *testing.T) {
	seen := make(map[string]bool, len(All()))
	for _, theme := range All() {
		key := strings.ToLower(theme.Name)
		if seen[key] {
			t.Errorf("duplicate theme name %q", theme.Name)
		}
		seen[key] = true
	}
}

func TestLookupIsCaseInsensitive(t *testing.T) {
	theme, ok := Lookup("3024 day")
	if !ok {
		t.Fatal("Lookup(3024 day) = false, want true")
	}
	if theme.Name != "3024 Day" {
		t.Errorf("name = %q, want the canonical %q", theme.Name, "3024 Day")
	}

	if _, ok := Lookup("solarized darcula"); !ok {
		t.Error("Lookup(solarized darcula) = false, want true")
	}

	if _, ok := Lookup("no such theme"); ok {
		t.Error("Lookup(no such theme) = true, want false")
	}
}

func TestLookupDefault(t *testing.T) {
	for _, name := range []string{"Default", "default", "DEFAULT"} {
		theme, ok := Lookup(name)
		if !ok || theme.Name != DefaultName {
			t.Errorf("Lookup(%q) = %+v, %t; want Default", name, theme, ok)
		}
	}
}

func TestEveryThemeHasValidColors(t *testing.T) {
	for _, theme := range All() {
		if theme.Name == "" {
			t.Error("a theme has an empty name")
			continue
		}
		if !hexColor.MatchString(theme.Foreground) {
			t.Errorf("%s: foreground = %q", theme.Name, theme.Foreground)
		}
		if !hexColor.MatchString(theme.Background) {
			t.Errorf("%s: background = %q", theme.Name, theme.Background)
		}
		for i, color := range theme.ANSI {
			if !hexColor.MatchString(color) {
				t.Errorf("%s: ANSI %d = %q", theme.Name, i, color)
			}
		}
		for name, color := range map[string]string{
			"cursor":               theme.Cursor,
			"cursor_text":          theme.CursorText,
			"selection_background": theme.SelectionBackground,
			"selection_foreground": theme.SelectionForeground,
		} {
			if color != "" && !hexColor.MatchString(color) {
				t.Errorf("%s: %s = %q", theme.Name, name, color)
			}
		}
	}
}

func TestSourceRecordsThePinnedCommit(t *testing.T) {
	repo, commit := Source()
	if repo == "" || commit == "" {
		t.Fatalf("source = %q, %q; want the upstream repository and commit", repo, commit)
	}
	if len(commit) != 40 {
		t.Errorf("commit = %q, want a full SHA", commit)
	}
}
