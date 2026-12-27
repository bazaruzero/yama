package config

import (
	"strings"
	"testing"
)

func TestFamilyAvailabilityBinding(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", "graphs: [{name: Sizes, family: sizes, status_metric: state}]")
	if cfg, err := LoadGraphs(path); err != nil || cfg.Graphs[0].StatusMetric != "state" {
		t.Fatalf("lost binding: %+v, error %v", cfg, err)
	}
	for _, fields := range []string{
		"family: sizes, status_metric: '  '",
		"family: sizes, status_metric: null",
		"family: sizes, status_metric: 42",
		"family: sizes, status_metric: [state]",
		"family: sizes, status_metric: sizes",
		"family: sizes, rate: true, reset_family: resets, status_metric: resets",
		"family: sizes, thresholds: [{metric: gauge}], status_metric: gauge",
		"family: hits, chart: line, ratio: {denominator: reads, mode: sum, numerator_unit: blocks, denominator_unit: blocks}, status_metric: reads",
		"metric: commits, status_metric: state",
		"format: table, metric: commits, status_metric: state",
		"source: os, family: sizes, status_metric: state",
	} {
		t.Run(fields, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs: [{name: Sizes, "+fields+"}]")
			_, err := LoadGraphs(path)
			if err == nil || !strings.Contains(err.Error(), "graphs.yaml") || !strings.Contains(err.Error(), "Sizes") || !strings.Contains(err.Error(), "status_metric") {
				t.Errorf("expected error identifying graph and field, got %v", err)
			}
		})
	}
}

func TestFamilyOmissionBinding(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", "graphs: [{name: Sizes, family: sizes, status_metric: state, omitted_metric: skipped}]")
	if _, err := LoadGraphs(path); err != nil {
		t.Fatal(err)
	}
	for _, fields := range []string{
		"family: sizes, omitted_metric: '  '",
		"family: sizes, omitted_metric: null",
		"family: sizes, omitted_metric: 42",
		"family: sizes, omitted_metric: [skipped]",
		"family: sizes, omitted_metric: sizes",
		"family: sizes, status_metric: skipped, omitted_metric: skipped",
		"family: sizes, rate: true, reset_family: resets, omitted_metric: resets",
		"family: sizes, thresholds: [{metric: skipped}], omitted_metric: skipped",
		"family: hits, chart: line, ratio: {denominator: reads, mode: sum, numerator_unit: blocks, denominator_unit: blocks}, omitted_metric: reads",
		"metric: commits, omitted_metric: skipped",
		"format: table, metric: commits, omitted_metric: skipped",
		"source: os, family: sizes, omitted_metric: skipped",
	} {
		t.Run(fields, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs: [{name: Sizes, "+fields+"}]")
			_, err := LoadGraphs(path)
			if err == nil || !strings.Contains(err.Error(), "graphs.yaml") || !strings.Contains(err.Error(), "Sizes") || !strings.Contains(err.Error(), "omitted_metric") {
				t.Errorf("expected error identifying graph and field, got %v", err)
			}
		})
	}
}
