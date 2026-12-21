package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

func TestSelfUnitBoundaries(t *testing.T) {
	for _, tc := range []struct {
		unit  string
		peak  float64
		want  string
		value float64
	}{
		{"KiB", 1023.5, "KiB", 1023.5},
		{"KiB", 1024, "MiB", 1},
		{"MiB", 1.0 / 1024, "KiB", 1},
		{"GiB", 1 << 30, "EiB", 1},
		{"MiB/h", 0, "MiB/h", 0},
		{"KiB/s", 0.5 / 1024, "B/s", 0.5},
		{"ms", 0.001, "µs", 1},
		{"ms", 0.000001, "ns", 1},
		{"ms", 999, "ms", 999},
		{"ms/s", 1000, "ms/s", 1000},
		{"%", 1024, "%", 1024},
		{"IOPS", 0.001, "IOPS", 0.001},
	} {
		lines := []chart.Series{{Points: []agent.Point{{Value: tc.peak}}}}
		got := scaleSelfSeries(tc.unit, tc.peak, lines)
		if got != tc.want || lines[0].Points[0].Value != tc.value {
			t.Errorf("%g %s got %g %s, want %g %s", tc.peak, tc.unit, lines[0].Points[0].Value, got, tc.value, tc.want)
		}
	}
}

func TestSelfUnitsBeforeAveraging(t *testing.T) {
	desc := fixtureSource(t)
	endpoint := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		from, _ := time.Parse(time.RFC3339Nano, r.URL.Query().Get("from"))
		to, _ := time.Parse(time.RFC3339Nano, r.URL.Query().Get("to"))
		// The single 1 GiB/h peak shares an interval with several zeros.
		// Every plotted mean is smaller than 1 GiB/h.
		const n = 6000
		points := make([]*float64, n)
		times := make([]time.Time, n)
		zero, peak := 0.0, 1024.0
		for i := range points {
			times[i] = from.Add(to.Sub(from) * time.Duration(i) / n)
			points[i] = &zero
		}
		points[n/2] = &peak
		json.NewEncoder(w).Encode(selfmon.History{Times: times, Series: map[string][]*float64{"growth": points}})
	})
	handler := directoryHandler(t, map[string]config.AgentConfig{"east": endpoint}, nil)
	path := "/agents/east/self-monitoring/panels/Badger%20Storage%20Growth?source=" + desc.ID
	body := directoryRequest(handler, path).Body.String()
	for _, want := range []string{`data-resolution="interval"`, `data-display-unit="GiB/h"`, `aria-label="Net growth mean 0.`, `class="legend-max">max 1<`} {
		if !strings.Contains(body, want) {
			t.Errorf("averaged growth missing %q", want)
		}
	}
}

func TestSelfDisplayUnits(t *testing.T) {
	desc := fixtureSource(t)
	// Each entry supplies one reading in its original API units.
	type sample struct {
		raw        float64
		unit, text string
	}
	samples := map[string]sample{
		selfmon.StorageBySource: {2048, "GiB", "2"},
		"rss":                   {2048, "GiB", "2"},
		"heap_alloc":            {0.5, "KiB", "512"},
		"alloc_rate":            {1.0 / 1048576, "B/s", "1"},
		"disk_read":             {1024, "MiB/s", "1"},
		"logical_write":         {1024 * 1024, "GiB/s", "1"},
		"query_avg":             {0.25, "µs", "250"},
		"collection_max":        {1000, "s", "1"},
		"wait_avg":              {0.000015, "ns", "15"},
		"gc_pause":              {0.0125, "µs/s", "12.5"},
		"size":                  {3072, "GiB", "3"},
		"growth":                {-2048, "GiB/h", "-2"},
		"fs_total":              {512 * 1024, "GiB", "512"},
	}
	endpoint := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		q := r.URL.Query()
		to, _ := time.Parse(time.RFC3339Nano, q.Get("to"))
		h := selfmon.History{Times: []time.Time{to.Add(-time.Second), to}, Series: map[string][]*float64{}}
		for _, name := range q["series"] {
			if name == "hk_limit" || name == "hk_target" {
				// With no active size policy, disk zoom can reuse the samples.
				h.Series[name] = []*float64{nil, nil}
				continue
			}
			v, last := samples[name].raw, 0.0
			if name == selfmon.StorageBySource {
				name = selfmon.SelfStorage
			}
			if name == "vlog" {
				v = 4.0 / 1024
			}
			h.Series[name] = []*float64{&v, &last}
		}
		json.NewEncoder(w).Encode(h)
	})
	handler := directoryHandler(t, map[string]config.AgentConfig{"east": endpoint}, nil)
	adaptive := 0
	for _, g := range selfGraphs() {
		path := "/agents/east/self-monitoring/panels/" + url.PathEscape(g.Name) + "?source=" + desc.ID
		body := directoryRequest(handler, path).Body.String()
		want := g.Unit
		for _, key := range g.Metric {
			if s, ok := samples[key]; ok {
				adaptive++
				want = s.unit
				if !strings.Contains(body, `data-value="`+s.text+`"`) || !strings.Contains(body, `"unitScale":`) || !strings.Contains(body, `data-display-unit="`+want+`"`) {
					t.Errorf("%s missing %s %s or zoom scale", g.Name, s.text, s.unit)
				}
			}
		}
		if !strings.Contains(body, `class="chart-unit" title="`+want+`"`) {
			t.Errorf("%s expected %s", g.Name, want)
		}
		if g.Name == "Badger Disk Usage" && (!strings.Contains(body, `data-value="0.00000381"`) || !strings.Contains(body, `max 0.00000381`)) {
			t.Error("4 KiB became zero alongside a 3 GiB total")
		}
		if g.Name == "Badger Disk Usage" && (strings.Contains(body, "Unavailable") || strings.Contains(body, "Retention limit") || strings.Contains(body, "Cleanup target")) {
			t.Error("disabled size policy should omit guides without an error")
		}
	}
	if adaptive != 13 {
		t.Errorf("tested %d automatic panels", adaptive)
	}
}
