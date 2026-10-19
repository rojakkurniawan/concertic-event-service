package main

import (
	"log"

	"github.com/rojakkurniawan/concertic-event-service/config"
	"github.com/rojakkurniawan/concertic-event-service/internal/app"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	app.Run(cfg)
}
