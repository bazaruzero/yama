package server

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/web/config"
)

func TestSelfHousekeepingBanner(t *testing.T) {
	desc := fixtureSource(t)
	cleanup := time.Date(2026, 12, 21, 9, 12, 12, 0, time.UTC)
	for _, tc := range []struct {
		name        string
		status      selfmon.HousekeepingStatus
		want, avoid []string
	}{
		{"disabled", selfmon.HousekeepingStatus{}, []string{"Disabled"}, []string{"0001-", "0 B", "0 ms"}},
		{"waiting", selfmon.HousekeepingStatus{Enabled: true}, []string{"Enabled", "Last check", "Last cleanup"}, []string{"0001-", "0 B", "0 ms"}},
		{"unknown", selfmon.HousekeepingStatus{
			Enabled: true, LastCleanup: cleanup, Reason: "size", DurationMS: 12.5, RemovedSegments: 1,
		}, []string{"Size", "Unknown", "12.5 ms"}, []string{"0 B"}},
		{"measured zero", selfmon.HousekeepingStatus{
			Enabled: true, LastCleanup: cleanup, Reason: "age", FreedBytes: new(int64), RemovedSegments: 1,
		}, []string{"Age", "0 B", "0 ms"}, nil},
		{"cleanup and error", selfmon.HousekeepingStatus{
			Enabled: true, LastCleanup: cleanup, LastCheck: cleanup.Add(time.Minute), Reason: "age_and_size",
			FreedBytes: new(int64(1572864)), RemovedSegments: 3, DurationMS: 32.125,
			LastError: "removal: permission_denied", LastErrorAt: cleanup.Add(2 * time.Minute),
		}, []string{
			`datetime="2026-12-21T09:13:12Z"`, `datetime="2026-12-21T09:12:12Z"`,
			"Age and size", "1.5 MiB", "Segments removed</dt><dd>3", "32.125 ms",
			"removal: permission_denied", `datetime="2026-12-21T09:14:12Z"`,
		}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/v1/source" {
					json.NewEncoder(w).Encode(desc)
					return
				}
				json.NewEncoder(w).Encode(selfmon.Status{
					Launch: selfmon.Launch{Started: cleanup.Add(-time.Hour)}, PID: 123, Interval: 5, Housekeeping: &tc.status,
				})
			})
			handler := directoryHandler(t, map[string]config.AgentConfig{"east": ep}, nil)
			body := directoryRequest(handler, "/agents/east/self-monitoring/banner?source="+desc.ID).Body.String()
			_, block, ok := strings.Cut(body, `class="self-housekeeping"`)
			if !ok {
				t.Fatal("missing housekeeping status")
			}
			block, _, _ = strings.Cut(block, "</section>")
			for _, want := range tc.want {
				if !strings.Contains(block, want) {
					t.Errorf("expected %q in %s", want, block)
				}
			}
			for _, avoid := range tc.avoid {
				if strings.Contains(block, avoid) {
					t.Errorf("unexpected %q in %s", avoid, block)
				}
			}
		})
	}
}

func TestSelfHousekeepingHistory(t *testing.T) {
	desc := fixtureSource(t)
	zero, one, half, large, target := 0.0, 1.0, 0.5, 2048.0, 1536.0
	values := map[string][]*float64{
		"hk_check_ms": {&half, nil}, "hk_rotation_ms": {nil, nil},
		"hk_freed_age": {&large, &zero}, "hk_freed_size": {&one, nil}, "hk_freed_both": {&zero, &zero},
		"hk_active": {&one, &one}, "hk_closed": {&one, &zero}, "hk_pending": {&zero, &one},
		"hk_retention_days": {nil, nil}, "hk_history_days": {&half, new(0.0001)},
		"hk_limit": {&large, &large}, "hk_target": {&target, &target},
	}
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		q := r.URL.Query()
		to, _ := time.Parse(time.RFC3339Nano, q.Get("to"))
		h := selfmon.History{Times: []time.Time{to.Add(-time.Minute), to}, Series: map[string][]*float64{}}
		for _, key := range q["series"] {
			h.Series[key] = values[key]
			if h.Series[key] == nil {
				h.Series[key] = []*float64{&one, &one}
			}
		}
		json.NewEncoder(w).Encode(h)
	})
	handler := directoryHandler(t, map[string]config.AgentConfig{"east": ep}, nil)
	for _, tc := range []struct {
		panel, filter string
		want, avoid   []string
	}{
		{"Housekeeping Duration", "", []string{"Check", "Rotation", `data-display-unit="µs"`, `data-value="500" role="img"`, `data-isolated`}, []string{"Unavailable", `data-value="0" role="img"`}},
		{"Housekeeping Duration", "hk_rotation_ms", []string{"No data"}, []string{"Unavailable", `class="hit"`}},
		{"Housekeeping Space Reclaimed", "", []string{"Age and size", `class="column-plot"`, `data-display-unit="GiB"`, `data-value="2" role="img"`, `data-value="0" role="img"`, "Unavailable at last sample · Size"}, nil},
		{"Badger Segments", "", []string{"Active", "Closed", "Pending removal", `title="segments"`, `data-value="1.00" role="img"`}, nil},
		{"Badger Retention Depth", "", []string{"Configured retention", "Available history", `title="days"`, `data-value="0.5" role="img"`, `data-value="0.0001" role="img"`}, []string{"Unavailable"}},
		{"Badger Disk Usage", "", []string{"Retention limit", "Cleanup target", `data-display-unit="GiB"`, `data-value="2" role="img"`, `data-value="1.5" role="img"`, "stroke-dasharray", `class="zoom-data"`, `"dashed":true`}, nil},
		{"Badger Disk Usage", "size", []string{`data-display-unit="MiB"`, `data-value="1"`}, []string{"stroke-dasharray"}},
	} {
		q := url.Values{"source": {desc.ID}}
		if tc.filter != "" {
			q.Set("p."+tc.panel+".series", tc.filter)
		}
		body := directoryRequest(handler, "/agents/east/self-monitoring/panels/"+url.PathEscape(tc.panel)+"?"+q.Encode()).Body.String()
		for _, want := range tc.want {
			if !strings.Contains(body, want) {
				t.Errorf("%s %s missing %q", tc.panel, tc.filter, want)
			}
		}
		for _, avoid := range tc.avoid {
			if strings.Contains(body, avoid) {
				t.Errorf("%s %s unexpectedly contains %q", tc.panel, tc.filter, avoid)
			}
		}
	}
}

