package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	gosundheit "github.com/AppsFlyer/go-sundheit"
)

// Server wires the HTTP router, middleware, and http.Server lifecycle.
type Server struct {
	httpServer       *http.Server
	router           http.Handler
	log              *slog.Logger
	addr             string
	staticAssetsPath string
	startTime        time.Time

	health gosundheit.Health
	store  *todoStore
}

// NewServer builds a Server with sensible defaults and applies options.
func NewServer(opts ...Option) *Server {
	s := &Server{
		log:       slog.Default(),
		addr:      ":8080",
		startTime: time.Now(),
		store:     newTodoStore(),
	}

	for _, opt := range opts {
		opt(s)
	}

	r := s.routes()
	s.router = r
	s.httpServer = &http.Server{
		Addr:         s.addr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return s
}

// ListenAndServe starts the HTTP server.
func (s *Server) ListenAndServe() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully stops the HTTP server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// HTTPServer exposes the underlying http.Server for helpers.
func (s *Server) HTTPServer() *http.Server {
	return s.httpServer
}
