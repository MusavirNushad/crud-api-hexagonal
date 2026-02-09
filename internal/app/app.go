package app

import (
	"go.uber.org/fx"
)

type application struct {
	app *fx.App
}

func NewApplication() *application {
	return &application{app: app}
}

func (a *application) Run() {

	a.app.Run()
}
