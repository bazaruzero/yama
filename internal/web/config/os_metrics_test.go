package config

import (
	"strings"
	"testing"
)

func TestOSGraphs(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", `
graphs:
  - {name: CPU, source: os, metric: [cpu.user, cpu.system], chart: stacked_area, unit: "%"}
  - {name: DB, metric: cpu.user}
  - {name: Info, source: os, format: table, metric: [host.cpu, {name: host.kernel, display_name: Kernel}]}
  - {name: Memory, source: os, metric: [memory.total, swap.used], category: OS}
  - {name: IO, source: os, family: io.traffic}
  - {name: Network, source: os, family: network.packets, chart: line}
  - {name: Utilization, source: os, metric: [cpu.total, cpu.iowait], unit: "%"}
`)
	cfg, err := LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	graphs := cfg.Graphs
	if len(graphs) != 7 || !graphs[0].OS || graphs[1].OS || !graphs[0].StackedArea || !graphs[2].Table ||
		graphs[2].MetricLabels["host.kernel"] != "Kernel" || graphs[3].Category != "OS" || !graphs[4].FamilyLines ||
		!graphs[5].FamilyLines || graphs[6].StackedArea {
		t.Fatalf("lost graph settings: %+v", graphs)
	}
}

func TestOSGraphErrors(t *testing.T) {
	for _, tc := range []struct{ fields, field string }{
		{"source: null, metric: x", "source"},
		{"source: secret, metric: x", "source"},
		{"source: os, source: os, metric: cpu.user", "source"},
		{"source: os, metric: secret", "metric"},
		{"source: os, metric: [cpu.user, memory.utilization]", "metric"},
		{"source: os, metric: [memory.total, swap.in]", "metric"},
		{"source: os, metric: [load.cpu_count, cpu.nice]", "metric"},
		{"source: os, metric: host.os", "metric"},
		{"source: os, format: table, metric: [host.os, load.avg5]", "metric"},
		{"source: os, metric: swap.in, rate: true", "rate"},
		{"source: os, metric: io.latency", "metric"},
		{"source: os, metric: memory.free, column_chart: true", "column_chart"},
		{"source: os, metric: load.avg1, chart: stacked_area", "chart"},
		{"source: os, metric: [cpu.nice, cpu.total], chart: stacked_area", "chart"},
		{"source: os, metric: cpu.total, chart: stacked_area", "chart"},
		{"source: os, family: io.iops, chart: stacked_area", "chart"},
		{"source: os, family: network.packets, chart: stacked_bar", "chart"},
		{"source: os, family: cpu.user", "family"},
		{"source: os, family: io.utilization, unit: secret", "unit"},
		{"source: os, metric: memory.free, unit: secret", "unit"},
		{"source: os, metric: cpu.user, unknown_key: secret", "unknown_key"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs:\n  - {name: Panel, "+tc.fields+"}\n")
			_, err := LoadGraphs(path)
			if err == nil || !strings.Contains(err.Error(), "graphs.yaml") || !strings.Contains(err.Error(), tc.field) ||
				(!strings.Contains(err.Error(), "Panel") && !strings.Contains(err.Error(), "graph #1")) ||
				strings.Contains(err.Error(), "secret") {
				t.Errorf("want graph and %q without private values, got %v", tc.field, err)
			}
		})
	}
}
