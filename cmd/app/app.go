package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/abhaysharma3021/go-template/internal/config"
	"github.com/abhaysharma3021/go-template/internal/logger"
	"github.com/abhaysharma3021/go-template/internal/observability"
)

type App struct {
	cfg           *config.Config
	logger        *logger.Logger
	observability *observability.Observability
}

func NewApp(cfg *config.Config, log *logger.Logger, obsv *observability.Observability) *App {
	return &App{
		cfg:           cfg,
		logger:        log,
		observability: obsv,
	}
}

func (a *App) Run() {
	a.logger.Info("Application started", "env", a.cfg.App.Env)

	// Starts metrics server
	a.observability.StartMetricsServer()

	// Initialize tracing
	ctx := context.Background()
	err := a.observability.InitTracing(ctx)
	if err != nil {
		a.logger.Error("Failed to initialize tracing", "error", err)
	}

	// Setup graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	<-stop // wait until SIGINT/SIGTERM
	a.logger.Info("Shutting down gracefully..")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	a.Shutdown(shutdownCtx)
}

func (a *App) Shutdown(ctx context.Context) {
	a.observability.Shutdown(ctx)
	a.logger.Close()
	a.logger.Info("Shutdown complete")
}
