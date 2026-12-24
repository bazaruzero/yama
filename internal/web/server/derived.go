package server

import (
	"context"
	"errors"

	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
)

func (s *Server) fetchDerivedSeries(ctx context.Context, cancelSource context.CancelCauseFunc, view panelView, window chart.Options, sourceID string) panelView {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.Agent.EffectiveTimeout())
	defer cancel()
	select {
	case s.dynamicSlots <- struct{}{}:
		defer func() { <-s.dynamicSlots }()
	case <-ctx.Done():
		view.State = stateDynamicNotice
		view.Message = "Metric history is busy. Try again shortly."
		return view
	}

	g := view.Graph
	name := g.Metric[0]
	series := chart.Series{Name: name, ColorHex: g.MetricColors[name]}
	read := func(name string) ([]agent.Point, error) {
		finish := s.observe(ctx, "history", g.Name, name)
		points, err := s.client.SourceNumericHistory(ctx, sourceID, name, window.InputFrom(), window.To, g.InputType())
		finish(err)
		return points, err
	}
	var err error
	series.Points, err = read(name)
	if err == nil && g.Derived.Denominator != "" {
		series.Denominator, err = read(g.Derived.Denominator)
	}
	if err != nil {
		if conflict, ok := errors.AsType[*agent.SourceConflict](err); ok {
			cancelSource(conflict)
		} else if errors.Is(err, agent.ErrNumericRange) {
			view.State = stateDynamicNotice
			view.Message = "Metric history exceeds the range limit. Select a shorter range."
		} else if errors.Is(err, agent.ErrNumericType) {
			view.State = stateDynamicNotice
			view.Message = "Incompatible metric type for this calculation"
		}
		return view
	}
	if conflict := s.fetchThresholds(ctx, window, g, sourceID, &agent.GaugeBudget{}); conflict != nil {
		cancelSource(conflict)
		return view
	}
	if ctx.Err() != nil {
		return view
	}
	return s.renderSeries(ctx, view, window, []chart.Series{series}, sourceID)
}
