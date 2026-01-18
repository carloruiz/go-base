package main

import (
	"context"

	"github.com/carloruiz/compliance/internal/config"
	"github.com/carloruiz/compliance/internal/health"
	"github.com/carloruiz/compliance/internal/logging"
	"github.com/carloruiz/compliance/internal/server"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		logging.Fatalf(ctx, "failed to load config: %v", err)
	}

	// Initialize otel before logging so logs can be sent to OTLP
	otelShutdown, err := server.InitOtel(ctx, cfg)
	if err != nil {
		logging.Fatalf(ctx, "failed to initialize otel: %v", err)
	}

	// Initialize logging after otel so OTLP core is available
	logging.Init(logging.NewLogger(cfg.JSONLogging))

	logging.Infof(ctx, "loaded config: %s", cfg)

	srv, err := server.New(cfg)
	if err != nil {
		logging.Fatalf(ctx, "failed to create server: %v", err)
	}

	debugSrv := server.NewDebugServer(cfg.DebugPort)
	logging.Infof(ctx, "starting debug server on port %d", cfg.DebugPort)
	debugSrv.Run()

	logging.Infof(ctx, "starting server on port %d", cfg.Port)
	srv.Run()

	<-server.AwaitShutdownSignals(cfg.DrainDelay, health.FailHealthCheck /* onSignalCallbacks */)

	logging.Infof(ctx, "shutting down server...")
	if err := srv.Shutdown(ctx); err != nil {
		logging.Fatalf(ctx, "failed to shutdown server: %v", err)
	}

	if err := otelShutdown(ctx); err != nil {
		logging.Errorf(ctx, "failed to shutdown otel: %v", err)
	}

	logging.Infof(ctx, "server stopped")
}
