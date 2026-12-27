package server

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
)

type hostView struct {
	ID, State              string
	Follow, Changed        bool
	Message, UseCurrentURL string
}

// Count raw host keys, including malformed values discarded by URL.Query.
// Preserve a bad pin as invalid in generated links, never as a live request.
func hostSelector(raw string) (string, bool) {
	var id string
	for field := range strings.SplitSeq(raw, "&") {
		key, value, _ := strings.Cut(field, "=")
		if decoded, _ := url.QueryUnescape(key); decoded != "host_id" {
			continue
		}
		next, err := url.QueryUnescape(value)
		if id != "" || err != nil || !source.ValidID(next) {
			return "invalid", true
		}
		id = next
	}
	return id, id != ""
}

func dashboardHost(u *url.URL, state agent.OSState) *hostView {
	id, pinned := hostSelector(u.RawQuery)
	v := &hostView{ID: state.HostID, State: state.State, Follow: !pinned}
	if pinned {
		v.ID = id
	}
	switch {
	case id == "invalid" || pinned && state.HostID != "" && id != state.HostID:
		v.Message = "The selected OS host does not match the current host."
		v.UseCurrentURL = withoutSelection(u, "host_id")
	case state.State != "enabled":
		v.Message = "OS metrics " + state.State + "."
	}
	return v
}

func setHostHeaders(w http.ResponseWriter, state agent.OSState) {
	w.Header().Set("Yama-OS-Metrics", state.State)
	if state.HostID != "" {
		w.Header().Set("Yama-OS-Host-ID", state.HostID)
	}
}

func writeHostConflict(w http.ResponseWriter, id string, conflict *agent.HostConflict) {
	w.Header().Set(source.IDHeader, id)
	setHostHeaders(w, conflict.Current)
	w.WriteHeader(http.StatusConflict)
}
