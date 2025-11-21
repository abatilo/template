package server

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	healthhttp "github.com/AppsFlyer/go-sundheit/http"
	"github.com/abatilo/template/internal/route"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// routes builds the chi router with demo endpoints.
func (s *Server) routes() *chi.Mux {
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// Health endpoints
	r.Get("/api/v1/readyz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	if s.health != nil {
		r.Handle("/api/v1/livez", healthhttp.HandleHealthJSON(s.health))
	} else {
		r.Get("/api/v1/livez", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status":    "ok",
				"uptime":    time.Since(s.startTime).String(),
				"timestamp": time.Now().UTC().Format(time.RFC3339Nano),
			})
		})
	}

	// Demo API
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/echo", s.echo())

		r.Route("/todos", func(r chi.Router) {
			r.Get("/", s.listTodos())
			r.Post("/", s.createTodo())
			r.Patch("/{id}/toggle", s.toggleTodo())
		})
	})

	// Static assets (SPA-friendly). Keep last.
	if strings.TrimSpace(s.staticAssetsPath) != "" {
		pattern, handler := route.ServeStaticAssets(s.staticAssetsPath)
		r.Handle(pattern, handler)
	}

	return r
}

func (s *Server) echo() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		msg := r.URL.Query().Get("message")
		if msg == "" {
			msg = "hello"
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"message": msg,
			"at":      time.Now().UTC().Format(time.RFC3339Nano),
		})
	}
}

func (s *Server) listTodos() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(s.store.All())
	}
}

func (s *Server) createTodo() http.HandlerFunc {
	type reqBody struct {
		Title string `json:"title"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		var body reqBody
		_ = json.NewDecoder(r.Body).Decode(&body)
		body.Title = strings.TrimSpace(body.Title)
		if body.Title == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}

		todo := s.store.Create(body.Title)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(todo)
	}
}

func (s *Server) toggleTodo() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}

		todo, ok := s.store.Toggle(id)
		if !ok {
			http.Error(w, "todo not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(todo)
	}
}

// static serving is delegated to internal/route.ServeStaticAssets
