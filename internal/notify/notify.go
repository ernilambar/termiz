// Package notify shows macOS desktop notifications for OSC 9 and OSC 777.
package notify

import (
	"os/exec"
	"strings"
	"unicode/utf8"
)

const (
	maxTitleRunes = 80
	maxBodyRunes  = 400
)

// Show displays a notification through osascript. Text is flattened to a
// single line and quoted, so a program cannot inject AppleScript.
func Show(title, body string) error {
	title = sanitize(title, maxTitleRunes)
	body = sanitize(body, maxBodyRunes)
	if title == "" {
		title = "Notification"
	}
	if body == "" {
		body = title
	}

	script := "display notification " + appleScriptString(body) + " with title " + appleScriptString(title)
	return exec.Command("/usr/bin/osascript", "-e", script).Run()
}

func sanitize(text string, maxRunes int) string {
	text = strings.ReplaceAll(text, "\r", " ")
	text = strings.ReplaceAll(text, "\n", " ")
	text = strings.Join(strings.Fields(text), " ")
	if utf8.RuneCountInString(text) <= maxRunes {
		return text
	}
	runes := []rune(text)
	return string(runes[:maxRunes])
}

// appleScriptString quotes text for an AppleScript string literal.
func appleScriptString(text string) string {
	text = strings.ReplaceAll(text, `\`, `\\`)
	text = strings.ReplaceAll(text, `"`, `\"`)
	return `"` + text + `"`
}
