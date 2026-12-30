package chart

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

func TestReplayBlocksLargeRank(t *testing.T) {
	opts := Options{From: winFrom, To: deltaTime(dynamic.MaxSnapshots + 1), FamilyLines: true, Rank: &config.FamilyRank{Limit: 1, By: "max"}}
	p := NewDynamicPlot("sizes", nil, opts)
	if err := p.ReplayBlocks(t.Context(), func(add func(*FamilyHistory) error) error {
		var piece FamilyHistory
		for i := 0; i <= dynamic.MaxSnapshots+1; i++ {
			s := lineSnapshot(deltaTime(i), dynamic.Gauge)
			if i == 0 {
				s.Observations = []dynamic.Observation{{Key: "early", Value: 11}}
			}
			if i == dynamic.MaxSnapshots+1 {
				s.Observations = []dynamic.Observation{{Key: "late", Value: 12}}
			}
			piece.Frames = append(piece.Frames, reportFrame{Sample: s})
			if len(piece.Frames) == 2048 {
				if err := add(&piece); err != nil {
					return err
				}
				piece.Frames = piece.Frames[:0]
			}
		}
		return add(&piece)
	}); err != nil {
		t.Fatal(err)
	}
	got := p.Render(t.Context())
	if got.Chart == "" || !strings.Contains(got.Legend, "late") || strings.Contains(got.Legend, "early") {
		t.Fatalf("ranked history lost its last observation: %v", got.Message)
	}
}

func TestReplayBlocksCompactedGaps(t *testing.T) {
	const n = 180001
	points := make([]agent.Point, n)
	for i := range points {
		v := float64(i % 317)
		if i > 4100 && i < 110001 {
			v = float64(n - i)
		}
		points[i] = agent.Point{Timestamp: deltaTime(i), Value: v}
	}
	for _, rate := range []bool{true, false} {
		opts := Options{From: winFrom, To: deltaTime(n - 1), Rate: rate, Delta: !rate}
		p := NewNamedReplay([]Series{{Name: "x"}}, opts)
		for block := range slices.Chunk(points, 2303) {
			p.Add([]Series{{Name: "x", Points: block}})
		}
		got, want := p.Render(), Render([]Series{{Name: "x", Points: points}}, opts)
		if got.Chart == "" || got != want {
			t.Fatalf("rate %t lost a gap, endpoint or coverage flag during compaction", rate)
		}
		s := p.series[0]
		if len(s.Points)+len(s.Breaks)+len(s.rejected) >= n {
			t.Fatalf("rate %t kept the entire history despite interval reduction", rate)
		}
	}
}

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
