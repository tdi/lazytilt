package app

import (
	"github.com/tdi/lazytilt/internal/gui"
	"github.com/tdi/lazytilt/internal/tilt"
)

type App struct {
	client *tilt.Client
	gui    *gui.Gui
}

func New(host, token, version string) *App {
	client := tilt.NewClient(host, token)
	g := gui.New(client, version)
	return &App{
		client: client,
		gui:    g,
	}
}

func (a *App) Run() error {
	return a.gui.Run()
}
