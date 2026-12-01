package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCwdOfTheCurrentProcess(t *testing.T) {
	want, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	// macOS reports the resolved path, so compare against the symlink-free
	// form of the working directory.
	if resolved, err := filepath.EvalSymlinks(want); err == nil {
		want = resolved
	}

	got, err := Cwd(os.Getpid())
	if err != nil {
		t.Fatalf("Cwd: %v", err)
	}
	if got != want {
		t.Errorf("Cwd = %q, want %q", got, want)
	}
}

func TestCwdOfAChildProcess(t *testing.T) {
	dir := t.TempDir()
	cmd := newSleepingCommand(t, dir)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	})

	got, err := Cwd(cmd.Process.Pid)
	if err != nil {
		t.Fatalf("Cwd: %v", err)
	}
	want := dir
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		want = resolved
	}
	if got != want {
		t.Errorf("Cwd = %q, want %q", got, want)
	}
}

func TestCwdRejectsInvalidPid(t *testing.T) {
	if _, err := Cwd(0); err == nil {
		t.Error("Cwd(0) error = nil, want an error")
	}
	if _, err := Cwd(-1); err == nil {
		t.Error("Cwd(-1) error = nil, want an error")
	}
}

func newSleepingCommand(t *testing.T, dir string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command("/bin/sh", "-c", "sleep 30")
	cmd.Dir = dir
	return cmd
}
