// Package logging writes the application log to a file that survives GUI
// launches, where stderr goes nowhere, and mirrors every line to stderr for
// terminal launches.
package logging

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
)

// DefaultMaxBytes is the size past which the log is truncated at launch.
const DefaultMaxBytes int64 = 1 << 20

// Logger writes timestamped lines to an optional file and a mirror writer.
// Its methods are safe on a nil receiver, so callers never need a nil check.
type Logger struct {
	mu   sync.Mutex
	file *os.File
	log  *log.Logger
}

// New returns a logger that writes only to w. A nil writer discards.
func New(w io.Writer) *Logger {
	if w == nil {
		w = io.Discard
	}
	return &Logger{log: log.New(w, "", log.LstdFlags)}
}

// Open appends to path, creating its directory, and mirrors lines to stderr.
// A log larger than maxBytes is truncated at launch; a non-positive maxBytes
// means DefaultMaxBytes.
func Open(path string, maxBytes int64) (*Logger, error) {
	return open(path, maxBytes, os.Stderr)
}

// open is Open with an injectable mirror writer so tests stay quiet.
func open(path string, maxBytes int64, mirror io.Writer) (*Logger, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBytes
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("log directory: %w", err)
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open log: %w", err)
	}

	logger := New(io.MultiWriter(mirror, file))
	logger.file = file

	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("stat log: %w", err)
	}
	if info.Size() > maxBytes {
		if err := file.Truncate(0); err != nil {
			_ = file.Close()
			return nil, fmt.Errorf("truncate log: %w", err)
		}
		logger.Printf("log truncated at launch: previous log was %d bytes (limit %d)", info.Size(), maxBytes)
	}

	return logger, nil
}

// Printf writes one timestamped line.
func (l *Logger) Printf(format string, args ...any) {
	if l == nil || l.log == nil {
		return
	}
	l.log.Printf(format, args...)
}

// Configf writes one line prefixed with "config: ", the marker used for
// configuration warnings that name the value being replaced.
func (l *Logger) Configf(format string, args ...any) {
	if l == nil {
		return
	}
	l.Printf("config: "+format, args...)
}

// Close closes the log file. It is safe to call more than once.
func (l *Logger) Close() error {
	if l == nil || l.file == nil {
		return nil
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	file := l.file
	l.file = nil
	if err := file.Close(); err != nil {
		return fmt.Errorf("close log: %w", err)
	}
	return nil
}
