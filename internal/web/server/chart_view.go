package server

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/bazaruzero/yama/internal/web/config"
)

func chartViewURL(name string, q url.Values, filter string, zoom *timeRange) string {
	selected := panelViewQuery(name, q, filter, zoom)
	selected.Set("panel", name)
	return "/chart?" + selected.Encode()
}

// Both directions carry only the selected panel's state and shared settings.
// The view state resolvers interpret those values on arrival.
func panelViewQuery(name string, q url.Values, filter string, zoom *timeRange) url.Values {
	selected := url.Values{}
	prefix := "p." + name + "."
	for _, key := range []string{
		"range", "from", "to", "refresh", "source", "host_id",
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
	if zoom != nil {
		// A standalone tab owns its own zoom. Its first Reset restores the
		// panel choice (an empty backup means inherit), even for 15m.
		backup := url.Values{}
		if override, ok := readRange(q, prefix); ok {
			override.setFields(backup, "")
		}
		selected.Set(prefix+"zoomBack", backup.Encode())
		selected.Del(prefix + "range")
		zoom.setFields(selected, prefix)
	}
	return selected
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
