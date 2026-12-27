package chart

import (
	"encoding/json"
	"maps"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
)

func rateHistory() []dynamic.Snapshot {
	a := func(v float64) dynamic.Observation { return dynamic.Observation{Key: "A", Value: v} }
	b := func(v float64) dynamic.Observation { return dynamic.Observation{Key: "B", Value: v} }
	return []dynamic.Snapshot{
		lineSnapshot(winFrom, dynamic.Counter, a(100), b(40)),
		lineSnapshot(winFrom.Add(5*time.Second), dynamic.Counter, b(40), a(125)),
		lineSnapshot(winFrom.Add(15*time.Second), dynamic.Counter, a(155)),
		lineSnapshot(winFrom.Add(20*time.Second), dynamic.Counter, b(80), a(4)),
		lineSnapshot(winFrom.Add(25*time.Second), dynamic.Counter, a(14), b(85)),
	}
}

func TestDynamicRatePairs(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		lines, columns, hideA bool
	}{
		{name: "area"},
		{name: "columns", columns: true},
		{name: "lines", lines: true},
		{name: "B only", lines: true, hideA: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := Options{From: winFrom, To: winFrom.Add(25 * time.Second), FamilyLines: tc.lines, Columns: tc.columns, Rate: true}
			view := RenderStacked("transactions", rateHistory(), func(key string) bool { return !tc.hideA || key == "B" }, opts)
			got := map[string]string{}
			for _, hit := range stackedClass(stackedNodes(t, view.Chart), "hit") {
				got[hit.attrs["data-series"]+hit.attrs["data-time"]] = hit.attrs["data-value"]
			}
			at := func(s int) string { return utcTimestamp(winFrom.Add(time.Duration(s) * time.Second)) }
			want := map[string]string{"B" + at(5): "0", "B" + at(25): "1"}
			if !tc.hideA {
				want["A"+at(5)], want["A"+at(15)], want["A"+at(25)] = "5", "3", "2"
			}
			if !maps.Equal(got, want) {
				t.Fatalf("rates %v, want %v", got, want)
			}
			if !tc.hideA {
				assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{
					{Key: "A", Latest: "2.00/s", Min: "min 2.00/s", Max: "max 5.00/s", Mean: "mean 3.33/s"},
					{Key: "B", Latest: "1.00/s", Min: "min 0.00/s", Max: "max 1.00/s", Mean: "mean 0.50/s"},
				})
			}
		})
	}
}

func TestDynamicRateBaselineOnly(t *testing.T) {
	view := RenderStacked("transactions", rateHistory()[:1], nil, Options{From: winFrom, To: winFrom.Add(time.Second), Rate: true})
	if view.Chart != "" || view.Message == "" {
		t.Fatal("baselines alone must yield a no-data panel")
	}
	assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{{Key: "A"}, {Key: "B"}})
}

func TestDynamicRateAreaGaps(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(6 * time.Second), Rate: true, AreaSmoothing: true}
	plot := NewDynamicPlot("transactions", nil, opts)
	for i, value := range []float64{100, 105, 110, 1, 4, 0, 0} {
		plot.Add(lineSnapshot(winFrom.Add(time.Duration(i)*time.Second), dynamic.Counter, dynamic.Observation{Key: "A", Value: value}))
	}
	view := plot.Render(t.Context())
	nodes := stackedNodes(t, view.Chart)
	if len(stackedClass(nodes, "stack-layer")) != 1 || len(stackedClass(nodes, "stack-mark")) != 1 || len(stackedClass(nodes, "stack-zero")) != 0 {
		t.Error("want one connected area, one isolated positive mark and no zero marks")
	}
	hits := stackedClass(nodes, "hit")
	if len(hits) != 4 || hits[2].attrs["data-value"] != "3" || hits[3].attrs["data-value"] != "0" {
		t.Errorf("only the four valid pairs should be inspectable: %v", hits)
	}
}

