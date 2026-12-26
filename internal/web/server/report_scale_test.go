package server

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

func scaleReader(t *testing.T, g config.Graph, a, b *reportChart) *ReportReader {
	t.Helper()
	g.Name = "Plot"
	state := reportState{From: chartTime(0), To: chartTime(10), Compare: &reportPeriod{From: chartTime(20), To: chartTime(30)}}
	panel := reportPanel{Graph: g, reportEvidence: reportEvidence{Chart: a}, Compare: &reportEvidence{Chart: b}}
	raw, err := json.Marshal(map[string]any{"state": state, "panels": []reportPanel{panel}})
	if err != nil {
		t.Fatal(err)
	}
	reader, err := OpenReport(raw)
	if err != nil {
		t.Fatal(err)
	}
	return reader
}

func checkPairScale(t *testing.T, a, b, ticks, unit string) {
	t.Helper()
	gutter := regexp.MustCompile(`data-plot-left="[^"]+" data-plot-right="[^"]+"`)
	labels := regexp.MustCompile(`<text class="label label-y".*?</text>`)
	left, right := labels.FindAllString(a, -1), labels.FindAllString(b, -1)
	if !slices.Equal(left, right) || gutter.FindString(a) == "" || gutter.FindString(a) != gutter.FindString(b) {
		t.Errorf("inconsistent axes with gutters %s / %s and ticks %v / %v", gutter.FindString(a), gutter.FindString(b), left, right)
	}
	var values []string
	for _, tick := range left {
		_, suffix, _ := strings.Cut(tick, `data-value="`)
		value, _, _ := strings.Cut(suffix, `"`)
		values = append(values, value)
	}
	if strings.Join(values, " ") != ticks {
		t.Errorf("got ticks %v, want %s", values, ticks)
	}
	for _, body := range []string{a, b} {
		if unit != "" && !strings.Contains(body, `class="chart-unit" title="`+unit+`">`+unit+`</span>`) {
			t.Errorf("missing chart unit %q", unit)
		}
	}
}

func TestReportPairScale(t *testing.T) {
	one := config.MetricList{"m"}
	multi := config.MetricList{"wait.CPU", "wait.IO"}
	bytes := &config.Derived{AutoByteStep: 1024, Unit: "B"}
	duration := &config.Derived{AutoDurationUnit: time.Millisecond, Unit: "ms"}
	for _, tc := range []struct {
		name                        string
		graph                       config.Graph
		a, b                        []float64
		ticks, unit, valueA, valueB string
	}{
		{"signed line", config.Graph{Metric: one}, []float64{-800}, []float64{100}, "-1000 -500 0 500", "", "-800.00", "100.00"},
		{"adjacent columns", config.Graph{Metric: config.MetricList{"a", "b"}, ColumnChart: true}, []float64{4, 5}, []float64{39, 40}, "0 10 20 30 40 50", "", "4.00", "40.00"},
		{"stacked columns", config.Graph{Metric: multi, ColumnChart: true}, []float64{4, 5}, []float64{39, 41}, "0 20 40 60 80 100", "", "4.00", "41.00"},
		{"area and zero", config.Graph{Metric: multi, StackedArea: true}, []float64{0, 0}, []float64{0.04, 0.04}, "0 0.02 0.04 0.06 0.08 0.1", "", "0.00", "0.04"},
		{"automatic stack", config.Graph{Metric: multi, StackedArea: true, Derived: bytes}, []float64{512, 256}, []float64{768, 768}, "0 0.5 1 1.5 2", "KiB", "0.5", "0.75"},
		{"duration", config.Graph{Metric: one, Derived: duration}, []float64{30000}, []float64{90000}, "0.5 1 1.5 2", "min", "0.5", "1.5"},
		{"dynamic lines", config.Graph{Family: "wait", FamilyLines: true, Derived: bytes}, []float64{-4096, 512}, []float64{0, 1024}, "-4 -2 0 2", "KiB", "-4", "1"},
		{"dynamic columns", config.Graph{Family: "wait", ColumnChart: true}, []float64{1, 2}, []float64{23, 17}, "0 10 20 30 40 50", "", "1", "17"},
		{"dynamic area", config.Graph{Family: "wait", StackedArea: true, Derived: duration}, []float64{100, 150}, []float64{750, 750}, "0 0.5 1 1.5 2", "s", "0.1", "0.75"},
		{"OS memory", config.Graph{OS: true, Metric: config.MetricList{"memory.total"}}, []float64{1 << 19}, []float64{10 << 30}, "0 5 10 15", "GiB", "0.000488", "10"},
		{"OS interfaces", config.Graph{OS: true, Family: "network.traffic", FamilyLines: true}, []float64{512}, []float64{5 << 20}, "0 2 4 6", "MiB/s", "0.000488", "5"},
		{"empty A", config.Graph{Metric: multi, Derived: bytes}, nil, []float64{1024, 4096}, "1 2 3 4 5", "KiB", "", "4"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := tc.graph
			data := func(offset int, values []float64) *reportChart {
				stamp := chartTime(offset + 1)
				keys := g.Metric
				if g.Family != "" {
					keys = multi
				}
				if g.OS {
					return &reportChart{OS: []osmetrics.Sample{{Timestamp: stamp, Values: map[string]float64{keys[0]: values[0]}}}}
				}
				if g.Family != "" {
					capture := chart.NewFamilyCapture(g.Family, chart.Options{From: chartTime(offset), To: chartTime(offset + 10)})
					frame := dynamic.Snapshot{Timestamp: stamp, ValueType: dynamic.Gauge}
					for i, value := range values {
						frame.Observations = append(frame.Observations, dynamic.Observation{Key: keys[i], Value: value})
					}
					capture.Add(frame)
					history, _, err := capture.Finish(t.Context())
					if err != nil {
						t.Fatal(err)
					}
					return &reportChart{Family: history}
				}
				inputs := make(map[string][]agent.Point)
				for i, key := range keys {
					inputs[key] = nil
					if i < len(values) {
						inputs[key] = []agent.Point{{Timestamp: stamp, Value: values[i]}}
					}
				}
				return &reportChart{Inputs: inputs}
			}
			reader := scaleReader(t, g, data(0, tc.a), data(20, tc.b))
			a, b := reader.PanelPair("Plot", comparisonA, chartTime(10).Format(time.RFC3339Nano), "")
			checkPairScale(t, a, b, tc.ticks, tc.unit)
			for i, body := range []string{a, b} {
				want := []string{tc.valueA, tc.valueB}[i]
				if want == "" {
					if !strings.Contains(body, "No data") || strings.Contains(body, `class="hit"`) {
						t.Error("lost empty state or invented evidence")
					}
				} else if !regexp.MustCompile(`class="hit"[^>]*data-value="` + regexp.QuoteMeta(want) + `"`).MatchString(body) {
					t.Errorf("period %d missing value %q", i, want)
				}
			}
		})
	}
}

