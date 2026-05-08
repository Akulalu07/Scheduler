package main

import (
	"scheduler/config"
	"scheduler/internal/app"
)

func main() {
	cfg := config.Load()

	if err := app.Start(cfg); err != nil {
		panic(err)
	}
}
