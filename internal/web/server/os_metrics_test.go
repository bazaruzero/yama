package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

func TestOSTable(t *testing.T) {
	desc := fixtureSource(t)
	host := strings.Repeat("a", 64)
	g := config.Graph{Name: "Machine", OS: true, Table: true,
		Metric:       config.MetricList{"host.boot_time", "host.memory", "host.kernel", "host.os", "host.fqdn"},
		MetricLabels: map[string]string{"host.boot_time": "System Boot Time"}}
	var reads atomic.Int32
	ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		reads.Add(1)
		q := r.URL.Query()
		if r.URL.Path != "/api/v1/os/info" || len(q) != 3 || q.Get("source") != desc.ID || q.Get("host_id") != host || q.Get("to") != tableTo {
			t.Error(r.URL)
		}
		w.Header().Set(source.IDHeader, desc.ID)
		w.Header().Set("Yama-OS-Metrics", "enabled")
		w.Header().Set("Yama-OS-Host-ID", host)
		fmt.Fprint(w, `{"host.boot_time":{"timestamp":"2025-02-01T00:00:00Z","type":"text","value":"2025-01-01T23:00:00Z"},
  "host.fqdn":{"timestamp":"2025-02-01T00:00:00Z","type":"text","value":"short"},
  "host.memory":{"timestamp":"`+tableTo+`","type":"gauge","value":137438953472},"host.os":`+tableReading+`}`)
	}, []config.Graph{g})
	body := get(t, ts.URL+"/panels/Machine?"+tableBounds+"&source="+desc.ID+"&host_id="+host)
	if reads.Load() != 1 {
		t.Errorf("info reads %d", reads.Load())
	}
	for _, part := range []string{`data-from="` + tableFrom + `"`, `data-to="` + tableTo + `"`, ">System Boot Time<", "2025-01-01T23:00:00Z", `datetime="2025-02-01T00:00:00Z"`, ">128 GiB<", `datetime="` + tableTo + `"`, "table-missing", "&lt;server&gt; &amp; SECRET", "short (short hostname)"} {
		if !strings.Contains(body, part) {
			t.Errorf("missing %q", part)
		}
	}
	if strings.Contains(body, "<server>") || strings.Index(body, "host.boot_time") > strings.Index(body, "host.memory") {
		t.Error("unsafe or reordered rows")
	}
}

func TestOSChart(t *testing.T) {
	desc := fixtureSource(t)
	host := strings.Repeat("b", 64)
	const query = "?" + tableBounds
	for _, tc := range []struct {
		family, key, unit, value string
		raw                      float64
	}{
		{"network.traffic", "eth0 OUT", "MiB/s", "2", 2097152},
		{"network.packets", "eth0 OUT", "packets/s", "40", 40},
		{"network.errors_drops", "eth0 TX Drops", "events/s", "5", 5},
		{"io.latency", "vg_pg-data (dm-0) Write", "µs", "25", 0.025},
		{"io.iops", "sda Read", "IOPS", "11", 11},
		{"io.traffic", "sda Write", "KiB/s", "4", 4096},
		{"io.utilization", "dm-0", "%", "25", 25},
	} {
		t.Run(tc.family, func(t *testing.T) {
			g := config.Graph{Name: "Family", OS: true, Family: tc.family, FamilyLines: true}
			first, _ := time.Parse(time.RFC3339Nano, tableFrom)
			values := map[string]float64{tc.key: tc.raw}
			if tc.family == "network.traffic" {
				values["eth0 IN"] = 1024
			}
			samples := []osmetrics.Sample{{Timestamp: first, Values: values}, {Timestamp: first.Add(time.Millisecond), Values: map[string]float64{}}, {Timestamp: first.Add(time.Second), Values: map[string]float64{tc.key: 0}}}
			ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("family") != tc.family {
					t.Error(r.URL)
				}
				w.Header().Set(source.IDHeader, desc.ID)
				w.Header().Set("Yama-OS-Metrics", "enabled")
				w.Header().Set("Yama-OS-Host-ID", host)
				json.NewEncoder(w).Encode(samples)
			}, []config.Graph{g})
			path := ts.URL + "/panels/Family" + query + "&source=" + desc.ID + "&host_id=" + host
			body := get(t, path)
			for _, want := range []string{`class="dynamic-zoom-data"`, `data-series="` + tc.key + `"`, `data-value="` + tc.value + `"`, `data-value="0"`, `>` + tc.unit + `</span>`} {
				if !strings.Contains(body, want) {
					t.Errorf("missing %s", want)
				}
			}
			if strings.Count(body, `class="line" data-series="`+tc.key+`"`) != 2 {
				t.Error("bridged missing frame")
			}
			if tc.family == "network.traffic" {
				selected := get(t, path+"&p.Family.dynamic_series=include.bmV0d29yay50cmFmZmlj.ZXRoMCBJTg")
				if !strings.Contains(selected, `data-value="1"`) || !strings.Contains(selected, `data-display-unit="KiB/s"`) || strings.Contains(selected, `data-value="2048"`) {
					t.Error("selection failed to rescale")
				}
			}
		})
	}
}

