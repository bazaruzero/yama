package server

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/bazaruzero/yama/internal/web/config"
)

// chartViewURL keeps the selected panel's state and shared settings intact.
// The view state resolvers interpret those values on arrival.
func chartViewURL(name string, q url.Values, filter string) string {
	selected := url.Values{"panel": {name}}
	prefix := "p." + name + "."
	for _, key := range []string{
		"range", "from", "to", "refresh", "source",
		prefix + "range", prefix + "from", prefix + "to", prefix + "series", prefix + "zoomBack",
		prefix + "compact",
	} {
		if values, ok := q[key]; ok {
			selected[key] = values
		}
	}
	if filter != "" {
		selected.Set(dynamicFilterKey(name), filter)
	}
	return "/chart?" + selected.Encode()
}

func (s *Server) handleChart(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	// Query discards malformed pairs. Count panel keys before validating
	// the remaining value so a malformed duplicate cannot hide a name.
	var panelFields int
	for field := range strings.SplitSeq(r.URL.RawQuery, "&") {
		key, _, _ := strings.Cut(field, "=")
		if decoded, err := url.QueryUnescape(key); err == nil && decoded == "panel" {
			panelFields++
		}
	}
	names := r.URL.Query()["panel"]
	if panelFields != 1 || len(names) != 1 || names[0] == "" {
		http.Error(w, "expected one panel name", http.StatusBadRequest)
		return
	}
	graph, ok := s.findGraph(names[0])
	if !ok {
		http.Error(w, "unknown panel", http.StatusNotFound)
		return
	}
	w.Header().Add("Vary", "HX-Request")
	if r.Header.Get("HX-Request") == "true" {
		s.renderPanel(w, r, graph)
		return
	}
	s.renderDashboard(w, r, []config.Graph{graph}, true)
}