func TestReportPairScaleSelection(t *testing.T) {
	g := config.Graph{Metric: config.MetricList{"m", "other"}, ColumnChart: true,
		Derived: &config.Derived{AutoByteStep: 1024, Unit: "B"}, Thresholds: []config.Threshold{{Metric: "limit"}}}
	data := func(at int, value, threshold float64) *reportChart {
		return &reportChart{Inputs: map[string][]agent.Point{
			"m":     {{Timestamp: chartTime(at + 2), Value: value}, {Timestamp: chartTime(at + 8), Value: 1 << 20}},
			"other": {{Timestamp: chartTime(at + 2), Value: 1 << 30}},
		}, Gauges: map[string][]agent.Point{
			"limit": {{Timestamp: chartTime(at), Value: threshold}, {Timestamp: chartTime(at + 9), Value: 1 << 30}},
		}}
	}
	reader := scaleReader(t, g, data(0, 512, 1024), data(20, 2048, 8192))
	const query = "p.Plot.series=m&p.Plot.compact=1"
	a, b := reader.PanelPair("Plot", comparisonA, chartTime(10).Format(time.RFC3339Nano), query)
	checkPairScale(t, a, b, "0 500 1000 1500", "MiB")
	from, to := chartTime(1).Format(time.RFC3339Nano), chartTime(4).Format(time.RFC3339Nano)
	a, b = reader.PanelPair("Plot", from, to, query)
	checkPairScale(t, a, b, "0 2 4 6 8 10", "KiB")
	if !strings.Contains(a, `data-threshold-value="1"`) || !strings.Contains(b, `data-threshold-value="8"`) ||
		strings.Count(a+b, `class="threshold-line"`) != 2 || !strings.Contains(a, "current 0.5 KiB") || !strings.Contains(b, "current 2 KiB") {
		t.Error("threshold spans or statistics were lost or combined")
	}
	if single := reader.Panel("Plot", from, to, query); !strings.Contains(single, "current 512 B") {
		t.Error("comparison scale leaked into the single-period render")
	}
}
