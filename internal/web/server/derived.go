package server

import (
	"context"
	"errors"
	"html/template"

	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
)

func (s *Server) fetchDerivedSeries(ctx context.Context, cancelSource context.CancelCauseFunc, view panelView, window chart.Options, series []chart.Series, sourceID string) panelView {
	// Keep selection controls on failure without exposing partial histories.
	if len(series) > 1 {
		view.Legend = template.HTML(chart.Legend(series))
	}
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
	read := func(name string) ([]agent.Point, error) {
		finish := s.observe(ctx, "history", g.Name, name)
		points, err := s.client.SourceNumericHistory(ctx, sourceID, name, window.InputFrom(), window.To, g.InputType())
		finish(err)
		return points, err
	}
	// All visible inputs share one slot and deadline.
	for i, input := range series {
		if input.Hidden {
			continue
		}
		if ctx.Err() != nil {
			return view
		}
		var err error
		series[i].Points, err = read(input.Name)
		if err == nil && g.Derived.Denominator != "" {
			series[i].Denominator, err = read(g.Derived.Denominator)
		}
		if err == nil {
			continue
		}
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
	return s.renderSeries(ctx, view, window, series, sourceID)
}
