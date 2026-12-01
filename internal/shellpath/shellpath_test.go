package shellpath

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseUserShell(t *testing.T) {
	cases := []struct {
		out  string
		want string
	}{
		{"UserShell: /bin/zsh\n", "/bin/zsh"},
		{"UserShell: /opt/homebrew/bin/fish", "/opt/homebrew/bin/fish"},
		{"", ""},
		{"garbage", ""},
	}

	for _, c := range cases {
		if got := parseUserShell(c.out); got != c.want {
			t.Errorf("parseUserShell(%q) = %q, want %q", c.out, got, c.want)
		}
	}
}

func TestLoginFallsBackToTheEnvironment(t *testing.T) {
	t.Setenv("SHELL", "/bin/zsh")
	if got := Login(); got != "/bin/zsh" {
		t.Errorf("Login = %q, want $SHELL", got)
	}
}

func TestResolveConfiguredShell(t *testing.T) {
	dir := t.TempDir()
	shell := filepath.Join(dir, "myshell")
	if err := os.WriteFile(shell, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write: %v", err)
	}

	got, err := Resolve(shell)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got != shell {
		t.Errorf("Resolve = %q, want %q", got, shell)
	}
}

func TestResolveConfiguredShellOnPath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "myshell"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	got, err := Resolve("myshell")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if filepath.Base(got) != "myshell" {
		t.Errorf("Resolve = %q, want the myshell on PATH", got)
	}
}

func TestResolveMissingConfiguredShellIsAnError(t *testing.T) {
	if _, err := Resolve("definitely-not-a-shell"); err == nil {
		t.Fatal("Resolve(missing) error = nil, want an error")
	}
}

func TestResolveUsesSHELL(t *testing.T) {
	dir := t.TempDir()
	shell := filepath.Join(dir, "fakeshell")
	if err := os.WriteFile(shell, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write: %v", err)
	}
	t.Setenv("SHELL", shell)

	got, err := Resolve("")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got != shell {
		t.Errorf("Resolve = %q, want $SHELL %q", got, shell)
	}
}

func TestResolveNeverChoosesBinSh(t *testing.T) {
	// The fallback list starts with zsh, so a host without one still must not
	// end up on /bin/sh.
	got, err := Resolve("")
	if err != nil {
		t.Skipf("no shell on this host: %v", err)
	}
	if got == "/bin/sh" {
		t.Fatalf("Resolve = /bin/sh, which must never be substituted")
	}
}

func TestArgs(t *testing.T) {
	cases := map[string][]string{
		"/bin/zsh":               {"-l"},
		"/bin/bash":              {"-l"},
		"/opt/homebrew/bin/fish": {"-l"},
		"/usr/local/bin/nu":      nil,
		"/usr/bin/python3":       nil,
	}

	for shell, want := range cases {
		got := Args(shell)
		if len(got) != len(want) || (len(want) == 1 && got[0] != want[0]) {
			t.Errorf("Args(%q) = %v, want %v", shell, got, want)
		}
	}
}

func TestLookPath(t *testing.T) {
	dir := t.TempDir()
	executable := filepath.Join(dir, "tool")
	if err := os.WriteFile(executable, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "plain"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	if got, ok := LookPath("tool", dir); !ok || got != executable {
		t.Errorf("LookPath(tool) = %q, %t; want %q", got, ok, executable)
	}
	if _, ok := LookPath("plain", dir); ok {
		t.Error("LookPath found a non-executable file")
	}
	if _, ok := LookPath("missing", dir); ok {
		t.Error("LookPath found a missing file")
	}
}

func TestSearchPathIncludesTheInheritedPath(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)

	got := SearchPath()
	if !strings.Contains(got, dir) {
		t.Errorf("SearchPath = %q, want it to contain %q", got, dir)
	}
}
