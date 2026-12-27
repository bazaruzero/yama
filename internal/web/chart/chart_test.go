package chart

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
)

var (
	winFrom = time.Date(2026, 10, 2, 11, 0, 0, 0, time.UTC)
	winTo   = time.Date(2026, 10, 2, 12, 0, 0, 0, time.UTC)
)

func at(min, sec int) time.Time {
	return time.Date(2026, 10, 2, 11, min, sec, 0, time.UTC)
}

func renderMarkup(series []Series, opts Options) string {
	view := Render(series, opts)
	if view.Chart == "" {
		return ""
	}
	return view.Chart + view.Legend
}

func TestPreciseCPUAxis(t *testing.T) {
	line := Series{Name: "host_total", ThreeDecimals: true, Points: []agent.Point{
		{Timestamp: winFrom, Value: 0.01}, {Timestamp: winTo, Value: 0.32},
	}}
	view := Render([]Series{line}, Options{From: winFrom, To: winTo})
	if strings.Contains(view.Chart, "0.30000000000000004") || !strings.Contains(view.Chart, `data-value="0.3"`) {
		t.Error("CPU tick contains binary rounding noise")
	}
}

func TestPreciseAveragedCPU(t *testing.T) {
	line := Series{Name: "cpu_total", ThreeDecimals: true}
	for i := range maxPlotTimes + 1 {
		line.Points = append(line.Points, agent.Point{Timestamp: winFrom.Add(time.Duration(i) * time.Second), Value: 0.0126})
	}
	view := Render([]Series{line}, Options{From: winFrom, To: winTo})
	if !strings.Contains(view.Chart, `data-value="0.013"`) || strings.Contains(view.Chart, `data-value="0.0126"`) || !strings.Contains(view.Legend, "mean 0.013") {
		t.Error("interval means and legend should retain CPU precision")
	}
}

func TestRenderEmpty(t *testing.T) {
	if view := Render(nil, Options{From: winFrom, To: winTo}); view.Legend != "" {
		t.Error("absent series produced an empty legend control")
	}
	if got := renderMarkup(nil, Options{From: winFrom, To: winTo}); got != "" {
		t.Errorf("renderMarkup(nil) = %q, want empty string", got)
	}
	empty := []Series{{Name: "a", Points: nil}}
	if got := renderMarkup(empty, Options{From: winFrom, To: winTo}); got != "" {
		t.Errorf("renderMarkup(no points) = %q, want empty string", got)
	}
	out := []Series{{Name: "a", Points: []agent.Point{{Timestamp: winFrom.Add(-time.Hour), Value: 1}}}}
	if got := renderMarkup(out, Options{From: winFrom, To: winTo}); got != "" {
		t.Errorf("renderMarkup(out-of-window) = %q, want empty string", got)
	}
	allEmpty := []Series{
		{Name: "a", Points: []agent.Point{{Timestamp: winFrom.Add(-time.Hour), Value: 1}}},
		{Name: "b", Points: nil},
	}
	if got := renderMarkup(allEmpty, Options{From: winFrom, To: winTo}); got != "" {
		t.Errorf("renderMarkup(all-series-empty) = %q, want empty string", got)
	}
}

func TestEmptyNamedLegend(t *testing.T) {
	for _, tc := range []struct {
		name string
		rate bool
		at   time.Time
	}{
		{"clipped sample", false, winFrom.Add(-time.Nanosecond)},
		{"rate without a pair", true, winFrom},
	} {
		t.Run(tc.name, func(t *testing.T) {
			series := []Series{{Name: "db.reads", ColorHex: "#123abc", Points: []agent.Point{{Timestamp: tc.at, Value: 42}}}}
			view := Render(series, Options{From: winFrom, To: winTo, Rate: tc.rate})
			if view.Chart != "" || strings.Contains(view.Legend, "<button") {
				t.Fatal("a single series without readings must not create plot or series controls")
			}
			for _, want := range []string{`--series-color:#123abc`, ">db.reads<", ">current —<", ">min —<", ">max —<", ">mean —<"} {
				if !strings.Contains(view.Legend, want) {
					t.Fatalf("missing %q from empty legend: %s", want, view.Legend)
				}
			}
		})
	}
}

