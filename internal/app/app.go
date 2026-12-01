package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"termiz/internal/config"
	"termiz/internal/logging"
	"termiz/internal/terminal"
)

const (
	terminalOutputEvent = "terminal:output"
	terminalExitEvent   = "terminal:exit"
)

// Config is the product identity read from wails.json.
type Config struct {
	Name    string
	Version string
}

// LoadConfig reads info.productName and info.productVersion from wails.json.
func LoadConfig(data []byte) Config {
	var parsed struct {
		Info struct {
			ProductName    string `json:"productName"`
			ProductVersion string `json:"productVersion"`
		} `json:"info"`
	}
	config := Config{Name: "app", Version: "dev"}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return config
	}
	if parsed.Info.ProductName != "" {
		config.Name = parsed.Info.ProductName
	}
	if parsed.Info.ProductVersion != "" {
		config.Version = parsed.Info.ProductVersion
	}
	return config
}

// App struct
type App struct {
	ctx context.Context

	settings config.Config
	logger   *logging.Logger

	mu      sync.Mutex
	session *terminal.Session
}

// NewApp creates a new App application struct. settings is the resolved
// configuration, so later phases can apply it without re-reading the file.
func NewApp(settings config.Config, logger *logging.Logger) *App {
	return &App{settings: settings, logger: logger}
}

// Startup is called when the app starts. The context is saved
// so we can call the runtime methods.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.logger.Printf("startup: window open")
}

// Shutdown stops the shell when the app closes.
func (a *App) Shutdown(_ context.Context) {
	a.StopTerminal()
	a.logger.Printf("shutdown: window closed")
}

// StartTerminal launches a login shell in a pseudo-terminal sized to the
// terminal view. Output arrives as base64-encoded chunks on terminal:output
// and terminal:exit is emitted when the shell exits on its own.
func (a *App) StartTerminal(cols, rows int) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.session != nil {
		_ = a.session.Close()
		a.session = nil
	}

	session, err := terminal.Start(
		terminalDimension(cols, 80),
		terminalDimension(rows, 24),
		func(chunk []byte) {
			runtime.EventsEmit(a.ctx, terminalOutputEvent, base64.StdEncoding.EncodeToString(chunk))
		},
		func() {
			runtime.EventsEmit(a.ctx, terminalExitEvent)
		},
	)
	if err != nil {
		a.logger.Printf("terminal: start: %v", err)
		return err
	}

	a.session = session
	return nil
}

// WriteTerminal sends keyboard input to the shell.
func (a *App) WriteTerminal(data string) error {
	session, err := a.currentSession()
	if err != nil {
		return err
	}
	return session.Write([]byte(data))
}

// ResizeTerminal reports the terminal view's new size to the pseudo-terminal.
func (a *App) ResizeTerminal(cols, rows int) error {
	a.mu.Lock()
	session := a.session
	a.mu.Unlock()

	if session == nil {
		// The view can resize before the shell has started.
		return nil
	}
	return session.Resize(terminalDimension(cols, 80), terminalDimension(rows, 24))
}

// StopTerminal hangs up the shell and releases the pseudo-terminal.
func (a *App) StopTerminal() {
	a.mu.Lock()
	session := a.session
	a.session = nil
	a.mu.Unlock()

	if session != nil {
		_ = session.Close()
	}
}

func (a *App) currentSession() (*terminal.Session, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session == nil {
		return nil, errors.New("terminal is not running")
	}
	return a.session, nil
}

func terminalDimension(value, fallback int) uint16 {
	if value <= 0 {
		value = fallback
	}
	if value > math.MaxUint16 {
		value = math.MaxUint16
	}
	return uint16(value)
}
