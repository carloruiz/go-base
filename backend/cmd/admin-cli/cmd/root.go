package cmd

import (
	"context"

	"github.com/carloruiz/albus/internal/config"
	"github.com/spf13/cobra"
)

func Execute(ctx context.Context, cfg config.Config) error {
	rootCmd := rootCmd(cfg)
	rootCmd.SetContext(ctx)
	return rootCmd.Execute()
}

func rootCmd(cfg config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "admin-cli",
		Short: "Admin CLI for albus backend operations",
	}
	cmd.AddCommand(serverCmd(cfg))
	return cmd
}

func serverCmd(cfg config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server",
		Short: "Server configuration commands",
	}
	cmd.AddCommand(secretsCmd(cfg))
	return cmd
}
