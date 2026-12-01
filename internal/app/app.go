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
	"termiz/internal/cursorlock"
	"termiz/internal/dialog"
	"termiz/internal/editor"
	"termiz/internal/keys"
	"termiz/internal/logging"
	"termiz/internal/notify"
	"termiz/internal/paths"
	"termiz/internal/pipe"
	"termiz/internal/process"
	"termiz/internal/shellpath"
	"termiz/internal/state"
	"termiz/internal/terminal"
)

const (
	terminalOutputEvent   = "terminal:output"
	quitConfirmTitle      = "Quit while the shell is running?"
	quitConfirmMessage    = "Quitting Termiz stops the running shell."
	settingsFailedMessage = "The configuration file could not be opened. See the log for details."
)

// Config is the product identity read from wails.json.
type Config struct {
	Name      string
	Version   string
	RepoURL   string
	AuthorURL string
}

// LoadConfig reads info.productName, info.productVersion, info.repository and
// author.url from wails.json.
func LoadConfig(data []byte) Config {
	var parsed struct {
		Info struct {
			ProductName    string `json:"productName"`
			ProductVersion string `json:"productVersion"`
			Repository     string `json:"repository"`
		} `json:"info"`
		Author struct {
			URL string `json:"url"`
		} `json:"author"`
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
	if parsed.Info.Repository != "" {
		config.RepoURL = parsed.Info.Repository
	}
	if parsed.Author.URL != "" {
		config.AuthorURL = parsed.Author.URL
	}
	return config
}

// TerminalSettings is the configuration subset the terminal view applies
// itself.
type TerminalSettings struct {
	Padding                    int           `json:"padding"`
	FontFamily                 string        `json:"fontFamily"`
	FontSize                   int           `json:"fontSize"`
	LineHeight                 float64       `json:"lineHeight"`
	FontWeight                 int           `json:"fontWeight"`
	FontBoldWeight             int           `json:"fontBoldWeight"`
	LetterSpacing              int           `json:"letterSpacing"`
	Ligatures                  bool          `json:"ligatures"`
	Scrollback                 int           `json:"scrollback"`
	CursorStyle                string        `json:"cursorStyle"`
	CursorBlink                bool          `json:"cursorBlink"`
	CursorLock                 bool          `json:"cursorLock"`
	CursorWidth                int           `json:"cursorWidth"`
	CursorInactiveStyle        string        `json:"cursorInactiveStyle"`
	OptionIsMeta               bool          `json:"optionIsMeta"`
	OptionClickForcesSelection bool          `json:"optionClickForcesSelection"`
	CopyOnSelect               bool          `json:"copyOnSelect"`
	RightClickSelectsWord      bool          `json:"rightClickSelectsWord"`
	Bell                       string        `json:"bell"`
	Theme                      ThemeView     `json:"theme"`
	Bindings                   keys.Bindings `json:"bindings"`
}

// ThemeView is a resolved color theme for the terminal view.
type ThemeView struct {
	Name                string   `json:"name"`
	Background          string   `json:"background"`
	Foreground          string   `json:"foreground"`
	Cursor              string   `json:"cursor"`
	CursorAccent        string   `json:"cursorAccent"`
	SelectionBackground string   `json:"selectionBackground"`
	SelectionForeground string   `json:"selectionForeground"`
	ANSI                []string `json:"ansi"`
	Light               bool     `json:"light"`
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
	filter  *cursorlock.Filter
	pipe    *pipe.Writer

	// Session-scoped protocol settings, captured when the shell starts because
	// terminal.allow_osc52 and terminal.download_dir need a restart.
	allowOSC52  bool
	downloadDir string

	// statePath is the session state file, empty when it cannot be resolved.
	statePath string

	// notifyLimit drops notification bursts from programs.
	notifyLimit *notify.Limiter
}

// NewApp creates a new App application struct. product carries the identity
// from wails.json and settings the resolved configuration.
func NewApp(product Config, settings config.Config, logger *logging.Logger) *App {
	statePath, err := paths.StateFile(product.Name)
	if err != nil {
		logger.Printf("state: %v", err)
		statePath = ""
	}
	return &App{
		product:     product,
		settings:    settings,
		logger:      logger,
		statePath:   statePath,
		notifyLimit: notify.NewLimiter(notify.DefaultInterval),
	}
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
	return terminalSettings(a.currentSettings())
}

func terminalSettings(settings config.Config) TerminalSettings {
	return TerminalSettings{
		Padding:                    settings.Window.Padding,
		FontFamily:                 settings.Font.Family,
		FontSize:                   settings.Font.Size,
		LineHeight:                 settings.Font.LineHeight,
		FontWeight:                 settings.Font.Weight,
		FontBoldWeight:             settings.Font.BoldWeight,
		LetterSpacing:              settings.Font.LetterSpacing,
		Ligatures:                  settings.Font.Ligatures,
		Scrollback:                 settings.Terminal.ScrollbackRows,
		CursorStyle:                settings.Terminal.CursorStyle,
		CursorBlink:                settings.Terminal.CursorBlink,
		CursorLock:                 settings.Terminal.CursorLock,
		CursorWidth:                settings.Terminal.CursorWidth,
		CursorInactiveStyle:        settings.Terminal.CursorInactiveStyle,
		OptionIsMeta:               settings.Terminal.OptionIsMeta,
		OptionClickForcesSelection: settings.Terminal.OptionClickForcesSelection,
		CopyOnSelect:               settings.Terminal.CopyOnSelect,
		RightClickSelectsWord:      settings.Terminal.RightClickSelectsWord,
		Bell:                       settings.Terminal.Bell,
		Theme:                      themeView(settings.Theme.Name),
		Bindings:                   settings.Bindings,
	}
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
// terminal view. Output arrives as base64-encoded chunks on terminal:output,
// and the app quits when the shell exits on its own.
func (a *App) StartTerminal(cols, rows int) error {
	settings := a.currentSettings()

	shell, err := shellpath.Resolve(settings.Terminal.Shell)
	if err != nil {
		a.logger.Printf("terminal: %v", err)
		go runtime.Quit(a.ctx)
		return err
	}
	dir := a.startDir(settings)
	filter := cursorlock.New(settings.Terminal.CursorLock)
	writer := pipe.New(func(data []byte) {
		runtime.EventsEmit(a.ctx, terminalOutputEvent, base64.StdEncoding.EncodeToString(data))
	}, pipe.Options{})

	a.mu.Lock()
	if a.pipe != nil {
		// Close the pump first so a reader blocked on backpressure can exit
		// before the PTY close waits for it.
		a.pipe.Close()
		a.pipe = nil
	}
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
			filtered := filter.Write(chunk)
			if len(filtered) == 0 {
				return
			}
			writer.Write(filtered)
		},
		func() {
			// The shell exiting on its own closes the window without a prompt,
			// as the single-shell window has nothing left to show.
			runtime.Quit(a.ctx)
		},
	)
	if err != nil {
		a.mu.Unlock()
		writer.Close()
		a.logger.Printf("terminal: start: %v", err)
		go runtime.Quit(a.ctx)
		return err
	}

	a.session = session
	a.filter = filter
	a.pipe = writer
	a.allowOSC52 = settings.Terminal.AllowOSC52
	a.downloadDir = settings.Terminal.DownloadDir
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
	writer := a.pipe
	a.session = nil
	a.tracker = nil
	a.pipe = nil
	a.filter = nil
	a.mu.Unlock()

	if tracker != nil {
		tracker.Stop()
	}
	if writer != nil {
		// Closing the pump releases a reader blocked on backpressure before the
		// PTY close waits for it.
		writer.Close()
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
