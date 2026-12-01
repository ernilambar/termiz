// Package editor opens the configuration file in the user's editor.
//
// Resolution follows $VISUAL, then $EDITOR, then the system text editor.
// Terminal editors count as unset because the app has no TTY, and commands
// are looked up with the login shell's PATH so a Dock launch still finds code
// or subl.
package editor

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"termiz/internal/shellpath"
)

// header seeds a new configuration file. It holds no values: the app never
// writes settings, so every key stays at its default until the user adds it.
const header = `# termiz configuration: every key is optional.
# Unset keys use the built-in defaults.
`

// Result describes the editor launch.
type Result struct {
	// Command is the executable that was started.
	Command string
	// Args are the arguments passed after the executable.
	Args []string
	// Created reports whether the configuration file was seeded.
	Created bool
}

// Resolver picks an editor command. Its fields are injectable so resolution
// is testable without a real environment.
type Resolver struct {
	lookupEnv func(string) string
	path      string
	fallback  string
}

// New returns a resolver using the process environment and the login shell's
// PATH ahead of the inherited one.
func New() *Resolver {
	return &Resolver{
		lookupEnv: os.Getenv,
		path:      searchPath(),
		fallback:  "/usr/bin/open",
	}
}

// Open resolves the editor for path, seeding the file when it does not exist,
// and starts it detached from the app.
func Open(path string) (Result, error) {
	result, err := New().Resolve(path)
	if err != nil {
		return Result{}, err
	}

	cmd := exec.Command(result.Command, result.Args...)
	if err := cmd.Start(); err != nil {
		return result, fmt.Errorf("start %s: %w", filepath.Base(result.Command), err)
	}
	return result, cmd.Process.Release()
}

// Resolve returns the command that should edit path, creating the file with
// its header when missing. An existing file is never modified.
func (r *Resolver) Resolve(path string) (Result, error) {
	created, err := EnsureFile(path)
	if err != nil {
		return Result{}, err
	}

	if command, args, ok := r.candidate(); ok {
		return Result{Command: command, Args: append(args, path), Created: created}, nil
	}

	// open -t hands the file to the user's default text editor.
	return Result{Command: r.fallback, Args: []string{"-t", path}, Created: created}, nil
}

// EnsureFile creates path and its parent directory with the comment header
// when the file is missing. It reports whether it created the file and never
// touches an existing one.
func EnsureFile(path string) (bool, error) {
	if _, err := os.Stat(path); err == nil {
		return false, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("stat config: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, fmt.Errorf("create config directory: %w", err)
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return false, nil
		}
		return false, fmt.Errorf("create config: %w", err)
	}
	defer func() { _ = file.Close() }()

	if _, err := file.WriteString(header); err != nil {
		return false, fmt.Errorf("seed config: %w", err)
	}
	return true, nil
}

// candidate returns the first usable $VISUAL/$EDITOR command. A terminal
// editor or an unresolvable command is skipped, not an error.
func (r *Resolver) candidate() (string, []string, bool) {
	for _, name := range []string{"VISUAL", "EDITOR"} {
		value := strings.TrimSpace(r.lookupEnv(name))
		if value == "" {
			continue
		}

		fields := strings.Fields(value)
		if len(fields) == 0 || isTerminalEditor(fields[0], fields[1:]) {
			continue
		}

		command, ok := r.lookup(fields[0])
		if !ok {
			continue
		}
		return command, fields[1:], true
	}
	return "", nil, false
}

// lookup finds an executable by absolute path or on the resolver's PATH.
func (r *Resolver) lookup(name string) (string, bool) {
	if strings.HasPrefix(name, "~") {
		expanded, err := expandHome(name)
		if err != nil {
			return "", false
		}
		name = expanded
	}

	if strings.ContainsRune(name, filepath.Separator) {
		if isExecutable(name) {
			return name, true
		}
		return "", false
	}

	for _, dir := range filepath.SplitList(r.path) {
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

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	return info.Mode()&0o111 != 0
}

// terminalEditors run inside a terminal and would fail without one.
var terminalEditors = map[string]bool{
	"ed":     true,
	"ex":     true,
	"helix":  true,
	"hx":     true,
	"joe":    true,
	"kak":    true,
	"mcedit": true,
	"micro":  true,
	"nano":   true,
	"nvim":   true,
	"pico":   true,
	"vi":     true,
	"view":   true,
	"vim":    true,
}

// isTerminalEditor reports whether command needs a TTY. emacs is a GUI app on
// macOS unless started with -nw.
func isTerminalEditor(command string, args []string) bool {
	base := strings.ToLower(filepath.Base(command))
	if base == "emacs" {
		for _, arg := range args {
			if arg == "-nw" || arg == "--no-window-system" {
				return true
			}
		}
		return false
	}
	return terminalEditors[base]
}

func searchPath() string {
	parts := make([]string, 0, 2)
	if login := shellpath.Path(); login != "" {
		parts = append(parts, login)
	}
	if inherited := os.Getenv("PATH"); inherited != "" {
		parts = append(parts, inherited)
	}
	return strings.Join(parts, string(os.PathListSeparator))
}

func expandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~")), nil
}
