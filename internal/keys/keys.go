// Package keys resolves the [keybindings] table into the chords each terminal
// action listens to.
//
// Chords use "+" between modifiers and the key ("Cmd+Shift+U"); several
// chords for one action are comma separated. Modifier names and key names are
// case-insensitive, and a value of none, off, or empty unbinds the action so
// the key reaches the program unchanged.
package keys

import (
	"fmt"
	"sort"
	"strings"
)

// Scope decides where a bound chord is active. Scopes keep context-specific
// keys such as Enter (find navigation, failure copy, copy mode yank) from
// colliding with each other.
type Scope string

const (
	ScopeGlobal   Scope = "global"
	ScopeFind     Scope = "find"
	ScopeFailure  Scope = "failure"
	ScopeCopyMode Scope = "copyMode"
)

// Bindings maps each scope's actions to their canonical chord strings.
type Bindings struct {
	Global   map[string][]string `json:"global"`
	Find     map[string][]string `json:"find"`
	Failure  map[string][]string `json:"failure"`
	CopyMode map[string][]string `json:"copyMode"`
}

// Warning reports a binding that was ignored, dropped or moved.
type Warning struct {
	Key     string
	Message string
}

// String renders the warning as one log line.
func (w Warning) String() string {
	return w.Key + ": " + w.Message
}

type actionSpec struct {
	scope    Scope
	defaults []string
}

// actions is the registry of bindable actions. The copy-mode entries are
// resolved now so configuration files can bind them before copy mode itself
// lands.
var actions = map[string]actionSpec{
	"copy":              {ScopeGlobal, []string{"Cmd+C", "Ctrl+Shift+C"}},
	"paste":             {ScopeGlobal, []string{"Cmd+V", "Ctrl+Shift+V"}},
	"select-all":        {ScopeGlobal, []string{"Cmd+A"}},
	"find":              {ScopeGlobal, []string{"Cmd+F"}},
	"prev-prompt":       {ScopeGlobal, []string{"Cmd+Up"}},
	"next-prompt":       {ScopeGlobal, []string{"Cmd+Down"}},
	"jump-failure":      {ScopeGlobal, []string{"Cmd+Shift+E"}},
	"jump-failure-next": {ScopeGlobal, []string{"Cmd+Ctrl+E"}},
	"select-output":     {ScopeGlobal, []string{"Cmd+Shift+O"}},
	"scroll-page-up":    {ScopeGlobal, []string{"PageUp"}},
	"scroll-page-down":  {ScopeGlobal, []string{"PageDown"}},
	"scroll-top":        {ScopeGlobal, []string{"Shift+Home"}},
	"scroll-bottom":     {ScopeGlobal, []string{"Shift+End"}},
	"font-inc":          {ScopeGlobal, []string{"Cmd+="}},
	"font-dec":          {ScopeGlobal, []string{"Cmd+-"}},
	"font-reset":        {ScopeGlobal, []string{"Cmd+0"}},
	"copy-mode":         {ScopeGlobal, []string{"Cmd+Shift+Space", "Ctrl+Shift+Space"}},
	"hints":             {ScopeGlobal, []string{"Cmd+Shift+U", "Ctrl+Shift+U"}},
	"hints-copy":        {ScopeGlobal, []string{"Cmd+Shift+Y", "Ctrl+Shift+Y"}},

	"toggle-regex": {ScopeFind, []string{"Ctrl+R"}},
	"next-match":   {ScopeFind, []string{"Enter"}},
	"prev-match":   {ScopeFind, []string{"Shift+Enter"}},

	"copy-failure": {ScopeFailure, []string{"Enter"}},

	"copy-mode.exit":           {ScopeCopyMode, []string{"Escape", "q"}},
	"copy-mode.left":           {ScopeCopyMode, []string{"h", "Left"}},
	"copy-mode.down":           {ScopeCopyMode, []string{"j", "Down"}},
	"copy-mode.up":             {ScopeCopyMode, []string{"k", "Up"}},
	"copy-mode.right":          {ScopeCopyMode, []string{"l", "Right"}},
	"copy-mode.word-fwd":       {ScopeCopyMode, []string{"w"}},
	"copy-mode.word-back":      {ScopeCopyMode, []string{"b"}},
	"copy-mode.line-start":     {ScopeCopyMode, []string{"0", "Home"}},
	"copy-mode.line-end":       {ScopeCopyMode, []string{"$", "End"}},
	"copy-mode.top":            {ScopeCopyMode, []string{"g"}},
	"copy-mode.bottom":         {ScopeCopyMode, []string{"Shift+G"}},
	"copy-mode.half-page-up":   {ScopeCopyMode, []string{"Ctrl+U"}},
	"copy-mode.half-page-down": {ScopeCopyMode, []string{"Ctrl+D"}},
	"copy-mode.page-up":        {ScopeCopyMode, []string{"PageUp", "Ctrl+B"}},
	"copy-mode.page-down":      {ScopeCopyMode, []string{"PageDown", "Ctrl+F"}},
	"copy-mode.select-char":    {ScopeCopyMode, []string{"v"}},
	"copy-mode.select-line":    {ScopeCopyMode, []string{"Shift+V"}},
	"copy-mode.yank":           {ScopeCopyMode, []string{"y", "Enter"}},
	"copy-mode.search-fwd":     {ScopeCopyMode, []string{"/"}},
	"copy-mode.search-back":    {ScopeCopyMode, []string{"?"}},
	"copy-mode.next-match":     {ScopeCopyMode, []string{"n"}},
	"copy-mode.prev-match":     {ScopeCopyMode, []string{"Shift+N"}},
	"copy-mode.prev-mark":      {ScopeCopyMode, []string{"["}},
	"copy-mode.next-mark":      {ScopeCopyMode, []string{"]"}},
}

