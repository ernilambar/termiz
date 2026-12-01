package app

import (
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"termiz/internal/downloads"
	"termiz/internal/notify"
)

// maxDownloadBytes bounds one OSC 1337 transfer.
const maxDownloadBytes = 10 << 20

// TerminalOutputAck releases the bytes the view finished writing, letting the
// output pump resume after backpressure.
func (a *App) TerminalOutputAck(bytes int) {
	a.mu.Lock()
	writer := a.pipe
	a.mu.Unlock()

	if writer != nil {
		writer.Ack(bytes)
	}
}

// OSC52Clipboard writes text from an OSC 52 request. It is ignored unless the
// session started with terminal.allow_osc52 enabled.
func (a *App) OSC52Clipboard(text string) error {
	a.mu.Lock()
	allowed := a.allowOSC52
	a.mu.Unlock()

	if !allowed {
		return errors.New("OSC 52 clipboard writes are disabled")
	}
	return runtime.ClipboardSetText(a.ctx, text)
}

// SaveDownload stores an OSC 1337 file transfer in terminal.download_dir.
func (a *App) SaveDownload(name, data string) error {
	a.mu.Lock()
	dir := a.downloadDir
	a.mu.Unlock()

	if dir == "" {
		return errors.New("file downloads are disabled")
	}

	decoded, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return fmt.Errorf("download %q: %w", name, err)
	}
	if len(decoded) > maxDownloadBytes {
		return fmt.Errorf("download %q is too large", name)
	}

	path, err := downloads.Save(dir, name, decoded)
	if err != nil {
		a.logger.Printf("download: %v", err)
		return err
	}
	a.logger.Printf("download: %s", path)
	return nil
}

// Notify shows a macOS notification requested by the shell (OSC 9/777).
func (a *App) Notify(title, body string) error {
	if title == "" {
		title = a.product.Name
	}
	if err := notify.Show(title, body); err != nil {
		a.logger.Printf("notify: %v", err)
		return err
	}
	a.logger.Printf("notify: %s", title)
	return nil
}
