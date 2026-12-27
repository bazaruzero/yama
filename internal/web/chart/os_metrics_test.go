package chart

import (
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/agent"
)

func TestOSDenseGapPosition(t *testing.T) {
	start := time.Unix(1800000000, 0)
	// The first two 50s buckets have readings at 0/10/20 and 90.
	// Break after the first bucket. The second joins the third at 100.
	opts := Options{Panel: "IO", From: start, To: start.Add(30 * time.Hour), FamilyLines: true, Sparse: true}
	plot := NewDynamicPlot("io.iops", nil, opts)
	for i := 0; i <= 10800; i++ {
		obs := []dynamic.Observation{{Key: "sda Read", Value: 2}}
		if i < 3 || i > 8 {
			obs = append(obs, dynamic.Observation{Key: "sda Write", Value: 3})
		}
		plot.Add(dynamic.Snapshot{Timestamp: start.Add(time.Duration(i) * 10 * time.Second), ValueType: dynamic.Gauge, Observations: obs})
	}
	svg := plot.Render(t.Context()).Chart
	runs := strings.Split(svg, `class="line" data-series="sda Write"`)
	if len(runs) != 3 || strings.Count(svg, `class="line" data-series="sda Read"`) != 1 {
		t.Fatal("expected two Write runs and an uninterrupted Read line")
	}
	first, _, _ := strings.Cut(runs[1], "/>")
	if !strings.Contains(first, " h0.01") {
		t.Error("first bucket should be isolated from the continuous run starting in bucket two")
	}
}

func TestOSSmallReadings(t *testing.T) {
	start := time.Unix(1800000000, 0)
	opts := Options{Panel: "CPU", From: start, To: start.Add(time.Minute), Sparse: true}
	lines := []Series{{Name: "cpu.irq", Points: []agent.Point{{Timestamp: start, Value: 0.001}}}}
	line := Render(lines, opts)
	opts.StackedArea = true
	stack := RenderMetricStack(lines, opts)
	opts.StackedArea, opts.FamilyLines = false, true
	plot := NewDynamicPlot("network.packets", nil, opts)
	plot.Add(dynamic.Snapshot{Timestamp: start, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "eth0 IN", Value: 0.001}}})
	for name, view := range map[string]View{"line": line, "stack": stack, "family": plot.Render(t.Context())} {
		if !strings.Contains(view.Chart, `data-value="0.001"`) || !strings.Contains(view.Legend, "mean 0.001<") {
			t.Errorf("%s lost positive reading in inspection or mean", name)
		}
	}
}

// A missing reading can share a display bucket with real samples.
func TestOSDenseGaps(t *testing.T) {
	start := time.Unix(1800000000, 0)
	opts := Options{Panel: "Latency", From: start, To: start.Add(time.Hour), FamilyLines: true, Sparse: true}
	plot := NewDynamicPlot("io.latency", nil, opts)
	for i := 0; i <= 3600; i++ {
		obs := []dynamic.Observation{{Key: "sda Read", Value: 1}}
		if i != 1800 {
			obs = append(obs, dynamic.Observation{Key: "sda Write", Value: 2})
		}
		plot.Add(dynamic.Snapshot{Timestamp: start.Add(time.Second * time.Duration(i)), ValueType: dynamic.Gauge, Observations: obs})
	}
	svg := plot.Render(t.Context()).Chart
	if !strings.Contains(svg, `data-resolution="interval"`) || strings.Count(svg, `class="line" data-series="sda Read"`) != 1 || strings.Count(svg, `class="line" data-series="sda Write"`) != 2 {
		t.Error("lost per-direction gap during reduction")
	}
}

func TestOSAxis(t *testing.T) {
	start := time.Unix(1800000000, 0)
	opts := Options{Panel: "Error rate", From: start, To: start.Add(time.Minute), FamilyLines: true, Sparse: true}
	plot := NewDynamicPlot("network.errors_drops", nil, opts)
	for i, v := range []float64{0, 0.2} {
		plot.Add(dynamic.Snapshot{Timestamp: start.Add(time.Second * time.Duration(i)), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "sda TX Drops", Value: v}}})
	}
	svg := plot.Render(t.Context()).Chart
	if strings.Contains(svg, "0.15000000000000002") || !strings.Contains(svg, `data-value="0.15"`) {
		t.Error("binary noise in fractional ticks")
	}
}
