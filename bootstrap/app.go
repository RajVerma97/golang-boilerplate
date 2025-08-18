package bootstrap

import "golang-boilerplate/internal/config"

type App struct {
	Config *config.Config
}

func NewApp() *App {
	app := &App{}
	app.Config = config.LoadConfig()
	return app
}
