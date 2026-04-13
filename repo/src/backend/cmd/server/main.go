package main

import (
	"log"

	"pharma-compliance-platform/src/backend/internal/app"
	"pharma-compliance-platform/src/backend/internal/config"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("invalid security configuration: %v", err)
	}
	server, cleanup, err := app.NewServer(cfg)
	if err != nil {
		log.Fatalf("bootstrap server failed: %v", err)
	}
	defer cleanup()

	if err := server.Run(cfg.HTTPAddr); err != nil {
		log.Fatalf("server exited with error: %v", err)
	}
}
