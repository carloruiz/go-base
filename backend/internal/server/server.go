package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/carloruiz/compliance/internal/api"
	"github.com/carloruiz/compliance/internal/config"
	"github.com/carloruiz/compliance/internal/gen"
	"github.com/carloruiz/compliance/internal/logging"
	"github.com/cockroachdb/errors"
)

// Server wraps the HTTP server.
type Server struct {
	httpServer *http.Server
}

// New creates a new server instance.
func New(cfg config.Config) (*Server, error) {
	handler := api.NewHandler()
	securityHandler := api.NewSecurityHandler([]byte(cfg.JWTSecret))

	ogenServer, err := gen.NewServer(handler, securityHandler)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create ogen server")
	}

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: RecoveryMiddleware(LoggingMiddleware(OtelMiddleware(ogenServer))),
	}

	return &Server{
		httpServer: httpServer,
	}, nil
}

// Run starts the server in a goroutine and returns immediately.
func (s *Server) Run() {
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logging.Fatalf(context.Background(), "server error: %v", err)
		}
	}()
}

// Shutdown gracefully shuts down the server.
// This will close the HTTP server and any other resources (e.g., db connections) in the future.
func (s *Server) Shutdown(ctx context.Context) error {
	if err := s.httpServer.Shutdown(ctx); err != nil {
		return errors.Wrap(err, "failed to shutdown http server")
	}
	return nil
}
