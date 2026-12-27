package server

import (
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/bazaruzero/yama/internal/web/config"
)

const (
	zoomFrom = "2026-01-01T00:16:00.000000001Z"
	zoomTo   = "2026-01-01T00:16:30.987654321Z"
	zoomPair = "zoom.from=2026-01-01T03:16:00.000000001%2B03:00&zoom.to=" + zoomTo
)

func TestDashboardZoomControlsAndLinks(t *testing.T) {
	const fixed = "p.Queries.from=" + chartTestFrom + "&p.Queries.to=" + chartTestTo
	const back = "from=2026-01-01T00%3A15%3A00.123456789Z&to=2026-01-01T00%3A20%3A00.987654321Z"
	for _, tc := range []struct{ name, override, base, backup string }{
		{"inherited", "", "inherit", ""},
		{"invalid override", "p.Queries.range=wrong", "inherit", ""},
		{"preset", "p.Queries.range=15m", "15m", "range=15m"},
		{"fixed override", fixed + "&p.Queries.zoomBack=range%3D1h", "fixed", back},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/v1/metrics/reads/data" || r.URL.Query().Get("from") != zoomFrom || r.URL.Query().Get("to") != zoomTo {
					t.Errorf("standalone metric request %s", r.URL)
				}
				io.WriteString(w, "[]")
			}, []config.Graph{{Name: "Queries", Metric: config.MetricList{"reads", "writes"}}})
			page := get(t, ts.URL+"/?range=3h&refresh=off&p.Queries.series=reads&p.Queries.compact=1&p.Other.range=1h&"+zoomPair+"&"+tc.override)
			dashboard := regexp.MustCompile(`<div id="dashboard"[^>]*>`).FindString(page)
			if !strings.Contains(dashboard, `data-zoom-from="`+zoomFrom+`"`) || !strings.Contains(dashboard, `data-zoom-to="`+zoomTo+`"`) {
				t.Errorf("missing exact dashboard zoom: %s", dashboard)
			}
			for _, control := range []struct {
				attr, base string
				disabled   bool
			}{
				{`id="dashboard-range"`, "3h", false},
				{`class="panel-range"`, tc.base, true},
			} {
				picker := regexp.MustCompile(`(?s)<select [^>]*` + control.attr + `[^>]*>.*?</select>`).FindString(page)
				tag, options, _ := strings.Cut(picker, ">")
				if !strings.Contains(tag, `data-base-range="`+control.base+`"`) || strings.Contains(tag, " disabled") != control.disabled ||
					!strings.Contains(options, `value="fixed" selected disabled>Fixed period</option>`) || strings.Count(options, " selected") != 1 {
					t.Errorf("incorrect active range or base choice on %s", tag)
				}
			}
			for _, attr := range []string{`id="dashboard-reset"`, `class="zoom-reset"`} {
				button := regexp.MustCompile(`<button [^>]*` + attr + `[^>]*>Reset</button>`).FindString(page)
				if strings.Contains(button, " hidden") || !strings.Contains(button, `aria-label="Reset dashboard zoom"`) {
					t.Errorf("missing accessible shared Reset on %s", attr)
				}
			}
			link, err := url.Parse(renderedLink(t, page, "chart-open"))
			if err != nil {
				t.Fatal(err)
			}
			want := url.Values{
				"panel": {"Queries"}, "source": {fixtureSource(t).ID}, "refresh": {"off"}, "range": {"3h"},
				"p.Queries.series": {"reads"}, "p.Queries.compact": {"1"}, "p.Queries.zoomBack": {tc.backup},
				"p.Queries.from": {zoomFrom}, "p.Queries.to": {zoomTo},
			}
			if link.Path != "/chart" || link.Query().Encode() != want.Encode() {
				t.Errorf("standalone query %v, want %v", link.Query(), want)
			}
			single := get(t, ts.URL+link.String())
			assertEmptyFrame(t, single, zoomFrom, zoomTo)
			if strings.Contains(single, `id="dashboard-reset"`) || strings.Contains(single, `data-base-range=`) ||
				!strings.Contains(single, `aria-label="Reset time range for Queries"`) {
				t.Error("standalone controls retained shared zoom")
			}
		})
	}
}

