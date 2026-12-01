package editor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureFileSeedsTheHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.toml")

	created, err := EnsureFile(path)
	if err != nil {
		t.Fatalf("EnsureFile: %v", err)
	}
	if !created {
		t.Fatal("created = false, want true")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(data) != header {
		t.Errorf("content = %q, want the header", data)
	}
	if !strings.Contains(string(data), "every key is optional") {
		t.Error("header does not describe the file")
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o644 {
		t.Errorf("mode = %o, want 644", mode)
	}
}

func TestEnsureFileNeverModifiesAnExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	content := "[font]\nsize = 16\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	created, err := EnsureFile(path)
	if err != nil {
		t.Fatalf("EnsureFile: %v", err)
	}
	if created {
		t.Fatal("created = true, want false")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(data) != content {
		t.Errorf("content = %q, want the original %q", data, content)
	}
}

func TestEnsureFileKeepsTheExistingMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	if _, err := EnsureFile(path); err != nil {
		t.Fatalf("EnsureFile: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("mode = %o, want 600", mode)
	}
}

func TestResolvePrefersVisual(t *testing.T) {
	dir := t.TempDir()
	code := fakeExecutable(t, dir, "code")
	fakeExecutable(t, dir, "subl")
	path := filepath.Join(dir, "config.toml")

	resolver := &Resolver{
		lookupEnv: env(map[string]string{"VISUAL": "code --wait", "EDITOR": "subl"}),
		path:      dir,
		fallback:  "/usr/bin/open",
	}

	result, err := resolver.Resolve(path)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if result.Command != code {
		t.Errorf("command = %q, want %q", result.Command, code)
	}
	if len(result.Args) != 2 || result.Args[0] != "--wait" || result.Args[1] != path {
		t.Errorf("args = %v, want [--wait %s]", result.Args, path)
	}
	if !result.Created {
		t.Error("created = false, want true")
	}
}

func TestResolveSkipsTerminalEditors(t *testing.T) {
	dir := t.TempDir()
	fakeExecutable(t, dir, "vim")
	fakeExecutable(t, dir, "nano")
	path := filepath.Join(dir, "config.toml")

	resolver := &Resolver{
		lookupEnv: env(map[string]string{"VISUAL": "vim", "EDITOR": "nano"}),
		path:      dir,
		fallback:  "/usr/bin/open",
	}

	result, err := resolver.Resolve(path)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if result.Command != "/usr/bin/open" {
		t.Errorf("command = %q, want the system text editor", result.Command)
	}
	if len(result.Args) != 2 || result.Args[0] != "-t" || result.Args[1] != path {
		t.Errorf("args = %v, want [-t %s]", result.Args, path)
	}
}

func TestResolveUsesEditorWhenVisualIsTerminal(t *testing.T) {
	dir := t.TempDir()
	fakeExecutable(t, dir, "vim")
	code := fakeExecutable(t, dir, "code")
	path := filepath.Join(dir, "config.toml")

	resolver := &Resolver{
		lookupEnv: env(map[string]string{"VISUAL": "vim", "EDITOR": "code"}),
		path:      dir,
		fallback:  "/usr/bin/open",
	}

	result, err := resolver.Resolve(path)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if result.Command != code {
		t.Errorf("command = %q, want %q", result.Command, code)
	}
}

func TestResolveTreatsEmacsAsGuiUnlessNoWindow(t *testing.T) {
	dir := t.TempDir()
	emacs := fakeExecutable(t, dir, "emacs")
	path := filepath.Join(dir, "config.toml")

	resolver := &Resolver{
		lookupEnv: env(map[string]string{"VISUAL": "emacs -nw"}),
		path:      dir,
		fallback:  "/usr/bin/open",
	}
	result, err := resolver.Resolve(path)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if result.Command != "/usr/bin/open" {
		t.Errorf("emacs -nw: command = %q, want the fallback", result.Command)
	}

	resolver.lookupEnv = env(map[string]string{"VISUAL": "emacs"})
	result, err = resolver.Resolve(path)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if result.Command != emacs {
		t.Errorf("emacs: command = %q, want %q", result.Command, emacs)
	}
}

func TestResolveFallsBackWhenUnresolvable(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	resolver := &Resolver{
		lookupEnv: env(map[string]string{"VISUAL": "definitely-not-installed", "EDITOR": "code"}),
		path:      dir,
		fallback:  "/usr/bin/open",
	}

	result, err := resolver.Resolve(path)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if result.Command != "/usr/bin/open" {
		t.Errorf("command = %q, want the system text editor", result.Command)
	}
}

func TestResolveAbsoluteCommandPath(t *testing.T) {
	dir := t.TempDir()
	command := fakeExecutable(t, dir, "my-editor")
	path := filepath.Join(dir, "config.toml")

	resolver := &Resolver{
		lookupEnv: env(map[string]string{"VISUAL": command}),
		path:      dir,
		fallback:  "/usr/bin/open",
	}

	result, err := resolver.Resolve(path)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if result.Command != command {
		t.Errorf("command = %q, want %q", result.Command, command)
	}
}

func TestIsTerminalEditor(t *testing.T) {
	cases := []struct {
		command string
		args    []string
		want    bool
	}{
		{"vim", nil, true},
		{"/usr/bin/nvim", nil, true},
		{"VIM", nil, true},
		{"ed", nil, true},
		{"code", nil, false},
		{"subl", nil, false},
		{"emacs", nil, false},
		{"emacs", []string{"-nw", "file"}, true},
		{"emacs", []string{"--no-window-system"}, true},
	}

	for _, c := range cases {
		if got := isTerminalEditor(c.command, c.args); got != c.want {
			t.Errorf("isTerminalEditor(%q, %v) = %t, want %t", c.command, c.args, got, c.want)
		}
	}
}

func TestExpandHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	for _, c := range []struct{ in, want string }{
		{"~/bin/code", filepath.Join(home, "bin", "code")},
		{"~", home},
		{"/usr/bin/code", "/usr/bin/code"},
		{"code", "code"},
	} {
		got, err := expandHome(c.in)
		if err != nil {
			t.Fatalf("expandHome(%q): %v", c.in, err)
		}
		if got != c.want {
			t.Errorf("expandHome(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func fakeExecutable(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func env(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}
