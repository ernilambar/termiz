package main

import (
	"context"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greeting returns the banner written to the terminal on startup.
func (a *App) Greeting() string {
	return "Termiz 0.1.0\r\n" +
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
