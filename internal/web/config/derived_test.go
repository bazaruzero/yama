package config

import (
	"strings"
	"testing"
)

func TestDerivedGraphUnits(t *testing.T) {
	cfg, err := LoadGraphs(writeConfig(t, "graphs.yaml", `
graphs:
  - name: Rollback
    metric: tx.rollback
    ratio: {denominator: tx.total, mode: total, numerator_unit: tx, denominator_unit: tx}
    precision: 0
  - name: Cache
    family: hits
    chart: line
    identity_keys: true
    sum_members: true
    reset_family: resets
    ratio: {denominator: reads, mode: sum, numerator_unit: blocks, denominator_unit: blocks}
    unit: '%'
  - name: Storage
    metric: bytes
    change: {lookback: 2h, tolerance: 5m, per: 1h}
    convert: &gb {from: bytes, to: GB}
    precision: 6
  - name: Size
    family: sizes
    chart: line
    convert: *gb
  - name: IO
    metric: temp_bytes
    rate: true
    aggregate_only: true
    convert: {from: bytes, to: MB}
    unit: MB/s
    precision: 2
  - name: Signed
    metric: sessions
    change: {lookback: 1m}
    unit: sessions
  - name: Precision
    metric: pressure
    precision: 3
  - name: Legacy
    metric: old
    rate: true
    unit: calls/second
`))
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"%", "%", "GB/h", "GB", "MB/s", "sessions", "", "calls/second"} {
		if g := cfg.Graphs[i]; g.Unit != want {
			t.Errorf("%s unit=%q, want %q", g.Name, g.Unit, want)
		}
	}
}

func TestDerivedRateUnits(t *testing.T) {
	cfg, err := LoadGraphs(writeConfig(t, "graphs.yaml", `
graphs:
  - {name: Calls, metric: calls, rate: true, precision: 3, unit: calls}
  - {name: Short, metric: calls, rate: true, precision: 3, unit: calls/s}
  - {name: Full, family: calls, chart: line, rate: true, precision: 3, unit: calls/second}
  - {name: Legacy, metric: calls, rate: true, unit: calls}
`))
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"calls/s", "calls/s", "calls/second", "calls"} {
		g := cfg.Graphs[i]
		if g.Unit != want || g.Derived != nil && g.Derived.Unit != want {
			t.Errorf("%s unit=%q, want %q", g.Name, g.Unit, want)
		}
	}
}

func TestInvalidDerivedGraph(t *testing.T) {
	const ratio = "ratio: {denominator: y, mode: total, numerator_unit: tx, denominator_unit: tx}"
	for _, tc := range []struct{ fields, field string }{
		{"metric: x, ratio: null", "ratio"},
		{"metric: x, ratio: {denominator: y, mode: sum}", "unit"},
		{"metric: x, ratio: {denominator: ' ', mode: sum, numerator_unit: tx, denominator_unit: tx}", "denominator"},
		{"metric: x, ratio: {denominator: y, mode: sum, numerator_unit: 1, denominator_unit: 1}", "unit"},
		{"metric: x, ratio: {denominator: y, mode: sum, numerator_unit: tx, denominator_unit: bytes}", "unit"},
		{"metric: y, " + ratio, "denominator"},
		{"metric: x, " + strings.Replace(ratio, "total", "bad", 1), "mode"},
		{"metric: x, " + ratio + ", unit: MB", "unit"},
		{"metric: x, " + ratio + ", delta: true", "ratio"},
		{"metric: x, " + ratio + ", rate: true", "ratio"},
		{"metric: x, " + ratio + ", change: {lookback: 2h}", "ratio"},
		{"family: x, chart: line, " + ratio + ", reset_family: y", "reset_family"},
		{"metric: x, " + ratio + ", convert: {from: bytes, to: MB}", "ratio"},
		{"metric: x, change: {lookback: 2h}, rate: true", "change"},
		{"metric: x, change: {lookback: 0s}", "lookback"},
		{"metric: x, change: {lookback: 1h, tolerance: -1m}", "tolerance"},
		{"metric: x, change: {lookback: 1h, per: 0s}", "per"},
		{"metric: x, change: {lookback: 1h, by: s}", "change"},
		{"metric: x, change: {lookback: 2000000h, tolerance: 1000000h}", "tolerance"},
		{"metric: x, change: {lookback: 2h, per: 1h}, convert: {from: bytes, to: GB}, unit: GB/s", "unit"},
		{"metric: x, convert: {from: MB, to: GB}", "from"},
		{"metric: x, convert: {from: bytes, to: MiB}", "to"},
		{"metric: x, convert: {from: bytes, to: GB}, unit: MB", "unit"},
		{"metric: x, precision: '2'", "precision"},
		{"metric: x, precision: null", "precision"},
		{"metric: x, precision: -1", "precision"},
		{"metric: x, precision: 3, rate: true, unit: calls/h", "unit"},
		{"metric: x, precision: 7", "precision"},
		{"format: table, metric: x, precision: 2", "precision"},
		{"source: os, metric: x, precision: 2", "precision"},
		{"metric: [x,y], " + ratio, "ratio"},
		{"metric: x, column_chart: true, change: {lookback: 1h}", "change"},
		{"family: x, " + ratio, "ratio"},
	} {
		t.Run(tc.fields, func(t *testing.T) {
			_, err := LoadGraphs(writeConfig(t, "graphs.yaml", "graphs: [{name: Derived, "+tc.fields+"}]"))
			if err == nil || !strings.Contains(err.Error(), "graphs.yaml") || !strings.Contains(err.Error(), "Derived") || !strings.Contains(err.Error(), tc.field) {
				t.Errorf("want graph-specific error for %s, got %v", tc.field, err)
			}
		})
	}
}