func TestEmptyNamedSelection(t *testing.T) {
	series := []Series{
		{Name: "db.reads", Label: "reads", Hidden: true, Points: []agent.Point{{Timestamp: winFrom, Value: 8}}},
		{Name: "db.writes", Label: "writes"},
	}
	for _, render := range []func([]Series, Options) View{Render, RenderMetricStack} {
		view := render(series, Options{From: winFrom, To: winTo})
		if view.Chart != "" || strings.Count(view.Legend, "—") != 4 {
			t.Errorf("expected only the selected series to have four placeholders: %s", view.Legend)
		}
		for _, want := range []string{`data-series="db.reads" aria-pressed="false"`, ">reads<", `data-series="db.writes" aria-pressed="true"`, ">writes<", "--series-color:#3f72af"} {
			if !strings.Contains(view.Legend, want) {
				t.Errorf("missing %q from selection: %s", want, view.Legend)
			}
		}
	}
}

func TestRenderExcludesOutOfWindowPoints(t *testing.T) {
	series := []Series{{Name: "m", Points: []agent.Point{
		{Timestamp: winFrom.Add(-10 * time.Minute), Value: 99}, // before window
		{Timestamp: at(10, 0), Value: 1},
		{Timestamp: at(20, 0), Value: 2},
		{Timestamp: winTo.Add(time.Minute), Value: 98}, // after window
	}}}
	got := renderMarkup(series, Options{From: winFrom, To: winTo})
	if strings.Count(got, `class="hit"`) != 2 {
		t.Errorf("inspection targets = %d, want 2 (out-of-window points must be excluded)\n%s", strings.Count(got, `class="hit"`), got)
	}
	if strings.Contains(got, "99.00") || strings.Contains(got, "98.00") {
		t.Errorf("out-of-window values leaked into chart:\n%s", got)
	}
}

func TestRenderSinglePoint(t *testing.T) {
	series := []Series{{Name: "m", Points: []agent.Point{{Timestamp: at(30, 0), Value: 1}}}}
	got := renderMarkup(series, Options{From: winFrom, To: winTo})
	if !strings.Contains(got, "<svg") {
		t.Errorf("missing svg element")
	}
	if strings.Count(got, `class="hit"`) != 1 {
		t.Errorf("inspection targets = %d, want 1", strings.Count(got, `class="hit"`))
	}
	if !strings.Contains(got, `data-time="2026-10-02T11:30:00Z"`) {
		t.Errorf("missing inspection timestamp:\n%s", got)
	}
}

func TestRenderFlatSeries(t *testing.T) {
	series := []Series{{Name: "m", Points: []agent.Point{
		{Timestamp: at(10, 0), Value: 5},
		{Timestamp: at(20, 0), Value: 5},
		{Timestamp: at(30, 0), Value: 5},
	}}}
	got := renderMarkup(series, Options{From: winFrom, To: winTo})
	if !strings.Contains(got, `<path class="line"`) {
		t.Errorf("missing line path")
	}
	if strings.Contains(got, "NaN") {
		t.Errorf("chart contains NaN:\n%s", got)
	}
	if !strings.Contains(got, `<strong class="legend-current">current 5</strong> <span class="legend-min">min 5</span> <span class="legend-max">max 5</span>`) {
		t.Errorf("missing flat legend values:\n%s", got)
	}
}

func TestRenderLineIsSmoothedWithRoundJoins(t *testing.T) {
	series := []Series{{Name: "m", Points: []agent.Point{
		{Timestamp: at(0, 0), Value: 0},
		{Timestamp: at(30, 0), Value: 5},
		{Timestamp: at(59, 0), Value: 1},
	}}}
	got := renderMarkup(series, Options{From: winFrom, To: winTo})
	if !strings.Contains(got, `stroke-linejoin="round"`) || !strings.Contains(got, `stroke-linecap="round"`) {
		t.Errorf("line missing round join/cap attributes:\n%s", got)
	}
	if !strings.Contains(got, `d="M `) || !strings.Contains(got, " C ") {
		t.Errorf("line is not drawn as a smooth curve path:\n%s", got)
	}
	if strings.Contains(got, "polyline") {
		t.Errorf("sharp polyline must not be used:\n%s", got)
	}
}

