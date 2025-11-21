package route

import (
	"encoding/json"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter wires HTTP routes similarly to the reference repos (readyz/livez + optional static assets).
func NewRouter(staticDir string) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/api/v1/readyz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	r.Get("/api/v1/livez", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "ts": time.Now().UTC().Format(time.RFC3339Nano)})
	})

	if staticDir != "" {
		pattern, handler := ServeStaticAssets(staticDir)
		r.Handle(pattern, handler)
	}

	return r
}

// ServeStaticAssets matches the MentallyAnimated pattern with cache headers and SPA fallback.
// If staticDir starts with http:// it will proxy to the dev server; otherwise it serves from disk.
func ServeStaticAssets(staticDir string) (string, http.HandlerFunc) {
	var staticHandler http.Handler
	proxy := strings.HasPrefix(staticDir, "http://")

	if proxy {
		target, _ := url.Parse(staticDir)
		staticHandler = httputil.NewSingleHostReverseProxy(target)
	} else {
		staticHandler = http.FileServer(http.Dir(staticDir))
	}

	return "/*", func(w http.ResponseWriter, r *http.Request) {
		if proxy {
			staticHandler.ServeHTTP(w, r)
			return
		}

		// Cache immutable assets, no-cache everything else for SPA correctness.
		if strings.HasPrefix(r.URL.Path, "/assets") {
			w.Header().Set("Cache-Control", "public, immutable, max-age=2678400") // 31 days
		} else {
			w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		}

		filePath := filepath.Join(staticDir, filepath.Clean(r.URL.Path))
		if info, err := os.Stat(filePath); err == nil && !info.IsDir() {
			staticHandler.ServeHTTP(w, r)
			return
		}

		// SPA fallback to index.html for client-side routing
		indexPath := filepath.Join(staticDir, "index.html")
		if _, err := os.Stat(indexPath); err == nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			http.ServeFile(w, r, indexPath)
			return
		}

		http.NotFound(w, r)
	}
}
