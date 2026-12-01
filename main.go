package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"termiz/internal/app"
	"termiz/internal/cli"
	"termiz/internal/config"
	"termiz/internal/logging"
	"termiz/internal/paths"
	"termiz/internal/themes"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed wails.json
var wailsConfig []byte

func main() {
	// Product name and version come from wails.json, the single source of truth.
	product := app.LoadConfig(wailsConfig)
	if code, handled := cli.Run(os.Args[1:], cliOptions(product), os.Stdout, os.Stderr); handled {
		os.Exit(code)
	}

	logger := openLogger(product)
	defer func() { _ = logger.Close() }()

	settings := loadSettings(product, logger)
	application := app.NewApp(settings, logger)

	// Create application with options
	err := wails.Run(&options.App{
		Title:  product.Name,
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		Menu:             app.BuildMenu(product, application),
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

// cliOptions collects the values the informational commands print.
func cliOptions(product app.Config) cli.Options {
	opts := cli.Options{
		Product: product.Name,
		Version: product.Version,
		Themes:  themes.Names(),
	}
	if path, err := paths.ConfigFile(product.Name); err == nil {
		opts.ConfigFile = path
	}
	return opts
}

// loadSettings reads the configuration chain and logs every warning. A file
// that cannot be read leaves the defaults in place; startup always continues.
func loadSettings(product app.Config, logger *logging.Logger) config.Config {
	path, err := paths.ConfigFile(product.Name)
	if err != nil {
		logger.Configf("%v; using defaults", err)
		return config.Default()
	}

	settings, warnings, err := config.Load(path)
	if err != nil {
		logger.Configf("%v; using defaults", err)
		return config.Default()
	}
	for _, warning := range warnings {
		logger.Configf("%s", warning)
	}

	theme := settings.Theme.Name
	if theme == "" {
		theme = themes.DefaultName
	}
	logger.Printf("settings: font %s %dpt, line-height %g, theme %s, padding %d",
		settings.Font.Family, settings.Font.Size, settings.Font.LineHeight, theme, settings.Window.Padding)

	return settings
}

// openLogger writes the application log to ~/Library/Logs and mirrors it to
// stderr. A log that cannot be opened never blocks startup.
func openLogger(product app.Config) *logging.Logger {
	logFile, err := paths.LogFile(product.Name)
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

	configFile, err := paths.ConfigFile(product.Name)
	if err != nil {
		logger.Printf("config file: %v", err)
		return logger
	}
	_, statErr := os.Stat(configFile)
	logger.Printf("%s %s started; config %s (exists: %t); log %s",
		product.Name, product.Version, configFile, statErr == nil, logFile)

	return logger
}