var modifiers = map[string]string{
	"cmd":     "cmd",
	"command": "cmd",
	"super":   "cmd",
	"meta":    "cmd",
	"ctrl":    "ctrl",
	"control": "ctrl",
	"alt":     "alt",
	"opt":     "alt",
	"option":  "alt",
	"shift":   "shift",
}

var modifierOrder = []string{"cmd", "ctrl", "alt", "shift"}

var namedKeys = map[string]string{
	"enter":        "enter",
	"return":       "enter",
	"escape":       "escape",
	"esc":          "escape",
	"tab":          "tab",
	"backspace":    "backspace",
	"back":         "backspace",
	"delete":       "delete",
	"del":          "delete",
	"insert":       "insert",
	"ins":          "insert",
	"home":         "home",
	"end":          "end",
	"pageup":       "pageup",
	"pgup":         "pageup",
	"pagedown":     "pagedown",
	"pgdn":         "pagedown",
	"up":           "up",
	"arrowup":      "up",
	"down":         "down",
	"arrowdown":    "down",
	"left":         "left",
	"arrowleft":    "left",
	"right":        "right",
	"arrowright":   "right",
	"space":        "space",
	"spacebar":     "space",
	"comma":        ",",
	"period":       ".",
	"slash":        "/",
	"backslash":    "\\",
	"semicolon":    ";",
	"quote":        "'",
	"backtick":     "`",
	"minus":        "-",
	"equal":        "=",
	"bracketleft":  "[",
	"bracketright": "]",
	"dollar":       "$",
	"question":     "?",
}

// DefaultBindings returns the shipped keymap.
func DefaultBindings() Bindings {
	bindings, _ := Resolve(nil)
	return bindings
}

// Resolve applies the user's [keybindings] table to the defaults. Invalid
// actions and chords are dropped with a warning, and a chord bound twice in
// one scope has one deterministic winner: an explicit binding beats a
// default, and between two explicit bindings the alphabetically first action
// keeps the chord.
func Resolve(user map[string]string) (Bindings, []Warning) {
	var warnings []Warning
	bindings := Bindings{
		Global:   map[string][]string{},
		Find:     map[string][]string{},
		Failure:  map[string][]string{},
		CopyMode: map[string][]string{},
	}
	owner := map[string]string{}

	for _, name := range sortedActions() {
		spec := actions[name]
		for _, raw := range spec.defaults {
			chord, ok := parseChord(raw)
			if !ok {
				continue // guarded by TestDefaultsParse
			}
			target := bindings.forScope(spec.scope)
			target[name] = append(target[name], chord)
			owner[scoped(spec.scope, chord)] = name
		}
	}

	userSet := map[string]bool{}
	for _, rawName := range sortedUserNames(user) {
		name, ok := canonicalAction(rawName)
		if !ok {
			warnings = append(warnings, Warning{
				Key:     "keybindings." + rawName,
				Message: "unknown action; ignored",
			})
			continue
		}
		spec := actions[name]
		key := "keybindings." + rawName
		value := user[rawName]

		if isUnbind(value) {
			removeAction(&bindings, owner, spec.scope, name)
			userSet[name] = true
			continue
		}

		chords, chordWarnings := parseList(key, value)
		warnings = append(warnings, chordWarnings...)
		if len(chords) == 0 {
			// Nothing usable was written; keep the defaults.
			continue
		}

		removeAction(&bindings, owner, spec.scope, name)
		target := bindings.forScope(spec.scope)
		for _, chord := range chords {
			slot := scoped(spec.scope, chord)
			if other, taken := owner[slot]; taken && other != name {
				if userSet[other] {
					warnings = append(warnings, Warning{
						Key:     key,
						Message: fmt.Sprintf("chord %q is already bound to %s; dropped", chord, other),
					})
					continue
				}
				// The default binding gives way to the explicit one.
				removeChord(&bindings, owner, actions[other].scope, other, chord)
				warnings = append(warnings, Warning{
					Key:     key,
					Message: fmt.Sprintf("chord %q moved from %s", chord, other),
				})
			}
			target[name] = append(target[name], chord)
			owner[slot] = name
		}
		userSet[name] = true
	}

	return bindings, warnings
}

