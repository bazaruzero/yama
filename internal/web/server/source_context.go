package server

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
)

type sourceView struct {
	ID, Endpoint    string
	Follow, Blocked bool
	Banner          bannerView
	Host            *hostView
	requestedID     string
}

type bannerView struct {
	Self                                          *selfOverview
	BackendDown, SourceUnavailable, SourceChanged bool
	SourceError, UseCurrentSourceURL              string
}

func metricsEndpoint(desc source.Descriptor) string {
	return agent.FormatEndpoint(desc.Host, desc.Port) + "/" + desc.Database
}

func (s *Server) loadDashboardSource(r *http.Request, q url.Values, focused *panelView) sourceView {
	expected, pinned, err := source.ParseSelector(r.URL.RawQuery)
	view := sourceView{Follow: !pinned, Endpoint: "Unavailable", requestedID: expected}
	// Parse host pins even if discovery fails. Recovery must not turn a
	// malformed or repeated selector into an unpinned OS view.
	if s.hasOS && (focused == nil || focused.Graph.OS) {
		view.Host = dashboardHost(r.URL, agent.OSState{State: "unavailable"})
	}
	if err != nil {
		view.Blocked = true
		view.Banner.SourceError = "Invalid metrics source selection."
	} else {
		for attempt := range 2 {
			desc, os, err := s.discoverSource(r.Context())
			if err != nil {
				break
			}
			if pinned && desc.ID != expected {
				view.Blocked = true
				view.Banner.SourceError = "The selected metrics source does not match the agent’s current source."
				break
			}
			if view.Host != nil {
				previous := view.Host
				view.Host = dashboardHost(r.URL, os)
				view.Host.Changed = attempt > 0 && view.Host.Follow && previous.ID != view.Host.ID
			}
			if focused != nil && view.Host != nil {
				focused.HostID = view.Host.ID
				focused.Message = view.Host.Message
			}
			switch {
			case focused == nil:
				view.Banner.BackendDown = s.conn.failed(desc.ID)
			case focused.Message != "":
				focused.State = stateDynamicUnavailable
				focused.from, focused.to = focused.selected.bounds(s.now().UTC())
			default:
				panel, conflict := s.fetchPanel(r.Context(), *focused, q, desc.ID)
				if conflict != nil {
					continue
				}
				if panel.hostConflict != nil {
					if attempt == 0 {
						continue
					}
					view.Host = dashboardHost(r.URL, panel.hostConflict.Current)
				}
				*focused = panel
				if !panel.Graph.OS {
					view.Banner.BackendDown = panel.State == stateError
					s.conn.set(r.Context(), desc.ID, !view.Banner.BackendDown)
				}
			}
			view.ID = desc.ID
			view.Endpoint = metricsEndpoint(desc)
			view.Banner.SourceChanged = !pinned && q.Get("source-changed") == "1"
			return view
		}
	}
	if view.Blocked {
		view.Banner.UseCurrentSourceURL = withoutSelection(r.URL, "source", "source-changed")
	} else {
		view.Banner.SourceUnavailable = true
	}
	if focused != nil {
		focused.State = stateError
		focused.from, focused.to = focused.selected.bounds(s.now().UTC())
	}
	return view
}

// withoutSelection preserves all other query fields verbatim, including
// repeated parameters and escaped values used by the view controls.
func withoutSelection(requestURL *url.URL, keys ...string) string {
	var kept []string
	for field := range strings.SplitSeq(requestURL.RawQuery, "&") {
		key, _, _ := strings.Cut(field, "=")
		decoded, _ := url.QueryUnescape(key)
		if !slices.Contains(keys, decoded) {
			kept = append(kept, field)
		}
	}
	target := url.URL{Path: requestURL.Path, RawQuery: strings.Join(kept, "&")}
	return target.RequestURI()
}

func (s *Server) discoverSource(ctx context.Context) (source.Descriptor, agent.OSState, error) {
	finish := s.observe(ctx, "source", "", "")
	desc, os, err := s.fetchSource(ctx)
	finish(err)
	return desc, os, err
}

func (s *Server) fetchSource(ctx context.Context) (source.Descriptor, agent.OSState, error) {
	if s.hasOS {
		return s.client.SourceWithOS(ctx)
	}
	desc, err := s.client.CurrentSource(ctx)
	return desc, agent.OSState{}, err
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
	desc, os, err := s.discoverSource(r.Context())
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
	if banner && s.hasOS {
		setHostHeaders(w, os)
	}
	return id, true
}

func writeSourceConflict(w http.ResponseWriter, currentID string) {
	w.Header().Set(source.IDHeader, currentID)
	w.WriteHeader(http.StatusConflict)
}
