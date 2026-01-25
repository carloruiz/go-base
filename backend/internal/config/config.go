package config

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/carloruiz/compliance/internal/logging"
	"github.com/carloruiz/compliance/internal/secretstore"
	"github.com/cockroachdb/errors"
	"github.com/spf13/viper"
)

// QueueConfig holds configuration for the task queue.
type QueueConfig struct {
	// BufferSize is the maximum number of tasks that can be buffered in the queue.
	BufferSize int `mapstructure:"buffer_size"`
	// WorkersPerCore is the number of worker goroutines per CPU core.
	WorkersPerCore int `mapstructure:"workers_per_core"`
	// EnqueueTimeout is how long to wait when enqueueing a task to a full queue.
	EnqueueTimeout time.Duration `mapstructure:"enqueue_timeout"`
}

// EmbeddingConfig holds configuration for the embedding service.
type EmbeddingConfig struct {
	// Model is the embedding model to use (e.g., "gemini-embedding-001").
	Model string `mapstructure:"model"`
	// OutputDimensions is the number of dimensions for the embedding vector.
	OutputDimensions int `mapstructure:"output_dimensions"`
}

// DatabaseConfig holds database connection configuration.
type DatabaseConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	Name            string        `mapstructure:"name"`
	SSLMode         string        `mapstructure:"ssl_mode"`
	MaxConns        int32         `mapstructure:"max_conns"`
	MinConns        int32         `mapstructure:"min_conns"`
	MaxConnLifetime time.Duration `mapstructure:"max_conn_lifetime"`
	MaxConnIdleTime time.Duration `mapstructure:"max_conn_idle_time"`
}

// URL returns the full database connection string.
func (d DatabaseConfig) URL() string {
	if d.Password == "" {
		return fmt.Sprintf("postgres://%s@%s:%d/%s?sslmode=%s",
			d.User, d.Host, d.Port, d.Name, d.SSLMode)
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.Name, d.SSLMode)
}

// String returns the connection string with password redacted.
func (d DatabaseConfig) String() string {
	password := ""
	if d.Password != "" {
		password = "****"
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		d.User, password, d.Host, d.Port, d.Name, d.SSLMode)
}

// Config holds application configuration.
type Config struct {
	// Env specifies the runtime environment (development, staging, production).
	Env Env `mapstructure:"env"`
	// Port is the primary HTTP server port.
	Port int `mapstructure:"port"`
	// DebugPort is the port for debug/profiling endpoints.
	DebugPort int `mapstructure:"debug_port"`
	// JWTSecret is the secret key used for signing and verifying JWT tokens.
	JWTSecret string `mapstructure:"jwt_secret"`
	// DrainDelay is the duration to wait for in-flight requests to complete during graceful shutdown.
	DrainDelay time.Duration `mapstructure:"drain_delay"`
	// OtelEndpoint is the OTLP endpoint for shipping logs and metrics (e.g., "otel.datadoghq.com:4317").
	OtelEndpoint string `mapstructure:"otel_endpoint"`
	// DatadogAPIKey is the API key for authenticating with Datadog.
	DatadogAPIKey string `mapstructure:"datadog_api_key"`
	// GCPProject is the GCP project ID for accessing cloud resources.
	GCPProject string `mapstructure:"gcp_project"`
	// JSONLogging enables JSON-formatted log output. Defaults to true.
	JSONLogging bool `mapstructure:"json_logging"`
	// MetricsPrefix is the prefix added to all exported metrics (e.g., "compliance").
	MetricsPrefix string `mapstructure:"metrics_prefix"`
	// Database holds database connection configuration.
	Database DatabaseConfig `mapstructure:"database"`
	// Queue holds task queue configuration.
	Queue QueueConfig `mapstructure:"queue"`
	// GoogleAPIKey is the API key for Google GenAI services.
	GoogleAPIKey string `mapstructure:"google_api_key"`
	// Embedding holds embedding service configuration.
	Embedding EmbeddingConfig `mapstructure:"embedding"`
}

// String returns a string representation of the config with secrets redacted.
func (c Config) String() string {
	v := reflect.ValueOf(c)
	t := v.Type()

	var parts []string
	for i := range v.NumField() {
		field := t.Field(i)
		value := v.Field(i)

		name := field.Name
		nameLower := strings.ToLower(name)

		var valStr string
		if strings.Contains(nameLower, "pass") ||
			strings.Contains(nameLower, "key") ||
			strings.Contains(nameLower, "secret") {
			if value.String() != "" {
				valStr = "************"
			}
		} else {
			valStr = fmt.Sprintf("%v", value.Interface())
		}

		parts = append(parts, fmt.Sprintf("%s:%s", name, valStr))
	}

	return "Config{" + strings.Join(parts, " ") + "}"
}

// Load loads configuration with precedence: base < env-specific < global secrets < env secrets < env vars.
func Load() (Config, error) {
	v := viper.New()

	// Enable env var overrides (highest precedence)
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Determine config directory (default to ./config)
	configDir := os.Getenv("CONFIG_DIR")
	if configDir == "" {
		configDir = "config"
	}

	// Load base config
	v.SetConfigType("yaml")
	baseFile, err := os.Open(filepath.Join(configDir, "base.yaml"))
	if err != nil {
		return Config{}, errors.Wrap(err, "failed to open base config")
	}
	defer baseFile.Close()

	if err := v.ReadConfig(baseFile); err != nil {
		return Config{}, errors.Wrap(err, "failed to read base config")
	}

	// Determine environment (default to development)
	env := Env(v.GetString("env"))
	if env == "" {
		env = Development
	}

	// Merge environment-specific config
	envFile, err := os.Open(filepath.Join(configDir, string(env)+".yaml"))
	if err == nil {
		defer envFile.Close()
		if err := v.MergeConfig(envFile); err != nil {
			return Config{}, errors.Wrapf(err, "failed to merge %s config", env)
		}
	}

	// Merge secrets from GCP Secret Manager if gcp_project is configured
	gcpProject := v.GetString("gcp_project")
	if gcpProject != "" {
		logging.Infof(context.Background(), "loading config secrets from GCP Secret Manager")
		store, err := secretstore.NewGCPSecretStore(context.Background(), gcpProject)
		if err != nil {
			return Config{}, errors.Wrap(err, "failed to create secret store")
		}
		if err := mergeSecrets(v, store, env); err != nil {
			return Config{}, errors.Wrap(err, "failed to merge secrets")
		}
	}

	// Unmarshal into struct
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, errors.Wrap(err, "failed to unmarshal config")
	}
	cfg.Env = env

	return cfg, nil
}

const secretName = "server/config"

func mergeSecrets(v *viper.Viper, store secretstore.SecretStore, env Env) error {
	ctx := context.Background()
	defer store.Close()

	// Merge global secrets
	globalPath := fmt.Sprintf("global/%s", secretName)
	if data, err := store.Get(ctx, globalPath); err == nil {
		if err := v.MergeConfig(bytes.NewReader(data)); err != nil {
			return errors.Wrap(err, "failed to merge global secrets")
		}
	}

	// Merge environment-specific secrets (overrides global)
	envPath := fmt.Sprintf("%s/%s", env, secretName)
	if data, err := store.Get(ctx, envPath); err == nil {
		if err := v.MergeConfig(bytes.NewReader(data)); err != nil {
			return errors.Wrapf(err, "failed to merge %s secrets", env)
		}
	}

	return nil
}
