package webui

import (
	"embed"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"path/filepath"
	"strings"
)

//go:embed all:dist
var distFS embed.FS

func Handler() http.Handler {
	subFS, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic("webui: failed to sub dist fs: " + err.Error())
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/swagger/") {
			http.NotFound(w, r)
			return
		}

		cleanPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")

		// Если запрошен конкретный файл (assets/*.js, *.css, favicon и т.д.) и он есть в dist
		if cleanPath != "" && cleanPath != "." {
			if data, err := fs.ReadFile(subFS, cleanPath); err == nil {
				if ct := mime.TypeByExtension(filepath.Ext(cleanPath)); ct != "" {
					w.Header().Set("Content-Type", ct)
				}
				if strings.HasPrefix(cleanPath, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}

				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(data)

				return
			}
		}

		// Для корня "/" и любых SPA-маршрутов Vue Router (/balances, /items, /topology) отдаём index.html
		indexBytes, err := fs.ReadFile(subFS, "index.html")
		if err != nil {
			http.Error(w, "Web UI index.html not found", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(indexBytes)
	})
}
