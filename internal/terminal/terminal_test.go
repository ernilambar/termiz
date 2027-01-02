package terminal

import (
	"bytes"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSessionStreamsOutputAndReportsExit(t *testing.T) {
	cmd := exec.Command("/bin/sh", "-c", "printf 'hello'")
	var output bytes.Buffer
	exited := make(chan struct{})

	session, err := start(cmd, 80, 24, func(chunk []byte) {
		output.Write(chunk)
	}, func() {
		close(exited)
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(func() {
		if err := session.Close(); err != nil {
			t.Errorf("close: %v", err)
		}
	})

	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		t.Fatal("shell did not report exit")
	}

	if got := output.String(); got != "hello" {
		t.Fatalf("output = %q, want %q", got, "hello")
	}
}

func TestSessionWriteAndResize(t *testing.T) {
	cmd := exec.Command("/bin/sh", "-c", "read line; printf 'got:%s' \"$line\"")
	var output bytes.Buffer
	exited := make(chan struct{})

	session, err := start(cmd, 80, 24, func(chunk []byte) {
		output.Write(chunk)
	}, func() {
		close(exited)
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(func() {
		if err := session.Close(); err != nil {
			t.Errorf("close: %v", err)
		}
	})

	if err := session.Resize(120, 40); err != nil {
		t.Fatalf("resize: %v", err)
	}
	if err := session.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write: %v", err)
	}

	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		t.Fatal("shell did not exit after input")
	}

	if got := output.String(); !strings.Contains(got, "got:ping") {
		t.Fatalf("output = %q, want it to contain %q", got, "got:ping")
	}
}

func TestCloseStopsRunningShell(t *testing.T) {
	cmd := exec.Command("/bin/sh", "-c", "sleep 30")

	session, err := start(cmd, 80, 24, nil, nil)
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	closed := make(chan error, 1)
	go func() {
		closed <- session.Close()
	}()

	select {
	case err := <-closed:
		if err != nil {
			t.Fatalf("close: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("close did not stop the shell")
	}
}

func TestSessionAliveTracksExit(t *testing.T) {
	cmd := exec.Command("/bin/sh", "-c", "sleep 30")
	session, err := start(cmd, 80, 24, nil, nil)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(func() {
		_ = session.Close()
	})

	if !session.Alive() {
		t.Fatal("Alive = false, want true while the shell runs")
	}

	if err := session.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if session.Alive() {
		t.Error("Alive = true after Close, want false")
	}
}

func TestSessionAliveFalseAfterShellExit(t *testing.T) {
	cmd := exec.Command("/bin/sh", "-c", "printf done")
	exited := make(chan struct{})

	session, err := start(cmd, 80, 24, nil, func() { close(exited) })
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(func() {
		_ = session.Close()
	})

	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		t.Fatal("shell did not report exit")
	}

	if session.Alive() {
		t.Error("Alive = true after the shell exited, want false")
	}
}

func TestSessionPid(t *testing.T) {
	cmd := exec.Command("/bin/sh", "-c", "sleep 30")
	session, err := start(cmd, 80, 24, nil, nil)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(func() {
		_ = session.Close()
	})

	if got, want := session.Pid(), cmd.Process.Pid; got != want {
		t.Errorf("Pid = %d, want %d", got, want)
	}
}

func TestShellEnvSetsTheTerminalIdentity(t *testing.T) {
	env := shellEnv(Options{
		TermProgram:        "termiz",
		TermProgramVersion: "9.9.9",
		ColorFGBG:          "0;15",
	})

	got := envMap(env)
	for name, want := range map[string]string{
		"TERM":                 "xterm-256color",
		"TERM_PROGRAM":         "termiz",
		"TERM_PROGRAM_VERSION": "9.9.9",
		"COLORTERM":            "truecolor",
		"COLORFGBG":            "0;15",
	} {
		if got[name] != want {
			t.Errorf("%s = %q, want %q", name, got[name], want)
		}
	}
	if count := countEnv(env, "TERM="); count != 1 {
		t.Errorf("TERM appears %d times, want once", count)
	}
}

func TestShellEnvOmitsEmptyOverrides(t *testing.T) {
	env := shellEnv(Options{})
	got := envMap(env)

	if got["TERM"] != "xterm-256color" {
		t.Errorf("TERM = %q, want xterm-256color", got["TERM"])
	}
	if got["COLORTERM"] != "truecolor" {
		t.Errorf("COLORTERM = %q, want truecolor", got["COLORTERM"])
	}
	if _, ok := got["COLORFGBG"]; ok {
		t.Errorf("COLORFGBG = %q, want it omitted when unset", got["COLORFGBG"])
	}
}

func TestShellEnvDefaultsLocale(t *testing.T) {
	t.Setenv("LANG", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_CTYPE", "")

	env := shellEnv(Options{})
	if got := envMap(env)["LANG"]; got != defaultLocale {
		t.Errorf("LANG = %q, want %q", got, defaultLocale)
	}
	if count := countEnv(env, "LANG="); count != 1 {
		t.Errorf("LANG appears %d times, want once", count)
	}
}

func TestShellEnvKeepsInheritedLocale(t *testing.T) {
	t.Setenv("LANG", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_CTYPE", "de_DE.UTF-8")

	env := shellEnv(Options{})
	got := envMap(env)
	if got["LANG"] != "" {
		t.Errorf("LANG = %q, want it left unset", got["LANG"])
	}
	if got["LC_CTYPE"] != "de_DE.UTF-8" {
		t.Errorf("LC_CTYPE = %q, want de_DE.UTF-8", got["LC_CTYPE"])
	}
}

func envMap(env []string) map[string]string {
	m := make(map[string]string, len(env))
	for _, entry := range env {
		name, value, ok := strings.Cut(entry, "=")
		if ok {
			m[name] = value
		}
	}
	return m
}

func countEnv(env []string, prefix string) int {
	count := 0
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			count++
		}
	}
	return count
}

func TestCloseKillsShellThatIgnoresHangup(t *testing.T) {
	cmd := exec.Command("/bin/sh", "-c", `trap "" HUP; printf ready; sleep 30`)
	ready := make(chan struct{})
	var once sync.Once

	session, err := start(cmd, 80, 24, func(chunk []byte) {
		if bytes.Contains(chunk, []byte("ready")) {
			once.Do(func() { close(ready) })
		}
	}, nil)
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("shell did not become ready")
	}

	closed := make(chan error, 1)
	go func() {
		closed <- session.Close()
	}()

	select {
	case err := <-closed:
		if err != nil {
			t.Fatalf("close: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("close did not kill a shell that ignores SIGHUP")
	}
}
