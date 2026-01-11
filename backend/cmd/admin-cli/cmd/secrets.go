package cmd

import (
	"github.com/carloruiz/compliance/internal/config"
	"github.com/carloruiz/compliance/internal/logging"
	"github.com/carloruiz/compliance/internal/secretstore"
	"github.com/spf13/cobra"
)

func secretsCmd(cfg config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "secrets",
		Short: "Manage secrets in GCP Secret Manager",
	}
	cmd.AddCommand(getCmd(cfg))
	cmd.AddCommand(setCmd(cfg))
	return cmd
}

func getCmd(cfg config.Config) *cobra.Command {
	var env string

	cmd := &cobra.Command{
		Use:   "get <name>",
		Short: "Get a secret from the secret store",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			name := args[0]

			if err := validateEnv(env); err != nil {
				return err
			}

			store, err := secretstore.NewGCPSecretStore(ctx, cfg.GCPProject)
			if err != nil {
				return err
			}
			defer store.Close()

			path := env + "/" + name
			value, err := store.Get(ctx, path)
			if err != nil {
				return err
			}

			logging.Infof(ctx, "%s", string(value))
			return nil
		},
	}

	cmd.Flags().StringVar(&env, "env", "", "environment (global, development, staging, production)")
	_ = cmd.MarkFlagRequired("env")

	return cmd
}

func setCmd(cfg config.Config) *cobra.Command {
	var env string

	cmd := &cobra.Command{
		Use:   "set <name> <value>",
		Short: "Set a secret in the secret store",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			name := args[0]
			value := args[1]

			if err := validateEnv(env); err != nil {
				return err
			}

			store, err := secretstore.NewGCPSecretStore(ctx, cfg.GCPProject)
			if err != nil {
				return err
			}
			defer store.Close()

			path := env + "/" + name
			if err := store.Set(ctx, path, []byte(value)); err != nil {
				return err
			}

			logging.Infof(ctx, "secret %s set successfully", path)
			return nil
		},
	}

	cmd.Flags().StringVar(&env, "env", "", "environment (global, development, staging, production)")
	_ = cmd.MarkFlagRequired("env")

	return cmd
}

func validateEnv(env string) error {
	if env == "global" {
		return nil
	}
	return config.Env(env).Validate()
}
