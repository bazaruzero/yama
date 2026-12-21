package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/config"
)

func TestSelfStorageBySource(t *testing.T) {
	desc := fixtureSource(t)
	previous, _ := source.New("past", 5433, "<archive>")
	one, two, large := 1.0, 2.0, 3072.0
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		q := r.URL.Query()
		if r.URL.Path != "/api/v1/self-monitoring/history" || len(q["series"]) != 1 || q.Get("series") != "storage_by_source" {
			t.Errorf("wrong query: %s", r.URL)
		}
		to, _ := time.Parse(time.RFC3339Nano, q.Get("to"))
		h := selfmon.History{Times: []time.Time{to.Add(-time.Minute), to}, Sources: []source.Descriptor{desc, previous}, Series: map[string][]*float64{
			"self_monitoring": {&one, &two}, previous.ID: {&large, &large}, desc.ID: {nil, &one}, "unassigned": {&one, &one},
			"os_metrics": {&large, &two},
		}}
		json.NewEncoder(w).Encode(h)
	})
	handler := directoryHandler(t, map[string]config.AgentConfig{"east": ep}, nil)
	const panel = "Badger Logical Size by Source"
	query := url.Values{"source": {desc.ID}}
	path := "/agents/east/self-monitoring/panels/" + url.PathEscape(panel) + "?"
	body := directoryRequest(handler, path+query.Encode()).Body.String()
	for _, want := range []string{`data-display-unit="GiB"`, "Self-monitoring", "past:5433/&lt;archive&gt;", desc.Database, "Unassigned", `data-value="3"`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(body, "<archive>") || strings.Contains(body, `class="zoom-data"`) {
		t.Error("unsafe label or missing source history became a real point")
	}
	query.Set("p."+panel+".series", "os_metrics")
	body = directoryRequest(handler, path+query.Encode()).Body.String()
	if !strings.Contains(body, "Operating System") || !strings.Contains(body, `data-display-unit="GiB"`) ||
		!strings.Contains(body, `data-value="3"`) {
		t.Error("missing OS storage series")
	}
	query.Set("p."+panel+".series", "self_monitoring")
	body = directoryRequest(handler, path+query.Encode()).Body.String()
	if !strings.Contains(body, `data-display-unit="MiB"`) || !strings.Contains(body, `data-value="2"`) || strings.Contains(body, `data-value="3072"`) {
		t.Error("hidden sources affected scale")
	}
	absent, _ := source.New("new", 5434, "later")
	key := "p." + panel + ".series"
	query.Add(key, absent.ID)
	body = directoryRequest(handler, path+query.Encode()).Body.String()
	if !strings.Contains(body, `data-value="2"`) || strings.Contains(body, `data-display-unit="GiB"`) || strings.Contains(body, `class="zoom-data"`) {
		t.Error("partial selection revealed hidden sources or enabled unsafe local zoom")
	}
	query.Set(key, absent.ID)
	body = directoryRequest(handler, path+query.Encode()).Body.String()
	if !strings.Contains(body, "No data") || strings.Contains(body, `class="hit"`) || strings.Contains(body, `class="zoom-data"`) {
		t.Error("absent source should have no data or local zoom snapshot")
	}
}

func TestSelfStorageStatus(t *testing.T) {
	for _, state := range []string{"initializing", "disabled", "unavailable"} {
		t.Run(state, func(t *testing.T) {
			desc := fixtureSource(t)
			ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/v1/source" {
					json.NewEncoder(w).Encode(desc)
					return
				}
				json.NewEncoder(w).Encode(map[string]any{"storage_state": state, "times": []string{}, "series": map[string][]float64{"self_monitoring": {}}})
			})
			handler := directoryHandler(t, map[string]config.AgentConfig{"east": ep}, nil)
			body := directoryRequest(handler, "/agents/east/self-monitoring/panels/Badger%20Logical%20Size%20by%20Source?source="+desc.ID).Body.String()
			want := map[string]string{"initializing": "Initializing", "disabled": "Disabled", "unavailable": "Unavailable"}[state]
			if !strings.Contains(body, want) || strings.Contains(body, `class="hit"`) || strings.Contains(body, "Data unavailable") {
				t.Errorf("missing %s state", want)
			}
		})
	}
}
