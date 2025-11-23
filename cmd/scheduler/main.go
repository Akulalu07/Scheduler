package main

import (
	"scheduler/config"
	"scheduler/internal/app"
)

func main() {
	// TODO: config

	if err := app.Start(config.Config{}); err != nil {
		panic(err)
	}
}
