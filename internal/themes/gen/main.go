// Command gen converts the Ghostty-format color schemes shipped by
// mbadolato/iTerm2-Color-Schemes into the embedded theme corpus
// (internal/themes/themes.gen.json).
//
// It reads a local clone and never touches the network, so a build cannot
// depend on GitHub being reachable. Pass the upstream commit SHA so the
// generated file records exactly what it came from. scripts/themes.sh does
// the clone, the pinned checkout and this command.
//
// Usage:
//
//	go run ./internal/themes/gen \
//	    -src /path/to/iTerm2-Color-Schemes/ghostty \
//	    -out internal/themes/themes.gen.json \
//	    -source https://github.com/mbadolato/iTerm2-Color-Schemes \
//	    -commit 875a82f0fdc773ae45099ce683a11c56bb0f8b3d
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"termiz/internal/themes"
)

func main() {
	src := flag.String("src", "", "directory of Ghostty-format theme files")
	out := flag.String("out", "", "output JSON path")
	source := flag.String("source", "https://github.com/mbadolato/iTerm2-Color-Schemes", "upstream repository recorded in the output")
	commit := flag.String("commit", "", "upstream commit SHA recorded in the output")
	flag.Parse()

	if *src == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: gen -src <dir> -out <file> -commit <sha>")
		os.Exit(2)
	}

	list, err := readCorpus(*src)
	if err != nil {
		fmt.Fprintf(os.Stderr, "gen: %v\n", err)
		os.Exit(1)
	}

	file, err := json.MarshalIndent(struct {
		Source string         `json:"source"`
		Commit string         `json:"commit"`
		Themes []themes.Theme `json:"themes"`
	}{Source: *source, Commit: *commit, Themes: list}, "", "    ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "gen: encode: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(*out, append(file, '\n'), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "gen: write: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("wrote %d themes to %s\n", len(list), *out)
}

// readCorpus parses every file in dir, sorted case-insensitively by name so
// the output is deterministic.
func readCorpus(dir string) ([]themes.Theme, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read themes: %w", err)
	}

	list := make([]themes.Theme, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		theme, err := parseTheme(path, strings.TrimSuffix(entry.Name(), ".itermcolors"))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Name(), err)
		}
		list = append(list, theme)
	}

	sort.SliceStable(list, func(i, j int) bool {
		a, b := strings.ToLower(list[i].Name), strings.ToLower(list[j].Name)
		if a == b {
			return list[i].Name < list[j].Name
		}
		return a < b
	})

	return list, nil
}

// parseTheme reads one Ghostty-format file. Palette slots 0-15, foreground
// and background are required; cursor and selection colors are optional and
// left empty when missing, so the terminal defaults apply.
func parseTheme(path, name string) (themes.Theme, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return themes.Theme{}, err
	}

	theme := themes.Theme{Name: name}
	var palette [16]bool
	seenForeground, seenBackground := false, false

	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return themes.Theme{}, fmt.Errorf("malformed line %q", line)
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)

		var err error
		switch key {
		case "palette":
			index, color, ok := strings.Cut(value, "=")
			if !ok {
				return themes.Theme{}, fmt.Errorf("malformed palette entry %q", value)
			}
			slot, convErr := parseSlot(index)
			if convErr != nil {
				return themes.Theme{}, convErr
			}
			if palette[slot] {
				return themes.Theme{}, fmt.Errorf("duplicate palette slot %d", slot)
			}
			theme.ANSI[slot], err = normalizeColor(color)
			palette[slot] = true
		case "background":
			theme.Background, err = normalizeColor(value)
			seenBackground = true
		case "foreground":
			theme.Foreground, err = normalizeColor(value)
			seenForeground = true
		case "cursor-color":
			theme.Cursor, err = normalizeColor(value)
		case "cursor-text":
			theme.CursorText, err = normalizeColor(value)
		case "selection-background":
			theme.SelectionBackground, err = normalizeColor(value)
		case "selection-foreground":
			theme.SelectionForeground, err = normalizeColor(value)
		}
		if err != nil {
			return themes.Theme{}, fmt.Errorf("%s: %w", key, err)
		}
	}

	for i := range palette {
		if !palette[i] {
			return themes.Theme{}, fmt.Errorf("missing palette slot %d", i)
		}
	}
	if !seenBackground {
		return themes.Theme{}, fmt.Errorf("missing background")
	}
	if !seenForeground {
		return themes.Theme{}, fmt.Errorf("missing foreground")
	}

	return theme, nil
}

func parseSlot(value string) (int, error) {
	var slot int
	if _, err := fmt.Sscanf(strings.TrimSpace(value), "%d", &slot); err != nil || slot < 0 || slot > 15 {
		return 0, fmt.Errorf("invalid palette slot %q", value)
	}
	return slot, nil
}

// normalizeColor converts #RGB or #RRGGBB to lowercase #rrggbb.
func normalizeColor(value string) (string, error) {
	color := strings.TrimSpace(value)
	if !strings.HasPrefix(color, "#") {
		return "", fmt.Errorf("invalid color %q", value)
	}
	color = strings.ToLower(strings.TrimPrefix(color, "#"))
	switch len(color) {
	case 3:
		color = string([]byte{color[0], color[0], color[1], color[1], color[2], color[2]})
	case 6:
	default:
		return "", fmt.Errorf("invalid color %q", value)
	}
	for _, r := range color {
		if !strings.ContainsRune("0123456789abcdef", r) {
			return "", fmt.Errorf("invalid color %q", value)
		}
	}
	return "#" + color, nil
}
