// Package themes holds the bundled color theme corpus.
//
// The themes are generated from the Ghostty-format schemes shipped by
// mbadolato/iTerm2-Color-Schemes (MIT); themes.gen.json is the vendored
// artifact and scripts/themes.sh regenerates it from a pinned commit.
package themes

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strings"
	"sync"
)

// DefaultName is the fallback theme. It has no palette of its own: the
// terminal library's defaults apply.
const DefaultName = "Default"

// Theme is one bundled color scheme.
type Theme struct {
	Name                string     `json:"name"`
	ANSI                [16]string `json:"ansi"`
	Foreground          string     `json:"foreground"`
	Background          string     `json:"background"`
	Cursor              string     `json:"cursor,omitempty"`
	CursorText          string     `json:"cursor_text,omitempty"`
	SelectionBackground string     `json:"selection_background,omitempty"`
	SelectionForeground string     `json:"selection_foreground,omitempty"`
}

// corpus is the shape of themes.gen.json.
type corpus struct {
	Source string  `json:"source"`
	Commit string  `json:"commit"`
	Themes []Theme `json:"themes"`
}

//go:embed themes.gen.json
var corpusJSON []byte

var (
	once   sync.Once
	themes []Theme
	index  map[string]int
	source corpus
)

func load() {
	var parsed corpus
	if err := json.Unmarshal(corpusJSON, &parsed); err != nil {
		// The corpus is generated and tested in the build, so a parse failure
		// here means the embedded file was corrupted: fall back to Default
		// rather than take the terminal down with it.
		return
	}

	sort.SliceStable(parsed.Themes, func(i, j int) bool {
		a, b := strings.ToLower(parsed.Themes[i].Name), strings.ToLower(parsed.Themes[j].Name)
		if a == b {
			return parsed.Themes[i].Name < parsed.Themes[j].Name
		}
		return a < b
	})

	themes = parsed.Themes
	source = parsed
	index = make(map[string]int, len(themes))
	for i, theme := range themes {
		index[strings.ToLower(theme.Name)] = i
	}
}

// All returns every bundled theme, sorted case-insensitively by name. The
// returned slice is shared and must not be mutated.
func All() []Theme {
	once.Do(load)
	return themes
}

// Names returns every valid theme name with Default first, then the bundled
// themes sorted case-insensitively. The list is what the `themes` command
// prints.
func Names() []string {
	all := All()
	names := make([]string, 0, len(all)+1)
	names = append(names, DefaultName)
	for _, theme := range all {
		names = append(names, theme.Name)
	}
	return names
}

// Lookup resolves a theme name case-insensitively. Default always resolves.
func Lookup(name string) (Theme, bool) {
	if name == DefaultName || strings.EqualFold(name, DefaultName) {
		return Theme{Name: DefaultName}, true
	}

	once.Do(load)
	i, ok := index[strings.ToLower(name)]
	if !ok {
		return Theme{}, false
	}
	return themes[i], true
}

// Source returns the upstream repository and commit the corpus was generated
// from, for diagnostics and attribution.
func Source() (repo, commit string) {
	once.Do(load)
	return source.Source, source.Commit
}
