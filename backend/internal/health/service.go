package health

import (
	"sync/atomic"

	"github.com/cockroachdb/errors"
)

var fail atomic.Bool

// FailHealthCheck signals that health checks should start failing.
// Once called, HealthCheck will return an error.
func FailHealthCheck() {
	fail.Store(true)
}

// HealthCheck performs a health check.
// Returns an error if the server is shutting down.
func HealthCheck() error {
	if fail.Load() {
		return errors.New("server is shutting down")
	}
	return nil
}
