// Package downloads stores files sent by programs through OSC 1337.
//
// The download directory comes from terminal.download_dir: when it is empty,
// downloads are disabled. Names are reduced to a base name so a program can
// never escape the directory, and files are created with mode 0600 and tagged
// with com.apple.quarantine, so Gatekeeper checks them before they are opened.
package downloads

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// maxNameAttempts bounds the suffix search for a free name.
const maxNameAttempts = 100

// quarantineAttr is the extended attribute Gatekeeper and LaunchServices read
// to decide whether a downloaded file needs a check before it opens.
const quarantineAttr = "com.apple.quarantine"

// Save writes data as name inside dir and returns the path it created. An
// existing file is never overwritten: a numeric suffix is added instead. agent
// is the application recorded as the file's source in the quarantine tag.
func Save(dir, name, agent string, data []byte) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", errors.New("downloads are disabled")
	}

	clean := sanitizeName(name)
	if clean == "" {
		return "", fmt.Errorf("invalid file name %q", name)
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create download directory: %w", err)
	}

	for attempt := 0; attempt < maxNameAttempts; attempt++ {
		candidate := clean
		if attempt > 0 {
			candidate = withSuffix(clean, attempt)
		}
		path := filepath.Join(dir, candidate)

		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			if errors.Is(err, fs.ErrExist) {
				continue
			}
			return "", fmt.Errorf("create download: %w", err)
		}

		// Tag the file before any data lands, so it is never on disk without
		// the quarantine flag.
		if err := quarantine(file, agent); err != nil {
			_ = file.Close()
			_ = os.Remove(path)
			return "", fmt.Errorf("quarantine download: %w", err)
		}

		if _, err := file.Write(data); err != nil {
			_ = file.Close()
			_ = os.Remove(path)
			return "", fmt.Errorf("write download: %w", err)
		}
		if err := file.Close(); err != nil {
			return "", fmt.Errorf("close download: %w", err)
		}
		return path, nil
	}

	return "", fmt.Errorf("no free file name for %q", clean)
}

// sanitizeName keeps only the base name, drops NUL bytes and rejects the
// names that would let a transfer target a directory or a hidden file.
func sanitizeName(name string) string {
	name = strings.ReplaceAll(name, "\x00", "")
	name = strings.TrimSpace(name)
	name = filepath.Base(name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return ""
	}
	if strings.HasPrefix(name, ".") {
		return ""
	}
	return name
}

// quarantine sets com.apple.quarantine on file. The value is
// "flags;hex timestamp;agent;" and flag 0x0081 marks a download that has not
// been approved yet.
func quarantine(file *os.File, agent string) error {
	value := fmt.Sprintf("0081;%x;%s;", time.Now().Unix(), agent)
	return unix.Fsetxattr(int(file.Fd()), quarantineAttr, []byte(value), 0)
}

func withSuffix(name string, attempt int) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	return fmt.Sprintf("%s (%d)%s", base, attempt, ext)
}
