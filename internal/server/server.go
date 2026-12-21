package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gateway-fm/midenscan-backend/pkg/clog"
	"github.com/gateway-fm/midenscan-backend/pkg/metrics"

	"github.com/gateway-fm/midenscan-backend/internal/api/handlers/graphql"
	"github.com/gateway-fm/midenscan-backend/internal/api/middlewares"
)

type Server struct {
	httpServer *http.Server
	logger     clog.CLog
	registry   metrics.Registry
}

type Config struct {
	Port                 int
	ReadTimeout          time.Duration
	WriteTimeout         time.Duration
	IdleTimeout          time.Duration
	AllowedOrigins       []string
	EnablePlayground     bool
	CacheSize            int
	LogRequestsResponses bool
}

func NewServer(
	cfg Config,
	logger clog.CLog,
	registry metrics.Registry,
	gqlHandler *graphql.Handler,
) *Server {
	mux := http.NewServeMux()

	mux.Handle("/graphql", gqlHandler.GraphQL())

	if cfg.EnablePlayground {
		mux.Handle("/playground", gqlHandler.Playground())
	}

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"health":"ok"}`)); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
	})

	handler := middlewares.CORS(cfg.AllowedOrigins, mux)
	handler = middlewares.Recovery(logger, handler)
	handler = middlewares.Logger(logger, cfg.LogRequestsResponses, handler)

	return &Server{
		httpServer: &http.Server{
			Addr:         fmt.Sprintf(":%d", cfg.Port),
			Handler:      handler,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			IdleTimeout:  cfg.IdleTimeout,
		},
		logger:   logger,
		registry: registry,
	}
}

func (s *Server) Start(ctx context.Context) error {
	s.logger.InfoCtx(ctx, "starting server on address "+s.httpServer.Addr)

	if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server failed to start: %w", err)
	}

	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.InfoCtx(ctx, "shutting down server")

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("server shutdown failed: %w", err)
	}

	return nil
}
