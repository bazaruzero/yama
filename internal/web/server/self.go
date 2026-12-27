package server

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
)

type selfOverview struct {
	selfmon.Status
	MetricsURL, Running, Downtime, UpdatedAt string
	CleanupReason, Reclaimed                 string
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
		if hk := st.Housekeeping; hk != nil && !hk.LastCleanup.IsZero() {
			v.CleanupReason = map[string]string{"age": "Age", "size": "Size", "age_and_size": "Age and size"}[hk.Reason]
			v.Reclaimed = "Unknown"
			if hk.FreedBytes != nil {
				v.Reclaimed = reclaimedSpace(*hk.FreedBytes)
			}
		}
	}
	return bannerView{Self: v}
}

type selfEvents struct {
	Launches []selfmon.Launch `json:"launches"`
	Outages  []selfmon.Outage `json:"outages"`
}

func diskGuide(name string) bool {
	return name == "hk_limit" || name == "hk_target"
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
	// The disk graph appends optional guides to the original measurements.
	// Treat a retry on older agents as part of the same observed operation.
	firstGuide := slices.IndexFunc(names, diskGuide)
	metric := g.Metric[0]
	if firstGuide == 0 {
		metric = names[0]
	}
	finish := s.observe(ctx, "self_history", g.Name, metric)
	h, err := s.client.SelfHistory(ctx, window.From, window.To, names)
	if firstGuide > 0 && errors.Is(err, agent.HTTPStatusError(http.StatusBadRequest)) {
		names = names[:firstGuide]
		h, err = s.client.SelfHistory(ctx, window.From, window.To, names)
	}
	finish(err)
	unsupported := strings.HasPrefix(metric, "hk_") && errors.Is(err, agent.HTTPStatusError(http.StatusBadRequest))
	if err != nil && !unsupported {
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
	// Omit unused guides in the default view. An explicit filter needs
	// every selected identity in the legend even if a guide has no data.
	if firstGuide > 0 && len(q["p."+g.Name+".series"]) == 0 {
		measured := func(v *float64) bool { return v != nil }
		if !slices.ContainsFunc(h.Series["hk_limit"], measured) && !slices.ContainsFunc(h.Series["hk_target"], measured) {
			g.Metric = g.Metric[:slices.IndexFunc(g.Metric, diskGuide)]
			view.Graph = g
		}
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
		if _, ok := h.Series[selfmon.OSStorage]; ok {
			g.Metric = append(g.Metric, selfmon.OSStorage)
			g.MetricLabels[selfmon.OSStorage] = "Operating System"
		}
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
	switch g.Metric[0] {
	case "hk_check_ms":
		window.Aggregation = "max"
	case "hk_freed_age":
		window.Aggregation = "sum"
		window.StackColumns = false
	}
	var peak float64
	anyData, hasGaps := false, false
	var missing []string
	for i, name := range g.Metric {
		line := &series[i]
		line.Name, line.Label, line.Hidden = name, g.MetricLabels[name], !visible[i]
		line.ColorHex = g.MetricColors[name]
		line.Dashed = diskGuide(name)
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
		// A quiet interval has no duration. Disabled policy limits also
		// leave genuine gaps without indicating a measurement failure.
		if line.MissingCurrent && window.Aggregation != "max" && !line.Dashed && name != "hk_retention_days" {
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
	if unsupported {
		// Keep the legend available so a guide-only selection can be reset.
		view.Message = "Unavailable · update the agent for housekeeping history"
		view.ZoomData = ""
	}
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
	case "lsm", "vlog", "memtable_wal", "badger_other", "size", "hk_limit", "hk_target":
		return value * 1024 // KiB
	case "fs_total", "fs_used", "fs_available":
		return value / 1024 // GiB
	default:
		return value
	}
}
