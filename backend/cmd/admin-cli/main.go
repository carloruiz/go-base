package main

import (
	"context"
	"os"

	"github.com/carloruiz/albus/cmd/admin-cli/cmd"
	"github.com/carloruiz/albus/internal/config"
	"github.com/carloruiz/albus/internal/logging"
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
