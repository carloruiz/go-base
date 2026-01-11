package config

import "github.com/cockroachdb/errors"

// Env represents the application environment.
type Env string

const (
	Development Env = "development"
	Production  Env = "production"
)

// IsLocal returns true if the environment is local/development.
func (e Env) IsLocal() bool {
	return e == Development
}

// Validate returns an error if the environment is not a known value.
func (e Env) Validate() error {
	switch e {
	case Development, Production:
		return nil
	default:
		return errors.Errorf("invalid environment: %s", e)
	}
}
