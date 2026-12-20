package server

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
)

type sourceView struct {
	ID, Endpoint    string
	Follow, Blocked bool
	Banner          bannerView
	requestedID     string
}

type bannerView struct {
	Self                                          *selfOverview
	BackendDown, SourceUnavailable, SourceChanged bool
	SourceError, UseCurrentSourceURL              string
}

func (s *Server) loadDashboardSource(r *http.Request, q url.Values, focused *panelView) sourceView {
	expected, pinned, err := source.ParseSelector(r.URL.RawQuery)
	view := sourceView{Follow: !pinned, Endpoint: "Unavailable", requestedID: expected}
	if err != nil {
		view.Blocked = true
		view.Banner.SourceError = "Invalid metrics source selection."
	} else {
		for range 2 {
			desc, err := s.discoverSource(r.Context())
			if err != nil {
				break
			}
			if pinned && desc.ID != expected {
				view.Blocked = true
				view.Banner.SourceError = "The selected metrics source does not match the agent’s current source."
				break
			}
			if focused != nil {
				panel, conflict := s.fetchPanel(r.Context(), *focused, q, desc.ID)
				if conflict != nil {
					continue
				}
				*focused = panel
				view.Banner.BackendDown = panel.State == stateError
				s.conn.set(r.Context(), desc.ID, !view.Banner.BackendDown)
			} else {
				view.Banner.BackendDown = s.conn.failed(desc.ID)
			}
			view.ID = desc.ID
			view.Endpoint = agent.FormatEndpoint(desc.Host, desc.Port) + "/" + desc.Database
			view.Banner.SourceChanged = !pinned && q.Get("source-changed") == "1"
			return view
		}
	}
	if view.Blocked {
		view.Banner.UseCurrentSourceURL = useCurrentSourceURL(r.URL)
	} else {
		view.Banner.SourceUnavailable = true
	}
	if focused != nil {
		focused.State = stateError
		focused.from, focused.to = focused.selected.bounds(s.now().UTC())
	}
	return view
}

// useCurrentSourceURL preserves all other query fields verbatim, including
// repeated parameters and escaped values used by the view controls.
func useCurrentSourceURL(requestURL *url.URL) string {
	var kept []string
	for field := range strings.SplitSeq(requestURL.RawQuery, "&") {
		key, _, _ := strings.Cut(field, "=")
		decoded, _ := url.QueryUnescape(key)
		if decoded != "source" && decoded != "source-changed" {
			kept = append(kept, field)
		}
	}
	target := url.URL{Path: requestURL.Path, RawQuery: strings.Join(kept, "&")}
	return target.RequestURI()
}

func (s *Server) discoverSource(ctx context.Context) (source.Descriptor, error) {
	finish := s.observe(ctx, "source", "", "")
	desc, err := s.client.CurrentSource(ctx)
	finish(err)
	return desc, err
}

// fragmentSource handles discovery for the banner and for any document that
// has yet to establish a source. A different ID always requires a full load.
func (s *Server) fragmentSource(w http.ResponseWriter, r *http.Request, banner bool) (string, bool) {
	id, bound, err := source.ParseSelector(r.URL.RawQuery)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return "", false
	}
	if bound && !banner {
		return id, true
	}
	desc, err := s.discoverSource(r.Context())
	if err != nil {
		status := http.StatusServiceUnavailable
		if bound {
			// This error markup belongs to the requesting view and includes no data.
			w.Header().Set(source.IDHeader, id)
			status = http.StatusOK
		}
		s.render(w, r, status, "banner.tmpl", bannerView{SourceUnavailable: true})
		return "", false
	}
	if desc.ID != id {
		writeSourceConflict(w, desc.ID)
		return "", false
	}
	return id, true
}

func writeSourceConflict(w http.ResponseWriter, currentID string) {
	w.Header().Set(source.IDHeader, currentID)
	w.WriteHeader(http.StatusConflict)
}
