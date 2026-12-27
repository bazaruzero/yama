package config

import (
	"strings"
	"testing"
)

func TestRankedFamilyGraphs(t *testing.T) {
	_, err := LoadGraphs(writeConfig(t, "graphs.yaml", `
graphs:
  - {name: Sizes, family: sizes, chart: line, change: {lookback: 1h}, rank: {limit: 1, by: max, contains: ' X&<' }}
  - {name: Writes, family: writes, chart: stacked_bar, rate: true, rank: {limit: 256, by: mean}}
  - {name: Reads, family: reads, chart: stacked_area, sum_members: false, rank: {limit: 2, by: max}}
`))
	if err != nil {
		t.Fatal(err)
	}
}

func TestInvalidFamilyRanking(t *testing.T) {
	for _, fields := range []string{
		"metric: size, rank: {limit: 1, by: max}",
		"format: table, metric: size, rank: {limit: 1, by: max}",
		"source: os, family: size, rank: {limit: 1, by: max}",
		"family: size, sum_members: true, delta: true, rank: {limit: 1, by: max}",
		"family: size, rank: null",
		"family: size, rank: false",
		"family: size, rank: [max]",
		"family: size, rank: {by: max}",
		"family: size, rank: {limit: 1}",
		"family: size, rank: {limit: '1', by: max}",
		"family: size, rank: {limit: null, by: max}",
		"family: size, rank: {limit: 1.0, by: max}",
		"family: size, rank: {limit: 0, by: max}",
		"family: size, rank: {limit: 257, by: max}",
		"family: size, rank: {limit: 1, by: null}",
		"family: size, rank: {limit: 1, by: [max]}",
		"family: size, rank: {limit: 1, by: MAX}",
		"family: size, rank: {limit: 1, by: max, contains: null}",
		"family: size, rank: {limit: 1, by: max, contains: '  '}",
		"family: size, rank: {limit: 1, by: max, contains: 42}",
		"family: size, rank: {limit: 1, by: max, contains: secret, by: mean}",
		"family: size, rank: {limit: 1, by: max, unknown: secret}",
		"family: size, rank: {limit: 1, by: max, contains: secret}, rank: {}",
	} {
		t.Run(fields, func(t *testing.T) {
			_, err := LoadGraphs(writeConfig(t, "graphs.yaml", "graphs: [{name: Sizes, "+fields+"}]"))
			if err == nil || !strings.Contains(err.Error(), "graphs.yaml") || !strings.Contains(err.Error(), "rank") ||
				!(strings.Contains(err.Error(), "Sizes") || strings.Contains(err.Error(), "graph #1")) || strings.Contains(err.Error(), "secret") {
				t.Errorf("expected safe graph and rank context, got %v", err)
			}
		})
	}
}
