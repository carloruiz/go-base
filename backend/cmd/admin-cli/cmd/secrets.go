package cmd

import (
	"fmt"

	"github.com/carloruiz/compliance/internal/config"
	"github.com/carloruiz/compliance/internal/logging"
	"github.com/carloruiz/compliance/internal/secretstore"
	"github.com/cockroachdb/errors"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

const secretName = "server/config"

func secretsCmd(cfg config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "secrets",
		Short: "Manage server secrets in GCP Secret Manager",
	}
	cmd.AddCommand(getCmd(cfg))
	cmd.AddCommand(setCmd(cfg))
	cmd.AddCommand(dumpCmd(cfg))
	return cmd
}

func getCmd(cfg config.Config) *cobra.Command {
	var env string

	cmd := &cobra.Command{
		Use:   "get <key>",
		Short: "Get a secret value by key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			key := args[0]

			if err := validateEnv(env); err != nil {
				return err
			}

			store, err := secretstore.NewGCPSecretStore(ctx, cfg.GCPProject)
			if err != nil {
				return err
			}
			defer store.Close()

			path := fmt.Sprintf("%s/%s", env, secretName)
			data, err := store.Get(ctx, path)
			if err != nil {
				return errors.Wrap(err, "failed to read secret")
			}

			var secrets map[string]string
			if err := yaml.Unmarshal(data, &secrets); err != nil {
				return errors.Wrap(err, "failed to parse secrets yaml")
			}

			value, ok := secrets[key]
			if !ok {
				return errors.Errorf("key %q not found", key)
			}

			logging.Infof(ctx, "%s", value)
			return nil
		},
	}

	cmd.Flags().StringVar(&env, "env", "", "environment (global, development, production)")
	_ = cmd.MarkFlagRequired("env")

	return cmd
}

func setCmd(cfg config.Config) *cobra.Command {
	var env string

	cmd := &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Set a secret value by key",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			key := args[0]
			value := args[1]

			if err := validateEnv(env); err != nil {
				return err
			}

			store, err := secretstore.NewGCPSecretStore(ctx, cfg.GCPProject)
			if err != nil {
				return err
			}
			defer store.Close()

			path := fmt.Sprintf("%s/%s", env, secretName)

			// Read existing secrets (or start with empty map)
			secrets := make(map[string]string)
			if data, err := store.Get(ctx, path); err == nil {
				if err := yaml.Unmarshal(data, &secrets); err != nil {
					return errors.Wrap(err, "failed to parse existing secrets yaml")
				}
			}

			// Upsert the key
			secrets[key] = value

			// Write back
			data, err := yaml.Marshal(secrets)
			if err != nil {
				return errors.Wrap(err, "failed to marshal secrets yaml")
			}

			if err := store.Set(ctx, path, data); err != nil {
				return errors.Wrap(err, "failed to write secret")
			}

			logging.Infof(ctx, "secret %s set successfully in %s", key, path)
			return nil
		},
	}

	cmd.Flags().StringVar(&env, "env", "", "environment (global, development, production)")
	_ = cmd.MarkFlagRequired("env")

	return cmd
}

func dumpCmd(cfg config.Config) *cobra.Command {
	var env string

	cmd := &cobra.Command{
		Use:   "dump",
		Short: "Dump all secrets as YAML",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()

			if err := validateEnv(env); err != nil {
				return err
			}

			store, err := secretstore.NewGCPSecretStore(ctx, cfg.GCPProject)
			if err != nil {
				return err
			}
			defer store.Close()

			path := fmt.Sprintf("%s/%s", env, secretName)
			data, err := store.Get(ctx, path)
			if err != nil {
				return errors.Wrap(err, "failed to read secret")
			}

			var secrets map[string]string
			if err := yaml.Unmarshal(data, &secrets); err != nil {
				return errors.Wrap(err, "failed to parse secrets yaml")
			}

			out, err := yaml.Marshal(secrets)
			if err != nil {
				return errors.Wrap(err, "failed to marshal secrets yaml")
			}

			logging.Infof(ctx, "\n%s", string(out))
			return nil
		},
	}

	cmd.Flags().StringVar(&env, "env", "", "environment (global, development, production)")
	_ = cmd.MarkFlagRequired("env")

	return cmd
}

func validateEnv(env string) error {
	if env == "global" {
		return nil
	}
	return config.Env(env).Validate()
}
