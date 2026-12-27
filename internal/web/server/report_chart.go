package server

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"sort"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

// reportChart is the immutable input to a fresh render at any saved cutoff.
// Keep only configured chart evidence, never a request, URL or live server.
type reportChart struct {
	keys      map[string]bool                // Eligible identities for filtering preferences, never serialized.
	Inputs    map[string][]agent.Point       `json:",omitempty"`
	Changes   map[string]*chart.GaugeChanges `json:",omitempty"`
	Family    *chart.FamilyHistory           `json:",omitempty"`
	Colors    []chart.ReportColor            `json:",omitempty"`
	OS        []osmetrics.Sample             `json:",omitempty"`
	Disabled  bool                           `json:",omitempty"`
	Gauges    map[string][]agent.Point       `json:",omitempty"`
	Omissions []agent.Point                  `json:",omitempty"`
	Status    []reportStatus                 `json:",omitempty"`
}

type reportStatus struct {
	At   time.Time
	Code string
}

func (s *Server) captureChart(ctx context.Context, g config.Graph, from, to time.Time, sourceID, hostID string) (*reportChart, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if g.OS {
		return s.captureOSChart(ctx, g, from, to, sourceID, hostID)
	}

	ctx, cancel := context.WithTimeout(ctx, s.cfg.Agent.EffectiveTimeout())
	defer cancel()
	if g.Family != "" || g.Derived != nil {
		select {
		case s.dynamicSlots <- struct{}{}:
			defer func() { <-s.dynamicSlots }()
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	data := &reportChart{}
	opts := panelView{Graph: g, from: from, to: to}.chartOptions()
	if g.Family != "" {
		capture := chart.NewFamilyCapture(g.Family, opts)
		if err := s.foldDynamicHistory(ctx, capture, sourceID, g, opts.InputFrom(), to); err != nil {
			return nil, err
		}
		history, keys, err := capture.Finish(ctx)
		if err != nil {
			return nil, err
		}
		data.Family = history
		data.keys = keys
		data.Colors = s.palettes[g.Name].ReportColors(sourceID, keys)
	} else if err := s.captureNamed(ctx, data, g, opts, sourceID); err != nil {
		return nil, err
	}
	// Reserve the end of the deadline for publishing verified inputs even
	// if an optional status, omission or threshold request stalls.
	deadline, _ := ctx.Deadline()
	evidence, stop := context.WithTimeout(ctx, time.Until(deadline)*3/4)
	defer stop()
	if err := s.captureEvidence(evidence, data, g, opts, sourceID); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return data, nil
}

func chartReadError(err error) error {
	if errors.Is(err, agent.ErrNumericRange) || errors.Is(err, agent.ErrGaugeRange) ||
		errors.Is(err, agent.ErrResponseLimit) || errors.Is(err, agent.HTTPStatusError(http.StatusUnprocessableEntity)) {
		return agent.ErrDynamicRange
	}
	return err
}

// Ordinary optional failures mean unknown evidence. Identity or volume
// failures invalidate the complete attachment, including optional reads.
func optionalChartError(err error) error {
	if _, conflict := errors.AsType[*agent.SourceConflict](err); conflict || errors.Is(err, agent.ErrSourceMismatch) || errors.Is(err, agent.ErrDynamicRange) {
		return err
	}
	return nil
}

func (s *Server) captureEvidence(ctx context.Context, data *reportChart, g config.Graph, opts chart.Options, sourceID string) error {
	var budget agent.GaugeBudget
	if g.HasSampledThresholds() {
		opts.GaugeHistory = make(map[string][]agent.Point)
		if err := s.readThresholds(ctx, opts, g, sourceID, &budget, true); err != nil {
			return err
		}
		data.Gauges = opts.GaugeHistory
	}
	if name := g.StatusMetric; name != "" && ctx.Err() == nil {
		finish := s.observe(ctx, "history", g.Name, name)
		rows, err := s.client.SourceStatusHistory(ctx, sourceID, name, opts.From, opts.To)
		for _, row := range rows {
			code, _ := row.Value.(string)
			if _, ok := statusLabels[code]; !ok {
				// Mark an unknown cutoff without disclosing arbitrary agent text.
				code = ""
				err = errors.New("invalid family status")
			}
			data.Status = append(data.Status, reportStatus{At: row.Timestamp, Code: code})
		}
		err = chartReadError(err)
		finish(err)
		if fatal := optionalChartError(err); fatal != nil {
			return fatal
		}
	}
	if name := g.OmittedMetric; name != "" && ctx.Err() == nil {
		if budget.Exhausted() {
			return agent.ErrDynamicRange
		}
		finish := s.observe(ctx, "history", g.Name, name)
		points, err := s.client.SourceOmissionHistory(ctx, sourceID, name, opts.From, opts.To, &budget)
		err = chartReadError(err)
		finish(err)
		if fatal := optionalChartError(err); fatal != nil {
			return fatal
		}
		data.Omissions = points
	}
	return nil
}

func (s *Server) captureNamed(ctx context.Context, data *reportChart, g config.Graph, opts chart.Options, sourceID string) error {
	data.Inputs = make(map[string][]agent.Point)
	names := []string(g.Metric)
	if g.Derived != nil && g.Derived.Denominator != "" {
		names = append(names[:len(names):len(names)], g.Derived.Denominator)
	}
	var count int
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, done := data.Inputs[name]; done {
			continue
		}
		operation := "series"
		if g.Derived != nil {
			operation = "history"
		}
		finish := s.observe(ctx, operation, g.Name, name)
		var points []agent.Point
		var err error
		if g.Derived == nil {
			points, err = s.client.ReportPoints(ctx, sourceID, name, opts.From, opts.To)
		} else {
			points, err = s.client.SourceNumericHistory(ctx, sourceID, name, opts.InputFrom(), opts.To, g.InputType())
		}
		count += len(points)
		if count > dynamic.MaxObservations {
			err = agent.ErrDynamicRange
		}
		err = chartReadError(err)
		finish(err)
		if err != nil {
			return err
		}
		if g.Derived != nil && g.Derived.Lookback > 0 {
			if data.Changes == nil {
				data.Changes = make(map[string]*chart.GaugeChanges)
			}
			data.Changes[name] = chart.CaptureGaugeChanges(points, opts)
		} else {
			data.Inputs[name] = points
		}
	}
	return nil
}

func (s *Server) captureOSChart(ctx context.Context, g config.Graph, from, to time.Time, sourceID, hostID string) (*reportChart, error) {
	name := g.Family
	if len(g.Metric) == 1 {
		name = g.Metric[0]
	}
	finish := s.observe(ctx, "os_history", g.Name, name)
	samples, err := s.client.OSHistory(ctx, sourceID, hostID, g.Metric, g.Family, from, to)
	err = chartReadError(err)
	finish(err)
	switch {
	case errors.Is(err, agent.HTTPStatusError(http.StatusNotFound)):
		return &reportChart{Disabled: true}, nil
	case err != nil:
		return nil, err
	}
	data := &reportChart{OS: samples}
	if g.Family != "" {
		keys := make(map[string]bool)
		for _, sample := range samples {
			for key := range sample.Values {
				keys[key] = true
			}
		}
		data.Colors = s.palettes[g.Name].ReportColors(sourceID+hostID, keys)
		data.keys = keys
	}
	return data, ctx.Err()
}

// A setting is effective up to its next observation. Copy the last known
// opening to the new left edge without changing the stored evidence.
func selectedGauge(points []agent.Point, from, to time.Time) []agent.Point {
	var selected []agent.Point
	for _, point := range points {
		if point.Timestamp.After(to) {
			break
		}
		if !point.Timestamp.After(from) {
			selected = selected[:0]
			point.Timestamp = from
		}
		selected = append(selected, point)
	}
	return selected
}

func (s *Server) replayChart(ctx context.Context, data *reportChart, view panelView, q url.Values) panelView {
	g := view.Graph
	opts := view.chartOptions()
	opts.PairScale = view.pairScale
	if g.Family != "" {
		s.palettes[g.Name].LoadReportColors(data.Colors)
	}
	if g.OS {
		if data.Disabled {
			view.State, view.Message = stateDynamicUnavailable, "OS metric group disabled."
			return view
		}
		start := sort.Search(len(data.OS), func(i int) bool { return !data.OS[i].Timestamp.Before(view.from) })
		end := sort.Search(len(data.OS), func(i int) bool { return data.OS[i].Timestamp.After(view.to) })
		return s.renderOS(ctx, view, opts, q, "", data.OS[start:end])
	}
	if g.HasSampledThresholds() {
		opts.GaugeHistory = make(map[string][]agent.Point)
		for name, points := range data.Gauges {
			opts.GaugeHistory[name] = selectedGauge(points, view.from, view.to)
		}
	}
	if g.Family == "" {
		series := namedSeries(g, q)
		for i, line := range series {
			if line.Hidden {
				continue
			}
			series[i].Points = data.Inputs[line.Name]
			if changes := data.Changes[line.Name]; changes != nil {
				series[i].LoadChanges(changes, opts)
			}
			if g.Derived != nil && g.Derived.Denominator != "" {
				series[i].Denominator = data.Inputs[g.Derived.Denominator]
			}
		}
		return s.renderSeries(ctx, view, opts, series, "")
	}
	plot := chart.NewDynamicPlot(g.Family, view.filter.visible, opts)
	if err := data.Family.Replay(ctx, plot); err != nil {
		return view
	}
	rendered := plot.RenderWithPalette(ctx, s.palettes[g.Name], "")
	i := sort.Search(len(data.Status), func(i int) bool { return data.Status[i].At.After(view.to) })
	if i > 0 {
		status := data.Status[i-1]
		if v, ok := statusLabels[status.Code]; ok {
			view.FamilyStatus = v
			view.StatusAt = status.At.UTC().Format(time.RFC3339Nano)
			if status.Code == dynamic.StatusChecksumsDisabled {
				view.emptyReason = v.Label
			}
		}
	}
	view.FamilyOmissions = omissionSummary(selectedGauge(data.Omissions, view.from, view.to), view.from)
	return s.renderDynamic(ctx, view, plot, rendered, nil, nil)
}
