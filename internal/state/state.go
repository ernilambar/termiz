// Package state persists the last shell directory across launches.
//
// The file lives at $XDG_STATE_HOME/<name>/state.toml, is written atomically
// with mode 0600, and is only touched when the directory changes.
package state

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/BurntSushi/toml"

	"termiz/internal/logging"
)

// SampleInterval is how often the shell's directory is checked.
const SampleInterval = 2 * time.Second

// State is the persisted session state.
type State struct {
	Dir string `toml:"dir"`
}

// Load reads the state file. A missing or unreadable file, or one that does
// not parse, is an empty state: startup never fails over it.
func Load(path string) State {
	data, err := os.ReadFile(path)
	if err != nil {
		return State{}
	}

	var loaded State
	if _, err := toml.Decode(string(data), &loaded); err != nil {
		return State{}
	}
	return loaded
}

// Save writes dir to path atomically: a temporary file in the same directory
// is synced and renamed over the target, so readers never see a partial file.
func Save(path, dir string) error {
	if dir == "" {
		return errors.New("empty directory")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create state directory: %w", err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".state-*.tmp")
	if err != nil {
		return fmt.Errorf("create state file: %w", err)
	}
	tmpName := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}()

	if err := tmp.Chmod(0o600); err != nil {
		return fmt.Errorf("state permissions: %w", err)
	}
	if err := toml.NewEncoder(tmp).Encode(State{Dir: dir}); err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("sync state: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close state: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("replace state: %w", err)
	}
	return nil
}

// Tracker samples the shell's directory and persists changes. The directory
// comes from OSC 7 when the shell reports it, else from the fallback (the
// shell process's working directory).
type Tracker struct {
	path     string
	fallback func() (string, error)
	logger   *logging.Logger

	interval time.Duration

	mu      sync.Mutex
	last    string
	osc7    string
	stop    chan struct{}
	done    chan struct{}
	started bool
}

// NewTracker returns a tracker that writes to path. fallback is consulted on
// every sample that OSC 7 has not answered.
func NewTracker(path string, fallback func() (string, error), logger *logging.Logger) *Tracker {
	return &Tracker{
		path:     path,
		fallback: fallback,
		logger:   logger,
		interval: SampleInterval,
	}
}

// Start begins sampling with dir as the known directory. Nothing is written
// until the shell moves somewhere else.
func (t *Tracker) Start(dir string) {
	t.mu.Lock()
	if t.started {
		t.mu.Unlock()
		return
	}
	t.started = true
	t.last = normalize(dir)
	t.stop = make(chan struct{})
	t.done = make(chan struct{})
	stop, done := t.stop, t.done
	t.mu.Unlock()

	go func() {
		defer close(done)
		ticker := time.NewTicker(t.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				t.sample()
			case <-stop:
				return
			}
		}
	}()
}

// SetOSC7 records a directory reported by the shell. It is picked up by the
// next sample, which also wins over the fallback.
func (t *Tracker) SetOSC7(dir string) {
	t.mu.Lock()
	t.osc7 = dir
	t.mu.Unlock()
}

// Stop ends sampling and flushes the current directory, so a close writes
// before the pseudo-terminal is torn down.
func (t *Tracker) Stop() {
	t.mu.Lock()
	if !t.started {
		t.mu.Unlock()
		return
	}
	t.started = false
	stop, done := t.stop, t.done
	t.mu.Unlock()

	close(stop)
	<-done
	t.sample()
}

func (t *Tracker) sample() {
	dir := normalize(t.current())
	if dir == "" {
		return
	}

	t.mu.Lock()
	changed := dir != t.last
	if changed {
		t.last = dir
	}
	t.mu.Unlock()
	if !changed {
		return
	}

	if err := Save(t.path, dir); err != nil {
		t.logger.Printf("state: %v", err)
		return
	}
	t.logger.Printf("state: saved %s", dir)
}

func (t *Tracker) current() string {
	t.mu.Lock()
	dir := t.osc7
	t.mu.Unlock()
	if dir != "" {
		return dir
	}
	if t.fallback == nil {
		return ""
	}

	dir, err := t.fallback()
	if err != nil {
		return ""
	}
	return dir
}

// normalize resolves symlinks so a logical path (OSC 7, a saved directory)
// and the kernel's resolved path compare equal instead of triggering a write.
func normalize(dir string) string {
	if dir == "" {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		return resolved
	}
	return dir
}
