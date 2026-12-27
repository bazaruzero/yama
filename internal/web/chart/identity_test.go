package chart

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
)

func TestIdentityKeysRenameAndReplacement(t *testing.T) {
	const label = `db:<new> & "east"`
	history := []dynamic.Snapshot{
		lineSnapshot(winFrom, dynamic.Counter, dynamic.Observation{Key: "v1:7:a:old", Value: 100}),
		lineSnapshot(deltaTime(5), dynamic.Counter, dynamic.Observation{Key: "v1:7:a:" + label, Value: 130}),
		lineSnapshot(deltaTime(10), dynamic.Counter, dynamic.Observation{Key: "v1:7:a:", Value: 140}),
		lineSnapshot(deltaTime(15), dynamic.Counter, dynamic.Observation{Key: "v1:8:a:" + label, Value: 700}),
		lineSnapshot(deltaTime(20), dynamic.Counter, dynamic.Observation{Key: "v1:8:b:" + label, Value: 800}),
		lineSnapshot(deltaTime(25), dynamic.Counter, dynamic.Observation{Key: label, Value: 900}),
	}
	opts := Options{From: winFrom, To: deltaTime(25), FamilyLines: true, Rate: true, IdentityKeys: true}
	view := RenderStacked("tx", history, nil, opts)
	hits := stackedClass(stackedNodes(t, view.Chart), "hit")
	if len(hits) != 2 || hits[0].attrs["data-value"] != "6" || hits[1].attrs["data-value"] != "2" {
		t.Fatalf("only renamed observations may continue: %v", hits)
	}
	for _, hit := range hits {
		if hit.attrs["data-series"] != "v1:7:a:" || !strings.HasPrefix(hit.attrs["aria-label"], label+" ") {
			t.Errorf("wrong identity or label: %v", hit.attrs)
		}
	}
	names := stackedClass(stackedNodes(t, view.Legend), "legend-name")
	if len(names) != 4 {
		t.Fatalf("want four identities, got %s", view.Legend)
	}
	for _, name := range names {
		if name.text != label {
			t.Fatalf("unexpected label %q", name.text)
		}
	}
	opts.Rate = false
	filter := func(key string) bool { return key == "v1:7:a:" }
	if got := stackedClass(stackedNodes(t, RenderStacked("tx", history, filter, opts).Chart), "hit"); len(got) != 3 {
		t.Errorf("raw identity selection lost a rename or included a replacement: %v", got)
	}
	opts.IdentityKeys = false
	if got := RenderStacked("tx", history, nil, opts); len(stackedClass(stackedNodes(t, got.Legend), "legend-name")) != 6 {
		t.Errorf("plain keys changed by default: %s", got.Legend)
	}
}

func TestIdentityKeysInvalidFrames(t *testing.T) {
	for _, invalid := range [][]dynamic.Observation{
		{{Key: "v1::a:private"}}, {{Key: "v1:7:private"}},
		{{Key: "v1:7::private"}, {Key: "v1:7::alias"}},
	} {
		for _, reset := range []bool{false, true} {
			opts := Options{From: winFrom, To: deltaTime(25), Rate: true, IdentityKeys: true, Panel: "tx"}
			plot := NewDynamicPlot("tx", nil, opts)
			if reset {
				plot.AddReset(lineSnapshot(winFrom, dynamic.Gauge, invalid...))
			} else {
				plot.Add(lineSnapshot(winFrom, dynamic.Counter, invalid...))
			}
			plot.Add(rateHistory()[1])
			plot.Add(rateHistory()[2])
			got := plot.Render(t.Context())
			if got.Chart != "" || got.Legend != "" || !strings.Contains(got.Message, "identity") || strings.Contains(got.Message, "private") {
				t.Errorf("invalid frame (reset=%t) published data or an unsafe message: %s", reset, got.Message)
			}
			if coverage, err := plot.ZoomSnapshot(t.Context(), strings.Repeat("a", 64)); err != nil || coverage != nil {
				t.Errorf("invalid identity published coverage (%d bytes), err %v", len(coverage), err)
			}
		}
	}
}

