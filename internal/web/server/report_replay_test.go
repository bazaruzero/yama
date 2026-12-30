package server

import (
	"context"
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

func compareReplayBlocks(t *testing.T, g config.Graph, whole *reportChart, blocks []*reportChart, from, to int, q url.Values) panelView {
	t.Helper()
	selected := timeRange{from: chartTime(from), to: chartTime(to)}
	view := panelMetadata(g, q, q.Encode(), selected, nil)
	view.from, view.to = selected.from, selected.to
	s := &Server{now: time.Now, palettes: map[string]*chart.DynamicPalette{g.Name: {}}}
	want := s.replayChart(t.Context(), whole, view, q)
	got, err := s.replayBlocks(t.Context(), view, q, func(add func(*reportChart) error) error {
		for _, block := range blocks {
			if err := add(block); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.State != want.State || got.Chart != want.Chart || got.Legend != want.Legend || got.AutoUnit != want.AutoUnit ||
		got.Graph.Unit != want.Graph.Unit || got.Message != want.Message || got.ShowAllDynamicSeries != want.ShowAllDynamicSeries ||
		got.FamilyStatus != want.FamilyStatus || got.StatusAt != want.StatusAt || !reflect.DeepEqual(got.FamilyOmissions, want.FamilyOmissions) {
		t.Fatalf("%s [%d,%d] block boundary changed replay, state %s/%s, chart lengths %d/%d, legend lengths %d/%d", g.Name, from, to, got.State, want.State, len(got.Chart), len(want.Chart), len(got.Legend), len(want.Legend))
	}
	return got
}

func TestReplayBlocksNamed(t *testing.T) {
	for _, g := range []config.Graph{
		{Name: "Lines", Derived: &config.Derived{AutoByteStep: 1024, Unit: "B"}},
		{Name: "Rates", Rate: true, StackedArea: true},
		{Name: "Increases", Delta: true},
		{Name: "Sums", Delta: true, ColumnChart: true},
		{Name: "Area", StackedArea: true},
		{Name: "Columns", ColumnChart: true},
	} {
		t.Run(g.Name, func(t *testing.T) {
			g.Metric = config.MetricList{"io.a", "io.b"}
			g.Thresholds = []config.Threshold{{Metric: "setting", Label: "Limit"}}
			var a, b, limits []agent.Point
			for i := range 3401 {
				at := chartTime(i)
				a = append(a, agent.Point{Timestamp: at, Value: float64(4096 * (i % 17))})
				if i%11 != 0 {
					b = append(b, agent.Point{Timestamp: at, Value: float64(i % 5)})
				}
				if i == 1 || i == 1700 {
					a = append(a, agent.Point{Timestamp: at, Value: 1})
				}
				if i%850 == 0 {
					limits = append(limits, agent.Point{Timestamp: at, Value: float64(i / 1700)})
				}
			}
			block := func(start, end int) *reportChart {
				take := func(points []agent.Point) []agent.Point {
					var out []agent.Point
					for _, p := range points {
						if !p.Timestamp.Before(chartTime(start)) && p.Timestamp.Before(chartTime(end)) {
							out = append(out, p)
						}
					}
					return out
				}
				return &reportChart{Inputs: map[string][]agent.Point{"io.a": take(a), "io.b": take(b)}, Gauges: map[string][]agent.Point{"setting": take(limits)}}
			}
			pieces := []*reportChart{block(0, 1), block(1, 17), block(17, 18), block(18, 1700), block(1700, 1701), block(1701, 3401)}
			whole := block(0, 3401)
			full := compareReplayBlocks(t, g, whole, pieces, 0, 3400, nil)
			if !strings.Contains(string(full.Chart), `data-resolution="interval"`) {
				t.Fatal("expected dense plot")
			}
			compareReplayBlocks(t, g, whole, pieces, 1697, 1710, nil)
			compareReplayBlocks(t, g, whole, pieces, 5, 20, url.Values{"p." + g.Name + ".series": {"io.a"}})
		})
	}
}

func TestReplayBlocksNamedDerived(t *testing.T) {
	p := func(i int, v float64) agent.Point { return agent.Point{Timestamp: chartTime(i), Value: v} }
	g := config.Graph{Name: "Ratio", Metric: config.MetricList{"x"}, Derived: &config.Derived{Denominator: "y", Unit: "%"}}
	a, b := []agent.Point{p(0, 0), p(1, 1), p(3, 2), p(4, 5), p(6, 7)}, []agent.Point{p(0, 0), p(1, 5), p(2, 7), p(3, 9), p(4, 12), p(6, 20)}
	part := func(a, b []agent.Point) *reportChart {
		return &reportChart{Inputs: map[string][]agent.Point{"x": a, "y": b}}
	}
	pieces := []*reportChart{part(a[:1], b[:1]), part(a[1:2], b[1:2]), part(nil, b[2:3]), part(a[2:3], b[3:4]), part(a[3:], b[4:]), part(nil, nil)}
	got := compareReplayBlocks(t, g, part(a, b), pieces, 0, 6, nil)
	if strings.Count(string(got.Chart), `class="hit"`) != 3 {
		t.Fatal("misaligned numerator and denominator")
	}
	compareReplayBlocks(t, g, part(a, b), pieces, 2, 4, nil)
	g.Name = "Changes"
	g.Derived = &config.Derived{Lookback: time.Second, ByteDivisor: 10}
	changes := func(values []agent.Point, missing ...int) *reportChart {
		c := &chart.GaugeChanges{Values: values}
		for _, sec := range missing {
			c.Missing = append(c.Missing, chartTime(sec))
		}
		return &reportChart{Changes: map[string]*chart.GaugeChanges{"x": c}}
	}
	v := []agent.Point{p(0, -31), p(4, -5), p(5, 0)}
	pieces = []*reportChart{changes(v[:1]), changes(nil, 1), changes(v[1:]), changes(nil, 6)}
	compareReplayBlocks(t, g, changes(v, 1, 6), pieces, 0, 6, nil)
	compareReplayBlocks(t, g, changes(v, 1, 6), pieces, 1, 5, nil)
}

func TestReplayBlocksFamily(t *testing.T) {
	rank := &config.FamilyRank{By: "mean", Limit: 1, Contains: "show"}
	ratio := &config.Derived{Denominator: "total", Unit: "%"}
	for _, g := range []config.Graph{
		{Name: "Rank", Rank: rank},
		{Name: "Lines", Rank: rank, FamilyLines: true},
		{Name: "Changes", Derived: &config.Derived{Lookback: time.Second}, FamilyLines: true, Rank: rank},
		{Name: "Rate", Rate: true, FamilyLines: true, ResetFamily: "reset"},
		{Name: "Stack", Delta: true, ResetFamily: "reset", Rank: rank},
		{Name: "Member ratio", Derived: ratio, FamilyLines: true, ResetFamily: "reset", Rank: rank},
		{Name: "Member sum", Delta: true, FamilyLines: true, ResetFamily: "reset", SumMembers: true},
		{Name: "Sum ratio", Derived: ratio, FamilyLines: true, ResetFamily: "reset", SumMembers: true},
	} {
		t.Run(g.Name, func(t *testing.T) {
			g.Family, g.IdentityKeys, g.StatusMetric, g.OmittedMetric = "items", true, "status", "omitted"
			g.Thresholds = []config.Threshold{{Metric: "setting", Label: "Limit"}}
			opts := (panelView{Graph: g, from: chartTime(0), to: chartTime(9)}).chartOptions()
			capture := chart.NewFamilyCapture(g.Family, opts)
			whole := &reportChart{Family: &chart.FamilyHistory{}, Gauges: map[string][]agent.Point{}}
			var pieces []*reportChart
			for i := range 10 {
				at := chartTime(i)
				a, b := dynamic.Observation{Key: "v1:a::show", Value: float64(i * i)}, dynamic.Observation{Key: "v1:b::show2", Value: float64(6 * i)}
				if i == 8 {
					b.Key = "v1:b::renamed"
				}
				if i == 9 {
					b.Key = "v1:b::"
				}
				s := dynamic.Snapshot{Timestamp: at, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{a, b}}
				if i == 4 {
					s.Observations = nil
				}
				if i == 7 {
					s.Observations = s.Observations[:1]
				}
				if g.ResetFamily != "" {
					s.ValueType = dynamic.Counter
					if i == 2 {
						capture.AddReset(dynamic.Snapshot{Timestamp: at, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: a.Key, Value: float64(at.Unix())}}})
					}
				}
				if g.Derived == ratio {
					d := dynamic.Snapshot{Timestamp: at, ValueType: dynamic.Counter, Observations: []dynamic.Observation{{Key: a.Key, Value: float64(20 * i)}, {Key: b.Key, Value: float64(30 * i)}}}
					if i == 3 {
						capture.AddRatio(nil, &d)
					} else {
						capture.AddRatio(&s, &d)
					}
				} else {
					capture.Add(s)
				}
				h, err := capture.Take()
				if err != nil {
					t.Fatal(err)
				}
				data := &reportChart{Family: h, Gauges: map[string][]agent.Point{}}
				if i == 0 || i == 6 {
					data.Gauges["setting"] = []agent.Point{{Timestamp: at, Value: float64(i + 1)}}
					whole.Gauges["setting"] = append(whole.Gauges["setting"], data.Gauges["setting"]...)
				}
				if i == 3 || i == 8 {
					data.Omissions = []agent.Point{{Timestamp: at, Value: float64(8 - i)}}
					whole.Omissions = append(whole.Omissions, data.Omissions...)
				}
				if i == 1 || i == 6 {
					code := dynamic.StatusPartialPrivileges
					if i == 6 {
						code = dynamic.StatusPollFailed
					}
					data.Status = []reportStatus{{At: at, Code: code}}
					whole.Status = append(whole.Status, data.Status...)
				}
				pieces = append(pieces, data)
			}
			for _, data := range pieces {
				if err := capture.Prepare(t.Context(), data.Family); err != nil {
					t.Fatal(err)
				}
				whole.Family.Frames = append(whole.Family.Frames, data.Family.Frames...)
				whole.Family.Totals = append(whole.Family.Totals, data.Family.Totals...)
			}
			got := compareReplayBlocks(t, g, whole, pieces, 0, 9, nil)
			if got.Chart == "" || got.FamilyOmissions == nil || got.FamilyOmissions.Count != 5 || got.StatusAt != chartTime(6).Format(time.RFC3339Nano) {
				t.Fatal("missing plotted or optional evidence")
			}
			compareReplayBlocks(t, g, whole, pieces, 0, 3, nil)
			compareReplayBlocks(t, g, whole, pieces, 5, 8, nil)
			compareReplayBlocks(t, g, whole, pieces, 2, 6, url.Values{dynamicFilterKey(g.Name): {"exclude.aXRlbXM.djE6Yjo6"}})
		})
	}
}

func TestReplayBlocksOS(t *testing.T) {
	for _, g := range []config.Graph{
		{Name: "Memory", OS: true, Metric: config.MetricList{"memory.used", "memory.free"}, Unit: "B"},
		{Name: "Network", OS: true, Family: "network.traffic", FamilyLines: true, Unit: "B/s"},
	} {
		t.Run(g.Name, func(t *testing.T) {
			key := "memory.used"
			if g.Family != "" {
				key = "eth0 IN"
			}
			samples := []osmetrics.Sample{
				{Timestamp: chartTime(0), Values: map[string]float64{key: 1 << 20}},
				{Timestamp: chartTime(1), Values: map[string]float64{key: 1024}},
				{Timestamp: chartTime(2), Values: map[string]float64{}},
				{Timestamp: chartTime(3), Values: map[string]float64{}},
				{Timestamp: chartTime(4), Values: map[string]float64{key: 4096}},
				{Timestamp: chartTime(5), Values: map[string]float64{}},
			}
			whole := &reportChart{OS: samples}
			pieces := []*reportChart{{OS: samples[:3]}, {OS: samples[3:4]}, {OS: samples[4:]}}
			compareReplayBlocks(t, g, whole, pieces, 0, 6, nil)
			if got := compareReplayBlocks(t, g, whole, pieces, 1, 4, nil); !strings.HasPrefix(got.Graph.Unit, "KiB") {
				t.Error("OS peak was not recomputed")
			}
			compareReplayBlocks(t, g, whole, pieces, 2, 3, nil)
		})
	}
}

func TestReplayBlocksFailure(t *testing.T) {
	s := &Server{now: time.Now}
	g := config.Graph{Name: "Events", Metric: config.MetricList{"events"}}
	v := panelView{Graph: g, from: chartTime(0), to: chartTime(10)}
	part := &reportChart{Inputs: map[string][]agent.Point{"events": {{Timestamp: chartTime(3), Value: 4}}}}
	broken := errors.New("invalid block")
	view, err := s.replayBlocks(t.Context(), v, nil, func(add func(*reportChart) error) error {
		if err := add(part); err != nil {
			return err
		}
		return broken
	})
	if !errors.Is(err, broken) || view.Chart != "" {
		t.Fatal("published a partial plot")
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	view, err = s.replayBlocks(ctx, v, nil, func(add func(*reportChart) error) error {
		if err := add(part); err != nil {
			return err
		}
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) || view.Chart != "" {
		t.Fatal("ignored cancellation")
	}
}

func TestReplayBlocksCounter(t *testing.T) {
	g := config.Graph{Name: "Events", Metric: config.MetricList{"events"}, Rate: true}
	samples := []agent.Point{{Timestamp: chartTime(0), Value: 8}, {Timestamp: chartTime(4), Value: 20}, {Timestamp: chartTime(5), Value: 1}, {Timestamp: chartTime(8), Value: 7}}
	block := func(points []agent.Point) *reportChart {
		return &reportChart{Inputs: map[string][]agent.Point{"events": points}}
	}
	pieces := []*reportChart{block(samples[:1]), block(samples[1:3]), block(samples[3:])}
	got := compareReplayBlocks(t, g, block(samples), pieces, 0, 8, nil)
	if !strings.Contains(string(got.Chart), `data-value="3"`) || !strings.Contains(string(got.Chart), `data-value="2"`) {
		t.Fatal("lost a counter pair at a cut")
	}
	compareReplayBlocks(t, g, block(samples), pieces, 1, 7, nil)
}

func TestReplayBlocksSettingSteps(t *testing.T) {
	g := config.Graph{Name: "Settings", Metric: config.MetricList{"load"}, Thresholds: []config.Threshold{
		{Metric: "capacity", Label: "Capacity"}, {Value: 5, Label: "Floor"}, {Metric: "quota", Label: "Quota"},
	}}
	opts := (panelView{Graph: g, from: chartTime(0), to: chartTime(4001)}).chartOptions()
	opts.GaugeHistory = make(map[string][]agent.Point)
	whole := &reportChart{Inputs: map[string][]agent.Point{"load": {{Timestamp: chartTime(1), Value: 2}}}, Gauges: map[string][]agent.Point{}}
	var pieces []*reportChart
	for i := 0; i < 4000; i += 100 {
		part := &reportChart{Inputs: map[string][]agent.Point{"load": nil}, Gauges: map[string][]agent.Point{}}
		if i == 0 {
			part.Inputs = whole.Inputs
			part.Gauges["quota"] = []agent.Point{{Timestamp: chartTime(-5), Value: 3}}
		}
		for j := i; j < i+100; j++ {
			part.Gauges["capacity"] = append(part.Gauges["capacity"], agent.Point{Timestamp: chartTime(j), Value: float64(j % 31)})
		}
		for name, points := range part.Gauges {
			whole.Gauges[name] = append(whole.Gauges[name], points...)
		}
		addSettings(opts, part.Gauges)
		pieces = append(pieces, part)
	}
	if len(opts.GaugeHistory["capacity"]) >= 4000 {
		t.Error("axis measurement retained the entire threshold history")
	}
	view := compareReplayBlocks(t, g, whole, pieces, 0, 4001, nil)
	if strings.Count(string(view.Chart), `class="threshold-step"`) != 3999 {
		t.Error("lost effective changes across cuts")
	}
	s := &Server{now: time.Now}
	damaged := errors.New("lost setting block")
	pass := 0
	got, err := s.replayBlocks(t.Context(), panelView{Graph: g, from: opts.From, to: opts.To}, nil, func(emit func(*reportChart) error) error {
		pass++
		for i, part := range pieces {
			if pass == 2 && i == 1 {
				return damaged
			}
			if err := emit(part); err != nil {
				return err
			}
		}
		return nil
	})
	if !errors.Is(err, damaged) || got.Chart != "" {
		t.Error("published a partial threshold history")
	}
}

func TestReplayBlocksPairedOS(t *testing.T) {
	s := &Server{now: time.Now}
	g := config.Graph{Name: "Memory", OS: true, Metric: config.MetricList{"memory.used"}, Unit: "B", Thresholds: []config.Threshold{{Value: 8192}}}
	replay := func(incremental bool) [2]panelView {
		scale := &chart.PairScale{}
		render := func() (views [2]panelView) {
			for i, peak := range []float64{1024, 1 << 20} {
				start := chartTime(20 * i)
				v := panelView{Graph: g, from: start, to: start.Add(10 * time.Second), pairScale: scale}
				points := []osmetrics.Sample{
					{Timestamp: start, Values: map[string]float64{"memory.used": peak}},
					{Timestamp: v.to, Values: map[string]float64{"memory.used": 16}},
				}
				if !incremental {
					views[i] = s.replayChart(t.Context(), &reportChart{OS: points}, v, nil)
					continue
				}
				got, err := s.replayBlocks(t.Context(), v, nil, func(add func(*reportChart) error) error {
					for j := range points {
						if err := add(&reportChart{OS: points[j : j+1]}); err != nil {
							return err
						}
					}
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
				views[i] = got
			}
			return
		}
		render()
		_, factor := displayScale(g.Unit, scale.OSPeak)
		scale.Resolve(factor)
		return render()
	}
	got, want := replay(true), replay(false)
	for i, view := range got {
		if view.Graph.Unit != "MiB" || view.Chart == "" || view.Chart != want[i].Chart || view.Legend != want[i].Legend {
			t.Fatalf("lost common scale or period statistics for side %d", i)
		}
	}
}
