package server

import (
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/bazaruzero/yama/internal/web/config"
)

func TestSeriesSelectionFetchesOnlyVisible(t *testing.T) {
	var mu sync.Mutex
	var fetched []string
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		fetched = append(fetched, r.URL.Path)
		mu.Unlock()
		okAgent(w, r)
	}, []config.Graph{{Name: "DB", Metric: config.MetricList{"db.commits", "db.reads"}}})
	for _, tc := range []struct {
		query string
		count int
	}{
		{"", 2}, {"p.DB.series=db.reads", 1}, {"p.DB.series=db.reads&p.DB.series=db.commits", 2},
		{"p.DB.series=unknown", 2}, {"p.DB.series=", 2}, {"p.DB.series=db.reads&p.DB.series=db.reads", 2},
	} {
		mu.Lock()
		fetched = nil
		mu.Unlock()
		page := getBound(t, ts.URL+"/panels/DB?"+tc.query)
		mu.Lock()
		n := len(fetched)
		onlyReads := n == 1 && strings.Contains(fetched[0], "/db.reads/data")
		mu.Unlock()
		if n != tc.count {
			t.Errorf("%s fetched %d want %d", tc.query, n, tc.count)
		}
		if tc.count == 1 && (!strings.Contains(page, `style="stroke:#3f72af"`) || strings.Contains(page, `style="stroke:#d97d45"`) || !strings.Contains(page, ">min ")) {
			t.Error("isolated plot lost identity or summary")
		}
		if tc.count == 1 && !onlyReads {
			t.Error("selection fetched the wrong metric")
		}
	}
}
