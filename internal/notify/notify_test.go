package notify

import (
	"strings"
	"testing"
)

func TestSanitizeFlattensAndTruncates(t *testing.T) {
	if got := sanitize("line one\nline two\r\n", 100); got != "line one line two" {
		t.Errorf("sanitize = %q", got)
	}

	long := strings.Repeat("a", 500)
	if got := sanitize(long, 10); got != strings.Repeat("a", 10) {
		t.Errorf("truncated = %q, want 10 runes", got)
	}

	if got := sanitize("héllo", 100); got != "héllo" {
		t.Errorf("unicode = %q", got)
	}
}

func TestAppleScriptStringEscapes(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"plain", `"plain"`},
		{`say "hi"`, `"say \"hi\""`},
		{`back\slash`, `"back\\slash"`},
		{`"`, `"\""`},
	}

	for _, c := range cases {
		if got := appleScriptString(c.in); got != c.want {
			t.Errorf("appleScriptString(%q) = %s, want %s", c.in, got, c.want)
		}
	}
}
