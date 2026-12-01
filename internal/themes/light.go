package themes

import "strconv"

// IsLight reports whether the theme is a light theme, judged by the perceived
// brightness of its background. The Default theme has no background of its own
// and counts as dark, matching the terminal's built-in colors.
func (t Theme) IsLight() bool {
	r, g, b, ok := ParseHex(t.Background)
	if !ok {
		return false
	}
	// YIQ brightness: cheap, monotonic, and stable across the corpus.
	brightness := (299*int(r) + 587*int(g) + 114*int(b)) / 1000
	return brightness >= 128
}

// BackgroundRGB returns the theme's background color, if it defines one.
func (t Theme) BackgroundRGB() (r, g, b uint8, ok bool) {
	return ParseHex(t.Background)
}

// ParseHex parses a #rrggbb color.
func ParseHex(value string) (r, g, b uint8, ok bool) {
	if len(value) != 7 || value[0] != '#' {
		return 0, 0, 0, false
	}
	parsed, err := strconv.ParseUint(value[1:], 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return uint8(parsed >> 16), uint8(parsed >> 8), uint8(parsed), true
}
