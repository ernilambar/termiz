package downloads

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestSaveWritesInsideTheDirectory(t *testing.T) {
	dir := t.TempDir()

	path, err := Save(dir, "photo.png", "test", []byte("data"))
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if want := filepath.Join(dir, "photo.png"); path != want {
		t.Errorf("path = %q, want %q", path, want)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(content) != "data" {
		t.Errorf("content = %q, want data", content)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("mode = %o, want 600", mode)
	}
}

func TestSaveStripsTraversal(t *testing.T) {
	dir := t.TempDir()

	cases := map[string]string{
		"../../etc/passwd": "passwd",
		"/tmp/elsewhere":   "elsewhere",
		"a/b/c.txt":        "c.txt",
	}

	for name, wantBase := range cases {
		path, err := Save(dir, name, "test", []byte("x"))
		if err != nil {
			t.Fatalf("Save(%q): %v", name, err)
		}
		if filepath.Dir(path) != dir {
			t.Errorf("Save(%q) escaped the directory: %s", name, path)
		}
		if filepath.Base(path) != wantBase {
			t.Errorf("Save(%q) base = %q, want %q", name, filepath.Base(path), wantBase)
		}
	}
}

func TestSaveRejectsEmptyAndHiddenNames(t *testing.T) {
	dir := t.TempDir()

	for _, name := range []string{"", "   ", ".", "..", ".hidden", `..\..\win`} {
		if _, err := Save(dir, name, "test", []byte("x")); err == nil {
			t.Errorf("Save(%q) error = nil, want a rejection", name)
		}
	}
}

func TestSaveRejectsDisabledDownloads(t *testing.T) {
	if _, err := Save("", "file", "test", []byte("x")); err == nil {
		t.Fatal("Save without a directory succeeded")
	}
}

func TestSaveAddsSuffixInsteadOfOverwriting(t *testing.T) {
	dir := t.TempDir()
	if _, err := Save(dir, "notes.txt", "test", []byte("one")); err != nil {
		t.Fatalf("first Save: %v", err)
	}

	path, err := Save(dir, "notes.txt", "test", []byte("two"))
	if err != nil {
		t.Fatalf("second Save: %v", err)
	}
	if base := filepath.Base(path); base != "notes (1).txt" {
		t.Errorf("second file = %q, want notes (1).txt", base)
	}

	first, err := os.ReadFile(filepath.Join(dir, "notes.txt"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(first) != "one" {
		t.Errorf("original was overwritten: %q", first)
	}
}

func TestSaveCreatesTheDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "downloads")

	path, err := Save(dir, "file.bin", "test", []byte("x"))
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if !strings.HasPrefix(path, dir) {
		t.Errorf("path = %q, want it inside %q", path, dir)
	}
}

func TestSaveQuarantinesTheFile(t *testing.T) {
	path, err := Save(t.TempDir(), "script.command", "test", []byte("x"))
	if err != nil {
		t.Fatalf("Save: %v", err)
	}

	buf := make([]byte, 256)
	n, err := unix.Getxattr(path, quarantineAttr, buf)
	if err != nil {
		t.Fatalf("Getxattr: %v", err)
	}
	value := string(buf[:n])
	if !strings.HasPrefix(value, "0081;") || !strings.HasSuffix(value, ";test;") {
		t.Errorf("quarantine = %q, want 0081;<time>;test;", value)
	}
}
