package chart

import (
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
)

func TestHousekeepingDenseInspection(t *testing.T) {
	// The first two 20 ms intervals contain two different readings each.
	// Other intervals have one value or none for the secondary series.
	first := Series{Name: "first", Label: "First", Breaks: []time.Time{winFrom.Add(15 * time.Millisecond)}}
	second := Series{Name: "second", Label: "Second"}
	for i := range 3001 {
		at := winFrom.Add(time.Duration(i) * 10 * time.Millisecond)
		first.Points = append(first.Points, agent.Point{Timestamp: at, Value: float64(2 + 4*(i%2))})
		if i == 1 {
			second.Points = append(second.Points, agent.Point{Timestamp: at, Value: 0})
		}
	}
	for _, tc := range []struct {
		mode, title, want string
		columns           bool
	}{
		{"max", "maxima", "6", false},
		{"sum", "sums", "8", true},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			opts := Options{From: winFrom, To: winFrom.Add(40 * time.Second), Aggregation: tc.mode, Columns: tc.columns}
			series := []Series{first, second}
			view := Render(series, opts)
			nodes := stackedNodes(t, view.Chart)
			if len(nodes) == 0 || nodes[0].attrs["data-aggregation"] != tc.mode ||
				!strings.Contains(nodes[0].attrs["aria-label"], "interval "+tc.title) {
				t.Errorf("missing interval %s description", tc.title)
			}
			hits := stackedClass(nodes, "hit")
			if len(hits) != 1502 {
				t.Fatalf("got %d interval readings, want 1501 first and one second", len(hits))
			}
			for i, want := range []string{tc.want, "0"} {
				h := hits[i].attrs
				if h["data-value"] != want || h["data-interval-start"] != "2026-10-02T11:00:00Z" ||
					h["data-interval-end"] != "2026-10-02T11:00:00.02Z" ||
					!strings.Contains(h["aria-label"], " "+tc.mode+" "+want+",") {
					t.Errorf("wrong first interval reading: %v", h)
				}
			}
			if !strings.Contains(view.Legend, "mean 4.00") {
				t.Error("legend statistics must cover original readings")
			}
			if tc.columns {
				bars := stackedClass(nodes, "metric-bar")
				if len(bars) != len(hits) || bars[0].attrs["data-series"] != "first" ||
					bars[1].attrs["data-series"] != "second" ||
					stackedNumber(t, bars[0].attrs["x"]) >= stackedNumber(t, bars[1].attrs["x"]) {
					t.Error("expected adjacent columns for the two reasons")
				}
			} else if len(stackedClass(nodes, "line")) != 3 {
				t.Error("the duration line must break across the reset")
			}
			if snapshot, err := ZoomSnapshot(series, opts, "source"); err != nil || snapshot != nil {
				t.Error("reduced intervals need server zoom")
			}
		})
	}
}

func TestHousekeepingCoarsening(t *testing.T) {
	// Seventeen series overflow the value budget even with 3,000 frames.
	// Each pair of one-second buckets must be merged.
	for mode, expected := range map[string]float64{"max": 7, "sum": 9} {
		p := newPlotAccumulator[int](winFrom, winFrom.Add(3000*time.Second))
		p.aggregation = mode
		readings := make([]plotReading[int], 17)
		for i := range 3000 {
			for k := range readings {
				readings[k] = plotReading[int]{key: k, value: float64(2 + 5*(i%2))}
			}
			p.addFrame(winFrom.Add(time.Duration(i)*time.Second), readings)
		}
		frames, reduced, fits := p.result()
		if !fits || !reduced || len(frames) != 1500 {
			t.Fatalf("%s produced %d frames, reduced %v, fits %v", mode, len(frames), reduced, fits)
		}
		for _, f := range frames {
			if len(f.readings) != 17 || f.readings[0].value != expected {
				t.Fatalf("%s merged interval: got %v", mode, f.readings)
			}
		}
	}
}

func TestHousekeepingRawReadings(t *testing.T) {
	series := []Series{{Name: "age", Points: []agent.Point{
		{Timestamp: winFrom, Value: 2}, {Timestamp: winFrom.Add(time.Millisecond), Value: 6},
	}}}
	for _, mode := range []string{"max", "sum"} {
		opts := Options{From: winFrom, To: winTo, Columns: mode == "sum"}
		raw := Render(series, opts)
		opts.Aggregation = mode
		if got := Render(series, opts); got != raw {
			t.Errorf("%s changed original readings", mode)
		}
		if snapshot, err := ZoomSnapshot(series, opts, "source"); err != nil || snapshot == nil {
			t.Errorf("%s lost complete originals for local zoom: %v", mode, err)
		}
	}
}

func TestHousekeepingDashedGuides(t *testing.T) {
	opts := Options{From: winFrom, To: winTo}
	points := []agent.Point{{Timestamp: winFrom, Value: 100}, {Timestamp: winFrom.Add(time.Second), Value: 200},
		{Timestamp: winFrom.Add(3 * time.Second), Value: 300}, {Timestamp: winFrom.Add(4 * time.Second), Value: 300}}
	series := []Series{
		{Name: "disk", Points: points},
		{Name: "limit", Points: points, Dashed: true, Breaks: []time.Time{winFrom.Add(2 * time.Second)}},
		{Name: "target", Points: points, Dashed: true},
	}
	nodes := stackedNodes(t, Render(series, opts).Chart)
	lines := stackedClass(nodes, "line")
	if len(lines) != 4 || lines[0].attrs["stroke-dasharray"] != "" ||
		lines[1].attrs["stroke-dasharray"] == "" || lines[2].attrs["stroke-dasharray"] == "" ||
		lines[3].attrs["stroke-dasharray"] == "" || len(stackedClass(nodes, "area")) != 1 {
		t.Error("expected one filled reading and two unfilled dashed guides with a gap in the limit")
	}
	if snapshot, err := ZoomSnapshot(series, opts, "source"); err != nil ||
		strings.Count(string(snapshot), `"dashed":true`) != 2 || !strings.Contains(string(snapshot), `"breakBefore":true`) {
		t.Error("a local redraw must preserve dashed guides and their gaps")
	}
	series[1].Hidden = true
	series[2].Points = nil
	if snapshot, err := ZoomSnapshot(series, opts, "source"); err != nil || snapshot == nil {
		t.Error("absent and hidden guides should preserve ordinary zoom")
	}
}
