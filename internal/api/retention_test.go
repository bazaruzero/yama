package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/store"
)

func TestSegmentedRetentionHTTP(t *testing.T) {
	dir := t.TempDir()
	d, err := source.New("alpha", 5432, "postgres")
	if err != nil {
		t.Fatal(err)
	}
	open := func(retention time.Duration) (*store.Segments, *store.SegmentSource) {
		t.Helper()
		db, err := store.OpenSegments(dir, config.HousekeepingConfig{Enabled: true, Retention: retention})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := db.Close(); err != nil {
				t.Error(err)
			}
		})
		st, err := db.ForSource(d)
		if err != nil {
			t.Fatal(err)
		}
		return db, st
	}
	db, st := open(0)
	now := time.Now().UTC().Truncate(time.Second)
	start := now.Add(-2 * time.Hour)
	for i := range 26 {
		p := store.Point{Name: "private", Type: "counter", Value: float64(i), Timestamp: start.Add(time.Duration(i+1) * time.Minute)}
		if err := st.Write(p); err != nil {
			t.Fatal(err)
		}
	}
	path := metricHistoryPath + "source=" + d.ID + "&from=" + start.Format(time.RFC3339) + "&to=" + now.Format(time.RFC3339)
	first := getMetricHistory(t, newTestServer(t, st).Handler(), path, d.ID)
	cursor, ok := first["next"].(string)
	if !ok || cursor == "" {
		t.Fatalf("no continuation: %v", first)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	_, st = open(time.Hour)
	h := newTestServer(t, st).Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path+"&cursor="+cursor, nil))
	assertMetricHistoryError(t, rec, http.StatusBadRequest)
	page := getMetricHistory(t, h, path, d.ID)
	end, ok := page["at_end"].(map[string]any)
	records, rows := page["records"].([]any)
	if !ok || end["value"] != 25.0 || end["timestamp"] != start.Add(26*time.Minute).Format(time.RFC3339) || page["at_start"] != nil || !rows || len(records) != 0 {
		t.Fatalf("expired history or missing state: %v", page)
	}
	for _, tc := range []struct {
		query string
		code  int
	}{
		{"", http.StatusOK},
		{"&to=" + now.Format(time.RFC3339), http.StatusOK},
		{"&to=" + start.Add(40*time.Minute).Format(time.RFC3339), http.StatusNotFound},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/metrics/private/latest?source="+d.ID+tc.query, nil))
		assertSourceHeader(t, rec, d.ID)
		if rec.Code != tc.code {
			t.Fatalf("latest %s: %d %s", tc.query, rec.Code, rec.Body)
		}
	}
}
