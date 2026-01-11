package server

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/carloruiz/compliance/internal/logging"
)

// AwaitShutdownSignals blocks until a shutdown signal is received and the drain delay has passed.
//
// Shutdown flow:
// 1. SIGTERM/SIGINT received
// 2. Callbacks are invoked (e.g., to fail health checks)
// 3. Wait for drainDelay (allows LB to remove instance from rotation)
// 4. Returned channel closes, signaling caller to proceed with shutdown
func AwaitShutdownSignals(drainDelay time.Duration, callbacks ...func()) <-chan struct{} {
	done := make(chan struct{})

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

		sig := <-quit
		logging.Infof(context.Background(), "received signal %v, waiting %v before shutdown...", sig, drainDelay)

		for _, cb := range callbacks {
			cb()
		}

		time.Sleep(drainDelay)

		close(done)
	}()

	return done
}
