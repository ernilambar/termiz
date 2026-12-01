package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"termiz/internal/config"
	"termiz/internal/dialog"
	"termiz/internal/editor"
	"termiz/internal/logging"
	"termiz/internal/paths"
	"termiz/internal/process"
	"termiz/internal/shellpath"
	"termiz/internal/state"
	"termiz/internal/terminal"
	"termiz/internal/themes"
)

const (
	terminalOutputEvent   = "terminal:output"
	terminalExitEvent     = "terminal:exit"
	settingsChangedEvent  = "settings:changed"
	quitConfirmTitle      = "Quit while the shell is running?"
	quitConfirmMessage    = "Quitting Termiz stops the running shell."
	settingsFailedMessage = "The configuration file could not be opened. See the log for details."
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

// TerminalSettings is the configuration subset the terminal view applies
// itself. More fields arrive with the rendering and keybinding phases.
type TerminalSettings struct {
	Padding int `json:"padding"`
}

// App struct
type App struct {
	ctx context.Context

	product Config
	logger  *logging.Logger

	settingsMu sync.RWMutex
	settings   config.Config

	mu      sync.Mutex
	session *terminal.Session
	tracker *state.Tracker

	// statePath is the session state file, empty when it cannot be resolved.
	statePath string
}

// NewApp creates a new App application struct. product carries the identity
// from wails.json and settings the resolved configuration.
func NewApp(product Config, settings config.Config, logger *logging.Logger) *App {
	statePath, err := paths.StateFile(product.Name)
	if err != nil {
		logger.Printf("state: %v", err)
		statePath = ""
	}
	return &App{product: product, settings: settings, logger: logger, statePath: statePath}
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

// TerminalSettings returns the settings the terminal view applies.
func (a *App) TerminalSettings() TerminalSettings {
	a.settingsMu.RLock()
	defer a.settingsMu.RUnlock()
	return TerminalSettings{Padding: a.settings.Window.Padding}
}

// SetWindowTitle follows the shell's title requests (OSC 0/1/2). An empty
// title falls back to the product name.
func (a *App) SetWindowTitle(title string) {
	title = strings.TrimSpace(title)
	if title == "" {
		title = a.product.Name
	}
	runtime.WindowSetTitle(a.ctx, title)
}

// StartTerminal launches the resolved shell in a pseudo-terminal sized to the
// terminal view. Output arrives as base64-encoded chunks on terminal:output
// and terminal:exit is emitted when the shell exits on its own.
func (a *App) StartTerminal(cols, rows int) error {
	settings := a.currentSettings()

	shell, err := shellpath.Resolve(settings.Terminal.Shell)
	if err != nil {
		a.logger.Printf("terminal: %v", err)
		go runtime.Quit(a.ctx)
		return err
	}
	dir := a.startDir(settings)

	a.mu.Lock()
	if a.session != nil {
		_ = a.session.Close()
		a.session = nil
	}
	if a.tracker != nil {
		a.tracker.Stop()
		a.tracker = nil
	}

	session, err := terminal.Start(
		terminal.Options{
			Command:            shell,
			Dir:                dir,
			TermProgram:        paths.DirName(a.product.Name),
			TermProgramVersion: a.product.Version,
			ColorFGBG:          colorFGBG(settings),
		},
		terminalDimension(cols, 80),
		terminalDimension(rows, 24),
		func(chunk []byte) {
			runtime.EventsEmit(a.ctx, terminalOutputEvent, base64.StdEncoding.EncodeToString(chunk))
		},
		func() {
			// The shell exiting on its own closes the window without a prompt,
			// as the single-shell window has nothing left to show.
			runtime.EventsEmit(a.ctx, terminalExitEvent)
			runtime.Quit(a.ctx)
		},
	)
	if err != nil {
		a.mu.Unlock()
		a.logger.Printf("terminal: start: %v", err)
		go runtime.Quit(a.ctx)
		return err
	}

	a.session = session
	if settings.Terminal.Dir == "" && a.statePath != "" {
		a.tracker = state.NewTracker(
			a.statePath,
			func() (string, error) { return process.Cwd(session.Pid()) },
			a.logger,
		)
		a.tracker.Start(dir)
	}
	a.mu.Unlock()

	a.logger.Printf("terminal: %s in %s", shell, dir)
	return nil
}

// ReportWorkingDir records an OSC 7 directory report for the session state.
// Only local file:// reports are accepted, so a remote host cannot redirect
// the next launch's directory.
func (a *App) ReportWorkingDir(value string) {
	dir := localDirectory(value)
	if dir == "" {
		return
	}

	a.mu.Lock()
	tracker := a.tracker
	a.mu.Unlock()
	if tracker != nil {
		tracker.SetOSC7(dir)
	}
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

// StopTerminal flushes the session state, hangs up the shell and releases the
// pseudo-terminal.
func (a *App) StopTerminal() {
	a.mu.Lock()
	session := a.session
	tracker := a.tracker
	a.session = nil
	a.tracker = nil
	a.mu.Unlock()

	if tracker != nil {
		tracker.Stop()
	}
	if session != nil {
		_ = session.Close()
	}
}

// BeforeClose returns the window's OnBeforeClose callback. It asks before
// closing while the shell is alive, but only when window.confirm_on_quit is on.
func BeforeClose(a *App) func(context.Context) bool {
	return a.beforeClose
}

func (a *App) beforeClose(context.Context) bool {
	a.settingsMu.RLock()
	confirm := a.settings.Window.ConfirmOnQuit
	a.settingsMu.RUnlock()

	if !confirm || !a.shellAlive() {
		return false
	}

	quit := dialog.Confirm(
		a.product.Name+" — "+quitConfirmTitle,
		quitConfirmMessage,
		"Quit",
		"Cancel",
	)
	return !quit
}

// openSettings seeds the configuration file if needed and opens it in the
// user's editor. Menu callbacks run on the main thread, so the work and the
// editor process stay off it.
func (a *App) openSettings() {
	go func() {
		path, err := paths.ConfigFile(a.product.Name)
		if err != nil {
			a.settingsError(err)
			return
		}

		result, err := editor.Open(path)
		if err != nil {
			a.settingsError(err)
			return
		}
		if result.Created {
			a.logger.Printf("settings: created %s", path)
		}
		a.logger.Printf("settings: opened with %s", result.Command)
	}()
}

// reloadConfiguration re-reads the whole chain off the main thread and hands
// the view-relevant values to the frontend. Unreadable or invalid files keep
// the running settings.
func (a *App) reloadConfiguration() {
	go func() {
		path, err := paths.ConfigFile(a.product.Name)
		if err != nil {
			a.logger.Configf("%v; keeping current settings", err)
			return
		}

		settings, warnings, err := config.Load(path)
		if err != nil {
			a.logger.Configf("%v; keeping current settings", err)
			return
		}
		for _, warning := range warnings {
			a.logger.Configf("%s", warning)
		}

		a.settingsMu.Lock()
		a.settings = settings
		a.settingsMu.Unlock()
		a.logger.Printf("reload: %s", path)

		runtime.EventsEmit(a.ctx, settingsChangedEvent, a.TerminalSettings())
	}()
}

func (a *App) settingsError(err error) {
	a.logger.Printf("settings: %v", err)
	dialog.Alert(a.product.Name+" — Settings", settingsFailedMessage+"\n\n"+err.Error())
}

func (a *App) shellAlive() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.session != nil && a.session.Alive()
}

func (a *App) currentSettings() config.Config {
	a.settingsMu.RLock()
	defer a.settingsMu.RUnlock()
	return a.settings
}

// startDir resolves where the shell starts: the pinned terminal.dir, else the
// last session's directory when it still exists, else home.
func (a *App) startDir(settings config.Config) string {
	if settings.Terminal.Dir != "" {
		return settings.Terminal.Dir
	}

	saved := state.Load(a.statePath)
	if saved.Dir != "" {
		if info, err := os.Stat(saved.Dir); err == nil && info.IsDir() {
			return saved.Dir
		}
		a.logger.Printf("state: saved directory %q is gone; starting in home", saved.Dir)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		a.logger.Printf("terminal: home directory: %v", err)
		return ""
	}
	return home
}

// localDirectory parses an OSC 7 report, accepting only local file:// URIs.
func localDirectory(value string) string {
	parsed, err := url.Parse(strings.TrimSpace(value))
	if err != nil || parsed.Scheme != "file" {
		return ""
	}

	if host := parsed.Host; host != "" && !strings.EqualFold(host, "localhost") {
		hostname, err := os.Hostname()
		if err != nil || !strings.EqualFold(host, hostname) {
			return ""
		}
	}

	if !filepath.IsAbs(parsed.Path) {
		return ""
	}
	return parsed.Path
}

// colorFGBG tells programs whether the theme is light or dark: foreground and
// background as ANSI color numbers.
func colorFGBG(settings config.Config) string {
	name := settings.Theme.Name
	if name == "" {
		name = themes.DefaultName
	}
	if theme, ok := themes.Lookup(name); ok && theme.IsLight() {
		return "0;15"
	}
	return "15;0"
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
