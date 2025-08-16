package main

import (
	"fmt"
	"golang-boilerplate/bootstrap"
)

func main() {
	app := bootstrap.NewApp()
	env := app.Env
	fmt.Printf("%+v\n", env)
}
