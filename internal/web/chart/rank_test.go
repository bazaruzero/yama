package chart

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/config"
)

func rankedKeys(t *testing.T, view View, want ...string) {
	t.Helper()
	var keys []string
	for _, chip := range stackedClass(stackedNodes(t, view.Legend), "legend-chip") {
		keys = append(keys, chip.attrs["data-series"])
	}
	if !slices.Equal(keys, want) {
		t.Errorf("legend keys %v, want %v (%s)", keys, want, view.Message)
	}
}

func rankReading(key string, value float64) dynamic.Observation {
	return dynamic.Observation{Key: key, Value: value}
}

func TestRankIdentityAndVisibility(t *testing.T) {
	opts := Options{From: winFrom, To: deltaTime(2), FamilyLines: true, IdentityKeys: true, Panel: "sizes",
		Rank: &config.FamilyRank{Limit: 3, By: "max", Contains: "<X&"}}
	history := []dynamic.Snapshot{
		lineSnapshot(winFrom, dynamic.Gauge, rankReading("v1:2:a:old", 4), rankReading("v1:1:a:<X&old", 100)),
		lineSnapshot(deltaTime(1), dynamic.Gauge, rankReading("v1:2:b:<X&a", 4), rankReading("v1:1:a:<x&", 200),
			rankReading("v1:2:a:<X&z", 0), rankReading("v1:9::<X&c", 7), rankReading("<X&legacy", -1)),
		lineSnapshot(deltaTime(2), dynamic.Gauge, rankReading("v1:2:a:", 1), rankReading("v1:3::<X&", 4)),
	}
	plot := NewDynamicPlot("sizes", func(key string) bool { return key != "v1:9::" }, opts)
	for _, row := range history {
		plot.Add(row)
	}
	view := plot.Render(t.Context())
	rankedKeys(t, view, "v1:9::", "v1:2:a:", "v1:2:b:")
	if !strings.Contains(view.Legend, "&lt;X&amp;z") || strings.Contains(view.Chart, "v1:9::") ||
		strings.Count(view.Chart, `class="hit"`) != 4 || !strings.Contains(view.Chart, `data-value="0"`) {
		t.Errorf("lost rename, generation, visibility or zero: %s", view.Legend)
	}
	id := strings.Repeat("a", 64)
	if data, err := plot.ZoomSnapshot(t.Context(), id); err != nil || data != nil {
		t.Error("ranked render offered local coverage")
	}
	if data, err := StackedZoomSnapshot("sizes", history, opts, id); err != nil || data != nil {
		t.Error("direct zoom encoding offered local coverage")
	}
	opts.Rank.Limit = 10
	rankedKeys(t, RenderStacked("sizes", history, nil, opts), "v1:9::", "v1:2:a:", "v1:2:b:", "v1:3::", "<X&legacy")
}

func TestRankDenseOriginalReadings(t *testing.T) {
	for _, by := range []string{"max", "mean"} {
		opts := Options{From: winFrom, To: deltaTime(4000), FamilyLines: true,
			Rank: &config.FamilyRank{Limit: 1, By: by}}
		plot := NewDynamicPlot("sizes", nil, opts)
		// One two-second bucket. A has the highest peak but mean 4,
		// below B's single 5. Empty frames give neither series a zero.
		plot.Add(lineSnapshot(winFrom, dynamic.Gauge, rankReading("A", 8)))
		plot.Add(lineSnapshot(deltaTime(1), dynamic.Gauge, rankReading("A", 0), rankReading("B", 5)))
		for i := 2; i <= 3000; i++ {
			plot.Add(lineSnapshot(deltaTime(i), dynamic.Gauge))
		}
		view := plot.Render(t.Context())
		key, value := "A", "4"
		if by == "mean" {
			key, value = "B", "5"
		}
		rankedKeys(t, view, key)
		hits := stackedClass(stackedNodes(t, view.Chart), "hit")
		if len(hits) != 1 || hits[0].attrs["data-value"] != value || strings.Contains(view.Legend, "legend-current") {
			t.Errorf("%s reduced before ranking or retained stale Current: %v", by, hits)
		}
	}
}

func TestRankSignedChangeAndPrecision(t *testing.T) {
	opts := Options{From: deltaTime(1), To: deltaTime(2), FamilyLines: true,
		Rank:    &config.FamilyRank{Limit: 1, By: "max"},
		Derived: &config.Derived{Lookback: time.Second, ByteDivisor: 1e6, Precision: new(1)}}
	history := []dynamic.Snapshot{
		lineSnapshot(winFrom, dynamic.Gauge, rankReading("a", 100e6), rankReading("b", 10e6)),
		lineSnapshot(deltaTime(1), dynamic.Gauge, rankReading("a", 98.98e6), rankReading("b", 8.99e6)),
		lineSnapshot(deltaTime(2), dynamic.Gauge, rankReading("new", 1e12)),
	}
	view := RenderStacked("sizes", history, nil, opts)
	rankedKeys(t, view, "b")
	if strings.Count(view.Chart, `data-value="-1.0"`) != 1 || strings.Contains(view.Legend, "legend-current") {
		t.Errorf("signed changes lost scale or gaps: %s", view.Legend)
	}
}

