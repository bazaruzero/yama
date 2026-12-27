package server

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/web/config"
)

func TestSelfExpectedResponses(t *testing.T) {
	desc := fixtureSource(t)
	cfg := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/source":
			json.NewEncoder(w).Encode(desc)
		case "/api/v1/self-monitoring/history":
			if r.URL.Query().Get("series") == selfmon.StorageBySource {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusUnprocessableEntity)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	var logs bytes.Buffer
	dir, err := NewDirectory(config.SystemConfig{Agents: map[string]config.AgentConfig{"east": cfg}}, nil, slog.New(slog.NewTextHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	const root = "/agents/east/self-monitoring"
	directoryRequest(dir.Handler(), root)
	body := directoryRequest(dir.Handler(), root+"/panels/Collection%20Throughput?source="+desc.ID).Body.String()
	old := directoryRequest(dir.Handler(), root+"/panels/Badger%20Logical%20Size%20by%20Source?source="+desc.ID).Body.String()
	if !strings.Contains(body, "shorter period") || !strings.Contains(old, "Unavailable") || strings.Contains(logs.String(), "ERROR") {
		t.Errorf("expected responses must not open incidents: %s", logs.String())
	}
}

func TestSelfCatalog(t *testing.T) {
	graphs := selfGraphs()
	categories, names, series := map[string]int{}, map[string]bool{}, map[string]bool{}
	lines := false
	for _, g := range graphs {
		if len(g.Description) < 160 || g.Unit == "" || g.Category == "" || names[g.Name] || len(g.Metric) == 0 || len(g.Metric) > 8 || g.Ungrouped {
			t.Errorf("invalid graph: %+v", g)
		}
		names[g.Name] = true
		if g.Name == "Housekeeping Space Reclaimed" && (g.Transparency == nil || *g.Transparency != 100) {
			t.Error("thin reclaimed columns require opaque paint")
		}
		categories[g.Category]++
		for _, key := range g.Metric {
			if selfmon.SeriesID(key) == 0 && key != selfmon.StorageBySource || g.MetricLabels[key] == "" || series[key] {
				t.Errorf("bad series %s: %s", g.Name, key)
			}
			series[key] = true
		}
		if len(g.Thresholds) == 2 && g.Metric[0] == "fs_percent" && g.Thresholds[0].Value == 80 && g.Thresholds[1].Value == 90 {
			lines = true
		}
	}
	if !lines || len(names) != 34 || len(categories) != 9 || len(series) != int(selfmon.SeriesID("hk_target"))+1 || !names["Collection Throughput"] || categories["Process CPU"] != 2 || categories["Housekeeping"] != 4 {
		t.Fatalf("catalog: %v %d series", categories, len(series))
	}
}

func TestMetricHealthExplainsSuspension(t *testing.T) {
	for _, g := range selfGraphs() {
		if g.Name != "Metric Health" {
			continue
		}
		for _, reason := range []string{"Suspended", "source outage", "server version", "excluded role", "unknown role"} {
			if !strings.Contains(g.Description, reason) {
				t.Errorf("Metric Health help missing %q", reason)
			}
		}
		return
	}
	t.Fatal("missing Metric Health panel")
}

func TestSelfStorageGraphs(t *testing.T) {
	want := map[string]struct {
		unit      string
		metrics   []string
		describes []string
	}{
		"Badger Disk Usage":             {"KiB", []string{"lsm", "vlog", "memtable_wal", "badger_other", "size", "hk_limit", "hk_target"}, []string{"allocated", ".sst", ".vlog", ".mem", "60 seconds", "sparse", "segments", "housekeeping", "agent directory", "pending removal", "retention limit", "cleanup target"}},
		"Badger Storage Growth":         {"MiB/h", []string{"growth"}, []string{"allocated", "current reading", "baseline", "hour", "negative"}},
		"Badger Logical Size by Source": {"MiB", []string{"storage_by_source"}, []string{"logical", "estimate", "keys", "values", "60 seconds", "disk", "source", "accounting", "checkpoint", "metadata", "unavailable", "disabled", "retained state"}},
		"Filesystem Space":              {"GiB", []string{"fs_total", "fs_used", "fs_available"}, []string{"statfs", "reserved", "unprivileged"}},
		"Filesystem Utilization":        {"%", []string{"fs_percent"}, []string{"statfs", "80%", "90%"}},
	}
	for _, g := range selfGraphs() {
		if g.Category != "Storage" {
			continue
		}
		spec, ok := want[g.Name]
		if !ok || g.Unit != spec.unit || !slices.Equal(g.Metric, spec.metrics) {
			t.Errorf("unexpected storage graph %s: %s %v", g.Name, g.Unit, g.Metric)
		}
		for _, word := range spec.describes {
			if !strings.Contains(strings.ToLower(g.Description), word) {
				t.Errorf("%s description missing %q", g.Name, word)
			}
		}
		delete(want, g.Name)
	}
	if len(want) != 0 {
		t.Errorf("missing storage graphs: %v", want)
	}
}

func TestSelfDashboard(t *testing.T) {
	desc := fixtureSource(t)
	var reads atomic.Int32
	var disabled, malformed atomic.Bool
	endpoint := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		send := func(data any) {
			if err := json.NewEncoder(w).Encode(data); err != nil {
				t.Error(err)
			}
		}
		switch r.URL.Path {
		case "/api/v1/source":
			send(desc)
		case "/api/v1/self-monitoring":
			if disabled.Load() {
				http.NotFound(w, r)
				return
			}
			send(selfmon.Status{Agent: "monitor", PID: 12, Interval: 5, Launch: selfmon.Launch{Started: time.Now().UTC(), Version: "0.14.0", Commit: "123abcd"}, Collection: selfmon.Collection{Connection: "Disconnected", Failures: []selfmon.Failure{{Metric: "<script>unsafe", Cause: "timeout", Consecutive: 2}}}})
		case "/api/v1/self-monitoring/history":
			reads.Add(1)
			q := r.URL.Query()
			if len(q) != 3 || len(q["series"]) == 0 || q.Get("from") == "" {
				t.Errorf("query %s", r.URL)
			}
			to, _ := time.Parse(time.RFC3339Nano, q.Get("to"))
			start := to.Add(-time.Minute)
			h := selfmon.History{Times: []time.Time{start, start.Add(time.Second), to}, Series: map[string][]*float64{}, Launches: []selfmon.Launch{{Started: start, Version: "0.14.0", Commit: "abc"}}, Outages: []selfmon.Outage{{From: start, To: to}}}
			v := 0.0126
			// Older agents may attach a live reason to a historical range.
			h.Unavailable = map[string]string{q["series"][0]: "disabled"}
			for _, key := range q["series"] {
				h.Series[key] = []*float64{&v, nil, &v}
				if mb, ok := map[string]float64{"size": 604.0 / 1024, "memtable_wal": 584.0 / 1024, "fs_total": 1024 * 1024, "fs_used": 1536, "fs_available": 512}[key]; ok {
					h.Series[key] = []*float64{&mb, nil, &mb}
				}
				if strings.HasPrefix(key, "iops_") {
					h.Series[key] = []*float64{nil, nil, nil}
				}
			}
			if malformed.Load() {
				h.Times = nil
			}
			send(h)
		default:
			t.Errorf("unexpected agent request %s", r.URL)
		}
	})
	handler := directoryHandler(t, map[string]config.AgentConfig{"east": endpoint}, map[string][]config.Graph{"east": {{Name: "Ordinary"}}})
	const root = "/agents/east/self-monitoring"
	page := directoryRequest(handler, root)
	body := page.Body.String()
	if page.Code != 200 || !strings.Contains(body, "123abcd") || !strings.Contains(body, "&lt;script&gt;unsafe") || strings.Count(body, `<details class="category">`) != 9 || strings.Count(body, "data-panel=") != 34 || strings.Contains(body, "Ordinary") || strings.Contains(body, `class="self-housekeeping"`) || reads.Load() != 0 {
		t.Fatalf("initial dashboard %d %d reads, %d bytes", page.Code, reads.Load(), len(body))
	}
	panel := func(name string) string {
		return directoryRequest(handler, root+"/panels/"+name+"?source="+desc.ID).Body.String()
	}
	cpu := panel("Process%20CPU%20Usage")
	if strings.Contains(cpu, "Unavailable at last sample") {
		t.Error("live reason hid a valid historical reading")
	}
	if strings.Contains(cpu, `class="zoom-data"`) {
		t.Error("local zoom would lose missing timestamps")
	}
	for _, s := range []string{`class="chart"`, "0.013", "User", "Total", "self-events", "outages", "launches"} {
		if !strings.Contains(cpu, s) {
			t.Errorf("CPU missing %q", s)
		}
	}
	if reads.Load() != 1 {
		t.Errorf("reads %d", reads.Load())
	}
	if !strings.Contains(panel("Block%20IOPS"), "Unavailable") {
		t.Error("missing IOPS should be unavailable")
	}
	disk := panel("Badger%20Disk%20Usage")
	for _, s := range []string{"KiB", "Memtable WAL", "Other", `data-value="604"`, `data-value="584"`} {
		if !strings.Contains(disk, s) {
			t.Errorf("disk usage missing %q", s)
		}
	}
	volume := panel("Filesystem%20Space")
	for _, s := range []string{"TiB", `data-value="1"`, `data-value="0.00146"`, `data-value="0.000488"`} {
		if !strings.Contains(volume, s) {
			t.Errorf("volume missing %q", s)
		}
	}
	malformed.Store(true)
	if !strings.Contains(panel("Process%20CPU%20Usage"), "Data unavailable") {
		t.Error("malformed response accepted")
	}
	disabled.Store(true)
	if !strings.Contains(directoryRequest(handler, root).Body.String(), "Self-monitoring is unavailable") {
		t.Error("missing disabled message")
	}
}
