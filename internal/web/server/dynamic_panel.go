package server

import (
	"context"
	"encoding/base64"
	"errors"
	"html/template"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

const maxDynamicFilterBytes = 8 << 10

type dynamicFilter struct {
	value   string
	exclude bool
	keys    map[string]struct{}
}

func dynamicFilterKey(panel string) string {
	return "p." + panel + ".dynamic_series"
}

func (f dynamicFilter) visible(key string) bool {
	_, selected := f.keys[key]
	return f.value == "" || selected != f.exclude
}

func readDynamicFilter(q url.Values, rawQuery, panel, family string) dynamicFilter {
	field := dynamicFilterKey(panel)
	values := q[field]
	if len(values) != 1 || len(values[0]) > maxDynamicFilterBytes {
		return dynamicFilter{}
	}
	// url.Values discards malformed pairs. Count even the ones with
	// unparseable values so a duplicate cannot be treated as a selection.
	fields := 0
	for pair := range strings.SplitSeq(rawQuery, "&") {
		key, _, _ := strings.Cut(pair, "=")
		if key, err := url.QueryUnescape(key); err == nil && key == field {
			fields++
		}
	}
	if fields != 1 {
		return dynamicFilter{}
	}

	value := values[0]
	parts := strings.SplitN(value, ".", 3)
	if len(parts) != 3 || (parts[0] != "include" && parts[0] != "exclude") {
		return dynamicFilter{}
	}
	if decoded, ok := decodeDynamicToken(parts[1]); !ok || decoded != family {
		return dynamicFilter{}
	}
	keys := make(map[string]struct{})
	for token := range strings.SplitSeq(parts[2], ",") {
		key, ok := decodeDynamicToken(token)
		if !ok || dynamic.ValidateKey(key) != nil {
			return dynamicFilter{}
		}
		if _, duplicate := keys[key]; duplicate {
			return dynamicFilter{}
		}
		keys[key] = struct{}{}
	}
	return dynamicFilter{value: value, exclude: parts[0] == "exclude", keys: keys}
}

func decodeDynamicToken(token string) (string, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	return string(raw), err == nil && token != "" && utf8.Valid(raw) && base64.RawURLEncoding.EncodeToString(raw) == token
}

// DynamicFamilyAttribute uses the same exact identity as the stacked SVG.
func (p panelView) DynamicFamilyAttribute() template.HTMLAttr {
	return template.HTMLAttr(chart.FamilyDataAttributes(p.Graph.Family))
}

func (s *Server) fetchDynamicPanel(ctx context.Context, cancelSource context.CancelCauseFunc, view panelView, filter dynamicFilter, window chart.Options, sourceID string) panelView {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.Agent.EffectiveTimeout())
	defer cancel()
	view.State = stateDynamicUnavailable
	view.Message = "Dynamic history is busy. Try again shortly."
	select {
	case s.dynamicSlots <- struct{}{}:
		// Keep the admission through rendering and coverage encoding.
		defer func() { <-s.dynamicSlots }()
	case <-ctx.Done():
		return view
	}
	if ctx.Err() != nil {
		return view
	}

	plot := chart.NewDynamicPlot(view.Graph.Family, filter.visible, window)
	err := s.foldDynamicHistory(ctx, plot, sourceID, view.Graph, window.InputFrom(), window.To)
	if err == nil {
		err = plot.FinalizeRank(ctx)
	}
	var budget agent.GaugeBudget
	if err == nil && plot.HasSelectedReadings() {
		// The plot uses this window's map only when rendering the verified data.
		if conflict := s.fetchThresholds(ctx, window, view.Graph, sourceID, &budget); conflict != nil {
			err = conflict
		}
	}
	var rendered chart.View
	var snapshot []byte
	var zoomErr error
	if err == nil {
		rendered = plot.RenderWithPalette(ctx, s.palettes[view.Graph.Name], sourceID)
		// Local zoom cannot verify a new status cutoff or omission range.
		if err = ctx.Err(); err == nil && view.Graph.StatusMetric == "" && view.Graph.OmittedMetric == "" {
			snapshot, zoomErr = plot.ZoomSnapshot(ctx, sourceID)
			err = ctx.Err()
		}
	}
	if err == nil && view.Graph.StatusMetric != "" {
		if conflict := s.fetchFamilyStatus(ctx, &view, sourceID); conflict != nil {
			err = conflict
		}
	}
	if err == nil && view.Graph.OmittedMetric != "" {
		if conflict := s.fetchFamilyOmissions(ctx, &view, sourceID, &budget); conflict != nil {
			err = conflict
		}
	}
	if err != nil {
		var conflict *agent.SourceConflict
		switch {
		case errors.As(err, &conflict):
			cancelSource(conflict)
			view.Message = "Data unavailable"
		case errors.Is(err, agent.ErrDynamicRange):
			view.State = stateDynamicNotice
			view.Message = "Dynamic history exceeds the range limit. Select a shorter range."
		case errors.Is(err, agent.ErrDynamicBusy):
			view.State = stateDynamicNotice
		case errors.Is(err, agent.ErrDynamicUnsupported):
			view.Message = "Dynamic history is unavailable on this agent"
		default:
			view.Message = "Data unavailable"
		}
		return view
	}

	return s.renderDynamic(ctx, view, plot, rendered, snapshot, zoomErr)
}