func TestDynamicRateDense(t *testing.T) {
	// The 4,000-second window gives two-second buckets. Only valid rates
	// of 5 and 0 belong to the first bucket. A decrease interrupts the line
	// before the valid reading at the start of the second bucket.
	opts := Options{From: winFrom, To: winFrom.Add(4000 * time.Second), Rate: true, FamilyLines: true, Panel: "tx"}
	plot := NewDynamicPlot("transactions", nil, opts)
	for i, value := range []float64{100, 102.5, 102.5, 0, 1} {
		plot.Add(lineSnapshot(winFrom.Add(time.Duration(i)*500*time.Millisecond), dynamic.Counter, dynamic.Observation{Key: "A", Value: value}))
	}
	for i := 3; i <= 3001; i++ {
		plot.Add(lineSnapshot(winFrom.Add(time.Duration(i)*time.Second), dynamic.Counter))
	}
	view := plot.Render(t.Context())
	nodes := stackedNodes(t, view.Chart)
	hits := stackedClass(nodes, "hit")
	if len(hits) != 2 || hits[0].attrs["data-value"] != "2.5" || hits[1].attrs["data-value"] != "2" {
		t.Fatalf("invalid bucket means: %v", hits)
	}
	if len(stackedClass(nodes, "line")) != 2 {
		t.Error("a decrease between adjacent bucket readings must split the line")
	}
	assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{
		{Key: "A", Min: "min 0.00/s", Max: "max 5.00/s", Mean: "mean 2.33/s"},
	})
	data, err := plot.ZoomSnapshot(t.Context(), strings.Repeat("a", 64))
	if data != nil || err != nil {
		t.Errorf("oversize coverage returned %d bytes, %v", len(data), err)
	}

	plot.opts.FamilyLines, plot.opts.AreaSmoothing = false, true
	base := rateAreaBase(t, plot.Render(t.Context()).Chart)
	if !base[0].RateReset || len(base[1].Gaps) != 1 || base[1].Gaps[0] != 0 {
		t.Fatalf("smoothing would join the first two means across a decrease: %+v", base[:2])
	}
}

type rateAreaRow struct {
	RateReset bool
	Gaps      []int
}

func rateAreaBase(t *testing.T, chart string) []rateAreaRow {
	t.Helper()
	metadata := stackedClass(stackedNodes(t, chart), "area-base")
	var rows []rateAreaRow
	if len(metadata) != 1 || json.Unmarshal([]byte(metadata[0].text), &rows) != nil || len(rows) < 2 {
		t.Fatal("missing area smoothing metadata")
	}
	return rows
}

func TestDynamicRateAreaResetWithPeer(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(25 * time.Second), Rate: true, AreaSmoothing: true}
	for _, hideA := range []bool{false, true} {
		plot := NewDynamicPlot("transactions", func(key string) bool { return !hideA || key != "A" }, opts)
		for i, value := range []float64{100, 125, 155, 4, 14} {
			at := winFrom.Add(time.Duration(i) * 5 * time.Second)
			if i == 2 {
				plot.AddReset(lineSnapshot(at, dynamic.Gauge, dynamic.Observation{Key: "A", Value: float64(at.Unix())}))
			}
			plot.Add(lineSnapshot(at, dynamic.Counter, dynamic.Observation{Key: "A", Value: value},
				dynamic.Observation{Key: "B", Value: float64(i)}))
		}
		base := rateAreaBase(t, plot.Render(t.Context()).Chart)
		for i, row := range base {
			if row.RateReset != (!hideA && (i == 2 || i == 3)) {
				t.Errorf("hideA=%v frame %d has unexpected reset metadata %+v", hideA, i, row)
			}
		}
	}
}

