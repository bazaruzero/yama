package chart

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/config"
)

func TestReportChartScopedColors(t *testing.T) {
	start := time.Unix(1800000000, 0).UTC()
	opts := Options{From: start, To: start.Add(time.Minute), FamilyLines: true}
	live, offline := new(DynamicPalette), new(DynamicPalette)
	render := func(p *DynamicPalette, source string, keys ...string) View {
		plot := NewDynamicPlot("tables", nil, opts)
		var observations []dynamic.Observation
		for _, key := range keys {
			observations = append(observations, dynamic.Observation{Key: key, Value: 1})
		}
		plot.Add(dynamic.Snapshot{Timestamp: start, ValueType: dynamic.Gauge, Observations: observations})
		return plot.RenderWithPalette(t.Context(), p, source)
	}
	render(live, "here", "absent", "kept")
	render(live, "other", "kept", "elsewhere")
	want := render(live, "here", "kept")
	if fresh := render(nil, "", "kept"); fresh.Legend == want.Legend {
		t.Fatal("fixture needs a nondefault retained color")
	}
	colors := live.ReportColors("here", map[string]bool{"kept": true, "elsewhere": true})
	raw, err := json.Marshal(colors)
	if err != nil || strings.Contains(string(raw), "absent") || strings.Contains(string(raw), "elsewhere") {
		t.Fatal("retained unrelated names")
	}
	offline.LoadReportColors(colors)
	if got := render(offline, "", "kept"); got.Chart != want.Chart || got.Legend != want.Legend {
		t.Error("lost the source's color")
	}
}

func TestReportChartRankedCompanions(t *testing.T) {
	start := time.Unix(1800000000, 0).UTC()
	opts := Options{From: start, To: start.Add(time.Minute), FamilyLines: true, IdentityKeys: true, Derived: &config.Derived{Denominator: "all"}, Rank: &config.FamilyRank{Limit: 1, By: "max", Contains: "keep"}}
	capture := NewFamilyCapture("items", opts)
	live := NewDynamicPlot("items", nil, opts)
	for i := range 2 {
		at := start.Add(time.Duration(i) * time.Second)
		a := dynamic.Snapshot{Timestamp: at, ValueType: dynamic.Counter, Observations: []dynamic.Observation{{Key: "v1:a::keep", Value: float64(i)}, {Key: "v1:b::exclude", Value: 7654321}}}
		b := dynamic.Snapshot{Timestamp: at, ValueType: dynamic.Counter, Observations: []dynamic.Observation{{Key: "v1:a::other", Value: float64(i) * 5}, {Key: "v1:b::exclude", Value: 7654321}}}
		marker := dynamic.Snapshot{Timestamp: at, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "v1:b::exclude", Value: 7654321}}}
		capture.AddReset(marker)
		capture.AddRatio(&a, &b)
		live.AddReset(marker)
		live.AddRatio(&a, &b)
	}
	history, keys, err := capture.Finish(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(history)
	if err != nil || strings.Contains(string(raw), "exclude") || strings.Contains(string(raw), "7654321") || keys["v1:b::"] {
		t.Fatal("companion leaked excluded data")
	}
	replay := NewDynamicPlot("items", nil, opts)
	if err := history.Replay(t.Context(), replay); err != nil {
		t.Fatal(err)
	}
	if got, want := replay.Render(t.Context()), live.Render(t.Context()); got.Chart == "" || got != want {
		t.Error("lost the matching percentage")
	}
}
