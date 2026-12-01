package logging

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenWritesToFileAndMirror(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "termiz.log")
	var mirror strings.Builder

	logger, err := open(path, DefaultMaxBytes, &mirror)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	logger.Printf("startup: %s %s", "Termiz", "0.1.0")
	if err := logger.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	want := "startup: Termiz 0.1.0"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	if !strings.Contains(string(data), want) {
		t.Errorf("log = %q, want it to contain %q", data, want)
	}
	if !strings.Contains(mirror.String(), want) {
		t.Errorf("mirror = %q, want it to contain %q", mirror.String(), want)
	}
}

func TestConfigfPrefixesTheLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "termiz.log")
	logger, err := open(path, DefaultMaxBytes, io.Discard)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	logger.Configf("theme.name %q not found; using Default", "nope")
	if err := logger.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	if want := `config: theme.name "nope" not found; using Default`; !strings.Contains(string(data), want) {
		t.Errorf("log = %q, want it to contain %q", data, want)
	}
}

func TestOpenTruncatesPastLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "termiz.log")
	if err := os.WriteFile(path, []byte(strings.Repeat("x", 128)), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	logger, err := open(path, 64, io.Discard)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := logger.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	if strings.Contains(string(data), strings.Repeat("x", 128)) {
		t.Error("old log content survived truncation")
	}
	if want := "log truncated at launch"; !strings.Contains(string(data), want) {
		t.Errorf("log = %q, want it to contain %q", data, want)
	}
}

func TestOpenKeepsLogUnderLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "termiz.log")
	if err := os.WriteFile(path, []byte("earlier line\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	logger, err := open(path, DefaultMaxBytes, io.Discard)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := logger.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	if !strings.Contains(string(data), "earlier line") {
		t.Error("log under the limit was truncated")
	}
}

func TestNilLoggerIsSafe(t *testing.T) {
	var logger *Logger
	logger.Printf("dropped %d", 1)
	logger.Configf("dropped")
	if err := logger.Close(); err != nil {
		t.Fatalf("nil Close: %v", err)
	}
}

func TestCloseTwice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "termiz.log")
	logger, err := open(path, DefaultMaxBytes, io.Discard)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := logger.Close(); err != nil {
		t.Fatalf("first close: %v", err)
	}
	if err := logger.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
}
