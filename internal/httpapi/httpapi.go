// Package httpapi exposes the App API as JSON over HTTP under /api and serves
// the SvelteKit frontend for every other path. It holds no behaviour of its
// own: each handler decodes a request, calls the App API and encodes the result.
package httpapi

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"

	"github.com/Penomatikus/weebs/internal/app"
)

// New returns the HTTP handler for a. frontend holds the built SvelteKit app;
// if it is nil, only /api is served.
func New(a *app.App, frontend fs.FS) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		if err := a.Health(r.Context()); err != nil {
			slog.ErrorContext(r.Context(), "health check failed", "err", err)
			writeError(w, http.StatusServiceUnavailable, "unavailable")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	routeSessions(mux, a)
	routeTitles(mux, a)
	routeGroups(mux, a)
	routeInvites(mux, a)
	routeEntries(mux, a)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})

	if frontend != nil {
		mux.Handle("/", spa(frontend))
	}
	return mux
}

// spa serves files from fsys, falling back to index.html so the SvelteKit
// router can handle client-side routes such as /groups/42.
func spa(fsys fs.FS) http.Handler {
	files := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name != "" {
			if info, err := fs.Stat(fsys, name); err == nil && !info.IsDir() {
				files.ServeHTTP(w, r)
				return
			} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
		}
		http.ServeFileFS(w, r, fsys, "index.html")
	})
}

type errorBody struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorBody{Error: msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write response", "err", err)
	}
}
