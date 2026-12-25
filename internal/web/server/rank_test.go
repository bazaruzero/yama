package server

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/config"
)

func TestRankAcrossSplitsBeforeThresholds(t *testing.T) {
	graph := config.Graph{Name: "Sizes", Family: "sizes", FamilyLines: true, IdentityKeys: true,
		Rank:       &config.FamilyRank{Limit: 1, By: "mean", Contains: "X&<"},
		Thresholds: []config.Threshold{{Metric: "freeze", Label: "Freeze"}}}
	var histories, settings atomic.Int32
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch r.URL.Path {
		case dynamicTestRoute:
			histories.Add(1)
			switch [2]string{q.Get("from"), q.Get("to")} {
			case [2]string{rateFrom, rateTo}:
				refuseDynamicHistory(w)
			case [2]string{rateFrom, rateMid}:
				writeDynamicHistory(w, r, q.Get("source"), `[{"key":"v1:1::X&<one","value":10},{"key":"v1:2::old","value":9}]`)
			case [2]string{rateRight, rateTo}:
				writeDynamicHistory(w, r, q.Get("source"), `[{"key":"v1:1::X&<one","value":0},{"key":"v1:2::X&<two","value":7},{"key":"v1:3::X&<three","value":6}]`)
			default:
				t.Errorf("unexpected split %s", r.URL)
			}
		case "/api/v1/metrics/freeze/history":
			settings.Add(1)
			fmt.Fprint(w, gaugePage)
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	}, []config.Graph{graph})
	token := base64.RawURLEncoding.EncodeToString
	for _, path := range []string{"/panels/Sizes?", "/chart?panel=Sizes&"} {
		for _, hidden := range []bool{false, true} {
			url := ts.URL + path + rateQuery
			if hidden {
				url += "&p.Sizes.dynamic_series=exclude." + token([]byte("sizes")) + "." + token([]byte("v1:2::"))
			}
			body := getBound(t, url)
			if strings.Count(body, `class="legend-chip"`) != 1 || !strings.Contains(body, ">X&amp;&lt;two<") ||
				strings.Contains(body, "Top 1 by mean · Label contains “X&amp;&lt;”") != strings.HasPrefix(path, "/chart?") || strings.Contains(body, "zoom-data") {
				t.Errorf("%s hidden=%t missing single ranked winner with latest escaped label and rule", path, hidden)
			}
			if hidden {
				if strings.Contains(body, "data-value=") || !strings.Contains(body, "dynamic-show-all") {
					t.Errorf("%s promoted a loser or lost restore after hiding the winner", path)
				}
			} else if !strings.Contains(body, `data-threshold-caption="Freeze · 400000000"`) ||
				!strings.Contains(body, `data-value="9"`) || !strings.Contains(body, `data-value="7"`) {
				t.Errorf("%s did not retain both readings and setting", path)
			}
		}
	}
	if settings.Load() != 2 || histories.Load() != 12 {
		t.Errorf("want only two settings and twelve family requests, got %d and %d", settings.Load(), histories.Load())
	}
}

func TestRankSplitBudgetAndSource(t *testing.T) {
	desc := fixtureSource(t)
	next := testSource(t, "other", "replacement")
	var conflict atomic.Bool
	var reads atomic.Int32
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, desc.ID)
		q := r.URL.Query()
		reads.Add(1)
		switch [2]string{q.Get("from"), q.Get("to")} {
		case [2]string{rateFrom, rateTo}:
			refuseDynamicHistory(w)
		case [2]string{rateFrom, rateMid}:
			writeDynamicHistory(w, r, desc.ID, `[{"key":"SECRET","value":197845}]`)
		case [2]string{rateRight, rateTo}:
			if conflict.Load() {
				w.Header().Set(source.IDHeader, next.ID)
				w.WriteHeader(409)
				return
			}
			at, _ := time.Parse(time.RFC3339Nano, rateRight)
			rows := make([]dynamic.Snapshot, dynamic.MaxSnapshots)
			for i := range rows {
				rows[i] = dynamic.Snapshot{Timestamp: at.Add(time.Duration(i)), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{}}
			}
			writeDynamicSnapshots(w, rows)
		default:
			t.Errorf("unexpected split %s", r.URL)
			http.Error(w, "SECRET", 500)
		}
	})
	ep.Timeout = &config.Duration{Duration: time.Minute}
	graph := testDynamicGraph("Sizes")
	graph.Rank = &config.FamilyRank{Limit: 1, By: "max", Contains: "SECRET"}
	var logs bytes.Buffer
	h := diagnosticDirectory(t, &logs, "debug", ep, graph).Handler()
	path := "/agents/east/panels/Sizes?source=" + desc.ID + "&" + rateQuery
	response := directoryRequest(h, path)
	body := response.Body.String()
	if response.Code != 200 || !strings.Contains(body, "shorter range") || strings.Contains(body, "legend-chip") ||
		strings.Contains(body, "197845") || reads.Load() != 3 {
		t.Errorf("expected no partial results or further splits after 100001 snapshots, got %d requests", reads.Load())
	}
	conflict.Store(true)
	response = directoryRequest(h, path)
	if response.Code != 409 || response.Header().Get(source.IDHeader) != next.ID || strings.Contains(response.Body.String(), "197845") {
		t.Error("source change did not discard ranking")
	}
	checkDiagnostics(t, logs.String(), "event=agent_request operation=family result=range_limit", "event=agent_request operation=family result=source_changed")
}
