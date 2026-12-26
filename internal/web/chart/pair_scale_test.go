package chart

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/config"
)

func TestReportPairScaleHiddenStatistics(t *testing.T) {
	var pair PairScale
	duration := &config.Derived{AutoDurationUnit: time.Millisecond, Unit: "ms"}
	render := func(offset int64, key string, value float64) View {
		start := time.Unix(offset, 0)
		opts := Options{From: start, To: start.Add(time.Second), FamilyLines: true, PairScale: &pair, Derived: duration}
		plot := NewDynamicPlot("duration", func(key string) bool { return key == "selected" }, opts)
		plot.Add(dynamic.Snapshot{Timestamp: start, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: key, Value: value}}})
		return plot.Render(t.Context())
	}
	render(0, "selected", 0.005)
	render(10, "hidden", math.MaxFloat64)
	pair.Resolve(1)
	a, b := render(0, "selected", 0.005), render(10, "hidden", math.MaxFloat64)
	if a.Unit != "ms" || !strings.Contains(a.Legend, "0.005 ms") || b.Chart != "" ||
		!strings.Contains(b.Legend, " ms") || strings.Contains(b.Legend, "Inf") {
		t.Fatalf("hidden statistics must stay finite in the common unit, got %q / %s", a.Unit, b.Legend)
	}
}