// TestRenderMultiSeries verifies one path per series with distinct palette
// colors, a per-series legend, and a shared y-domain across all series.
func TestRenderMultiSeries(t *testing.T) {
	series := []Series{
		{Name: "commits", Points: []agent.Point{
			{Timestamp: winFrom.Add(-time.Second), Value: 200},
			{Timestamp: at(0, 0), Value: 0},
			{Timestamp: at(30, 0), Value: 4},
		}},
		{Name: "reads", Points: []agent.Point{
			{Timestamp: at(0, 0), Value: 1},
			{Timestamp: at(30, 0), Value: 9},
			{Timestamp: winTo.Add(time.Second), Value: -200},
		}},
		{Name: "idle", Points: []agent.Point{{Timestamp: winFrom.Add(-time.Second), Value: 42}}},
	}
	view := Render(series, Options{From: winFrom, To: winTo})
	got := view.Chart

	if n := strings.Count(got, `<path class="line"`); n != 2 {
		t.Errorf("line paths = %d, want 2:\n%s", n, got)
	}

	// Two distinct stroke colors via inline styles.
	strokes := regexp.MustCompile(`style="stroke:([^"]+)"`).FindAllStringSubmatch(got, -1)
	if len(strokes) != 2 {
		t.Fatalf("stroke styles = %d, want 2:\n%s", len(strokes), got)
	}
	if strokes[0][1] == strokes[1][1] {
		t.Errorf("series share stroke color %s", strokes[0][1])
	}
	if strokes[0][1] != palette[0] || strokes[1][1] != palette[1] {
		t.Errorf("strokes = [%s, %s], want palette order [%s, %s]", strokes[0][1], strokes[1][1], palette[0], palette[1])
	}

	if strings.Count(got, "<linearGradient") != 2 || strings.Contains(got, "<circle") {
		t.Error("expected gradient per line and no sample dots")
	}
	assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{
		{Key: "commits", Latest: "4", Min: "min 0", Max: "max 4", Mean: "mean 2.00"},
		{Key: "reads", Latest: "9", Min: "min 1", Max: "max 9", Mean: "mean 5.00"},
		{Key: "idle", Latest: "—"},
	})

	// The shared nice-number domain extends to ten.
	if !strings.Contains(got, ">10<") {
		t.Errorf("y axis does not span both series (want top label 10):\n%s", got)
	}
}

// TestRenderMultiSeriesWithEmptySeries verifies a series with no in-window
// points draws no path but still appears in the legend.
func TestRenderPreservesSeriesLineEndingsInAttributes(t *testing.T) {
	markup := renderMarkup([]Series{
		{Name: "wait\rcount", Points: []agent.Point{{Timestamp: at(15, 0), Value: 1}}},
		{Name: "wait\ncount", Points: []agent.Point{{Timestamp: at(15, 0), Value: 2}}},
	}, Options{From: winFrom, To: winTo, Panel: "waits"})
	for _, attr := range []string{`data-series="wait&#13;count"`, `data-series="wait&#10;count"`} {
		if count := strings.Count(markup, attr); count != 3 {
			t.Errorf("expected exact series attribute on hit, chip, and button: %s occurred %d times", attr, count)
		}
	}
}

func TestRenderMultiSeriesWithEmptySeries(t *testing.T) {
	series := []Series{
		{Name: "alive", Points: []agent.Point{
			{Timestamp: at(10, 0), Value: 2},
		}},
		{Name: "dead", Points: nil},
	}
	got := renderMarkup(series, Options{From: winFrom, To: winTo})

	if n := strings.Count(got, `<path class="line"`); n != 1 {
		t.Errorf("line paths = %d, want 1 (empty series draws nothing):\n%s", n, got)
	}
	if !strings.Contains(got, `alive</span> <strong class="legend-current">2</strong>`) {
		t.Errorf("missing legend for populated series:\n%s", got)
	}
	if !strings.Contains(got, `dead</span> <strong class="legend-current">—</strong>`) {
		t.Errorf("missing legend entry for empty series:\n%s", got)
	}
}

// TestRenderPaletteCycles verifies the palette repeats after six series.
func TestRenderPaletteCycles(t *testing.T) {
	var series []Series
	for i := 0; i < 7; i++ {
		series = append(series, Series{
			Name:   fmt.Sprintf("s%d", i),
			Points: []agent.Point{{Timestamp: at(10, 0), Value: float64(i)}},
		})
	}
	got := renderMarkup(series, Options{From: winFrom, To: winTo})
	strokes := regexp.MustCompile(`style="stroke:([^"]+)"`).FindAllStringSubmatch(got, -1)
	if len(strokes) != 7 {
		t.Fatalf("stroke styles = %d, want 7:\n%s", len(strokes), got)
	}
	if strokes[0][1] != strokes[6][1] {
		t.Errorf("series 0 and 6 should share a color (palette cycles): %s vs %s", strokes[0][1], strokes[6][1])
	}
	uniq := map[string]bool{}
	for _, s := range strokes {
		uniq[s[1]] = true
	}
	if len(uniq) != 6 {
		t.Errorf("distinct colors = %d, want 6", len(uniq))
	}
}