func TestDashboardZoomFragments(t *testing.T) {
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("to") != zoomTo {
			t.Errorf("wrong cutoff: %s", r.URL)
		}
		switch r.URL.Path {
		case "/api/v1/metrics/q/data":
			if q.Get("from") != zoomFrom {
				t.Errorf("wrong chart start: %s", r.URL)
			}
			io.WriteString(w, "[]")
		case "/api/v1/metrics/role/latest":
			if q.Has("from") {
				t.Errorf("unexpected table start: %s", r.URL)
			}
			io.WriteString(w, tableReading)
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	}, []config.Graph{
		{Name: "Queries", Metric: config.MetricList{"q"}},
		{Name: "..", Metric: config.MetricList{"q"}},
		{Name: "State", Table: true, Metric: config.MetricList{"role"}},
	})
	query := "from=" + chartTestFrom + "&to=" + chartTestTo + "&p.Queries.range=15m&p.State.range=1h&" + zoomPair
	page := get(t, ts.URL+"/?"+query)
	form := regexp.MustCompile(`<form id="absolute-range"[^>]*>`).FindString(page)
	if !strings.Contains(form, `data-from="`+chartTestFrom+`"`) || !strings.Contains(form, `data-to="`+chartTestTo+`"`) {
		t.Errorf("lost underlying calendar bounds: %s", form)
	}
	if strings.Count(page, `class="zoom-reset"`) != 2 || strings.Count(page, `value="fixed" selected`) != 4 ||
		len(regexp.MustCompile(`<select class="panel-range"[^>]* disabled`).FindAllString(page, -1)) != 3 {
		t.Error("expected disabled fixed ranges on all panels and chart Reset on charts only")
	}
	assertEmptyFrame(t, getPanelBody(t, ts.URL, page, "Queries"), zoomFrom, zoomTo)
	for _, path := range []string{"/panels/Queries?", "/chart?panel=..&", "/panels/State?"} {
		status, _, body := requestChartView(t, boundFixtureURL(t, ts.URL+path+query), true)
		if status != http.StatusOK || !strings.Contains(body, `data-from="`+zoomFrom+`"`) || !strings.Contains(body, `data-to="`+zoomTo+`"`) {
			t.Errorf("%s fragment did not render the selected bounds (status %d)", path, status)
		}
	}
}

func TestDashboardZoomInvalid(t *testing.T) {
	ts := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "[]") },
		[]config.Graph{{Name: "Queries", Metric: config.MetricList{"q"}}})
	const base = "range=3h&p.Queries.from=" + chartTestFrom + "&p.Queries.to=" + chartTestTo + "&"
	for _, tc := range []struct{ name, query string }{
		{"missing start", "zoom.to=" + zoomTo},
		{"missing end", "zoom.from=" + zoomFrom},
		{"duplicate start", zoomPair + "&zoom.from=" + zoomFrom},
		{"duplicate end", zoomPair + "&zoom.to=" + zoomTo},
		{"malformed duplicate", zoomPair + "&%7Aoom.from=%ZZ"},
		{"malformed", "zoom.from=bad&zoom.to=" + zoomTo},
		{"equal", "zoom.from=" + zoomTo + "&zoom.to=" + zoomTo},
		{"reversed", "zoom.from=" + zoomTo + "&zoom.to=" + zoomFrom},
		{"too long", "zoom.from=1600-01-01T00:00:00Z&zoom.to=" + zoomTo},
		{"preset only", "zoom.range=1h"},
		{"conflict", zoomPair + "&zoom.range=1h"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := get(t, ts.URL+"/?"+base+tc.query)
			if strings.Contains(page, "data-zoom-from") || strings.Contains(page, "data-base-range") ||
				regexp.MustCompile(`<select class="panel-range"[^>]* disabled`).MatchString(page) ||
				!strings.Contains(page, `value="3h" selected`) {
				t.Error("invalid zoom changed the ordinary controls")
			}
			reset := regexp.MustCompile(`<button [^>]*id="dashboard-reset"[^>]*>`).FindString(page)
			if !strings.Contains(reset, " hidden") {
				t.Error("expected hidden dashboard Reset")
			}
			assertEmptyFrame(t, getBound(t, ts.URL+"/panels/Queries?"+base+tc.query), chartTestFrom, chartTestTo)
		})
	}
}

func TestDashboardZoomIgnoredOnStandalone(t *testing.T) {
	ts := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "[]") },
		[]config.Graph{{Name: "Queries", Metric: config.MetricList{"q"}}})
	page := get(t, ts.URL+"/chart?panel=Queries&from="+chartTestFrom+"&to="+chartTestTo+"&"+zoomPair)
	assertEmptyFrame(t, page, chartTestFrom, chartTestTo)
	if strings.Contains(page, "data-zoom-from") || strings.Contains(page, `id="dashboard-reset"`) ||
		strings.Contains(renderedLink(t, page, "chart-open"), "zoom.from") {
		t.Error("standalone view unexpectedly activated dashboard zoom")
	}
}
