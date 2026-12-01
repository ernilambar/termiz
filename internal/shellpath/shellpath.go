// Package shellpath resolves the user's login shell and the PATH it exports.
//
// A Dock launch inherits launchd's minimal environment, so commands that only
// the login shell's rc files put on PATH (code, subl) are invisible unless the
// shell is asked. One interactive login call is cached for the process.
package shellpath

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// probeTimeout bounds the login shell call so startup never hangs on a slow
// rc file.
const probeTimeout = 2 * time.Second

var (
	pathOnce  sync.Once
	loginPath string
)

// Login returns the user's login shell: $SHELL, then the directory service,
// then an empty string when neither is available. Callers own the fallback.
func Login() string {
	if shell := strings.TrimSpace(os.Getenv("SHELL")); shell != "" {
		return shell
	}
	return directoryShell()
}

// Resolve returns the absolute path of the shell to run, in the documented
// order: the configured terminal.shell, then $SHELL, then the directory
// service's login shell, then zsh. It never falls back to /bin/sh.
func Resolve(configured string) (string, error) {
	if value := strings.TrimSpace(configured); value != "" {
		if path, ok := resolveCommand(value); ok {
			return path, nil
		}
		return "", fmt.Errorf("shell %q not found", value)
	}

	for _, candidate := range []string{os.Getenv("SHELL"), directoryShell()} {
		if value := strings.TrimSpace(candidate); value != "" {
			if path, ok := resolveCommand(value); ok {
				return path, nil
			}
		}
	}

	// macOS ships zsh; bash is the fallback when zsh is missing. /bin/sh is
	// deliberately never chosen.
	for _, fallback := range []string{"/bin/zsh", "/bin/bash"} {
		if isExecutable(fallback) {
			return fallback, nil
		}
	}
	return "", errors.New("no shell found")
}

// Args returns the arguments that make shell a login shell. A program that is
// not a known shell gets none, because -l is meaningless or harmful there.
func Args(shell string) []string {
	if loginShells[strings.ToLower(filepath.Base(shell))] {
		return []string{"-l"}
	}
	return nil
}

// LookPath searches pathEnv for an executable file named name.
func LookPath(name, pathEnv string) (string, bool) {
	for _, dir := range filepath.SplitList(pathEnv) {
		if dir == "" {
			continue
		}
		candidate := filepath.Join(dir, name)
		if isExecutable(candidate) {
			return candidate, true
		}
	}
	return "", false
}

// SearchPath returns the login shell's PATH ahead of the inherited one, so a
// Dock launch can find commands the shell's rc files add.
func SearchPath() string {
	parts := make([]string, 0, 2)
	if login := Path(); login != "" {
		parts = append(parts, login)
	}
	if inherited := os.Getenv("PATH"); inherited != "" {
		parts = append(parts, inherited)
	}
	return strings.Join(parts, string(os.PathListSeparator))
}

// loginShells are the shells that accept -l and read their login files.
var loginShells = map[string]bool{
	"ash":   true,
	"bash":  true,
	"csh":   true,
	"dash":  true,
	"fish":  true,
	"ksh":   true,
	"mksh":  true,
	"pdksh": true,
	"sh":    true,
	"tcsh":  true,
	"yash":  true,
	"zsh":   true,
}

func resolveCommand(name string) (string, bool) {
	if strings.ContainsRune(name, filepath.Separator) {
		if isExecutable(name) {
			return name, true
		}
		return "", false
	}
	return LookPath(name, SearchPath())
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	return info.Mode()&0o111 != 0
}

// Path returns the PATH exported by the login shell, or an empty string when
// the probe fails. The result is computed once.
func Path() string {
	pathOnce.Do(func() {
		loginPath = probe()
	})
	return loginPath
}

func probe() string {
	shell := Login()
	if shell == "" {
		return ""
	}

	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, shell, "-i", "-l", "-c", `printf %s "$PATH"`)
	cmd.Stderr = io.Discard
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func directoryShell() string {
	user := strings.TrimSpace(os.Getenv("USER"))
	if user == "" {
		return ""
	}

	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()

	out, err := exec.CommandContext(ctx, "/usr/bin/dscl", ".", "-read", "/Users/"+user, "UserShell").Output()
	if err != nil {
		return ""
	}
	return parseUserShell(string(out))
}

// parseUserShell reads the value from `dscl . -read /Users/<user> UserShell`,
// whose output looks like "UserShell: /bin/zsh".
func parseUserShell(output string) string {
	_, value, ok := strings.Cut(strings.TrimSpace(output), ":")
	if !ok {
		return ""
	}
	return strings.TrimSpace(value)
}
