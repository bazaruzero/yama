package chart

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

func thresholdOptions() Options {
	return Options{From: winFrom, To: winTo, Thresholds: []config.Threshold{
		{Value: 80, Label: `Warn <&"`, ColorHex: "#AB6800", LineStyle: "solid"},
		{Value: -2.5, ColorHex: "#6B7280", LineStyle: "dashed"},
	}}
}

func requireThresholdPlot(t *testing.T, markup string) {
	t.Helper()
	lines := regexp.MustCompile(`<g class="threshold-lines"[^>]*>(.*?)</g>`).FindStringSubmatch(markup)
	if len(lines) == 0 {
		t.Fatal("rendered plot has no threshold lines")
	}
	for _, want := range []string{
		`class="threshold-line"`, `x1="48" x2="788" y1="42.8" y2="42.8"`,
		`x1="48" x2="788" y1="161.6" y2="161.6"`,
		`stroke="#AB6800"`, `stroke="#6B7280"`, `stroke-dasharray="7 5"`,
		`pointer-events="none"`, `tabindex="0"`,
		`data-threshold-caption="Warn &lt;&amp;&#34; · 80"`,
		`aria-label="Warn &lt;&amp;&#34; · 80"`, `aria-label="-2.5"`,
	} {
		if !strings.Contains(lines[1], want) {
			t.Errorf("threshold group lacks %s: %s", want, lines[1])
		}
	}
	for _, tick := range []string{`data-value="-50"`, `data-value="0"`, `data-value="50"`, `data-value="100"`} {
		if !strings.Contains(markup, tick) {
			t.Errorf("rounded axis lacks tick %s", tick)
		}
	}
}

func TestThresholdsShareAxisWithoutChangingNamedSummaries(t *testing.T) {
	opts := thresholdOptions()
	series := []Series{{Name: "total", Points: []agent.Point{
		{Timestamp: winFrom, Value: 36},
		{Timestamp: winTo, Value: 42},
	}}}
	for _, columns := range []bool{false, true} {
		opts.Columns = columns
		markup := renderMarkup(series, opts)
		requireThresholdPlot(t, markup)
		if columns {
			bar := regexp.MustCompile(`<rect class="metric-bar"[^>]+ y="([^"]+)"[^>]+ height="([^"]+)"`).FindStringSubmatch(markup)
			if len(bar) == 0 {
				t.Fatal("positive column is missing")
			}
			y, _ := strconv.ParseFloat(bar[1], 64)
			height, _ := strconv.ParseFloat(bar[2], 64)
			if math.Abs(y+height-158) > 0.01 {
				t.Errorf("positive column ends at %g, want zero baseline at 158", y+height)
			}
		}
		for _, want := range []string{"current 42", "min 36", "max 42", "mean 39.00"} {
			if !strings.Contains(markup, want) {
				t.Errorf("legend lacks %q", want)
			}
		}
		if strings.Count(markup, `class="legend-chip"`) != 1 {
			t.Error("legend must contain only the measured series")
		}
	}
}

func TestThresholdScaleIncludesStackTotal(t *testing.T) {
	opts := thresholdOptions()
	samples := []dynamic.Snapshot{{Timestamp: winFrom, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{
		{Key: "CPU", Value: 40}, {Key: "IO", Value: 55},
	}}}
	// 95 of measured stack height lifts the rounded upper bound to 150.
	for _, columns := range []bool{false, true} {
		opts.Columns = columns
		view := RenderStacked("wait_activity", samples, nil, opts)
		if !strings.Contains(view.Chart, `data-value="150"`) ||
			!strings.Contains(view.Chart, `y1="89.6" y2="89.6"`) {
			t.Errorf("stack total and thresholds must share the rounded [-50, 150] axis (columns=%t)", columns)
		}
	}
	opts.Columns = true
	view := RenderMetricStack([]Series{
		{Name: "CPU", Points: []agent.Point{{Timestamp: winFrom, Value: 40}}},
		{Name: "IO", Points: []agent.Point{{Timestamp: winFrom, Value: 55}}},
	}, opts)
	if !strings.Contains(view.Chart, `data-value="150"`) ||
		!strings.Contains(view.Chart, `y1="89.6" y2="89.6"`) {
		t.Error("named stack total and thresholds must share the rounded [-50, 150] axis")
	}
}

func TestThresholdsRequireObservationsButAcceptRecordedZero(t *testing.T) {
	opts := thresholdOptions()
	series := []Series{{Name: "total", Points: []agent.Point{{Timestamp: winFrom, Value: 0}}}}
	requireThresholdPlot(t, renderMarkup(series, opts))
	opts.From = winFrom.Add(time.Second)
	if got := renderMarkup(series, opts); got != "" {
		t.Error("thresholds produced a chart for an empty time window")
	}
}

