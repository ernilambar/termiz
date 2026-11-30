package app

import (
	"context"
	"encoding/json"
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
	ctx    context.Context
	config Config
}

// NewApp creates a new App application struct
func NewApp(config Config) *App {
	return &App{config: config}
}

// Startup is called when the app starts. The context is saved
// so we can call the runtime methods.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

// Greeting returns the banner written to the terminal on startup.
func (a *App) Greeting() string {
	return a.config.Name + " " + a.config.Version + "\r\n" +
		"Hello from Go. Type something and press Enter.\r\n\r\n" +
		"termiz> "
}

// Echo returns the terminal output for one chunk of user input.
func (a *App) Echo(input string) string {
	switch input {
	case "\r":
		return "\r\ntermiz> "
	case "\u007f":
		return "\b \b"
	case "\u0003":
		return "^C\r\ntermiz> "
	}
	return input
}