// forScope returns the map a scope writes to.
func (b *Bindings) forScope(scope Scope) map[string][]string {
	switch scope {
	case ScopeFind:
		return b.Find
	case ScopeFailure:
		return b.Failure
	case ScopeCopyMode:
		return b.CopyMode
	default:
		return b.Global
	}
}

func sortedActions() []string {
	names := make([]string, 0, len(actions))
	for name := range actions {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func sortedUserNames(user map[string]string) []string {
	type entry struct{ raw, canonical string }
	entries := make([]entry, 0, len(user))
	for raw := range user {
		canonical, ok := canonicalAction(raw)
		if !ok {
			canonical = raw
		}
		entries = append(entries, entry{raw: raw, canonical: canonical})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].canonical == entries[j].canonical {
			return entries[i].raw < entries[j].raw
		}
		return entries[i].canonical < entries[j].canonical
	})

	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.raw
	}
	return names
}

// canonicalAction accepts a bare name, a term.* alias, or a find.* alias for
// a find-scope action.
func canonicalAction(raw string) (string, bool) {
	name := strings.ToLower(strings.TrimSpace(raw))
	if _, ok := actions[name]; ok {
		return name, true
	}
	if rest, ok := strings.CutPrefix(name, "term."); ok {
		if _, ok := actions[rest]; ok {
			return rest, true
		}
	}
	if rest, ok := strings.CutPrefix(name, "find."); ok {
		if spec, ok := actions[rest]; ok && spec.scope == ScopeFind {
			return rest, true
		}
	}
	return "", false
}

func isUnbind(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "none", "off":
		return true
	default:
		return false
	}
}

// parseList parses a comma-separated chord list, dropping duplicates.
func parseList(key, value string) ([]string, []Warning) {
	var warnings []Warning
	var chords []string
	seen := map[string]bool{}

	for _, raw := range strings.Split(value, ",") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		chord, ok := parseChord(raw)
		if !ok {
			warnings = append(warnings, Warning{
				Key:     key,
				Message: fmt.Sprintf("invalid chord %q; ignored", raw),
			})
			continue
		}
		if seen[chord] {
			warnings = append(warnings, Warning{
				Key:     key,
				Message: fmt.Sprintf("duplicate chord %q; ignored", chord),
			})
			continue
		}
		seen[chord] = true
		chords = append(chords, chord)
	}
	return chords, warnings
}

// parseChord normalises "Shift+Cmd+C" to "cmd+shift+c".
func parseChord(raw string) (string, bool) {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(raw)), "+")
	if len(parts) == 0 || parts[len(parts)-1] == "" {
		return "", false
	}

	key, ok := keyToken(parts[len(parts)-1])
	if !ok {
		return "", false
	}

	mods := map[string]bool{}
	for _, part := range parts[:len(parts)-1] {
		mod, ok := modifiers[strings.TrimSpace(part)]
		if !ok {
			return "", false
		}
		mods[mod] = true
	}

	var b strings.Builder
	for _, mod := range modifierOrder {
		if mods[mod] {
			b.WriteString(mod)
			b.WriteByte('+')
		}
	}
	b.WriteString(key)
	return b.String(), true
}

func keyToken(raw string) (string, bool) {
	key := strings.TrimSpace(raw)
	if key == "" {
		return "", false
	}
	if named, ok := namedKeys[key]; ok {
		return named, true
	}
	if len(key) == 1 {
		r := key[0]
		if r > ' ' && r < 0x7f {
			return key, true
		}
		return "", false
	}
	if isFunctionKey(key) {
		return key, true
	}
	return "", false
}

func isFunctionKey(key string) bool {
	if len(key) < 2 || key[0] != 'f' {
		return false
	}
	var n int
	for _, r := range key[1:] {
		if r < '0' || r > '9' {
			return false
		}
		n = n*10 + int(r-'0')
	}
	return n >= 1 && n <= 25
}

func scoped(scope Scope, chord string) string {
	return string(scope) + "\x00" + chord
}

func removeAction(bindings *Bindings, owner map[string]string, scope Scope, name string) {
	target := bindings.forScope(scope)
	for _, chord := range target[name] {
		delete(owner, scoped(scope, chord))
	}
	delete(target, name)
}

func removeChord(bindings *Bindings, owner map[string]string, scope Scope, name, chord string) {
	target := bindings.forScope(scope)
	chords := target[name]
	kept := chords[:0]
	for _, existing := range chords {
		if existing != chord {
			kept = append(kept, existing)
		}
	}
	if len(kept) == 0 {
		delete(target, name)
	} else {
		target[name] = kept
	}
	delete(owner, scoped(scope, chord))
}
