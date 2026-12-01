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

// Start launches the user's login shell in a pseudo-terminal of the given
// size. onOutput receives every chunk of shell output as it is read; the
// slice is only valid for the duration of the call. onExit runs once after
// the shell exits on its own, not when the session is closed here.
func Start(cols, rows uint16, onOutput func([]byte), onExit func()) (*Session, error) {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/zsh"
	}

	cmd := exec.Command(shell, "-l")
	cmd.Env = shellEnv()
	if home, err := os.UserHomeDir(); err == nil {
		cmd.Dir = home
	}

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

// shellEnv returns the process environment with TERM set to a 256-colour
// terminal, replacing any inherited TERM.
func shellEnv() []string {
	env := os.Environ()
	filtered := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if !strings.HasPrefix(entry, "TERM=") {
			filtered = append(filtered, entry)
		}
	}
	return append(filtered, "TERM=xterm-256color")
}
