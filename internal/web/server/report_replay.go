package server

import (
	"context"
	"net/url"
	"slices"
	"sort"
	"time"

	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
)

// replayBlocks owns all calculation state for one selection in one period.
// The visitor loads only intersecting pieces and can restart for a second
// pass. No panel is published until every required pass has completed.
func (s *Server) replayBlocks(ctx context.Context, view panelView, q url.Values, visit func(func(*reportChart) error) error) (panelView, error) {
	pass := func(emit func(*reportChart) error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := visit(func(block *reportChart) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			return emit(block)
		})
		if err != nil {
			return err
		}
		return ctx.Err()
	}
	g := view.Graph
	opts := view.chartOptions()
	opts.PairScale = view.pairScale
	if g.OS {
		return s.replayOS(ctx, view, opts, q, pass)
	}
	var stepErr error
	if g.HasSampledThresholds() {
		opts.GaugeHistory = make(map[string][]agent.Point)
		opts.GaugeSteps = func(metric string, emit func(agent.Point)) {
			if stepErr != nil {
				return
			}
			stepErr = pass(func(block *reportChart) error {
				for _, point := range selectedGauge(block.Gauges[metric], view.from, view.to) {
					emit(point)
				}
				return nil
			})
		}
	}
	result, err := s.replayMetrics(ctx, view, opts, q, pass)
	if stepErr != nil {
		return panelView{}, stepErr
	}
	return result, err
}

func (s *Server) replayMetrics(ctx context.Context, view panelView, opts chart.Options, q url.Values, pass func(func(*reportChart) error) error) (panelView, error) {
	g := view.Graph
	if g.Family == "" {
		series := namedSeries(g, q)
		plot := chart.NewNamedReplay(series, opts)
		err := pass(func(block *reportChart) error {
			addSettings(opts, block.Gauges)
			part := slices.Clone(series)
			block.restoreSeries(part, opts)
			plot.Add(part)
			return nil
		})
		if err != nil {
			return panelView{}, err
		}
		return s.finishReplay(ctx, view, plot.Render())
	}
	plot := chart.NewDynamicPlot(g.Family, view.filter.visible, opts)
	var status reportStatus
	first := true
	err := plot.ReplayBlocks(ctx, func(add func(*chart.FamilyHistory) error) error {
		err := pass(func(block *reportChart) error {
			if first {
				addSettings(opts, block.Gauges)
				view.addOmissions(block.Omissions)
				i := sort.Search(len(block.Status), func(i int) bool { return block.Status[i].At.After(view.to) })
				if i > 0 {
					status = block.Status[i-1]
				}
			}
			return add(block.Family)
		})
		first = false
		return err
	})
	if err != nil {
		return panelView{}, err
	}
	view.applyReportStatus(status)
	return s.finishFamilyReplay(ctx, view, plot)
}

func (s *Server) finishReplay(ctx context.Context, view panelView, rendered chart.View) (panelView, error) {
	if err := ctx.Err(); err != nil {
		return panelView{}, err
	}
	view.UpdatedAt = s.now().UTC().Format(time.RFC3339Nano)
	return finishSeries(view, rendered), nil
}

func (s *Server) finishFamilyReplay(ctx context.Context, view panelView, plot *chart.DynamicPlot) (panelView, error) {
	rendered := plot.RenderWithPalette(ctx, s.palettes[view.Graph.Name], "")
	if err := ctx.Err(); err != nil {
		return panelView{}, err
	}
	return s.renderDynamic(ctx, view, plot, rendered, nil, nil), nil
}

// Axis and display-unit selection only need the two extrema. A constant
// setting retains its exact opening and can be painted without another pass.
func addSettings(opts chart.Options, gauges map[string][]agent.Point) {
	if opts.GaugeHistory == nil {
		return
	}
	for name, points := range gauges {
		bounds := opts.GaugeHistory[name]
		for _, point := range points {
			if point.Timestamp.After(opts.To) {
				break
			}
			if !point.Timestamp.After(opts.From) {
				bounds = bounds[:0]
				point.Timestamp = opts.From
			}
			if len(bounds) == 0 {
				bounds = append(bounds, point)
				continue
			}
			if len(bounds) == 1 && point.Value != bounds[0].Value {
				bounds = append(bounds, bounds[0])
			}
			if point.Value < bounds[0].Value {
				bounds[0] = point
			} else if point.Value > bounds[len(bounds)-1].Value {
				bounds[len(bounds)-1] = point
			}
		}
		opts.GaugeHistory[name] = bounds
	}
}

func (view *panelView) addOmissions(points []agent.Point) {
	for _, point := range points {
		if point.Timestamp.After(view.to) {
			break
		}
		if view.FamilyOmissions == nil || !point.Timestamp.After(view.from) {
			view.FamilyOmissions = &omissionPeak{OpeningUnknown: point.Timestamp.After(view.from)}
		}
		view.FamilyOmissions.Count = max(view.FamilyOmissions.Count, uint64(point.Value))
	}
}

func (s *Server) replayOS(ctx context.Context, view panelView, opts chart.Options, q url.Values, pass func(func(*reportChart) error) error) (panelView, error) {
	g := view.Graph
	series := osSeries(g, q)
	var peak float64
	var disabled bool
	selected := func(block *reportChart) []osmetrics.Sample {
		disabled = disabled || block.Disabled
		start := sort.Search(len(block.OS), func(i int) bool { return !block.OS[i].Timestamp.Before(view.from) })
		end := sort.Search(len(block.OS), func(i int) bool { return block.OS[i].Timestamp.After(view.to) })
		return block.OS[start:end]
	}
	// A paired render already has a measuring pass. A single scalable
	// chart needs one pass for its visible peak before multiplying values.
	if scale, _ := displayScale(g.Unit, 0); opts.PairScale == nil && scale != nil {
		if err := pass(func(block *reportChart) error {
			peak = max(peak, osPeak(view, series, selected(block)))
			return nil
		}); err != nil {
			return panelView{}, err
		}
	}
	factor := scaleOS(&view, &opts, series, peak)
	var family *chart.DynamicPlot
	var named *chart.NamedReplay
	if g.Family != "" {
		family = chart.NewDynamicPlot(g.Family, view.filter.visible, opts)
	} else {
		named = chart.NewNamedReplay(series, opts)
	}
	err := pass(func(block *reportChart) error {
		samples := selected(block)
		if pair := opts.PairScale; pair.Measuring() {
			pair.OSPeak = max(pair.OSPeak, osPeak(view, series, samples))
		}
		if family != nil {
			return addOSFamily(ctx, family, samples, factor)
		}
		part := slices.Clone(series)
		addOSSeries(part, samples, factor)
		for i := range part {
			series[i].MissingCurrent = part[i].MissingCurrent
		}
		named.Add(part)
		return nil
	})
	if err != nil {
		return panelView{}, err
	}
	if disabled {
		view.State, view.Message = stateDynamicUnavailable, "OS metric group disabled."
		return view, nil
	}
	if family != nil {
		return s.finishFamilyReplay(ctx, view, family)
	}
	return s.finishReplay(ctx, view, named.Render())
}
