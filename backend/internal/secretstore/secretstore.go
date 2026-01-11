package secretstore

import "context"

// SecretStore is an interface for managing secrets.
type SecretStore interface {
	// Get retrieves a secret by name. Returns an error if the secret doesn't exist.
	Get(ctx context.Context, name string) ([]byte, error)

	// Set creates or updates a secret with the given value.
	Set(ctx context.Context, name string, value []byte) error

	// Close releases any resources held by the store.
	Close() error
}