type chartSeverity string

const (
	chartInfo    chartSeverity = "Information"
	chartWarning chartSeverity = "Warning"
	chartError   chartSeverity = "Error"
)

type familyStatus struct {
	Label    string
	Severity chartSeverity
}

type omissionPeak struct {
	Count          uint64
	OpeningUnknown bool
}

var statusLabels = map[string]familyStatus{
	dynamic.StatusOK:                     {"Measurements available", chartInfo},
	dynamic.StatusPartialPrivileges:      {"Partial coverage due to limited privileges", chartWarning},
	dynamic.StatusChecksumsDisabled:      {"Checksums disabled", chartInfo},
	dynamic.StatusInsufficientPrivileges: {"Insufficient privileges", chartWarning},
	dynamic.StatusEmpty:                  {"Successful empty snapshot", chartInfo},
	dynamic.StatusUnavailable:            {"Feature unavailable", chartWarning},
	dynamic.StatusUnsupportedVersion:     {"Unsupported PostgreSQL version", chartInfo},
	dynamic.StatusUnknownVersion:         {"PostgreSQL version unknown", chartWarning},
	dynamic.StatusExcludedRole:           {"Server role excluded", chartInfo},
	dynamic.StatusUnknownRole:            {"Server role unknown", chartWarning},
	dynamic.StatusMissingExtension:       {"Required PostgreSQL extension missing", chartWarning},
	dynamic.StatusPollFailed:             {"Poll failed", chartError},
}

// ChartSeverity treats unverified configured evidence as unknown, including
// when the primary family read failed before optional reads could start.
func (p panelView) ChartSeverity() chartSeverity {
	if p.State == "" {
		return chartInfo
	}
	if p.FamilyStatus.Severity == chartError {
		return chartError
	}
	if p.Graph.StatusMetric != "" && p.FamilyStatus.Severity != chartInfo ||
		p.Graph.OmittedMetric != "" && (p.FamilyOmissions == nil || p.FamilyOmissions.Count > 0) {
		return chartWarning
	}
	return chartInfo
}

// Read under the family slot and remaining panel deadline even when no
// observations were returned. Only a source change invalidates the plot.
func (s *Server) fetchFamilyStatus(ctx context.Context, view *panelView, sourceID string) *agent.SourceConflict {
	name := view.Graph.StatusMetric
	finish := s.observe(ctx, "latest", view.Graph.Name, name)
	reading, err := s.client.SourceLatest(ctx, sourceID, name, view.to)
	if err == nil && reading != nil {
		code, _ := reading.Value.(string)
		if status, known := statusLabels[code]; known && reading.Type == "text" {
			view.FamilyStatus = status
			view.StatusAt = reading.Timestamp.UTC().Format(time.RFC3339Nano)
			if code == dynamic.StatusChecksumsDisabled {
				view.emptyReason = status.Label
			}
		} else {
			err = errors.New("invalid family status")
		}
	}
	finish(err)
	conflict, _ := errors.AsType[*agent.SourceConflict](err)
	return conflict
}

// The opening gauge is clipped to the lower bound by SourceOmissionHistory.
// A later reading alone can only establish a peak for the recorded portion.
func (s *Server) fetchFamilyOmissions(ctx context.Context, view *panelView, sourceID string, budget *agent.GaugeBudget) *agent.SourceConflict {
	if ctx.Err() != nil || budget.Exhausted() {
		return nil
	}
	name := view.Graph.OmittedMetric
	finish := s.observe(ctx, "history", view.Graph.Name, name)
	points, err := s.client.SourceOmissionHistory(ctx, sourceID, name, view.from, view.to, budget)
	finish(err)
	if err == nil {
		view.FamilyOmissions = omissionSummary(points, view.from)
	}
	conflict, _ := errors.AsType[*agent.SourceConflict](err)
	return conflict
}

func omissionSummary(points []agent.Point, from time.Time) *omissionPeak {
	if len(points) == 0 {
		return nil
	}
	var peak float64
	for _, point := range points {
		peak = max(peak, point.Value)
	}
	return &omissionPeak{Count: uint64(peak), OpeningUnknown: points[0].Timestamp.After(from)}
}

