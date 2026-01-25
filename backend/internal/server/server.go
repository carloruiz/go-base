package server

import (
	"context"
	"fmt"
	"net/http"
	"runtime"

	"github.com/carloruiz/compliance/internal/api"
	"github.com/carloruiz/compliance/internal/config"
	"github.com/carloruiz/compliance/internal/domains/conversations"
	"github.com/carloruiz/compliance/internal/database"
	"github.com/carloruiz/compliance/internal/embedding"
	"github.com/carloruiz/compliance/internal/gen"
	"github.com/carloruiz/compliance/internal/logging"
	"github.com/carloruiz/compliance/internal/queue"
	"github.com/cockroachdb/errors"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Server wraps the HTTP server.
type Server struct {
	httpServer *http.Server
	pool       *pgxpool.Pool
	db         *database.DB
	queue      *queue.Queue
	embedder   embedding.Embedder
}

// New creates a new server instance.
func New(ctx context.Context, cfg config.Config, pool *pgxpool.Pool) (*Server, error) {
	db := database.NewDB(pool)

	// Initialize and start task queue (workers = GOMAXPROCS * workers_per_core)
	workers := runtime.GOMAXPROCS(0) * cfg.Queue.WorkersPerCore
	taskQueue := queue.New(cfg.Queue.BufferSize, workers, cfg.Queue.EnqueueTimeout)
	taskQueue.Start()
	logging.Infof(ctx, "started task queue with %d workers", workers)

	// Initialize embedder
	embedder, err := embedding.NewGeminiEmbedder(
		ctx,
		cfg.GoogleAPIKey,
		cfg.Embedding.Model,
		cfg.Embedding.OutputDimensions,
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create embedder")
	}

	// Create domains
	conversationsDomain := conversations.NewDomain(db, taskQueue, embedder)

	handler := api.NewHandler(conversationsDomain)
	securityHandler := NewSecurityHandler([]byte(cfg.JWTSecret))

	ogenServer, err := gen.NewServer(handler, securityHandler, gen.WithErrorHandler(ErrorHandler))
	if err != nil {
		return nil, errors.Wrap(err, "failed to create ogen server")
	}

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: RecoveryMiddleware(LoggingMiddleware(OtelMiddleware(ogenServer))),
	}

	return &Server{
		httpServer: httpServer,
		pool:       pool,
		db:         db,
		queue:      taskQueue,
		embedder:   embedder,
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
func (s *Server) Shutdown(ctx context.Context) error {
	if err := s.httpServer.Shutdown(ctx); err != nil {
		return errors.Wrap(err, "failed to shutdown http server")
	}
	s.queue.Stop()
	return nil
}
