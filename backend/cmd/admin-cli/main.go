package main

import (
	"context"
	"os"

	"github.com/carloruiz/compliance/cmd/admin-cli/cmd"
	"github.com/carloruiz/compliance/internal/config"
	"github.com/carloruiz/compliance/internal/logging"
	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()
	logging.Init(logger)
	defer func() { _ = logging.Sync() }()

	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		logging.Fatalf(ctx, "failed to load config: %v", err)
	}

	if err := cmd.Execute(ctx, cfg); err != nil {
		os.Exit(1)
	}
}
