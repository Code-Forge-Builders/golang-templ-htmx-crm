package main

import (
	"log"
	"rainanDeveloper/golang-templ-htmx-crm/internal/app"
	"rainanDeveloper/golang-templ-htmx-crm/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	app := app.New(cfg)
	app.Run()
}
