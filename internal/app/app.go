package app

import (
	"codeberg.org/darekd/lazytilt/internal/gui"
	"codeberg.org/darekd/lazytilt/internal/tilt"
)

type App struct {
	client *tilt.Client
	gui    *gui.Gui
}

func New(host, version string) *App {
	client := tilt.NewClient(host)
	g := gui.New(client, version)
	return &App{
		client: client,
		gui:    g,
	}
}

func (a *App) Run() error {
	return a.gui.Run()
}
