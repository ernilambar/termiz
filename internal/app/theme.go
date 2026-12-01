package app

import (
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"termiz/internal/appearance"
	"termiz/internal/config"
	"termiz/internal/themes"
)

// themeView resolves a theme name into the colors the terminal view needs.
// The Default theme has no colors of its own, so its palette is the built-in
// VS Code Dark+ approximation the terminal library uses.
func themeView(name string) ThemeView {
	theme, ok := themes.Lookup(name)
	if !ok || theme.Name == themes.DefaultName {
		return defaultThemeView()
	}

	return ThemeView{
		Name:                theme.Name,
		Background:          theme.Background,
		Foreground:          theme.Foreground,
		Cursor:              firstNonEmpty(theme.Cursor, theme.Foreground),
		CursorAccent:        firstNonEmpty(theme.CursorText, theme.Background),
		SelectionBackground: firstNonEmpty(theme.SelectionBackground, theme.ANSI[8]),
		SelectionForeground: firstNonEmpty(theme.SelectionForeground, theme.Foreground),
		ANSI:                append([]string(nil), theme.ANSI[:]...),
		Light:               theme.IsLight(),
	}
}

func defaultThemeView() ThemeView {
	return ThemeView{
		Name:                themes.DefaultName,
		Background:          "#141418",
		Foreground:          "#e5e5e5",
		Cursor:              "#e5e5e5",
		CursorAccent:        "#141418",
		SelectionBackground: "#264f78",
		SelectionForeground: "#e5e5e5",
		ANSI: []string{
			"#000000", "#cd3131", "#0dbc79", "#e5e510",
			"#2472c8", "#bc3fbc", "#11a8cd", "#e5e5e5",
			"#666666", "#f14c4c", "#23d18b", "#f5f543",
			"#3b8eea", "#d670d6", "#29b8db", "#e5e5e5",
		},
	}
}

// applyWindowTheme keeps the native window chrome and background in step with
// the terminal theme. It runs off the main thread; the runtime setters and the
// appearance shim dispatch where AppKit requires.
func (a *App) applyWindowTheme(settings config.Config) {
	view := themeView(settings.Theme.Name)
	if r, g, b, ok := themes.ParseHex(view.Background); ok {
		runtime.WindowSetBackgroundColour(a.ctx, r, g, b, 255)
	}
	appearance.Set(view.Light)
}

// colorFGBG tells programs whether the theme is light or dark: foreground and
// background as ANSI color numbers.
func colorFGBG(settings config.Config) string {
	name := settings.Theme.Name
	if name == "" {
		name = themes.DefaultName
	}
	if theme, ok := themes.Lookup(name); ok && theme.IsLight() {
		return "0;15"
	}
	return "15;0"
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