func (s *Server) renderDynamic(ctx context.Context, view panelView, plot *chart.DynamicPlot, rendered chart.View, snapshot []byte, zoomErr error) panelView {
	view.UpdatedAt = s.now().UTC().Format(time.RFC3339Nano)
	view.State = stateNoData
	view.Message = rendered.Message
	if rendered.NoObservations && view.emptyReason != "" {
		view.Message = view.emptyReason
	}
	view.Legend = template.HTML(rendered.Legend)
	if rendered.Chart != "" {
		if rendered.Unit != "" {
			view.Graph.Unit = rendered.Unit
		}
		view.State = stateChart
		view.Chart = template.HTML(rendered.Chart)
	} else if view.filter.value != "" {
		view.ShowAllDynamicSeries = !plot.HasSelectedReadings()
	}
	if zoomErr != nil {
		s.zoomFailure(ctx, view.Graph)
	} else {
		// ZoomSnapshot escapes markup-sensitive bytes during JSON encoding.
		view.DynamicZoomData = template.JS(snapshot)
	}
	return view
}

type familyAccumulator interface {
	Add(dynamic.Snapshot)
	AddReset(dynamic.Snapshot)
	AddRatio(*dynamic.Snapshot, *dynamic.Snapshot)
}

func (s *Server) foldDynamicHistory(ctx context.Context, plot *chart.DynamicPlot, sourceID string, graph config.Graph, from, to time.Time) error {
	// One diagnostic per logical family, even if the shared window splits.
	var names []string
	observers := make(map[string]func(error))
	read := func(name string, start, end time.Time) ([]dynamic.Snapshot, error) {
		if observers[name] == nil {
			names = append(names, name)
			observers[name] = s.observe(ctx, "family", graph.Name, name)
		}
		return s.client.DynamicHistory(ctx, sourceID, name, start, end)
	}
	err := foldDynamicWindows(ctx, from, to, func(start, end time.Time) error {
		snapshots, err := read(graph.Family, start, end)
		if err != nil {
			return err
		}
		var other []dynamic.Snapshot
		if graph.Derived != nil && graph.Derived.Denominator != "" {
			other, err = read(graph.Derived.Denominator, start, end)
			if err != nil {
				return err
			}
		}
		var resets []dynamic.Snapshot
		if graph.ResetFamily != "" {
			resets, err = read(graph.ResetFamily, start, end)
			if err != nil {
				return err
			}
		}
		return mergeFamilyFrames(ctx, plot, snapshots, other, resets, plot.RankLimitExceeded)
	})
	if errors.Is(err, dynamic.ErrRangeLimit) {
		err = agent.ErrDynamicRange
	}

	// A failed window aborts its peer. Only the affected family should
	// open an incident, and neither history can confirm recovery yet.
	failure, _ := errors.AsType[*agent.Error](err)
	for _, name := range names {
		if failure != nil && failure.Metric != name {
			observers[name](context.Canceled)
		} else {
			observers[name](err)
		}
	}
	return err
}

func mergeFamilyFrames(ctx context.Context, plot familyAccumulator, snapshots, other, resets []dynamic.Snapshot, limit func() bool) error {
	// The client verifies ascending timestamps. A tied marker belongs
	// to the pair ending at this counter, not the following pair.
	for len(snapshots) > 0 || len(other) > 0 || len(resets) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		if len(resets) > 0 && (len(snapshots) == 0 || !resets[0].Timestamp.After(snapshots[0].Timestamp)) &&
			(len(other) == 0 || !resets[0].Timestamp.After(other[0].Timestamp)) {
			plot.AddReset(resets[0])
			resets = resets[1:]
		} else if len(other) > 0 && (len(snapshots) == 0 || other[0].Timestamp.Before(snapshots[0].Timestamp)) {
			plot.AddRatio(nil, &other[0])
			other = other[1:]
		} else if len(other) > 0 && other[0].Timestamp.Equal(snapshots[0].Timestamp) {
			plot.AddRatio(&snapshots[0], &other[0])
			snapshots, other = snapshots[1:], other[1:]
		} else {
			plot.Add(snapshots[0])
			snapshots = snapshots[1:]
		}
		if limit != nil && limit() {
			// The accumulated input cannot be made smaller by splitting.
			return dynamic.ErrRangeLimit
		}
	}
	return ctx.Err()
}

// Read each piece in a separate call so a refusal releases both response
// buffers before descending into smaller windows.
func foldDynamicWindows(ctx context.Context, from, to time.Time, fold func(time.Time, time.Time) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	err := fold(from, to)
	if errors.Is(err, agent.ErrDynamicRange) && from.Before(to) {
		// Both request ends are inclusive. Visit the older half first so the
		// accumulator sees each snapshot once in ascending time order.
		middle := from.Add(to.Sub(from) / 2)
		if err := foldDynamicWindows(ctx, from, middle, fold); err != nil {
			return err
		}
		return foldDynamicWindows(ctx, middle.Add(time.Nanosecond), to, fold)
	}
	return err
}