func TestDynamicRateDenseInteriorReset(t *testing.T) {
	// The middle two-second interval has valid rates both before and
	// after the decrease at 2.5s. Its mean must stay out of both neighbors.
	opts := Options{From: winFrom, To: winFrom.Add(4000 * time.Second), Rate: true, AreaSmoothing: true}
	plot := NewDynamicPlot("transactions", nil, opts)
	for i, value := range []float64{100, 100.5, 101, 101.5, 102, 1, 2, 3, 4} {
		plot.Add(lineSnapshot(winFrom.Add(time.Duration(i)*500*time.Millisecond), dynamic.Counter,
			dynamic.Observation{Key: "A", Value: value}, dynamic.Observation{Key: "B", Value: float64(i)}))
	}
	for i := 5; i <= 3001; i++ {
		plot.Add(lineSnapshot(winFrom.Add(time.Duration(i)*time.Second), dynamic.Counter))
	}
	base := rateAreaBase(t, plot.Render(t.Context()).Chart)
	for _, row := range base[1:3] {
		if len(row.Gaps) != 1 || row.Gaps[0] != 0 {
			t.Fatalf("smoothing must isolate only A's mixed interval: %+v", base[:3])
		}
	}
}

func TestDynamicRateIntervals(t *testing.T) {
	sample := func(offset time.Duration, v float64) dynamic.Snapshot {
		return lineSnapshot(winFrom.Add(offset), dynamic.Counter, dynamic.Observation{Key: "A", Value: v})
	}
	opts := Options{From: winFrom, To: winFrom.Add(3 * time.Second), Rate: true, FamilyLines: true}
	for _, tc := range []struct {
		name    string
		history []dynamic.Snapshot
		want    string
	}{
		{"empty frame", []dynamic.Snapshot{sample(0, 10), lineSnapshot(winFrom.Add(time.Second), dynamic.Counter), sample(2*time.Second, 30)}, ""},
		{"duplicate time and fractional elapsed", []dynamic.Snapshot{sample(0, 10), sample(0, 20), sample(1500*time.Millisecond, 23)}, "2"},
		{"decreasing time", []dynamic.Snapshot{sample(time.Second, 30), sample(0, 20)}, ""},
		{"non-finite rate", []dynamic.Snapshot{sample(0, 0), sample(time.Nanosecond, math.MaxFloat64)}, ""},
		{"small rate", []dynamic.Snapshot{sample(0, 0), sample(3*time.Second, 1)}, "0.3333333333333333"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := RenderStacked("transactions", tc.history, nil, opts)
			if tc.want == "" {
				if view.Chart != "" || !strings.Contains(view.Message, "No data") {
					t.Fatalf("expected no valid pairs, got %q and %d chart bytes", view.Message, len(view.Chart))
				}
				assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{{Key: "A"}})
				return
			}
			hits := stackedClass(stackedNodes(t, view.Chart), "hit")
			if len(hits) != 1 || hits[0].attrs["data-value"] != tc.want {
				t.Fatalf("want one rate of %s, got %v", tc.want, hits)
			}
		})
	}
}

func TestDynamicRateCoverage(t *testing.T) {
	history := rateHistory()
	history = append(history, lineSnapshot(winFrom.Add(26*time.Second), dynamic.Counter))
	for _, tc := range []struct {
		name       string
		rate       bool
		start, end int
		want       string
	}{
		{"with hidden A", true, 0, 6, "[[null,null],[5,0],[3],[null,null],[2,1],[]]"},
		{"clipped", true, 2, 5, "[[null],[null,null],[2,1]]"},
		{"empty", true, 0, 0, "[]"},
		{"recorded", false, 0, 6, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := Options{From: history[tc.start].Timestamp, To: winFrom.Add(26 * time.Second), Panel: "tx", Rate: tc.rate}
			plot := NewDynamicPlot("transactions", func(key string) bool { return key == "B" }, opts)
			for _, s := range history[:tc.end] {
				plot.Add(s)
			}
			data, err := plot.ZoomSnapshot(t.Context(), strings.Repeat("a", 64))
			if err != nil {
				t.Fatal(err)
			}
			var got struct {
				Snapshots []dynamic.Snapshot
				Rates     json.RawMessage
			}
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if string(got.Rates) != tc.want || len(got.Snapshots) != tc.end-tc.start {
				t.Fatalf("got rates %s with %d snapshots, want %s", got.Rates, len(got.Snapshots), tc.want)
			}
			if tc.end == 6 && (len(got.Snapshots[1].Observations) != 2 || got.Snapshots[1].Observations[0] != (dynamic.Observation{Key: "A", Value: 125}) || history[1].Observations[0].Key != "B") {
				t.Error("coverage needs sorted original counters without mutating inputs")
			}
		})
	}
}