func TestSelfHousekeepingDenseHistory(t *testing.T) {
	desc := fixtureSource(t)
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		q := r.URL.Query()
		from, _ := time.Parse(time.RFC3339Nano, q.Get("from"))
		// More than 3,000 readings in one displayed interval. The two
		// non-zero observations have a maximum of 6 and a sum of 8.
		times := make([]time.Time, 3001)
		values := make([]float64, len(times))
		for i := range times {
			times[i] = from.Add(time.Duration(i) * time.Microsecond)
		}
		values[0], values[1] = 2, 6
		json.NewEncoder(w).Encode(map[string]any{"times": times, "series": map[string][]float64{q.Get("series"): values}})
	})
	handler := directoryHandler(t, map[string]config.AgentConfig{"east": ep}, nil)
	for _, tc := range []struct{ panel, key, value string }{
		{"Housekeeping Duration", "hk_rotation_ms", "6"},
		{"Housekeeping Space Reclaimed", "hk_freed_both", "8"},
	} {
		q := url.Values{"source": {desc.ID}, "p." + tc.panel + ".series": {tc.key}}
		body := directoryRequest(handler, "/agents/east/self-monitoring/panels/"+url.PathEscape(tc.panel)+"?"+q.Encode()).Body.String()
		if !strings.Contains(body, `data-resolution="interval"`) || !strings.Contains(body, `data-value="`+tc.value+`" role="img"`) {
			t.Errorf("%s missed interval value %s", tc.panel, tc.value)
		}
	}
}

func TestSelfHousekeepingOlderAgent(t *testing.T) {
	desc := fixtureSource(t)
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		q := r.URL.Query()
		to, _ := time.Parse(time.RFC3339Nano, q.Get("to"))
		h := selfmon.History{Times: []time.Time{to}, Series: map[string][]*float64{}}
		v := 15.0
		for _, key := range q["series"] {
			if strings.HasPrefix(key, "hk_") {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			h.Series[key] = []*float64{&v}
		}
		json.NewEncoder(w).Encode(h)
	})
	var logs bytes.Buffer
	dir, err := NewDirectory(config.SystemConfig{Agents: map[string]config.AgentConfig{"east": ep}}, nil, slog.New(slog.NewTextHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	const root = "/agents/east/self-monitoring/panels/"
	for _, path := range []string{"Badger%20Segments", "Badger%20Disk%20Usage"} {
		panel := root + path + "?source=" + desc.ID
		if path == "Badger%20Disk%20Usage" {
			body := directoryRequest(dir.Handler(), panel).Body.String()
			if !strings.Contains(body, `data-value="15"`) || !strings.Contains(body, `class="zoom-data"`) || strings.Contains(body, "Unavailable") {
				t.Error("legacy disk samples lost")
			}
			panel += "&p.Badger%20Disk%20Usage.series=hk_target"
			mixed := directoryRequest(dir.Handler(), panel+"&p.Badger%20Disk%20Usage.series=size").Body.String()
			if !strings.Contains(mixed, `data-value="15"`) || !strings.Contains(mixed, `data-series="hk_target"`) {
				t.Error("mixed selection lost the requested guide or disk data")
			}
		}
		body := directoryRequest(dir.Handler(), panel).Body.String()
		if !strings.Contains(body, "update the agent") || strings.Contains(body, `class="hit"`) || !strings.Contains(body, `class="legend"`) {
			t.Errorf("unexpected unsupported state for %s", panel)
		}
	}
	if strings.Contains(logs.String(), "ERROR") {
		t.Error(logs.String())
	}
}
