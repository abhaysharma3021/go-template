package main

import (
	"log"

	"github.com/abhaysharma3021/go-template/cmd/app"
	"github.com/abhaysharma3021/go-template/internal/config"
	"github.com/abhaysharma3021/go-template/internal/logger"
	"github.com/abhaysharma3021/go-template/internal/observability"
)

func main() {
	// Load config
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Initialize logger once for the whole app
	logr, err := logger.NewLogger(cfg)
	if err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}

	obsv := observability.NewObservability(cfg)

	myApp := app.NewApp(cfg, logr, obsv)
	myApp.Run()
}
