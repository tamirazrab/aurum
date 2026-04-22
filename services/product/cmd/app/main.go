package main

import (
	"log"

	"github.com/ducnpdev/godev-kit/services/product/config"
	"github.com/ducnpdev/godev-kit/services/product/internal/app"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("config error: %s", err)
	}

	app.Run(cfg)
}
