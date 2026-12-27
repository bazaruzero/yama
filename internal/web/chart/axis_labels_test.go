package chart

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/bazaruzero/yama/internal/web/agent"
)

func TestAxisLabels(t *testing.T) {
	data, err := os.ReadFile("testdata/axis_labels.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name          string
		Values        []float64
		Full, Compact []string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			for compact, want := range map[bool][]string{false: tc.Full, true: tc.Compact} {
				if got := axisLabels(tc.Values, compact); !slices.Equal(got, want) {
					t.Errorf("compact=%t got %q, want %q", compact, got, want)
				}
			}
		})
	}
}

func TestRenderRawAxisValues(t *testing.T) {
	series := []Series{{Name: "reads", Points: []agent.Point{
		{Timestamp: winFrom, Value: 8000},
		{Timestamp: winTo, Value: 12000},
	}}}
	opts := Options{From: winFrom, To: winTo}
	full := renderMarkup(series, opts)
	if !strings.Contains(full, `data-compact="false"`) {
		t.Error("missing default full axis mode")
	}
	ticks := regexp.MustCompile(`<text class="label label-y"[^>]*>[^<]*</text>`).FindAllString(full, -1)
	want := []string{"8000", "9000", "10000", "11000", "12000", "13000"}
	if len(ticks) != len(want) {
		t.Fatalf("unexpected ticks %v", ticks)
	}
	for i, tick := range ticks {
		if !strings.Contains(tick, `data-value="`+want[i]+`"`) || !strings.Contains(tick, ">"+want[i]+"<") {
			t.Errorf("want raw and visible value %s in %s", want[i], tick)
		}
	}
}

func TestRenderCompactAxisPreservesGeometryAndReadings(t *testing.T) {
	series := []Series{{Name: "reads", Points: []agent.Point{
		{Timestamp: winFrom, Value: 8000},
		{Timestamp: winTo, Value: 12000},
	}}}
	opts := Options{From: winFrom, To: winTo}
	full := renderMarkup(series, opts)
	opts.CompactYAxis = true
	compact := renderMarkup(series, opts)
	if !strings.Contains(compact, `data-compact="true"`) {
		t.Error("missing compact axis mode")
	}
	if !strings.Contains(compact, `data-value="12000" role="img" aria-label="12000"><tspan aria-hidden="true">12K</tspan>`) {
		t.Error("compact caption should retain the full value as its accessible name")
	}
	if !strings.Contains(compact, `data-value="12000.00" role="img"`) ||
		!strings.Contains(compact, `<strong class="legend-current">current 12000</strong>`) ||
		!strings.Contains(compact, `<span class="legend-mean">mean 10000.00</span>`) {
		t.Error("expected full sample and legend readings")
	}
	// Leave tick coordinates, raw values, gridlines, plot geometry, hits, and
	// legends in the comparison. Caption text and accessibility may change.
	tickText := regexp.MustCompile(`(<text class="label label-y" [^>]*?)( role="img" aria-label="[^"]+")?>.*?</text>`)
	withoutCaptions := func(svg string) string {
		svg = strings.ReplaceAll(svg, ` data-compact="true"`, ` data-compact="false"`)
		return tickText.ReplaceAllString(svg, `$1></text>`)
	}
	if withoutCaptions(compact) != withoutCaptions(full) {
		t.Error("compact mode changed original SVG geometry or readings")
	}
}
