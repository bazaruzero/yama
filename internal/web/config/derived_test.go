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

func TestAutoByteUnits(t *testing.T) {
	cfg, err := LoadGraphs(writeConfig(t, "graphs.yaml", `
graphs:
  - {name: Size, metric: size, convert: &iec {from: bytes, to: auto_iec}}
  - {name: Throughput, metric: written, rate: true, convert: &si {from: bytes, to: auto_si}}
  - {name: Growth, family: sizes, chart: line, change: {lookback: 2h, per: 1h}, convert: *si, precision: 0}
  - {name: Activity, family: writes, chart: line, delta: true, convert: *iec, precision: 6}
  - {name: Total, family: writes, chart: line, sum_members: true, rate: true, convert: *iec}
`))
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []struct {
		unit string
		step int
	}{{"B", 1024}, {"B/s", 1000}, {"B/h", 1000}, {"B", 1024}, {"B/s", 1024}} {
		g := cfg.Graphs[i]
		if g.Unit != want.unit || g.Derived == nil || g.Derived.Unit != want.unit || g.Derived.AutoByteStep != want.step {
			t.Errorf("%s unit=%q derived=%+v, want %+v", g.Name, g.Unit, g.Derived, want)
		}
	}
}

func TestAutoDurationUnits(t *testing.T) {
	cfg, err := LoadGraphs(writeConfig(t, "graphs.yaml", `
graphs:
  - {name: Wait, metric: wait, convert: {from: nanoseconds, to: auto_duration}}
  - {name: IO, family: io, chart: line, delta: true, convert: {from: microseconds, to: auto_duration}}
  - {name: Checkpoint, metric: write, rate: true, convert: {from: milliseconds, to: auto_duration}}
  - {name: Time, metric: elapsed, rate: true, convert: &seconds {from: seconds, to: auto_duration}}
  - {name: Drift, family: waits, chart: line, change: {lookback: 1h, per: 30s}, convert: *seconds}
`))
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"ns", "µs", "ms/s", "s/s", "s/30s"} {
		g := cfg.Graphs[i]
		if g.Unit != want || g.Derived == nil || g.Derived.Unit != want {
			t.Errorf("%s unit=%q derived=%+v, want %s", g.Name, g.Unit, g.Derived, want)
		}
	}
}

func TestAutomaticChartForms(t *testing.T) {
	for _, fields := range []string{
		"metric: [a, b], convert: {from: bytes, to: auto_iec}",
		"metric: a, column_chart: true, convert: {from: bytes, to: auto_si}",
		"metric: [a, b], column_chart: true, convert: {from: bytes, to: auto_iec}",
		"metric: [io.a, io.b], column_chart: true, rate: true, convert: {from: seconds, to: auto_duration}",
		"metric: [a, b], chart: stacked_area, change: {lookback: 1m}, convert: {from: milliseconds, to: auto_duration}",
		"family: sizes, convert: {from: bytes, to: auto_iec}, precision: 0",
		"family: io, chart: stacked_bar, delta: true, convert: {from: bytes, to: auto_si}",
	} {
		cfg, err := LoadGraphs(writeConfig(t, "graphs.yaml", "graphs: [{name: Comparison, "+fields+"}]"))
		if err != nil || cfg.Graphs[0].Derived == nil {
			t.Errorf("%s: expected automatic chart, got %v", fields, err)
		}
	}
}

func TestInvalidDerivedGraph(t *testing.T) {
	const ratio = "ratio: {denominator: y, mode: total, numerator_unit: tx, denominator_unit: tx}"
	const auto = "convert: {from: bytes, to: auto_si}"
	const duration = "convert: {from: milliseconds, to: auto_duration}"
	for _, tc := range []struct{ fields, field string }{
		{"metric: x, " + duration + ", unit: ms", "unit"},
		{"metric: x, " + duration + ", unit: ''", "unit"},
		{"metric: x, convert: {from: bytes, to: auto_duration}", "convert.from"},
		{"metric: x, convert: {from: ms, to: auto_duration}", "convert.from"},
		{"metric: x, convert: {from: seconds, to: auto_si}", "convert.from"},
		{"metric: x, convert: {to: auto_duration}", "convert.from"},
		{"metric: x, convert: {from: milliseconds}", "convert.to"},
		{"metric: x, convert: {from: milliseconds, to: unknown}", "convert.to"},
		{"metric: x, " + duration + ", " + ratio, "ratio"},
		{"metric: x, " + duration + ", precision: 7", "precision"},
		{"metric: [x,y], " + duration + ", unit: ''", "unit"},
		{"metric: x, format: table, " + duration, "convert"},
		{"metric: x, source: os, " + duration, "convert"},
		{"metric: x, column_chart: true, " + duration + ", precision: 7", "precision"},
		{"family: x, " + duration + ", " + ratio, "ratio"},
		{"metric: x, " + auto + ", unit: B", "unit"},
		{"family: x, chart: line, " + auto + ", unit: ''", "unit"},
		{"metric: x, convert: {from: MB, to: auto_iec}", "convert.from"},
		{"metric: x, convert: {from: bytes, to: auto}", "convert.to"},
		{"metric: x, " + auto + ", " + ratio, "ratio"},
		{"metric: x, " + auto + ", precision: 7", "precision"},
		{"metric: [x,y], convert: {from: bytes, to: MB}", "convert"},
		{"metric: [x,' '], " + auto, "metric"},
		{"metric: [x,y], chart: stacked_area, " + auto + ", unit: B", "unit"},
		{"metric: x, format: table, " + auto, "convert"},
		{"metric: x, source: os, " + auto, "convert"},
		{"metric: x, column_chart: true, precision: 2", "precision"},
		{"family: x, convert: {from: bytes, to: GB}", "convert"},
		{"family: x, precision: 1", "precision"},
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
