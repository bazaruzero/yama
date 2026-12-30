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

// Bound the combined work for a block, including empty family frames.
const reportPieceValues = 32_768

// The agent buffers the entire numeric /data response. Keep even the
// first request below the block target at one reading per second.
const reportSeriesWindow = 8 * time.Hour

type chartAttempt struct {
	data                   reportChart
	pages                  []*reportPages
	primary, other, resets []dynamic.Snapshot
	count                  int
}

func (w *reportWalk) readChart(ctx context.Context, piece timeRange) (*reportChart, error) {
	if err := w.admit(ctx); err != nil {
		return nil, err
	}
	defer w.release()
	g := w.graph
	if g.OS {
		return w.readOS(ctx, piece)
	}
	var a chartAttempt
	if g.Family != "" {
		fetch := func(name string) ([]dynamic.Snapshot, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			r := w.input(ctx, reportInput{operation: "family", name: name})
			call, cancel := context.WithTimeout(ctx, w.server.cfg.Agent.EffectiveTimeout())
			defer cancel()
			frames, err := w.server.client.DynamicHistory(call, w.source, name, piece.from, piece.to)
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if errors.Is(err, agent.ErrDynamicRange) {
				return nil, r.sizeError(piece.from.Before(piece.to))
			}
			if err != nil {
				return nil, r.fail(err)
			}
			for _, frame := range frames {
				a.count += 1 + len(frame.Observations)
			}
			if a.count > reportPieceValues && piece.from.Before(piece.to) {
				return nil, errSmallerPiece
			}
			return frames, nil
		}
		var err error
		if a.primary, err = fetch(g.Family); err != nil {
			return nil, err
		}
		if g.Derived != nil && g.Derived.Denominator != "" {
			if a.other, err = fetch(g.Derived.Denominator); err != nil {
				return nil, err
			}
		}
		if g.ResetFamily != "" {
			if a.resets, err = fetch(g.ResetFamily); err != nil {
				return nil, err
			}
		}
	} else if err := w.readNamed(ctx, piece, &a); err != nil {
		return nil, err
	}

	if !piece.to.Before(w.window.from) {
		if err := w.readOptional(ctx, piece, &a); err != nil {
			return nil, err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Commit only after every input fits the same interval. A refusal by
	// the last input must leave earlier types and baselines untouched.
	for _, p := range a.pages {
		p.read.previous, p.read.kind = p.End, p.kind
		p.read.accepted = true
	}
	if w.family != nil {
		if err := mergeFamilyFrames(ctx, w.family, a.primary, a.other, a.resets, nil); err != nil {
			return nil, err
		}
		block, err := w.family.Take()
		if err != nil {
			return nil, err
		}
		a.data.Family = block
	} else if w.changes != nil {
		a.data.Changes = make(map[string]*chart.GaugeChanges)
		for name, points := range a.data.Inputs {
			if w.changes[name] == nil {
				w.changes[name] = new(chart.GaugeChangeCapture)
			}
			a.data.Changes[name] = w.changes[name].Add(points, w.options)
		}
		a.data.Inputs = nil
	}
	return &a.data, nil
}

func (w *reportWalk) readNamed(ctx context.Context, piece timeRange, a *chartAttempt) error {
	g := w.graph
	if g.Derived == nil && piece.to.Sub(piece.from) > reportSeriesWindow {
		return errSmallerPiece
	}
	a.data.Inputs = make(map[string][]agent.Point)
	names := []string(g.Metric)
	if g.Derived != nil && g.Derived.Denominator != "" {
		names = append(names[:len(names):len(names)], g.Derived.Denominator)
	}
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, ok := a.data.Inputs[name]; ok {
			continue
		}
		var points []agent.Point
		if g.Derived != nil {
			batch, err := w.chartPages(ctx, piece, name, false, a)
			if err != nil {
				return err
			}
			points = batch.points(piece.from, false)
		} else {
			r := w.input(ctx, reportInput{operation: "series", name: name})
			call, cancel := context.WithTimeout(ctx, w.server.cfg.Agent.EffectiveTimeout())
			var err error
			points, err = w.server.client.ReportPoints(call, w.source, name, piece.from, piece.to)
			cancel()
			if err := ctx.Err(); err != nil {
				return err
			}
			if reportRefusal(err) {
				return r.sizeError(piece.from.Before(piece.to))
			}
			if err != nil {
				return r.fail(err)
			}
		}
		a.data.Inputs[name] = points
		a.count += len(points)
		if a.count > reportPieceValues && piece.from.Before(piece.to) {
			return errSmallerPiece
		}
	}
	return nil
}

// A subsequent page range starts at the previous inclusive end. Its
// at_start verifies continuity, but is never another measured sample.
func (w *reportWalk) chartPages(ctx context.Context, piece timeRange, name string, optional bool, a *chartAttempt) (*reportPages, error) {
	first := w.options.InputFrom()
	if optional {
		first = w.window.from
	}
	if piece.from.After(first) || piece.from.Equal(piece.to) {
		piece.from = piece.from.Add(-time.Nanosecond)
	}
	batch, err := w.pages(ctx, name, piece, optional)
	if err != nil {
		return nil, err
	}
	a.pages = append(a.pages, batch)
	return batch, nil
}

func (h *reportPages) points(from time.Time, setting bool) []agent.Point {
	var result []agent.Point
	if p := h.Start; p != nil && (setting || p.Timestamp.Equal(from)) {
		at := p.Timestamp
		if at.Before(from) {
			at = from
		}
		result = append(result, agent.Point{Timestamp: at, Value: p.Value.(float64)})
	}
	for i := len(h.Records) - 1; i >= 0; i-- {
		p := h.Records[i]
		result = append(result, agent.Point{Timestamp: p.Timestamp, Value: p.Value.(float64)})
	}
	return result
}

func (w *reportWalk) readOptional(ctx context.Context, piece timeRange, a *chartAttempt) error {
	g := w.graph
	if piece.from.Before(w.window.from) {
		piece.from = w.window.from
	}
	d := &a.data
	if g.HasSampledThresholds() {
		d.Gauges = make(map[string][]agent.Point)
	}
	get := func(name string) (*reportPages, error) {
		h, err := w.chartPages(ctx, piece, name, true, a)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if _, conflict := errors.AsType[*agent.SourceConflict](err); conflict || errors.Is(err, agent.ErrSourceMismatch) ||
				errors.Is(err, agent.ErrDynamicRange) || errors.Is(err, errSmallerPiece) {
				return nil, err
			}
			// Ordinary optional failures discard the entire logical input.
			w.input(ctx, reportInput{operation: "history", name: name, optional: true}).absent = true
			return &reportPages{}, nil
		}
		a.count += len(h.Records)
		if a.count > reportPieceValues && piece.from.Before(piece.to) {
			return nil, errSmallerPiece
		}
		return h, nil
	}
	for _, threshold := range g.Thresholds {
		name := threshold.Metric
		if _, ok := d.Gauges[name]; name == "" || ok {
			continue
		}
		h, err := get(name)
		if err != nil {
			return err
		}
		d.Gauges[name] = h.points(w.window.from, true)
	}
	if name := g.StatusMetric; name != "" {
		h, err := get(name)
		if err != nil {
			return err
		}
		add := func(row reportReading) {
			code := row.Value.(string)
			if _, ok := statusLabels[code]; !ok {
				code = ""
				h.read.failure = errors.New("invalid family status")
			}
			d.Status = append(d.Status, reportStatus{At: row.Timestamp, Code: code})
		}
		if h.Start != nil {
			add(*h.Start)
		}
		for i := len(h.Records) - 1; i >= 0; i-- {
			add(h.Records[i])
		}
	}
	if name := g.OmittedMetric; name != "" {
		h, err := get(name)
		if err != nil {
			return err
		}
		d.Omissions = h.points(w.window.from, true)
	}
	return nil
}

