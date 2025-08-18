package main

import (
	"fmt"
	"golang-boilerplate/bootstrap"
)

func main() {
	app := bootstrap.NewApp()
	fmt.Printf("%+v\n", app.Config)
}
