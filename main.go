package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"termiz/internal/app"
	"termiz/internal/cli"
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
	application := app.NewApp()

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
		println("Error:", err.Error())
	}
}
