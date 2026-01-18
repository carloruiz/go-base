package main

import (
	"context"
	"os"

	"github.com/carloruiz/compliance/cmd/admin-cli/cmd"
	"github.com/carloruiz/compliance/internal/config"
	"github.com/carloruiz/compliance/internal/logging"
)

func main() {
	logging.Init(logging.NewLocalLogger())
	defer func() { _ = logging.Sync() }()

	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		logging.Fatalf(ctx, "failed to load config: %v", err)
	}
	logging.Infof(ctx, "loaded config: %s", cfg)

	if err := cmd.Execute(ctx, cfg); err != nil {
		os.Exit(1)
	}
}