func TestRankAlignedPercentages(t *testing.T) {
	opts := Options{From: winFrom, To: deltaTime(3), FamilyLines: true,
		Rank: &config.FamilyRank{Limit: 1, By: "max"}, Derived: &config.Derived{Denominator: "total"}}
	plot := NewDynamicPlot("part", nil, opts)
	for i := range 4 {
		a := lineSnapshot(deltaTime(i), dynamic.Counter, rankReading("a", 10*float64(i)), rankReading("b", float64(i)))
		b := lineSnapshot(deltaTime(i), dynamic.Counter, rankReading("a", 100*float64(i)), rankReading("b", 2*float64(i)))
		if i == 2 {
			plot.AddRatio(nil, &b)
		} else {
			plot.AddRatio(&a, &b)
		}
	}
	view := plot.Render(t.Context())
	rankedKeys(t, view, "b")
	if strings.Count(view.Chart, `class="hit"`) != 1 || !strings.Contains(view.Chart, `data-value="50"`) || strings.Contains(view.Legend, "legend-current") {
		t.Errorf("unmatched ratio endpoints or wrong basis: %s", view.Legend)
	}
}

func TestRankResetsAndBaselines(t *testing.T) {
	for _, rate := range []bool{false, true} {
		opts := Options{From: winFrom, To: deltaTime(7), Rate: rate, Delta: !rate, AreaSmoothing: true,
			Rank: &config.FamilyRank{Limit: 1, By: "max"}}
		plot := NewDynamicPlot("tx", nil, opts)
		row := func(t int, a, b float64) {
			plot.Add(lineSnapshot(deltaTime(t), dynamic.Counter, rankReading("a", a), rankReading("b", b)))
		}
		row(0, 100, 5)
		plot.AddReset(lineSnapshot(deltaTime(1), dynamic.Gauge, rankReading("a", float64(deltaTime(1).Unix()))))
		row(1, 900, 8)
		row(5, 904, 8)
		row(6, 1, 10)
		plot.Add(lineSnapshot(deltaTime(7), dynamic.Counter, rankReading("new", 10000)))
		view := plot.Render(t.Context())
		key, count := "a", 1
		if rate {
			key, count = "b", 3
		}
		rankedKeys(t, view, key)
		base := rateAreaBase(t, view.Chart)
		if len(base) != 5 || base[1].RateReset == rate || base[3].RateReset == rate ||
			strings.Count(view.Chart, `class="hit"`) != count || strings.Contains(view.Legend, "legend-current") {
			t.Errorf("rate=%t wrong per-winner reset or timing: %v", rate, base)
		}
	}
}

func TestRankStackUsesOnlyVisibleWinners(t *testing.T) {
	opts := Options{From: winFrom, To: deltaTime(3), StackOrder: []string{"b", "a"},
		Rank: &config.FamilyRank{Limit: 2, By: "max"}}
	history := []dynamic.Snapshot{
		lineSnapshot(winFrom, dynamic.Gauge, rankReading("a", 3), rankReading("b", 4), rankReading("c", -1)),
		lineSnapshot(deltaTime(1), dynamic.Gauge, rankReading("c", -2)),
		lineSnapshot(deltaTime(2), dynamic.Gauge),
		lineSnapshot(deltaTime(3), dynamic.Gauge, rankReading("a", 2)),
	}
	view := RenderStacked("sizes", history, nil, opts)
	rankedKeys(t, view, "b", "a")
	hits := stackedClass(stackedNodes(t, view.Chart), "hit")
	if len(hits) != 4 || hits[0].attrs["data-series"] != "a" || hits[1].attrs["data-series"] != "b" ||
		hits[2].attrs["class"] != "hit empty-hit" || hits[2].attrs["data-time"] != utcTimestamp(deltaTime(2)) {
		t.Errorf("stack reordered layers, charged a losing negative or fabricated an empty snapshot: %v %s", hits, view.Message)
	}
	opts.Columns = true
	opts.Rank.Limit = 1
	huge := []dynamic.Snapshot{lineSnapshot(winFrom, dynamic.Gauge, rankReading("z", math.MaxFloat64), rankReading("a", math.MaxFloat64))}
	view = RenderStacked("sizes", huge, nil, opts)
	rankedKeys(t, view, "a")
	if view.Chart == "" {
		t.Errorf("included losing observation in stack total: %s", view.Message)
	}
}

