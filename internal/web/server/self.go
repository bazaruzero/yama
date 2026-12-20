package server

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
)

type selfOverview struct {
	selfmon.Status
	MetricsURL, Running, Downtime, UpdatedAt string
	Available                                bool
}

func (s *Server) selfBanner(ctx context.Context) bannerView {
	finish := s.observe(ctx, "self_status", "", "")
	st, err := s.client.SelfStatus(ctx)
	finish(err)
	v := &selfOverview{MetricsURL: "/agents/" + s.id + "/"}
	if err == nil {
		v.Status = st
		v.Available = true
		v.Running = (time.Duration(st.Uptime) * time.Second).String()
		v.UpdatedAt = s.now().UTC().Format(time.RFC3339Nano)
		if !st.DownSince.IsZero() {
			v.Downtime = max(0, s.now().Sub(st.DownSince)).Truncate(time.Second).String()
		}
	}
	return bannerView{Self: v}
}

type selfEvents struct {
	Launches []selfmon.Launch `json:"launches"`
	Outages  []selfmon.Outage `json:"outages"`
}

func (s *Server) fetchSelf(ctx context.Context, view panelView, window chart.Options, q url.Values, sourceID string) panelView {
	g := view.Graph
	usage := g.Metric[0] == selfmon.StorageBySource
	visible := visibleSeries(q, g.Name, g.Metric)
	var names []string
	for i, name := range g.Metric {
		if visible[i] {
			names = append(names, name)
		}
	}
	finish := s.observe(ctx, "self_history", g.Name, g.Metric[0])
	h, err := s.client.SelfHistory(ctx, window.From, window.To, names)
	finish(err)
	if err != nil {
		if usage && errors.Is(err, agent.HTTPStatusError(http.StatusBadRequest)) {
			view.State = stateNoData
			view.Message = "Unavailable · update the agent for logical storage history"
		}
		if errors.Is(err, agent.HTTPStatusError(http.StatusUnprocessableEntity)) {
			view.State = stateNoData
			view.Message = "Too many samples. Choose a shorter period."
		}
		return view
	}
	incompleteSelection := false
	if usage {
		if h.StorageState != "" {
			view.State = stateNoData
			switch h.StorageState {
			case selfmon.StorageInitializing:
				view.Message = "Initializing"
			case selfmon.StorageDisabled:
				view.Message = "Disabled"
			case selfmon.StorageUnavailable:
				view.Message = "Unavailable"
			}
			return view
		}
		// The selector expands into the sources present in this window. Keep
		// these labels local to this request and the catalog immutable.
		g.Metric = []string{selfmon.SelfStorage}
		g.MetricLabels = map[string]string{selfmon.SelfStorage: g.MetricLabels[selfmon.StorageBySource]}
		for _, d := range h.Sources {
			g.Metric = append(g.Metric, d.ID)
			g.MetricLabels[d.ID] = agent.FormatEndpoint(d.Host, d.Port) + "/" + d.Database
		}
		if _, ok := h.Series[selfmon.UnassignedStorage]; ok {
			g.Metric = append(g.Metric, selfmon.UnassignedStorage)
			g.MetricLabels[selfmon.UnassignedStorage] = "Unassigned"
		}
		// A selected source may have no readings in this window. Keep the
		// intersection, even when empty, instead of resetting to all sources.
		selection := q["p."+g.Name+".series"]
		selected := make(map[string]bool, len(selection))
		for _, id := range selection {
			selected[id] = true
		}
		visible = make([]bool, len(g.Metric))
		for i, id := range g.Metric {
			visible[i] = len(selection) == 0 || selected[id]
			delete(selected, id)
		}
		incompleteSelection = len(selected) > 0
		view.Graph = g
	}
	series := make([]chart.Series, len(g.Metric))
	var peak float64
	anyData, hasGaps := false, false
	var missing []string
	for i, name := range g.Metric {
		line := &series[i]
		line.Name, line.Label, line.Hidden = name, g.MetricLabels[name], !visible[i]
		line.ThreeDecimals = g.Category == "Process CPU"
		if !visible[i] {
			continue
		}
		launch := 0
		for j, value := range h.Series[name] {
			at := h.Times[j]
			for launch < len(h.Launches) && !h.Launches[launch].Started.After(at) {
				line.Breaks = append(line.Breaks, h.Launches[launch].Started)
				launch++
			}
			if value == nil {
				hasGaps = true
				if !line.MissingCurrent {
					line.Breaks = append(line.Breaks, at)
				}
				line.MissingCurrent = true
				continue
			}
			line.MissingCurrent = false
			v := selfDisplayValue(name, *value)
			peak = max(peak, math.Abs(v))
			line.Points = append(line.Points, agent.Point{Timestamp: at, Value: v})
		}
		if len(line.Points) > 0 {
			anyData = true
		}
		if line.MissingCurrent {
			missing = append(missing, line.Label)
		}
	}
	if len(h.Launches)+len(h.Outages) > 0 {
		// Encoding uses JSON's default markup escapes for the inert script element.
		if data, err := json.Marshal(selfEvents{h.Launches, h.Outages}); err == nil {
			view.SelfEvents = template.JS(data)
		}
	}
	view.Graph.Unit = scaleSelfSeries(g.Unit, peak, series)
	view.AutoUnit = series[0].UnitScale != nil
	view = s.renderSeries(ctx, view, window, series, sourceID)
	if len(missing) > 0 {
		if !anyData {
			view.Message = "Unavailable"
			switch h.Unavailable[names[0]] {
			case "disabled":
				view.Message += " · cgroup I/O disabled"
			case "isolation_unknown":
				view.Message += " · cgroup isolation unverified"
			case "hour_baseline":
				view.Message += " · waiting for one hour of samples"
			}
		} else {
			view.SelfNote = "Unavailable at last sample · " + strings.Join(missing, ", ")
		}
	}
	if hasGaps || len(missing) > 0 || incompleteSelection {
		// Local zoom cannot reconstruct gaps or match absent source IDs.
		view.ZoomData = ""
	}
	return view
}

// History keeps size gauges in MiB. Normalize them to the catalog defaults
// before selecting the display unit for the visible range.
func selfDisplayValue(name string, value float64) float64 {
	switch name {
	case "lsm", "vlog", "memtable_wal", "badger_other", "size":
		return value * 1024 // KiB
	case "fs_total", "fs_used", "fs_available":
		return value / 1024 // GiB
	default:
		return value
	}
}
