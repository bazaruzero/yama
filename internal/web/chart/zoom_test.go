package chart

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
)

func TestZoomSnapshot(t *testing.T) {
	const sourceID = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	const unsafeName = "</script>&\u2028\u2029"
	offset := time.FixedZone("offset", 3*60*60)
	opts := Options{
		From:  time.Date(2026, 1, 1, 3, 0, 0, 123456789, offset),
		To:    time.Date(2026, 1, 1, 4, 0, 0, 987654321, offset),
		Panel: "Queries " + unsafeName,
	}

	t.Run("named rate area", func(t *testing.T) {
		window := opts
		window.StackedArea, window.Rate = true, true
		series := []Series{{Name: "commits", Points: []agent.Point{
			{Timestamp: window.From, Value: 20}, {Timestamp: window.To, Value: 40},
		}}}
		data, err := ZoomSnapshot(series, window, sourceID)
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			StackedArea, StackColumns, Rate bool
			Series                          []zoomSeries
		}
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if !got.StackedArea || got.StackColumns || !got.Rate || len(got.Series) != 1 ||
			len(got.Series[0].Points) != 2 || got.Series[0].Points[0].Value != 20 || got.Series[0].Points[1].Value != 40 {
			t.Errorf("expected named area mode with original counters: %s", data)
		}
	})

	t.Run("mixed coverage", func(t *testing.T) {
		cases := []struct {
			name     string
			count    int
			hidden   bool
			complete bool
		}{
			{"empty", 0, false, true},
			{unsafeName, 1, false, true},
			{"hidden", 1, true, false},
			{"coincident observations", 1001, false, true},
		}
		series := make([]Series, len(cases))
		for i, tc := range cases {
			points := make([]agent.Point, tc.count+2)
			points[0] = agent.Point{Timestamp: opts.From.Add(-time.Nanosecond), Value: 19}
			for j := range tc.count {
				points[j+1] = agent.Point{
					Timestamp: opts.From.Add(time.Duration(j / 2)),
					Value:     float64(j) - 0.123456789,
				}
			}
			if tc.count > 1 {
				points[tc.count].Timestamp = opts.To
			}
			points[len(points)-1] = agent.Point{Timestamp: opts.To.Add(time.Nanosecond), Value: 21}
			series[i] = Series{Name: tc.name, Hidden: tc.hidden, Points: points}
		}

		data, err := ZoomSnapshot(series, opts, sourceID)
		if err != nil {
			t.Fatal(err)
		}
		if strings.ContainsAny(string(data), "<>&\u2028\u2029") {
			t.Error("snapshot contains unescaped markup-sensitive text")
		}
		var snapshot struct {
			Version, MaxPoints, MaxValues int
			Panel, From, To, SourceID     string
			Series                        []struct {
				Index            int
				Name             string
				Hidden, Complete *bool
				Points           json.RawMessage
			}
		}
		if err := json.Unmarshal(data, &snapshot); err != nil {
			t.Fatalf("decode snapshot: %v", err)
		}
		if snapshot.Version != 2 || snapshot.SourceID != sourceID || snapshot.MaxPoints != 3000 || snapshot.MaxValues != 48000 || snapshot.Panel != opts.Panel ||
			snapshot.From != "2026-01-01T00:00:00.123456789Z" || snapshot.To != "2026-01-01T01:00:00.987654321Z" {
			t.Errorf("incorrect header: version=%d maxPoints=%d panel=%q from=%q to=%q",
				snapshot.Version, snapshot.MaxPoints, snapshot.Panel, snapshot.From, snapshot.To)
		}
		if len(snapshot.Series) != len(cases) {
			t.Fatalf("got %d configured series, want %d", len(snapshot.Series), len(cases))
		}
		for i, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got := snapshot.Series[i]
				if got.Index != i || got.Name != tc.name {
					t.Errorf("got index=%d name=%q, want index=%d name=%q", got.Index, got.Name, i, tc.name)
				}
				if got.Hidden == nil || got.Complete == nil || *got.Hidden != tc.hidden || *got.Complete != tc.complete {
					t.Errorf("series needs explicit hidden=%t and complete=%t flags", tc.hidden, tc.complete)
				}
				if !tc.complete {
					if got.Points != nil {
						t.Error("incomplete series includes a points field")
					}
					return
				}
				var points []struct {
					Timestamp string
					Value     float64
				}
				if err := json.Unmarshal(got.Points, &points); err != nil {
					t.Fatalf("decode complete series points: %v", err)
				}
				if points == nil || len(points) != tc.count {
					t.Fatalf("complete series points must be a JSON array with %d entries, got %d", tc.count, len(points))
				}
				for j, p := range points {
					want := series[i].Points[j+1]
					if p.Timestamp != want.Timestamp.UTC().Format(time.RFC3339Nano) || p.Value != want.Value {
						t.Errorf("point %d = %+v, want %+v (timestamp in UTC)", j, p, want)
					}
				}
			})
		}
	})

	for _, tc := range []struct {
		name  string
		value float64
	}{{"NaN", math.NaN()}, {"positive infinity", math.Inf(1)}, {"negative infinity", math.Inf(-1)}} {
		t.Run(tc.name, func(t *testing.T) {
			series := []Series{{Name: "invalid", Points: []agent.Point{{Timestamp: opts.From, Value: tc.value}}}}
			if data, err := ZoomSnapshot(series, opts, sourceID); err == nil || len(data) != 0 {
				t.Errorf("unencodable sample yielded data %q and error %v, want no data and an error", data, err)
			}
		})
	}
}

func TestZoomSnapshotBoundsTheWholeNamedPanel(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(time.Hour), Panel: "Queries"}
	const sourceID = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	points := make([]agent.Point, 3000)
	for i := range points {
		points[i] = agent.Point{Timestamp: opts.From.Add(time.Duration(i) * time.Second), Value: float64(i)}
	}
	for _, tc := range []struct {
		name string
		data []Series
		fits bool
	}{
		{"shared times at the limit", []Series{{Name: "a", Points: points}, {Name: "b", Points: points}}, true},
		{"union exceeds time limit", []Series{{Name: "a", Points: points}, {Name: "b", Points: []agent.Point{{Timestamp: opts.To, Value: 10}}}}, false},
		{"hidden later time", []Series{{Name: "a", Points: points}, {Name: "b", Hidden: true, Points: []agent.Point{{Timestamp: opts.To, Value: 10}}}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := ZoomSnapshot(tc.data, opts, sourceID)
			if err != nil || (len(data) > 0) != tc.fits {
				t.Fatalf("raw coverage bytes = %d, error = %v, want eligible = %t", len(data), err, tc.fits)
			}
		})
	}
	wide := make([]Series, 17)
	for i := range wide {
		wide[i] = Series{Name: strings.Repeat("m", i+1), Points: points}
	}
	wide[16].Points = points[:1]
	if data, err := ZoomSnapshot(wide, opts, sourceID); err != nil || data != nil {
		t.Fatalf("48,001 observations yielded a cache: %d bytes, %v", len(data), err)
	}
	if data, err := ZoomSnapshot(wide[:16], opts, sourceID); err != nil || len(data) == 0 {
		t.Fatalf("48,000 observations did not yield a cache: %d bytes, %v", len(data), err)
	}
}
