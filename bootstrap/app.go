package bootstrap

type App struct {
	Env *Env
}

func NewApp() *App {
	app := &App{}
	app.Env = NewEnv()
	return app
}
