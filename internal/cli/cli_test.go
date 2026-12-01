package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunWithoutArgumentsOpensTheWindow(t *testing.T) {
	var stdout, stderr strings.Builder

	code, handled := Run(nil, Options{Product: "Termiz"}, &stdout, &stderr)
	if handled {
		t.Fatalf("handled = true, want false")
	}
	if code != 0 {
		t.Errorf("code = %d, want 0", code)
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Errorf("output = %q %q, want none", stdout.String(), stderr.String())
	}
}

func TestRunHelp(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.toml")

	for _, arg := range []string{"help", "-h", "--help"} {
		var stdout, stderr strings.Builder
		code, handled := Run([]string{arg}, Options{Product: "Termiz", ConfigFile: configPath}, &stdout, &stderr)
		if !handled || code != 0 {
			t.Fatalf("%s: handled = %t, code = %d", arg, handled, code)
		}
		if stderr.Len() != 0 {
			t.Errorf("%s: stderr = %q, want none", arg, stderr.String())
		}

		out := stdout.String()
		for _, want := range []string{"Usage:", "themes", configPath, "(not found)"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s: help missing %q:\n%s", arg, want, out)
			}
		}
	}
}

func TestRunHelpReportsAnExistingConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("[font]\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	var stdout, stderr strings.Builder
	if code, handled := Run([]string{"help"}, Options{Product: "Termiz", ConfigFile: path}, &stdout, &stderr); !handled || code != 0 {
		t.Fatalf("handled = %t, code = %d", handled, code)
	}

	if want := path + " (exists)"; !strings.Contains(stdout.String(), want) {
		t.Errorf("help = %q, want it to contain %q", stdout.String(), want)
	}
}

func TestRunVersion(t *testing.T) {
	for _, arg := range []string{"version", "-V", "--version"} {
		var stdout, stderr strings.Builder
		code, handled := Run([]string{arg}, Options{Product: "Termiz", Version: "0.1.0"}, &stdout, &stderr)
		if !handled || code != 0 {
			t.Fatalf("%s: handled = %t, code = %d", arg, handled, code)
		}
		if want := "Termiz 0.1.0\n"; stdout.String() != want {
			t.Errorf("%s: stdout = %q, want %q", arg, stdout.String(), want)
		}
	}
}

func TestRunThemes(t *testing.T) {
	var stdout, stderr strings.Builder
	code, handled := Run([]string{"themes"}, Options{Themes: []string{"Default", "3024 Day", "Aizen Dark"}}, &stdout, &stderr)
	if !handled || code != 0 {
		t.Fatalf("handled = %t, code = %d", handled, code)
	}

	lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("lines = %v, want three", lines)
	}
	if lines[0] != "Default" {
		t.Errorf("first theme = %q, want Default", lines[0])
	}
	if lines[1] != "3024 Day" || lines[2] != "Aizen Dark" {
		t.Errorf("themes = %v", lines)
	}
}

func TestRunUnknownArgument(t *testing.T) {
	var stdout, stderr strings.Builder
	code, handled := Run([]string{"--bogus"}, Options{Product: "Termiz"}, &stdout, &stderr)
	if !handled {
		t.Fatal("handled = false, want true")
	}
	if code != 2 {
		t.Errorf("code = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want none", stdout.String())
	}
	out := stderr.String()
	for _, want := range []string{"unknown argument: --bogus", "Usage:"} {
		if !strings.Contains(out, want) {
			t.Errorf("stderr missing %q:\n%s", want, out)
		}
	}
}
