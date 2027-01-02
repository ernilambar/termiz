// Package terminal runs a login shell in a pseudo-terminal.
package terminal

import (
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/creack/pty"

	"termiz/internal/shellpath"
)

// Session is a shell attached to a pseudo-terminal.
type Session struct {
	cmd  *exec.Cmd
	pty  *os.File
	done chan struct{}

	closeOnce sync.Once
	mu        sync.Mutex
	closed    bool
	exited    bool
}

// Options configures the shell launch.
type Options struct {
	// Command is the resolved shell executable.
	Command string
	// Dir is the starting directory. Empty keeps the process working
	// directory, which the app sets to home.
	Dir string
	// TermProgram and TermProgramVersion are advertised to the shell.
	TermProgram        string
	TermProgramVersion string
	// ColorFGBG tells programs whether the theme is light or dark.
	ColorFGBG string
}

// Start launches the shell in a pseudo-terminal of the given size. onOutput
// receives every chunk of shell output as it is read; the slice is only valid
// for the duration of the call. onExit runs once after the shell exits on its
// own, not when the session is closed here.
func Start(opts Options, cols, rows uint16, onOutput func([]byte), onExit func()) (*Session, error) {
	cmd := exec.Command(opts.Command, shellpath.Args(opts.Command)...)
	cmd.Env = shellEnv(opts)
	cmd.Dir = opts.Dir

	return start(cmd, cols, rows, onOutput, onExit)
}

// start runs cmd in a new pseudo-terminal. It is separate from Start so tests
// can drive a deterministic command instead of the user's shell.
func start(cmd *exec.Cmd, cols, rows uint16, onOutput func([]byte), onExit func()) (*Session, error) {
	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: cols, Rows: rows})
	if err != nil {
		return nil, err
	}

	session := &Session{cmd: cmd, pty: ptmx, done: make(chan struct{})}
	go session.read(onOutput, onExit)
	return session, nil
}

// read pumps output until the pseudo-terminal is closed and reaps the shell.
// It owns cmd.Wait so an exited shell leaves no zombie behind.
func (s *Session) read(onOutput func([]byte), onExit func()) {
	defer close(s.done)

	buf := make([]byte, 32*1024)
	for {
		n, err := s.pty.Read(buf)
		if n > 0 && onOutput != nil {
			onOutput(buf[:n])
		}
		if err != nil {
			break
		}
	}

	_ = s.cmd.Wait()

	s.mu.Lock()
	s.exited = true
	closed := s.closed
	s.mu.Unlock()
	if !closed && onExit != nil {
		onExit()
	}
}

// Alive reports whether the shell is still running. It is false once the
// shell has exited on its own or the session has been closed.
func (s *Session) Alive() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.exited && !s.closed
}

// Write sends input to the shell.
func (s *Session) Write(data []byte) error {
	_, err := s.pty.Write(data)
	return err
}

// Resize changes the pseudo-terminal's window size.
func (s *Session) Resize(cols, rows uint16) error {
	if cols == 0 || rows == 0 {
		return nil
	}
	return pty.Setsize(s.pty, &pty.Winsize{Cols: cols, Rows: rows})
}

// Close hangs up the pseudo-terminal and waits for the shell to be reaped.
// Closing the master alone does not stop an interactive shell or wake a read
// blocked on the terminal, so the shell's process group is signalled first;
// if it does not exit, it is killed.
func (s *Session) Close() error {
	s.closeOnce.Do(func() {
		s.mu.Lock()
		s.closed = true
		s.mu.Unlock()

		s.signal(syscall.SIGHUP)
		_ = s.pty.Close()

		if !s.wait(2 * time.Second) {
			s.signal(syscall.SIGKILL)
			s.wait(2 * time.Second)
		}
	})
	return nil
}

func (s *Session) signal(sig syscall.Signal) {
	if s.cmd.Process != nil {
		// pty.Start makes the shell a session leader, so its pid is its
		// process group; signal the group to reach the shell and its jobs.
		_ = syscall.Kill(-s.cmd.Process.Pid, sig)
	}
}

func (s *Session) wait(timeout time.Duration) bool {
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case <-s.done:
		return true
	case <-timer.C:
		return false
	}
}

// Pid returns the shell's process id, or 0 before it is running.
func (s *Session) Pid() int {
	if s.cmd.Process == nil {
		return 0
	}
	return s.cmd.Process.Pid
}

// shellEnv returns the process environment with the terminal identity set,
// replacing any inherited values for the same names.
func shellEnv(opts Options) []string {
	overrides := map[string]string{
		"TERM":                 "xterm-256color",
		"TERM_PROGRAM":         opts.TermProgram,
		"TERM_PROGRAM_VERSION": opts.TermProgramVersion,
		// The view renders 24-bit color, but programs only emit it when
		// COLORTERM says so; the rest quantize to the 256-color cube.
		"COLORTERM": "truecolor",
		"COLORFGBG": opts.ColorFGBG,
	}

	env := os.Environ()
	// Apps launched from Finder or the Dock inherit no locale, which leaves the
	// shell in the C locale and breaks UTF-8 input and output.
	if !hasLocale(env) {
		overrides["LANG"] = defaultLocale
	}

	filtered := make([]string, 0, len(env)+len(overrides))
	for _, entry := range env {
		name, _, _ := strings.Cut(entry, "=")
		if _, replaced := overrides[name]; replaced {
			continue
		}
		filtered = append(filtered, entry)
	}

	// Map iteration is unordered, so append the overrides in a fixed order.
	for _, name := range []string{"TERM", "TERM_PROGRAM", "TERM_PROGRAM_VERSION", "COLORTERM", "COLORFGBG", "LANG"} {
		if value := overrides[name]; value != "" {
			filtered = append(filtered, name+"="+value)
		}
	}
	return filtered
}

// defaultLocale is used when the environment carries no locale of its own.
const defaultLocale = "en_US.UTF-8"

// hasLocale reports whether env sets any variable that selects the character
// encoding.
func hasLocale(env []string) bool {
	for _, entry := range env {
		name, value, _ := strings.Cut(entry, "=")
		if value != "" && (name == "LANG" || name == "LC_ALL" || name == "LC_CTYPE") {
			return true
		}
	}
	return false
}
