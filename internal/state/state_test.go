package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadMissingOrInvalidIsEmpty(t *testing.T) {
	dir := t.TempDir()

	if got := Load(filepath.Join(dir, "missing.toml")); got.Dir != "" {
		t.Errorf("missing file: Dir = %q, want empty", got.Dir)
	}

	bad := filepath.Join(dir, "bad.toml")
	if err := os.WriteFile(bad, []byte("dir = ["), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got := Load(bad); got.Dir != "" {
		t.Errorf("invalid file: Dir = %q, want empty", got.Dir)
	}
}

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "state.toml")

	if err := Save(path, "/Users/example/Code"); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if got := Load(path).Dir; got != "/Users/example/Code" {
		t.Errorf("Dir = %q, want the saved path", got)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("mode = %o, want 600", mode)
	}

	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatalf("readdir: %v", err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".state-") {
			t.Errorf("temporary file left behind: %s", entry.Name())
		}
	}
}

func TestSaveReplacesExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.toml")
	if err := Save(path, "/one"); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := Save(path, "/two"); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if got := Load(path).Dir; got != "/two" {
		t.Errorf("Dir = %q, want /two", got)
	}
}

func TestSaveRejectsEmptyDir(t *testing.T) {
	if err := Save(filepath.Join(t.TempDir(), "state.toml"), ""); err == nil {
		t.Error("Save(empty) error = nil, want an error")
	}
}

func TestTrackerWritesOnlyOnChange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.toml")
	dir := "/start"

	tracker := NewTracker(path, func() (string, error) { return dir, nil }, nil)
	tracker.interval = 5 * time.Millisecond
	tracker.Start(dir)
	t.Cleanup(tracker.Stop)

	// Waiting longer than several intervals must not create the file, since
	// the directory has not changed.
	time.Sleep(40 * time.Millisecond)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("state file written without a change: %v", err)
	}

	dir = "/moved"
	waitFor(t, path, "/moved")

	dir = "/moved"
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	time.Sleep(40 * time.Millisecond)
	after, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if !after.ModTime().Equal(info.ModTime()) {
		t.Error("state file rewritten without a change")
	}
}

func TestTrackerPrefersOSC7(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.toml")

	tracker := NewTracker(path, func() (string, error) { return "/fallback", nil }, nil)
	tracker.interval = 5 * time.Millisecond
	tracker.Start("/start")
	t.Cleanup(tracker.Stop)

	tracker.SetOSC7("/reported")
	waitFor(t, path, "/reported")
}

func TestTrackerStopFlushes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.toml")

	tracker := NewTracker(path, func() (string, error) { return "/last", nil }, nil)
	tracker.interval = time.Hour
	tracker.Start("/start")
	tracker.Stop()

	waitFor(t, path, "/last")
}

func TestTrackerNormalizesSymlinks(t *testing.T) {
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	path := filepath.Join(t.TempDir(), "state.toml")
	tracker := NewTracker(path, func() (string, error) { return real, nil }, nil)
	tracker.interval = 5 * time.Millisecond
	tracker.Start(link)
	t.Cleanup(tracker.Stop)

	time.Sleep(50 * time.Millisecond)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("state file written for a symlink-only difference: %v", err)
	}
}

func TestTrackerIgnoresFallbackErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.toml")

	tracker := NewTracker(path, func() (string, error) { return "", os.ErrNotExist }, nil)
	tracker.interval = 5 * time.Millisecond
	tracker.Start("/start")
	time.Sleep(30 * time.Millisecond)
	tracker.Stop()

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("state file written despite fallback errors: %v", err)
	}
}

func waitFor(t *testing.T, path, want string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if got := Load(path).Dir; got == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("state file never reached %q (last %q)", want, Load(path).Dir)
}