func TestUnverifiedSampledThreshold(t *testing.T) {
	series := []Series{{Name: "db", Points: []agent.Point{{Timestamp: winFrom, Value: 42}}}}
	opts := Options{From: winFrom, To: winTo}
	plain := Render(series, opts)
	opts.Thresholds = []config.Threshold{{Metric: "missing"}}
	if Render(series, opts) != plain {
		t.Error("an absent reference changed the chart or legend")
	}
}

func TestSampledThresholdSteps(t *testing.T) {
	middle := winFrom.Add(30 * time.Minute)
	opts := Options{From: winFrom, To: winTo, Thresholds: []config.Threshold{
		{Metric: "freeze", Label: "Freeze", ColorHex: "#AB6800", LineStyle: "solid"},
		{Metric: "late", Label: "Late", ColorHex: "#666666", LineStyle: "dashed"},
		{Value: 100, Label: "Limit"},
	}, GaugeHistory: map[string][]agent.Point{
		"freeze": {{Timestamp: winFrom, Value: 20}, {Timestamp: middle, Value: 80}, {Timestamp: winTo, Value: 80}},
		"late":   {{Timestamp: middle, Value: 0}},
	}}
	series := []Series{{Name: "db", Points: []agent.Point{{Timestamp: winFrom, Value: 42}}}}
	rows := []dynamic.Snapshot{{Timestamp: winFrom, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "db", Value: 42}}}}
	views := []View{Render(series, opts), RenderStacked("ages", rows, nil, opts)}
	opts.FamilyLines = true
	views = append(views, RenderStacked("ages", rows, nil, opts))
	for i, view := range views {
		lines := regexp.MustCompile(`<line class="threshold-(line|step)"[^>]*>`).FindAllString(view.Chart, -1)
		// The observed 42 and all effective references share the [0,150] axis.
		want := []string{
			`x1="48" x2="418" y1="201.2" y2="201.2"`,
			`x1="418" x2="418" y1="201.2" y2="114.8"`,
			`x1="418" x2="788" y1="114.8" y2="114.8"`,
			`x1="418" x2="788" y1="230" y2="230"`,
			`x1="48" x2="788" y1="86" y2="86"`,
		}
		if len(lines) != len(want) {
			t.Fatalf("view %d: got %d marks, want 4 spans and one step", i, len(lines))
		}
		for j, attrs := range want {
			if !strings.Contains(lines[j], attrs) {
				t.Errorf("view %d: %s lacks %s", i, lines[j], attrs)
			}
		}
		if !strings.Contains(lines[3], `data-threshold-caption="Late · 0"`) || !strings.Contains(lines[3], `stroke-dasharray=`) || strings.Contains(view.Legend, "Freeze") {
			t.Errorf("view %d lost zero or style, or exposed a setting as a member", i)
		}
	}
}

func TestThresholdScaleUsesActualZeroStackBounds(t *testing.T) {
	for _, tc := range []struct {
		name       string
		level      float64
		axisTop    string
		thresholdY string
	}{
		{"positive threshold", .001, "0.0015", "86"},
		{"negative threshold", -.001, "0.0005", "230"},
		{"zero threshold", 0, "1.5", "230"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := Options{From: winFrom, To: winTo, Thresholds: []config.Threshold{{Value: tc.level}}}
			samples := []dynamic.Snapshot{{Timestamp: winFrom, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{
				{Key: "CPU", Value: 0},
			}}}
			stack := []Series{
				{Name: "CPU", Points: []agent.Point{{Timestamp: winFrom, Value: 0}}},
				{Name: "IO", Points: []agent.Point{{Timestamp: winFrom, Value: 0}}},
			}
			area := RenderStacked("wait_activity", samples, nil, opts)
			opts.Columns = true
			for _, chart := range []View{area, RenderStacked("wait_activity", samples, nil, opts), RenderMetricStack(stack, opts)} {
				if !strings.Contains(chart.Chart, `data-value="`+tc.axisTop+`"`) {
					t.Errorf("zero-only stack axis lacks the upper tick %s", tc.axisTop)
				}
				line := regexp.MustCompile(`<line class="threshold-line"[^>]*>`).FindString(chart.Chart)
				if !strings.Contains(line, `y1="`+tc.thresholdY+`" y2="`+tc.thresholdY+`"`) {
					t.Errorf("threshold position = %s, want y=%s", line, tc.thresholdY)
				}
			}
		})
	}
}