func TestSumMembersCompatibleIntervals(t *testing.T) {
	for _, rate := range []bool{false, true} {
		opts := Options{From: winFrom, To: deltaTime(25), Rate: rate, Delta: !rate,
			Columns: !rate, IdentityKeys: true, SumMembers: true, Panel: "tx"}
		plot := NewDynamicPlot("tx", nil, opts)
		a := dynamic.Observation{Key: "v1:1::A", Value: 100}
		b := dynamic.Observation{Key: "v1:2::B", Value: 40}
		plot.Add(lineSnapshot(winFrom, dynamic.Counter, b, a))
		plot.AddReset(lineSnapshot(deltaTime(5), dynamic.Gauge, dynamic.Observation{Key: "v1:1::alias", Value: float64(deltaTime(2).Unix())}))
		a.Key, a.Value, b.Value = "v1:1::renamed", 130, 42
		plot.Add(lineSnapshot(deltaTime(5), dynamic.Counter, a, b))
		plot.Add(lineSnapshot(deltaTime(10), dynamic.Counter, b))
		b.Value = 47
		plot.Add(lineSnapshot(deltaTime(15), dynamic.Counter, b, a))
		b.Value, a.Value = 50, 140
		plot.Add(lineSnapshot(deltaTime(20), dynamic.Counter, b, a))
		plot.Add(lineSnapshot(deltaTime(25), dynamic.Counter))
		view := plot.Render(t.Context())
		hits := stackedClass(stackedNodes(t, view.Chart), "hit")
		if len(hits) > 0 && hits[len(hits)-1].attrs["class"] == "hit empty-hit" {
			// A successful empty area frame allows inspection without a value.
			hits = hits[:len(hits)-1]
		}
		want := []string{"2", "0", "5", "13"}
		if rate {
			want = []string{"0.4", "0", "1", "2.6"}
		}
		if len(hits) != len(want) || strings.Contains(view.Legend, "legend-current") {
			t.Fatalf("wrong number of totals or stale current (rate=%t): %v %s", rate, hits, view.Legend)
		}
		for i, hit := range hits {
			attrs := hit.attrs
			if attrs["data-series"] != "Total" || attrs["data-time"] != utcTimestamp(deltaTime((i+1)*5)) ||
				attrs["data-value"] != want[i] || (attrs["data-partial"] == "true") != (i < 3) ||
				strings.Contains(attrs["aria-label"], "partial") != (i < 3) {
				t.Errorf("wrong total or coverage: %v", attrs)
			}
		}
		coverage, err := plot.ZoomSnapshot(t.Context(), strings.Repeat("b", 64))
		var data stackedCoverage
		if err != nil || json.Unmarshal(coverage, &data) != nil || len(data.Snapshots) != 6 ||
			len(data.Snapshots[1].Observations) != 2 || data.Snapshots[1].Observations[0].Key != a.Key || len(data.CategoryColors) != 1 {
			t.Fatalf("zoom lost original observations or total: %s, err %v", coverage, err)
		}
		pairs := data.Deltas
		if rate {
			pairs = data.Rates
		}
		if len(pairs) != 6 || pairs[1][0] != nil || pairs[1][1] == nil {
			t.Errorf("reset evidence was lost in zoom coverage: %s", coverage)
		}
	}
}

func TestSumMembersOverflow(t *testing.T) {
	row := func(second int, value float64) dynamic.Snapshot {
		return lineSnapshot(deltaTime(second), dynamic.Counter, dynamic.Observation{Key: "A", Value: value},
			dynamic.Observation{Key: "B", Value: value})
	}
	for _, rate := range []bool{false, true} {
		opts := Options{From: winFrom, To: deltaTime(2), Rate: rate, Delta: !rate, FamilyLines: rate, SumMembers: true}
		view := RenderStacked("tx", []dynamic.Snapshot{row(0, 0), row(1, math.MaxFloat64)}, nil, opts)
		if view.Chart != "" || !strings.Contains(view.Message, "non-finite") || strings.Contains(view.Legend, "legend-current") {
			t.Errorf("unrepresentable member total (rate=%t) gave %s", rate, view.Message)
		}
	}
}

func TestSumMembersDensePartial(t *testing.T) {
	for _, rate := range []bool{false, true} {
		opts := Options{From: winFrom, To: deltaTime(4000), Rate: rate, Delta: !rate, SumMembers: true, FamilyLines: true}
		plot := NewDynamicPlot("tx", nil, opts)
		for i, value := range []float64{10, 12, 15, 15, 20, 0, 1} {
			b := dynamic.Observation{Key: "B", Value: 0}
			if i == 1 {
				b.Value = 1
			}
			plot.Add(lineSnapshot(winFrom.Add(time.Duration(i)*500*time.Millisecond), dynamic.Counter,
				dynamic.Observation{Key: "A", Value: value}, b))
		}
		for i := 4; i <= 3001; i++ {
			plot.Add(lineSnapshot(deltaTime(i), dynamic.Counter))
		}
		view := plot.Render(t.Context())
		hits := stackedClass(stackedNodes(t, view.Chart), "hit")
		want := []string{"6", "6"} // First bucket contains 3, 3 (partial), 0. Second has 5, 0 (partial), 1.
		if rate {
			want = []string{"4", "4"}
		}
		if len(hits) != 2 {
			t.Fatalf("want two occupied buckets, got %v", hits)
		}
		for i, hit := range hits {
			if hit.attrs["data-value"] != want[i] || hit.attrs["data-partial"] != "true" {
				t.Errorf("wrong dense total (rate=%t): %v", rate, hit.attrs)
			}
		}
	}
}
