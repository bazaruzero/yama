package server

import (
	"context"
	"errors"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

// Resolve settings only after the data has arrived. Give the renderer time
// to publish verified observations even if an optional history stalls.
func (s *Server) fetchThresholds(ctx context.Context, window chart.Options, graph config.Graph, sourceID string, budget *agent.GaugeBudget) *agent.SourceConflict {
	err := s.readThresholds(ctx, window, graph, sourceID, budget, false)
	conflict, _ := errors.AsType[*agent.SourceConflict](err)
	return conflict
}

func (s *Server) readThresholds(ctx context.Context, window chart.Options, graph config.Graph, sourceID string, budget *agent.GaugeBudget, report bool) error {
	if window.GaugeHistory == nil {
		return nil
	}
	deadline, _ := ctx.Deadline()
	ctx, cancel := context.WithTimeout(ctx, time.Until(deadline)*3/4)
	defer cancel()
	if graph.Family == "" && graph.Derived == nil {
		// Family and typed panels hold a history slot through rendering.
		select {
		case s.dynamicSlots <- struct{}{}:
			defer func() { <-s.dynamicSlots }()
		case <-ctx.Done():
			return nil
		}
	}

	for _, threshold := range window.Thresholds {
		if ctx.Err() != nil {
			break
		}
		name := threshold.Metric
		if _, tried := window.GaugeHistory[name]; name == "" || tried {
			continue
		}
		if budget.Exhausted() {
			if report {
				return agent.ErrDynamicRange
			}
			break
		}
		finish := s.observe(ctx, "history", graph.Name, name)
		points, err := s.client.SourceGaugeHistory(ctx, sourceID, name, window.From, window.To, budget)
		if report {
			err = chartReadError(err)
		}
		finish(err)
		if report {
			if fatal := optionalChartError(err); fatal != nil {
				return fatal
			}
		} else if conflict, ok := errors.AsType[*agent.SourceConflict](err); ok {
			return conflict
		}
		// Errors and empty histories yield no points. Remember both outcomes
		// to avoid duplicate reads for another label on the same metric.
		window.GaugeHistory[name] = points
	}
	return nil
}