func TestSmoothPath(t *testing.T) {
	tests := []struct {
		name  string
		verts [][2]float64
		want  string
	}{
		{
			name:  "empty",
			verts: nil,
			want:  "",
		},
		{
			name:  "single point draws nothing",
			verts: [][2]float64{{4, 8}},
			want:  "M 4 8",
		},
		{
			name:  "two points are a straight segment",
			verts: [][2]float64{{0, 0}, {3, 3}},
			want:  "M 0 0 C 1 1 2 2 3 3",
		},
		{
			// Peak at (3,3): monotone tangent 0 there, so both control
			// points touching the peak sit at its exact y — rounded
			// without overshooting the data.
			name:  "peak has zero tangent and no overshoot",
			verts: [][2]float64{{0, 0}, {3, 3}, {6, 0}},
			want:  "M 0 0 C 1 1 2 3 3 3 4 3 5 1 6 0",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := smoothPath(tt.verts); got != tt.want {
				t.Errorf("smoothPath = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSmoothPathSkipsDuplicateX(t *testing.T) {
	verts := [][2]float64{{0, 0}, {0, 0}, {3, 3}}
	got := smoothPath(verts)
	// The zero-width first segment draws nothing; the path stays valid and
	// ends at the final vertex (no NaN, no panic).
	if !strings.HasPrefix(got, "M 0 0 C ") || !strings.HasSuffix(got, "3 3") || strings.Contains(got, "NaN") {
		t.Errorf("smoothPath with duplicate x = %q", got)
	}
}

func TestRenderLegendAxesAndScaling(t *testing.T) {
	series := []Series{{Name: "m", Points: []agent.Point{
		{Timestamp: at(0, 0), Value: 0},
		{Timestamp: at(30, 0), Value: 5},
		{Timestamp: at(59, 0), Value: 1},
	}}}
	got := renderMarkup(series, Options{From: winFrom, To: winTo})

	if !strings.Contains(got, `<strong class="legend-current">current 1</strong> <span class="legend-min">min 0</span> <span class="legend-max">max 5</span>`) {
		t.Errorf("missing min/max/current legend:\n%s", got)
	}

	for _, want := range []string{">0<", ">2<", ">4<", ">6<", `data-x="48"`, `data-x="418"`, ">11:00<", ">12:00<", `</svg><ul class="legend"`, `data-series-index="0"`, `class="crosshair"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestDensePayload(t *testing.T) {
	var points []agent.Point
	for i := 0; i < 360; i++ {
		points = append(points, agent.Point{Timestamp: winFrom.Add(time.Duration(i) * 10 * time.Second), Value: math.Sin(float64(i) / 12)})
	}
	got := renderMarkup([]Series{{Name: "metric", Points: points}}, Options{From: winFrom, To: winTo})
	t.Logf("dense chart bytes: %d", len(got))
	if strings.Count(got, `class="hit"`) != 360 || len(got) > 105*1024 {
		t.Error("dense inspection payload exceeds budget or omits readings")
	}
}

func TestSharedTimeHitRegionsAndIdentity(t *testing.T) {
	series := []Series{
		{Name: "empty"},
		{Name: "<high>", Points: []agent.Point{{Timestamp: at(30, 0), Value: 10}}},
		{Name: "low", Points: []agent.Point{{Timestamp: at(30, 0), Value: 0}}},
	}
	got := renderMarkup(series, Options{From: winFrom, To: winTo, Panel: "my panel"})
	for _, want := range []string{
		`class="hit" x="48" y="14" width="740" height="144" data-x="418" data-series="&lt;high&gt;"`,
		`class="hit" x="48" y="158" width="740" height="72" data-x="418" data-series="low"`,
		`data-series="&lt;high&gt;" data-series-index="1" style="--series-color:` + palette[1],
		`aria-label="&lt;high&gt; 2026-10-02T11:30:00Z 10.00"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s", want)
		}
	}
	for _, line := range regexp.MustCompile(`<line class="grid"[^>]* y1="([^"]+)"[^>]* y2="([^"]+)"`).FindAllStringSubmatch(got, -1) {
		if line[1] != line[2] {
			t.Errorf("non-horizontal grid %s", line[0])
		}
	}
	second := renderMarkup(series, Options{From: winFrom, To: winTo, Panel: "another panel"})
	id := regexp.MustCompile(`<linearGradient id="([^"]+)"`).FindStringSubmatch(got)[1]
	if strings.Contains(second, id) {
		t.Errorf("gradient id %s reused across panels", id)
	}
}
func TestAdjacentValuesAndWideTickGutter(t *testing.T) {
	for _, v := range []float64{5, 1234567} {
		points := []agent.Point{{Timestamp: winFrom, Value: v}, {Timestamp: winTo, Value: math.Nextafter(v, math.Inf(1))}}
		got := renderMarkup([]Series{{Name: "m", Points: points}}, Options{From: winFrom, To: winTo})
		if strings.Contains(got, "NaN") || strings.Contains(got, "Inf") {
			t.Errorf("nonfinite geometry near %g", v)
		}
		if v > 1e6 && strings.Contains(got, `data-plot-left="48"`) {
			t.Errorf("static gutter for wide labels")
		}
		ticks := regexp.MustCompile(`label-y"[^>]*>([^<]+)`).FindAllStringSubmatch(got, -1)
		if len(ticks) < 2 || ticks[0][1] == ticks[1][1] {
			t.Errorf("indistinct tick labels near %g", v)
		}
	}
}

func TestLeadingCoverageAndCompactAxis(t *testing.T) {
	latest := Series{Name: "recent", Points: []agent.Point{{Timestamp: at(45, 12), Value: 0.01234}}}
	for _, tc := range []struct {
		name string
		data []Series
		note bool
	}{
		{"late sample", []Series{latest}, true},
		{"one series has earlier data", []Series{latest, {Name: "early", Points: []agent.Point{{Timestamp: at(29, 59), Value: 1}}}}, false},
		{"half covered", []Series{{Name: "m", Points: []agent.Point{{Timestamp: at(30, 0), Value: 1}}}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := renderMarkup(tc.data, Options{From: winFrom, To: winTo})
			if strings.Contains(got, ">No earlier samples</text>") != tc.note {
				t.Errorf("coverage annotation mismatch")
			}
			for _, want := range []string{`viewBox="0 0 800 260"`, `data-plot-bottom="230"`, `data-time="2026-10-02T11:00:00Z">11:00<`} {
				if !strings.Contains(got, want) {
					t.Errorf("missing %s", want)
				}
			}
			if tc.name == "late sample" {
				for _, want := range []string{`data-time="2026-10-02T11:45:12Z"`, "current 0.01234<"} {
					if !strings.Contains(got, want) {
						t.Errorf("missing %s", want)
					}
				}
			}
		})
	}
}

func TestDayRenderingBudget(t *testing.T) {
	points := make([]agent.Point, 86400)
	for i := range points {
		points[i] = agent.Point{Timestamp: winFrom.Add(time.Second * time.Duration(i)), Value: float64(i % 99)}
	}
	points[2143].Value = -111
	points[2144].Value = 999
	points[len(points)-1].Value = 27
	got := renderMarkup([]Series{{Name: "m", Points: points}}, Options{From: winFrom, To: winFrom.Add(24 * time.Hour)})

	n := strings.Count(got, `class="hit"`)
	t.Logf("86400 samples: %d inspection targets, %d bytes", n, len(got))
	if n != 1728 {
		t.Errorf("50-second means: got %d inspection targets, want 1728", n)
	}
	for _, want := range []string{"current 27<", "min -111<", "max 999<",
		`data-interval-start="2026-10-02T11:00:00Z" data-interval-end="2026-10-02T11:00:50Z" data-value="24.5"`,
		`data-time-format="date-time"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(got, `data-value="999.00"`) {
		t.Error("dense chart plotted an individual reading")
	}
}

func TestAdaptiveTimeLabels(t *testing.T) {
	series := []Series{{Name: "m", Points: []agent.Point{{Timestamp: winFrom, Value: 1}}}}
	for _, span := range []time.Duration{12*time.Hour - time.Nanosecond, 12 * time.Hour, 24 * time.Hour} {
		got := renderMarkup(series, Options{From: winFrom, To: winFrom.Add(span)})
		dateTicks := strings.Count(got, `data-time-format="date-time"`)
		long := span >= 12*time.Hour
		if (dateTicks > 0) != long || (long && (dateTicks > 5 || !strings.Contains(got, ">10-02 11:00<"))) {
			t.Errorf("date ticks = %d for %s", dateTicks, span)
		}
	}
}

func TestHiddenSeriesRefitsScaleAndPreservesPalette(t *testing.T) {
	series := []Series{
		{Name: "noise", Hidden: true, Points: []agent.Point{{Timestamp: winFrom, Value: 9000}}},
		{Name: "db.reads", Points: []agent.Point{{Timestamp: winFrom, Value: 1}, {Timestamp: winTo, Value: 3}}},
	}
	opts := Options{From: winFrom, To: winTo}
	if !Clip(series, opts)[0].Hidden {
		t.Fatal("clip lost hidden flag")
	}
	got := renderMarkup(series, opts)
	for _, want := range []string{`<button type="button" data-series="noise" aria-pressed="false"`, `<button type="button" data-series="db.reads" aria-pressed="true"`, `style="stroke:` + palette[1] + `"`, ">min 1<", ">max 3<", ">current 3<", ">3</text>"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(got, "9000") || strings.Count(got, `class="hit"`) != 2 || strings.Count(got, `class="line"`) != 1 {
		t.Error("hidden samples rendered")
	}
	series[1].Points = nil
	if renderMarkup(series, opts) != "" {
		t.Error("hidden-only data should leave chart empty")
	}
	legend := Legend(series)
	if !strings.Contains(legend, `data-series="db.reads" aria-pressed="true"`) {
		t.Error("empty state missing controls")
	}
}
func TestSeriesLegendModes(t *testing.T) {
	series := []Series{{Name: "a"}, {Name: "<b>"}, {Name: "c"}}
	if strings.Contains(Legend(series[:1]), "<button") {
		t.Error("single-series legend is interactive")
	}
	if strings.Contains(Legend(series), "data-series-all") {
		t.Error("redundant all control rendered")
	}
	series[0].Hidden = true
	got := Legend(series)
	if !strings.Contains(got, `data-series="&lt;b&gt;" aria-pressed="true"`) || strings.Count(got, `class="legend-current"`) != 2 || strings.Contains(got, `class="legend-min"`) {
		t.Error("incorrect mixed selection")
	}
}
func TestWindowSummaryDecimalAndMean(t *testing.T) {
	points := make([]agent.Point, 2000)
	for i := range points {
		points[i] = agent.Point{Timestamp: winFrom.Add(time.Duration(i) * time.Second), Value: 1809010}
	}
	points[100].Value = 1809014
	series := []Series{{Name: "commits", Points: append(points, agent.Point{Timestamp: winFrom.Add(-time.Second), Value: 999999999})}}
	got := renderMarkup(series, Options{From: winFrom, To: winTo})
	for _, want := range []string{">current 1809010<", ">min 1809010<", ">max 1809014<", ">mean 1809010.00<"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s", want)
		}
	}
	multi := renderMarkup(append(series, Series{Name: "reads", Points: []agent.Point{{Timestamp: winFrom, Value: 1}, {Timestamp: winTo, Value: 1.25}}}), Options{From: winFrom, To: winTo})
	if strings.Count(multi, "legend-mean") != 2 || !strings.Contains(multi, ">mean 1.13<") {
		t.Error("missing multi-series means")
	}
}

func TestLegendRoundsSignedMeansToTwoPlaces(t *testing.T) {
	for _, tc := range []struct {
		value float64
		mean  string
	}{
		{-1.125, "-1.13"},
		{1.005, "1.01"},
		{9.999, "10.00"},
		{-0.001, "0.00"},
		{1e21, "1000000000000000000000.00"},
	} {
		markup := Legend([]Series{{Name: "delta", Points: []agent.Point{{Value: tc.value}}}})
		if !strings.Contains(markup, ">mean "+tc.mean+"<") {
			t.Errorf("mean of %g should display %s: %s", tc.value, tc.mean, markup)
		}
	}
}
func TestChartPeakHasHeadroom(t *testing.T) {
	got := renderMarkup([]Series{{Name: "sessions", Points: []agent.Point{
		{Timestamp: winFrom, Value: 1}, {Timestamp: winTo, Value: 2},
	}}}, Options{From: winFrom, To: winTo})
	if !strings.Contains(got, ">2.5</text>") {
		t.Error("axis must reserve headroom above peak 2")
	}
	if !strings.Contains(got, ">max 2<") {
		t.Error("headroom changed reported peak")
	}
}
