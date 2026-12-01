package keys

import (
	"slices"
	"testing"
)

func TestDefaultsParseAndResolve(t *testing.T) {
	bindings, warnings := Resolve(nil)
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none", warnings)
	}

	if got, want := bindings.Global["copy"], []string{"cmd+c", "ctrl+shift+c"}; !slices.Equal(got, want) {
		t.Errorf("copy = %v, want %v", got, want)
	}
	if got, want := bindings.Find["toggle-regex"], []string{"ctrl+r"}; !slices.Equal(got, want) {
		t.Errorf("toggle-regex = %v, want %v", got, want)
	}
	if got := bindings.Failure["copy-failure"]; !slices.Equal(got, []string{"enter"}) {
		t.Errorf("copy-failure = %v, want [enter]", got)
	}
	if got := bindings.CopyMode["copy-mode.yank"]; !slices.Equal(got, []string{"y", "enter"}) {
		t.Errorf("copy-mode.yank = %v, want [y enter]", got)
	}

	for name, spec := range actions {
		if len(spec.defaults) == 0 {
			continue
		}
		if _, ok := bindings.forScope(spec.scope)[name]; !ok {
			t.Errorf("action %q is missing from its scope", name)
		}
	}
}

func TestParseChord(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"Cmd+C", "cmd+c", true},
		{"shift+cmd+c", "cmd+shift+c", true},
		{"Option+PageUp", "alt+pageup", true},
		{"Ctrl+Shift+Space", "ctrl+shift+space", true},
		{"F25", "f25", true},
		{"f1", "f1", true},
		{"Esc", "escape", true},
		{"Return", "enter", true},
		{"Cmd+=", "cmd+=", true},
		{"Cmd+-", "cmd+-", true},
		{"Alt+ArrowLeft", "alt+left", true},
		{"Cmd+Ctrl+Shift+Alt+X", "cmd+ctrl+alt+shift+x", true},
		{"Cmd", "", false},
		{"Hyper+C", "", false},
		{"Cmd+", "", false},
		{"Cmd+F26", "", false},
		{"", "", false},
	}

	for _, c := range cases {
		got, ok := parseChord(c.in)
		if ok != c.ok || got != c.want {
			t.Errorf("parseChord(%q) = %q, %t; want %q, %t", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestResolveReplacesAnActionsChords(t *testing.T) {
	bindings, warnings := Resolve(map[string]string{"copy": "Cmd+X"})
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none", warnings)
	}
	if got := bindings.Global["copy"]; !slices.Equal(got, []string{"cmd+x"}) {
		t.Errorf("copy = %v, want [cmd+x]", got)
	}
}

func TestResolveUnbind(t *testing.T) {
	for _, value := range []string{"none", "off", "", "NONE"} {
		bindings, warnings := Resolve(map[string]string{"copy": value})
		if len(warnings) != 0 {
			t.Errorf("%q: warnings = %v, want none", value, warnings)
		}
		if _, ok := bindings.Global["copy"]; ok {
			t.Errorf("%q: copy still bound = %v", value, bindings.Global["copy"])
		}
	}
}

func TestResolveUnknownAction(t *testing.T) {
	bindings, warnings := Resolve(map[string]string{"yank": "y"})

	if _, ok := bindings.Global["yank"]; ok {
		t.Error("unknown action was bound")
	}
	if len(warnings) != 1 || warnings[0].Key != "keybindings.yank" {
		t.Fatalf("warnings = %v, want one for keybindings.yank", warnings)
	}
	if warnings[0].Message != "unknown action; ignored" {
		t.Errorf("message = %q", warnings[0].Message)
	}
}

func TestResolveInvalidChordKeepsDefaults(t *testing.T) {
	bindings, warnings := Resolve(map[string]string{"copy": "Hyper+C"})

	if got, want := bindings.Global["copy"], []string{"cmd+c", "ctrl+shift+c"}; !slices.Equal(got, want) {
		t.Errorf("copy = %v, want the defaults %v", got, want)
	}
	if len(warnings) != 1 || warnings[0].Key != "keybindings.copy" {
		t.Fatalf("warnings = %v, want one invalid-chord warning", warnings)
	}
}

func TestResolvePartialChordList(t *testing.T) {
	bindings, warnings := Resolve(map[string]string{"copy": "Cmd+X, Hyper+C"})

	if got := bindings.Global["copy"]; !slices.Equal(got, []string{"cmd+x"}) {
		t.Errorf("copy = %v, want [cmd+x]", got)
	}
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v, want one", warnings)
	}
}

func TestResolveDuplicateChord(t *testing.T) {
	bindings, warnings := Resolve(map[string]string{"copy": "Cmd+X, cmd+x"})

	if got := bindings.Global["copy"]; !slices.Equal(got, []string{"cmd+x"}) {
		t.Errorf("copy = %v, want [cmd+x]", got)
	}
	if len(warnings) != 1 || warnings[0].Key != "keybindings.copy" {
		t.Fatalf("warnings = %v, want one duplicate warning", warnings)
	}
}

func TestResolveUserBeatsDefault(t *testing.T) {
	bindings, warnings := Resolve(map[string]string{"find": "Cmd+C"})

	if got := bindings.Global["find"]; !slices.Equal(got, []string{"cmd+c"}) {
		t.Errorf("find = %v, want [cmd+c]", got)
	}
	if got := bindings.Global["copy"]; !slices.Equal(got, []string{"ctrl+shift+c"}) {
		t.Errorf("copy = %v, want its remaining default", got)
	}
	if len(warnings) != 1 || warnings[0].Key != "keybindings.find" {
		t.Fatalf("warnings = %v, want one moved-chord warning", warnings)
	}
}

func TestResolveEarlierUserActionWins(t *testing.T) {
	// copy sorts before hints, so copy keeps the chord and hints' binding is
	// dropped.
	bindings, warnings := Resolve(map[string]string{
		"hints": "Cmd+C",
		"copy":  "Cmd+C",
	})

	if got := bindings.Global["copy"]; !slices.Equal(got, []string{"cmd+c"}) {
		t.Errorf("copy = %v, want [cmd+c]", got)
	}
	if _, ok := bindings.Global["hints"]; ok {
		t.Errorf("hints = %v, want no binding", bindings.Global["hints"])
	}
	if len(warnings) != 1 || warnings[0].Key != "keybindings.hints" {
		t.Fatalf("warnings = %v, want one drop warning for hints", warnings)
	}
}

func TestResolveScopesDoNotCollide(t *testing.T) {
	bindings, warnings := Resolve(map[string]string{
		"copy-failure": "Enter",
		"next-match":   "Enter",
	})

	if got := bindings.Failure["copy-failure"]; !slices.Equal(got, []string{"enter"}) {
		t.Errorf("copy-failure = %v, want [enter]", got)
	}
	if got := bindings.Find["next-match"]; !slices.Equal(got, []string{"enter"}) {
		t.Errorf("next-match = %v, want [enter]", got)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none across scopes", warnings)
	}
}

func TestResolveNamespacedActions(t *testing.T) {
	bindings, warnings := Resolve(map[string]string{
		"term.copy":           "Cmd+X",
		"find.next-match":     "Ctrl+N",
		"term.copy-mode.yank": "z",
	})

	if got := bindings.Global["copy"]; !slices.Equal(got, []string{"cmd+x"}) {
		t.Errorf("copy = %v, want [cmd+x]", got)
	}
	if got := bindings.Find["next-match"]; !slices.Equal(got, []string{"ctrl+n"}) {
		t.Errorf("next-match = %v, want [ctrl+n]", got)
	}
	if got := bindings.CopyMode["copy-mode.yank"]; !slices.Equal(got, []string{"z"}) {
		t.Errorf("copy-mode.yank = %v, want [z]", got)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none", warnings)
	}
}

func TestResolveWrongFindNamespace(t *testing.T) {
	_, warnings := Resolve(map[string]string{"find.copy": "Cmd+X"})

	if len(warnings) != 1 || warnings[0].Key != "keybindings.find.copy" {
		t.Fatalf("warnings = %v, want one unknown-action warning", warnings)
	}
}

func TestResolveIsDeterministic(t *testing.T) {
	user := map[string]string{
		"hints": "Cmd+C",
		"copy":  "Cmd+C",
	}

	first, firstWarnings := Resolve(user)
	second, secondWarnings := Resolve(user)
	if len(firstWarnings) != len(secondWarnings) {
		t.Fatalf("warning counts differ: %d vs %d", len(firstWarnings), len(secondWarnings))
	}
	if !slices.Equal(first.Global["copy"], second.Global["copy"]) {
		t.Errorf("copy differs between runs: %v vs %v", first.Global["copy"], second.Global["copy"])
	}
}
