// Package shellpath resolves the user's login shell and the PATH it exports.
//
// A Dock launch inherits launchd's minimal environment, so commands that only
// the login shell's rc files put on PATH (code, subl) are invisible unless the
// shell is asked. One interactive login call is cached for the process.
package shellpath

import (
	"context"
	"io"
	"os"
	"os/exec"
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