func TestDynamicRateReset(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(10 * time.Second), Panel: "tx", Rate: true}
	plot := NewDynamicPlot("transactions", nil, opts)
	plot.Add(rateHistory()[0])
	epoch := float64(winFrom.Unix())
	reset := func(s int, key string, v float64) {
		plot.AddReset(lineSnapshot(winFrom.Add(time.Duration(s)*time.Second), dynamic.Gauge, dynamic.Observation{Key: key, Value: epoch + v}))
	}
	reset(0, "B", 1)
	reset(2, "A", 2)
	reset(3, "B", -1)
	reset(4, " B", 4)
	reset(5, "B", 0)
	plot.Add(lineSnapshot(winFrom.Add(5*time.Second), dynamic.Counter,
		dynamic.Observation{Key: "A", Value: 130}, dynamic.Observation{Key: "B", Value: 50}))
	view := plot.Render(t.Context())
	assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{
		{Key: "A"},
		{Key: "B", Latest: "2.00/s", Min: "min 2.00/s", Max: "max 2.00/s", Mean: "mean 2.00/s"},
	})
	reset(10, "B", 10.1)
	reset(10, "A", 2)
	plot.Add(lineSnapshot(opts.To, dynamic.Counter, dynamic.Observation{Key: "B", Value: 75}, dynamic.Observation{Key: "A", Value: 140}))
	view = plot.Render(t.Context())
	assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{
		{Key: "A", Latest: "2.00/s", Min: "min 2.00/s", Max: "max 2.00/s", Mean: "mean 2.00/s"},
		{Key: "B", Min: "min 2.00/s", Max: "max 2.00/s", Mean: "mean 2.00/s"},
	})
	data, err := plot.ZoomSnapshot(t.Context(), strings.Repeat("a", 64))
	if err != nil || !strings.Contains(string(data), `"rates":[[null,null],[null,2],[2,null]]`) {
		t.Errorf("reset evidence missing from coverage: %s, %v", data, err)
	}
}

func TestDynamicRateResetAcrossSecondBoundary(t *testing.T) {
	opts := Options{From: winFrom.Add(-time.Nanosecond), To: winFrom.Add(time.Second), Rate: true}
	plot := NewDynamicPlot("transactions", nil, opts)
	plot.Add(lineSnapshot(opts.From, dynamic.Counter, dynamic.Observation{Key: "A", Value: 100}))
	plot.AddReset(lineSnapshot(winFrom, dynamic.Gauge, dynamic.Observation{Key: "A", Value: float64(winFrom.Unix())}))
	plot.Add(lineSnapshot(opts.To, dynamic.Counter, dynamic.Observation{Key: "A", Value: 130}))
	if view := plot.Render(t.Context()); view.Chart != "" {
		t.Error("a reset one nanosecond after the baseline was ignored")
	}
}

func TestDynamicRateTypes(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"gauge", "counter"}, {"mixed", "mixed value types"}, {"reset", "gauge"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := Options{From: winFrom, To: winFrom.Add(20 * time.Second), Rate: true, Panel: "tx"}
			plot := NewDynamicPlot("transactions", nil, opts)
			for i, s := range rateHistory()[:3] {
				if tc.name == "gauge" || tc.name == "mixed" && i == 2 {
					s.ValueType = dynamic.Gauge
				}
				plot.Add(s)
			}
			if tc.name == "reset" {
				plot.AddReset(lineSnapshot(opts.To, dynamic.Counter))
			}
			view := plot.Render(t.Context())
			if view.Chart != "" || !strings.Contains(view.Message, tc.want) {
				t.Errorf("incompatible history needs %q and no readings, got %q, %s", tc.want, view.Message, view.Legend)
			}
			assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{{Key: "A"}, {Key: "B"}})
			data, err := plot.ZoomSnapshot(t.Context(), strings.Repeat("a", 64))
			if data != nil || err != nil {
				t.Errorf("incompatible history must disable local reuse, got %d bytes, %v", len(data), err)
			}
		})
	}
}
