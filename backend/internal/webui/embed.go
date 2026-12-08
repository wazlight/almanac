package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var distFS embed.FS

// Handler serves the embedded Vue 3 SPA and falls back to index.html for client routes.
func Handler() http.Handler {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		return http.NotFoundHandler()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}

		cleanPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if cleanPath == "" || cleanPath == "." {
			cleanPath = "index.html"
		}

		// Serve exact static asset if present.
		if f, err := sub.Open(cleanPath); err == nil {
			_ = f.Close()
			if strings.HasPrefix(cleanPath, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			http.FileServer(http.FS(sub)).ServeHTTP(w, r)
			return
		}

		// SPA fallback to index.html if built.
		if idxBytes, err := fs.ReadFile(sub, "index.html"); err == nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			_, _ = w.Write(idxBytes)
			return
		}

		// Helpful message if running go run without building frontend yet.
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<!doctype html><html lang="ru"><body style="font-family:system-ui;padding:40px">
		<h1>Almanac Backend Running</h1>
		<p>Frontend bundle is not embedded yet. Run <code>make dev</code> (for Vite on :5173) or <code>make build</code>.</p>
		</body></html>`))
	})
}
