package server

import (
	"context"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

// The comparison fixtures exercise the same capture as the
// block writer and compare the result with a fresh live panel.
func (s *Server) captureChart(ctx context.Context, g config.Graph, from, to time.Time, sourceID, hostID string) (*reportChart, error) {
	var result *reportChart
	metadata, err := s.walkReport(ctx, g, timeRange{from: from, to: to}, sourceID, agent.OSState{State: "enabled", HostID: hostID}, func(piece timeRange, e reportEvidence) error {
		d := e.Chart
		if result == nil {
			result = d
			return nil
		}
		for name, points := range d.Inputs {
			result.Inputs[name] = append(result.Inputs[name], points...)
		}
		for name, changes := range d.Changes {
			if result.Changes[name] == nil {
				result.Changes[name] = new(chart.GaugeChanges)
			}
			result.Changes[name].Values = append(result.Changes[name].Values, changes.Values...)
			result.Changes[name].Missing = append(result.Changes[name].Missing, changes.Missing...)
		}
		if d.Family != nil {
			result.Family.Frames = append(result.Family.Frames, d.Family.Frames...)
			result.Family.Totals = append(result.Family.Totals, d.Family.Totals...)
		}
		result.OS = append(result.OS, d.OS...)
		for name, points := range d.Gauges {
			for _, pt := range points {
				if !pt.Timestamp.Before(piece.from) {
					result.Gauges[name] = append(result.Gauges[name], pt)
				}
			}
		}
		for _, pt := range d.Omissions {
			if !pt.Timestamp.Before(piece.from) {
				result.Omissions = append(result.Omissions, pt)
			}
		}
		for _, pt := range d.Status {
			if !pt.At.Before(piece.from) {
				result.Status = append(result.Status, pt)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	result.keys, result.Colors = metadata.keys, metadata.Colors
	return result, nil
}

func (s *Server) captureTable(ctx context.Context, g config.Graph, from, to time.Time, sourceID, hostID string) (*reportTable, error) {
	result := &reportTable{From: from, To: to, Metrics: make(map[string]reportReadings)}
	_, err := s.walkReport(ctx, g, timeRange{from: from, to: to}, sourceID, agent.OSState{State: "enabled", HostID: hostID}, func(_ timeRange, e reportEvidence) error {
		result.Disabled = e.Table.Disabled
		for name, rows := range e.Table.Metrics {
			if _, ok := result.Metrics[name]; !ok {
				result.Metrics[name] = reportReadings{}
			}
			result.Metrics[name] = append(result.Metrics[name], rows...)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
