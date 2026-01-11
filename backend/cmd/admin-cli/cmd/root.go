package cmd

import (
	"context"

	"github.com/carloruiz/compliance/internal/config"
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
		Short: "Admin CLI for compliance backend operations",
	}
	cmd.AddCommand(secretsCmd(cfg))
	return cmd
}
