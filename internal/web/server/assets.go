package server

import (
	"embed"
	"io"
	"net/http"

	"github.com/bazaruzero/yama/logo"
)

//go:embed assets/htmx.min.js assets/app.css assets/axis-labels.js assets/zoom.js assets/area-smoothing.js assets/stacked.js assets/chart-layout.js assets/column-paint.js assets/panel-description.js assets/app.js
//go:embed assets/table.js assets/export.js assets/agents.css assets/agents.js
//go:embed assets/self.css assets/self.js
var assetsFS embed.FS

// staticHandler serves the embedded page assets at fixed same-origin paths.
func staticHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /static/self.css", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "self.css", "text/css; charset=utf-8")
	})
	mux.HandleFunc("GET /static/self.js", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "self.js", "text/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /static/yama.svg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = io.WriteString(w, logo.SVG)
	})
	mux.HandleFunc("GET /static/favicon.svg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		// Browsers revisit the tab icon on chart history changes.
		if r.URL.Query().Get("v") == "2" {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		_, _ = io.WriteString(w, logo.Favicon)
	})
	mux.HandleFunc("GET /static/htmx.min.js", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "htmx.min.js", "text/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /static/app.css", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "app.css", "text/css; charset=utf-8")
	})
	mux.HandleFunc("GET /static/agents.css", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "agents.css", "text/css; charset=utf-8")
	})
	mux.HandleFunc("GET /static/agents.js", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "agents.js", "text/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /static/axis-labels.js", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "axis-labels.js", "text/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /static/zoom.js", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "zoom.js", "text/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /static/area-smoothing.js", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "area-smoothing.js", "text/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /static/stacked.js", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "stacked.js", "text/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /static/chart-layout.js", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "chart-layout.js", "text/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /static/column-paint.js", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "column-paint.js", "text/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /static/panel-description.js", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "panel-description.js", "text/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /static/table.js", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "table.js", "text/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /static/export.js", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "export.js", "text/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /static/app.js", func(w http.ResponseWriter, r *http.Request) {
		serveAsset(w, "app.js", "text/javascript; charset=utf-8")
	})
	return mux
}

func serveAsset(w http.ResponseWriter, name, contentType string) {
	b, err := assetsFS.ReadFile("assets/" + name)
	if err != nil {
		http.Error(w, "asset not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", contentType)
	_, _ = w.Write(b)
}