func TestOSNamedCharts(t *testing.T) {
	desc := fixtureSource(t)
	host := strings.Repeat("b", 64)
	ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, desc.ID)
		w.Header().Set("Yama-OS-Metrics", "enabled")
		w.Header().Set("Yama-OS-Host-ID", host)
		values := map[string]float64{}
		for _, key := range r.URL.Query()["series"] {
			values[key] = map[string]float64{"load.cpu_count": 128, "load.avg1": 2, "memory.used": 2048, "memory.total": 137438953472, "cpu.user": 10, "cpu.system": 20}[key]
		}
		first, _ := time.Parse(time.RFC3339Nano, tableFrom)
		json.NewEncoder(w).Encode([]osmetrics.Sample{{Timestamp: first, Values: values}, {Timestamp: first.Add(time.Millisecond), Values: map[string]float64{}}, {Timestamp: first.Add(time.Second), Values: values}})
	}, []config.Graph{
		{Name: "Load", OS: true, Metric: config.MetricList{"load.avg1", "load.cpu_count"}},
		{Name: "Memory", OS: true, Metric: config.MetricList{"memory.total", "memory.used"}},
		{Name: "Mixed", OS: true, Metric: config.MetricList{"memory.total", "memory.used", "swap.used"}},
		{Name: "CPU", OS: true, Metric: config.MetricList{"cpu.user", "cpu.system"}, StackedArea: true},
	})
	panel := func(name, query string) string {
		return get(t, ts.URL+"/panels/"+name+"?"+tableBounds+"&source="+desc.ID+"&host_id="+host+query)
	}
	if body := panel("Load", ""); !strings.Contains(body, `data-series="load.cpu_count" aria-pressed="false"`) || !strings.Contains(body, ">CPU Count<") || strings.Count(body, `class="line"`) != 2 {
		t.Error("missing hidden CPU Count or load gap")
	}
	if body := panel("Load", "&p.Load.series=load.cpu_count"); !strings.Contains(body, `data-value="128"`) {
		t.Error("lost explicit selection")
	}
	if body := panel("Memory", "&p.Memory.series=memory.used"); !strings.Contains(body, `data-display-unit="KiB"`) || !strings.Contains(body, `data-value="2"`) || !strings.Contains(body, `"breakBefore":true`) {
		t.Error("memory units or gap lost")
	}
	for _, tc := range []struct{ name, query, labels string }{
		{"Memory", "", "Total,Used"},
		{"Mixed", "", "Total,Memory Used,Swap Used"},
		{"Mixed", "&p.Mixed.series=swap.used", "Total,Memory Used,Swap Used"},
	} {
		body := panel(tc.name, tc.query)
		for _, label := range strings.Split(tc.labels, ",") {
			if !strings.Contains(body, `<span class="legend-name">`+label+`</span>`) {
				t.Errorf("%s%s missing legend and tooltip label %q", tc.name, tc.query, label)
			}
		}
	}
	if body := panel("CPU", ""); strings.Count(body, `class="stack-mark"`) != 4 || strings.Contains(body, `class="stack-layer"`) {
		t.Error("CPU stack bridged missing frame")
	}
}

// The web layer can reuse raw readings without reversing either direction.
func TestOSDisplayValues(t *testing.T) {
	at := time.Unix(1800000000, 0)
	s := &Server{now: func() time.Time { return at }}
	window := chart.Options{From: at, To: at.Add(time.Second), Panel: "Network", FamilyLines: true}
	view := panelView{Graph: config.Graph{Name: "Network", Family: "network.traffic", OS: true, Unit: "B/s"}}
	samples := []osmetrics.Sample{{Timestamp: at, Values: map[string]float64{"eth0 IN": 1024, "eth0 OUT": 2097152}}}
	result := s.renderOS(t.Context(), view, window, nil, strings.Repeat("a", 64), samples)
	if result.Graph.Unit != "MiB/s" || !strings.Contains(string(result.Chart), `data-value="2"`) || samples[0].Values["eth0 OUT"] != 2097152 {
		t.Error("display conversion altered the source or lost scale")
	}
	if !strings.Contains(string(result.Legend), "mean 0.000977<") || !strings.Contains(string(result.Chart), `data-value="0.000977"`) {
		t.Error("small input component must stay visible in statistics and inspection")
	}
}
