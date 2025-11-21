package server

import (
	"log/slog"

	gosundheit "github.com/AppsFlyer/go-sundheit"
)

// Option configures the Server.
type Option func(*Server)

// WithLogger sets the structured logger.
func WithLogger(log *slog.Logger) Option {
	return func(s *Server) {
		if log != nil {
			s.log = log
		}
	}
}

// WithAddr sets the listen address (default ":8080").
func WithAddr(addr string) Option {
	return func(s *Server) {
		if addr != "" {
			s.addr = addr
		}
	}
}

// WithStaticAssetsPath tells the server where built frontend assets live.
func WithStaticAssetsPath(path string) Option {
	return func(s *Server) {
		s.staticAssetsPath = path
	}
}

// WithHealthChecker injects a gosundheit health checker (optional).
func WithHealthChecker(health gosundheit.Health) Option {
	return func(s *Server) {
		s.health = health
	}
}