func (w *reportWalk) readOS(ctx context.Context, piece timeRange) (*reportChart, error) {
	g := w.graph
	name := g.Family
	if len(g.Metric) == 1 {
		name = g.Metric[0]
	}
	r := w.input(ctx, reportInput{operation: "os_history", name: name})
	samples, err := w.server.client.OSHistory(ctx, w.source, w.host, g.Metric, g.Family, piece.from, piece.to)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !w.osRead && errors.Is(err, agent.HTTPStatusError(http.StatusNotFound)) {
		r.failure = err
		w.meta.Disabled = true
		return &reportChart{Disabled: true}, nil
	}
	w.osRead = true
	if reportRefusal(err) {
		return nil, r.sizeError(piece.from.Before(piece.to))
	}
	if errors.Is(err, agent.ErrResponseLimit) {
		return nil, r.fail(agent.ErrDynamicRange)
	}
	if err != nil {
		return nil, r.fail(err)
	}
	count := len(samples)
	for _, sample := range samples {
		count += len(sample.Values)
		if count > reportPieceValues && piece.from.Before(piece.to) {
			return nil, errSmallerPiece
		}
	}
	if g.Family != "" {
		for _, sample := range samples {
			for key := range sample.Values {
				w.meta.keys[key] = true
			}
		}
	}
	return &reportChart{OS: samples}, ctx.Err()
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

func (data *reportChart) restoreSeries(series []chart.Series, opts chart.Options) {
	for i, line := range series {
		if line.Hidden {
			continue
		}
		series[i].Points = data.Inputs[line.Name]
		if changes := data.Changes[line.Name]; changes != nil {
			series[i].LoadChanges(changes, opts)
		}
		if opts.Derived != nil && opts.Derived.Denominator != "" {
			series[i].Denominator = data.Inputs[opts.Derived.Denominator]
		}
	}
}

func (view *panelView) applyReportStatus(status reportStatus) {
	if v, ok := statusLabels[status.Code]; ok {
		view.FamilyStatus = v
		view.StatusAt = status.At.UTC().Format(time.RFC3339Nano)
		if status.Code == dynamic.StatusChecksumsDisabled {
			view.emptyReason = v.Label
		}
	}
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
		data.restoreSeries(series, opts)
		return s.renderSeries(ctx, view, opts, series, "")
	}
	plot := chart.NewDynamicPlot(g.Family, view.filter.visible, opts)
	if err := data.Family.Replay(ctx, plot); err != nil {
		return view
	}
	rendered := plot.RenderWithPalette(ctx, s.palettes[g.Name], "")
	i := sort.Search(len(data.Status), func(i int) bool { return data.Status[i].At.After(view.to) })
	if i > 0 {
		view.applyReportStatus(data.Status[i-1])
	}
	view.FamilyOmissions = omissionSummary(selectedGauge(data.Omissions, view.from, view.to), view.from)
	return s.renderDynamic(ctx, view, plot, rendered, nil, nil)
}
