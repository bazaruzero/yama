package server

import (
	"cmp"
	"context"
	"errors"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

// OS reads are always scoped by both selectors. A host conflict leaves
// SQL panels and the agent connectivity banner independent.
func (s *Server) fetchOS(ctx context.Context, view panelView, window chart.Options, q url.Values, sourceID string) panelView {
	g := view.Graph
	var err error
	if g.Table {
		finish := s.observe(ctx, "os_info", g.Name, "")
		var info map[string]*agent.Scalar
		info, err = s.client.OSInfo(ctx, sourceID, view.HostID, window.To)
		finish(err)
		if err == nil {
			return s.renderOSInfo(view, info)
		}
	} else {
		name := g.Family
		if len(g.Metric) == 1 {
			name = g.Metric[0]
		}
		finish := s.observe(ctx, "os_history", g.Name, name)
		var samples []osmetrics.Sample
		samples, err = s.client.OSHistory(ctx, sourceID, view.HostID, g.Metric, g.Family, window.From, window.To)
		finish(err)
		if err == nil {
			return s.renderOS(ctx, view, window, q, sourceID, samples)
		}
	}
	view.State = stateDynamicUnavailable
	switch {
	case errors.As(err, &view.sourceConflict):
	case errors.As(err, &view.hostConflict):
		view.Message = "OS host changed"
	case errors.Is(err, agent.HTTPStatusError(http.StatusNotFound)):
		view.Message = "OS metric group disabled."
	case errors.Is(err, agent.HTTPStatusError(http.StatusUnprocessableEntity)):
		view.Message = "OS history exceeds the response limit. Select a shorter range."
	default:
		view.Message = "OS metrics unavailable."
	}
	return view
}

func (s *Server) renderOSInfo(view panelView, info map[string]*agent.Scalar) panelView {
	g := view.Graph
	rows := make([]tableRow, len(g.Metric))
	for i, name := range g.Metric {
		row := &rows[i]
		row.Name, row.Label = name, cmp.Or(g.MetricLabels[name], name)
		if point := info[name]; point != nil {
			display := *point
			switch name {
			case "host.memory":
				display.Value = binarySize(point.Value.(float64))
			case "host.fqdn":
				if value := point.Value.(string); value != "" && !strings.Contains(value, ".") {
					display.Value = value + " (short hostname)"
				}
			}
			row.Reading = &display
			row.Timestamp = point.Timestamp.UTC().Format(time.RFC3339Nano)
		}
	}
	return s.renderTable(view, rows)
}

// Each label belongs to the OS catalog, independently of any SQL names.
var osLabels = map[string]string{
	"cpu.total": "Total", "cpu.user": "User", "cpu.nice": "Nice", "cpu.system": "System", "cpu.iowait": "IOWait",
	"cpu.irq": "IRQ", "cpu.softirq": "SoftIRQ", "cpu.steal": "Steal",
	"load.avg1": "1 min", "load.avg5": "5 min", "load.avg15": "15 min", "load.cpu_count": "CPU Count",
	"memory.utilization": "Utilization", "memory.total": "Total", "memory.used": "Used",
	"memory.available": "Available", "memory.free": "Free", "memory.cached": "Cached", "memory.buffers": "Buffers",
	"memory.dirty": "Dirty", "memory.writeback": "Writeback",
	"swap.total": "Total", "swap.used": "Used", "swap.free": "Free", "swap.in": "IN", "swap.out": "OUT",
}

func osUnit(g config.Graph) string {
	if g.Family != "" {
		return osmetrics.Unit(g.Family)
	}
	return osmetrics.Unit(g.Metric[0])
}

func osSeries(g config.Graph, q url.Values) []chart.Series {
	visible := visibleSeries(q, g.Name, g.Metric)
	labelCounts := make(map[string]int, len(g.Metric))
	for _, key := range g.Metric {
		labelCounts[osLabels[key]]++
	}
	series := make([]chart.Series, len(g.Metric))
	for i, key := range g.Metric {
		if key == "load.cpu_count" && len(g.Metric) > 1 && !q.Has("p."+g.Name+".series") {
			visible[i] = false
		}
		line := &series[i]
		line.Name, line.Label, line.Hidden = key, osLabels[key], !visible[i]
		if labelCounts[line.Label] > 1 {
			group, _, _ := strings.Cut(key, ".")
			line.Label = strings.ToUpper(group[:1]) + group[1:] + " " + line.Label
		}
		line.ColorHex = g.MetricColors[key]
	}
	return series
}

func osPeak(view panelView, series []chart.Series, samples []osmetrics.Sample) float64 {
	selected := make(map[string]bool, len(series))
	for _, line := range series {
		selected[line.Name] = !line.Hidden
	}
	var peak float64
	for _, sample := range samples {
		for key, v := range sample.Values {
			if selected[key] || view.Graph.Family != "" && view.filter.visible(key) {
				peak = max(peak, math.Abs(v))
			}
		}
	}
	return peak
}

func scaleOS(view *panelView, window *chart.Options, series []chart.Series, peak float64) float64 {
	window.Sparse = true
	if pair := window.PairScale; pair != nil {
		if pair.Measuring() {
			pair.OSPeak = max(pair.OSPeak, peak)
			peak = 0 // Measure bounds in the original OS unit.
		} else {
			peak = pair.OSPeak
		}
	}
	scale, factor := displayScale(view.Graph.Unit, peak)
	if scale != nil {
		view.Graph.Unit = scale.Units[scale.Index]
		view.AutoUnit = true
		window.UnitScale = scale
		window.Thresholds = slices.Clone(window.Thresholds)
		for i := range window.Thresholds {
			window.Thresholds[i].Value *= factor
		}
	}
	for i := range series {
		series[i].UnitScale = scale
	}
	return factor
}

func addOSFamily(ctx context.Context, plot *chart.DynamicPlot, samples []osmetrics.Sample, factor float64) error {
	for _, sample := range samples {
		if err := ctx.Err(); err != nil {
			return err
		}
		frame := dynamic.Snapshot{Timestamp: sample.Timestamp, ValueType: dynamic.Gauge, Observations: make([]dynamic.Observation, 0, len(sample.Values))}
		for key, value := range sample.Values {
			frame.Observations = append(frame.Observations, dynamic.Observation{Key: key, Value: value * factor})
		}
		plot.Add(frame)
	}
	return nil
}

func (s *Server) renderOS(ctx context.Context, view panelView, window chart.Options, q url.Values, sourceID string, samples []osmetrics.Sample) panelView {
	g := view.Graph
	series := osSeries(g, q)
	factor := scaleOS(&view, &window, series, osPeak(view, series, samples))
	if g.Family != "" {
		plot := chart.NewDynamicPlot(g.Family, view.filter.visible, window)
		if err := addOSFamily(ctx, plot, samples, factor); err != nil {
			return view
		}
		if sourceID == "" {
			rendered := plot.RenderWithPalette(ctx, s.palettes[g.Name], "")
			return s.renderDynamic(ctx, view, plot, rendered, nil, nil)
		}
		rendered := plot.RenderWithPalette(ctx, s.palettes[g.Name], sourceID+view.HostID)
		snapshot, err := plot.ZoomSnapshot(ctx, sourceID)
		return s.renderDynamic(ctx, view, plot, rendered, snapshot, err)
	}
	addOSSeries(series, samples, factor)
	return s.renderSeries(ctx, view, window, series, sourceID)
}

func addOSSeries(series []chart.Series, samples []osmetrics.Sample, factor float64) {
	for i := range series {
		line := &series[i]
		if line.Hidden {
			continue
		}
		for _, sample := range samples {
			value, ok := sample.Values[line.Name]
			if !ok && !line.MissingCurrent {
				line.Breaks = append(line.Breaks, sample.Timestamp)
			}
			line.MissingCurrent = !ok
			if ok {
				line.Points = append(line.Points, agent.Point{Timestamp: sample.Timestamp, Value: value * factor})
			}
		}
	}
}