func TestRankInputLimits(t *testing.T) {
	for _, budget := range []string{"frames", "candidates", "observations"} {
		t.Run(budget, func(t *testing.T) {
			opts := Options{From: winFrom, To: deltaTime(100000), Delta: true, FamilyLines: true,
				Rank: &config.FamilyRank{Limit: 1, By: "max"}}
			plot := NewDynamicPlot("counter", nil, opts)
			row := func(i int, members ...dynamic.Observation) {
				plot.Add(lineSnapshot(deltaTime(i), dynamic.Counter, members...))
			}
			row(0, rankReading("valid", 0))
			row(1, rankReading("valid", 1))
			switch budget {
			case "frames":
				for i := 2; i <= 100000; i++ {
					row(i)
				}
			case "candidates":
				for i := 2; i <= 48001; i++ {
					row(i, rankReading(fmt.Sprint(i), 0))
				}
			case "observations":
				for i := 2; i < 5002; i++ {
					members := make([]dynamic.Observation, 100)
					for j := range members {
						members[j] = rankReading(fmt.Sprint(j), float64(5002-i))
					}
					row(i, members...)
				}
			}
			view := plot.Render(t.Context())
			if view.Chart != "" || view.Legend != "" || !strings.Contains(view.Message, "shorter range") {
				t.Errorf("published a partial rank or missed %s budget: %s", budget, view.Message)
			}
		})
	}
}

func TestRankRejectsMixedAndInvalidHistory(t *testing.T) {
	opts := Options{From: winFrom, To: deltaTime(3), IdentityKeys: true, FamilyLines: true,
		Rank: &config.FamilyRank{Limit: 1, By: "max", Contains: "winner"}}
	for _, tc := range []struct {
		kind         dynamic.ValueType
		key, message string
	}{
		{dynamic.Counter, "other", "mixed value types"},
		{dynamic.Gauge, "v1:invalid", "identity"},
	} {
		view := RenderStacked("sizes", []dynamic.Snapshot{
			lineSnapshot(winFrom, dynamic.Gauge, rankReading("winner", 4)),
			lineSnapshot(deltaTime(1), tc.kind, rankReading(tc.key, 1)),
		}, nil, opts)
		if view.Chart != "" || !strings.Contains(view.Message, tc.message) || strings.Contains(view.Legend, tc.key) || strings.Contains(view.Legend, "legend-mean") {
			t.Errorf("invalid input hidden by ranking or loser exposed: %s %s", view.Message, view.Legend)
		}
	}
}

func TestRankInvalidInputsDoNotQualifyForThresholds(t *testing.T) {
	for _, tc := range []struct {
		kind           dynamic.ValueType
		rate           bool
		filter, notice string
	}{
		{dynamic.Counter, false, "missing", "mixed value types"},
		{dynamic.Counter, false, "", "mixed value types"},
		{dynamic.Gauge, true, "", "counter family"},
	} {
		opts := Options{From: winFrom, To: deltaTime(1), Rate: tc.rate,
			Rank: &config.FamilyRank{Limit: 1, By: "max", Contains: tc.filter}}
		plot := NewDynamicPlot("sizes", nil, opts)
		plot.Add(lineSnapshot(winFrom, dynamic.Gauge, rankReading("db", 1)))
		plot.Add(lineSnapshot(deltaTime(1), tc.kind, rankReading("db", 2)))
		view := plot.Render(t.Context())
		if plot.HasSelectedReadings() || view.Chart != "" || !strings.Contains(view.Message, tc.notice) {
			t.Errorf("invalid input qualified for thresholds or lost notice %q: %s", tc.notice, view.Message)
		}
	}
}

func TestRankLookbackIsOnlyBaseline(t *testing.T) {
	opts := Options{From: winFrom, To: deltaTime(1), FamilyLines: true, Rank: &config.FamilyRank{Limit: 1, By: "mean"},
		Derived: &config.Derived{Lookback: time.Second}}
	view := RenderStacked("sizes", []dynamic.Snapshot{
		lineSnapshot(deltaTime(-1), dynamic.Gauge, rankReading("before", 9)),
		lineSnapshot(winFrom, dynamic.Gauge),
	}, nil, opts)
	if !strings.Contains(view.Message, "No categories observed") || view.Legend != "" {
		t.Errorf("baseline leaked into empty selection: %s %s", view.Message, view.Legend)
	}
}

func TestRankCancellationDuringSelection(t *testing.T) {
	opts := Options{From: winFrom, To: deltaTime(1000), FamilyLines: true, Rank: &config.FamilyRank{Limit: 1, By: "mean"}}
	plot := NewDynamicPlot("sizes", nil, opts)
	for i := range 1000 {
		plot.Add(lineSnapshot(deltaTime(i), dynamic.Gauge, rankReading("a", float64(i))))
	}
	parent, cancel := context.WithCancel(t.Context())
	defer cancel()
	ctx := &cancelAfterRenderChecks{Context: parent, cancel: cancel, checks: 100}
	if got := plot.Render(ctx); got != (View{}) || parent.Err() == nil || plot.HasSelectedReadings() {
		t.Error("canceled selection published a partial result")
	}
}
