package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"termiz/internal/app"
	"termiz/internal/cli"
	"termiz/internal/logging"
	"termiz/internal/paths"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed wails.json
var wailsConfig []byte

func main() {
	// Product name and version come from wails.json, the single source of truth.
	config := app.LoadConfig(wailsConfig)
	if cli.Run(os.Args[1:], config.Name, config.Version, os.Stdout) {
		return
	}

	logger := openLogger(config)
	defer func() { _ = logger.Close() }()

	application := app.NewApp(config, logger)

	// Create application with options
	err := wails.Run(&options.App{
		Title:  config.Name,
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		Menu:             app.BuildMenu(config, application),
		OnStartup:        application.Startup,
		OnShutdown:       application.Shutdown,
		Bind: []interface{}{
			application,
		},
	})

	if err != nil {
		logger.Printf("startup: %v", err)
	}
}

// openLogger writes the application log to ~/Library/Logs and mirrors it to
// stderr. A log that cannot be opened never blocks startup.
func openLogger(config app.Config) *logging.Logger {
	logFile, err := paths.LogFile(config.Name)
	if err != nil {
		logger := logging.New(os.Stderr)
		logger.Printf("logging: %v", err)
		return logger
	}

	logger, err := logging.Open(logFile, logging.DefaultMaxBytes)
	if err != nil {
		logger = logging.New(os.Stderr)
		logger.Printf("logging: %s unavailable: %v", logFile, err)
		return logger
	}

	configFile, err := paths.ConfigFile(config.Name)
	if err != nil {
		logger.Printf("config file: %v", err)
		return logger
	}
	_, statErr := os.Stat(configFile)
	logger.Printf("%s %s started; config %s (exists: %t); log %s",
		config.Name, config.Version, configFile, statErr == nil, logFile)

	return logger
}
