package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/store"
)

// fixedNow is the clock for deterministic tests.
var fixedNow = time.Date(2026, 9, 15, 15, 0, 0, 0, time.UTC)

func scope(t testing.TB, db *store.BadgerStore, host string) *store.ScopedStore {
	t.Helper()
	desc, err := source.New(host, 5432, "metrics")
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := db.ForSource(desc)
	if err != nil {
		t.Fatal(err)
	}
	return scoped
}

func newTestDB(t testing.TB) *store.BadgerStore {
	t.Helper()
	db, err := store.OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func newTestServer(t testing.TB, st metricReader) *Server {
	t.Helper()
	s := NewServer(st, slog.New(slog.NewTextHandler(io.Discard, nil)))
	s.now = func() time.Time { return fixedNow }
	return s
}

func BenchmarkMetricData(b *testing.B) {
	st := scope(b, newTestDB(b), "db-a")
	for i := range 10000 {
		p := store.Point{Name: "load", Type: "gauge", Value: float64(i) / 10, Timestamp: fixedNow.Add(-time.Duration(i) * time.Second)}
		if err := st.Write(p); err != nil {
			b.Fatal(err)
		}
	}
	h := newTestServer(b, st).Handler()
	req := httptest.NewRequest("GET", "/api/v1/metrics/load/data", nil)
	for b.Loop() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 200 || rec.Body.Len() < 400000 {
			b.Fatalf("status %d, %d bytes", rec.Code, rec.Body.Len())
		}
	}
}

func seed(t *testing.T, st store.Store) {
	t.Helper()
	base := fixedNow.Add(-4 * time.Hour) // 11:00 — outside the 3h default window
	for i := 0; i < 5; i++ {
		p := store.Point{
			Name:      "select_1",
			Type:      "gauge",
			Value:     1,
			Timestamp: base.Add(time.Duration(i) * time.Hour), // 11:00, 12:00, 13:00, 14:00, 15:00
		}
		if err := st.Write(p); err != nil {
			t.Fatal(err)
		}
	}
}

type dataPoint struct {
	Timestamp string  `json:"timestamp"`
	Value     float64 `json:"value"`
}

func getData(t *testing.T, s *Server, url string) (int, []dataPoint) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	if rec.Code == http.StatusOK {
		var points []dataPoint
		if err := json.Unmarshal(rec.Body.Bytes(), &points); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		return rec.Code, points
	}
	return rec.Code, nil
}

func TestMetricDataExplicitRange(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	seed(t, st)
	s := newTestServer(t, st)

	from := fixedNow.Add(-5 * time.Hour).Format(time.RFC3339) // 10:00
	to := fixedNow.Add(-2 * time.Hour).Format(time.RFC3339)   // 13:00
	code, points := getData(t, s, "/api/v1/metrics/select_1/data?from="+from+"&to="+to)
	if code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if len(points) != 3 {
		t.Fatalf("got %d points, want 3 (11:00, 12:00, 13:00)", len(points))
	}
	if points[0].Timestamp >= points[1].Timestamp || points[1].Timestamp >= points[2].Timestamp {
		t.Errorf("points not ascending: %+v", points)
	}
}

func TestMetricDataPreservesJSON(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	var want []dataPoint
	for i, v := range []float64{
		math.Copysign(0, -1), math.SmallestNonzeroFloat64, -1e-7, 1e-6, math.Pi,
		math.Nextafter(1, 2), -1e20, 1e21, math.MaxFloat64,
	} {
		ts := fixedNow.Add(time.Duration(i - 10)).In(time.FixedZone("east", 10800))
		if err := st.Write(store.Point{Name: "load", Type: "gauge", Timestamp: ts, Value: v}); err != nil {
			t.Fatal(err)
		}
		want = append(want, dataPoint{Timestamp: ts.UTC().Format(time.RFC3339Nano), Value: v})
	}
	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	newTestServer(t, st).Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/metrics/load/data", nil))
	assertSourceHeader(t, rec, st.Source().ID)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/json" || rec.Body.String() != string(encoded)+"\n" {
		t.Fatalf("status %d, got %s, want %s", rec.Code, rec.Body, encoded)
	}
}

func TestMetricDataRejectsNonFiniteAfterValidPoint(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	h := newTestServer(t, st).Handler()
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		for i, value := range []float64{42, v} {
			if err := st.Write(store.Point{Name: "load", Type: "gauge", Timestamp: fixedNow.Add(time.Duration(i - 1)), Value: value}); err != nil {
				t.Fatal(err)
			}
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/metrics/load/data", nil))
		if rec.Code != 500 || rec.Body.String() != "{\"error\":\"internal error\"}\n" {
			t.Errorf("value %v: status %d with %s", v, rec.Code, rec.Body)
		}
	}
}

type cancelingReader struct {
	*store.ScopedStore
	cancel context.CancelFunc
}

func (s cancelingReader) VisitPoints(ctx context.Context, _ string, _, _ time.Time, visit func(store.Point) error) error {
	if err := visit(store.Point{Timestamp: fixedNow, Value: 42}); err != nil {
		return err
	}
	s.cancel()
	return ctx.Err()
}

func (s cancelingReader) LatestContext(ctx context.Context, _ string, _ *time.Time) (store.Point, bool, error) {
	s.cancel()
	return store.Point{}, false, ctx.Err()
}

func TestMetricReadCanceled(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	for _, route := range []string{"data", "latest", "latest?to=2026-09-15T15:00:00Z"} {
		ctx, cancel := context.WithCancel(t.Context())
		rec := httptest.NewRecorder()
		h := newTestServer(t, cancelingReader{st, cancel}).Handler()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, "GET", "/api/v1/metrics/load/"+route, nil))
		cancel()
		var body map[string]string
		if rec.Code != 408 || json.Unmarshal(rec.Body.Bytes(), &body) != nil || body["error"] == "" || len(body) != 1 {
			t.Errorf("%s: status %d with %s, want cancellation without observations", route, rec.Code, rec.Body)
		}
	}
}

func TestMetricDataDefaultWindow(t *testing.T) {
	db := newTestDB(t)
	st := scope(t, db, "db-a")
	other := scope(t, db, "db-b")
	seed(t, db)
	seed(t, other)
	seed(t, st)
	s := newTestServer(t, st)

	// No params: window is [now-3h, now] = [12:00, 15:00] → points at 12,13,14,15.
	code, points := getData(t, s, "/api/v1/metrics/select_1/data")
	if code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if len(points) != 4 {
		t.Fatalf("got %d points, want 4 (points within the last 3h)", len(points))
	}
	first, _ := time.Parse(time.RFC3339Nano, points[0].Timestamp)
	if first.Before(fixedNow.Add(-3 * time.Hour)) {
		t.Errorf("point before default window start: %s", first)
	}
}

func TestMetricDataStartOnlyDefaultsEndToNow(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	seed(t, st)
	s := newTestServer(t, st)

	// from=13:30, to omitted → window [13:30, now=15:00] → points at 14:00, 15:00.
	from := fixedNow.Add(-90 * time.Minute).Format(time.RFC3339)
	code, points := getData(t, s, "/api/v1/metrics/select_1/data?from="+from)
	if code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if len(points) != 2 {
		t.Fatalf("got %d points, want 2", len(points))
	}
}

func TestMetricDataEmptyResultIsEmptyArray(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	s := newTestServer(t, st)

	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/metrics/nothing/data?source="+st.Source().ID, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if body != "[]\n" {
		t.Errorf("body = %q, want empty JSON array", body)
	}
	assertSourceHeader(t, rec, st.Source().ID)
}

func TestMetricDataInvalidTimeParam(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	s := newTestServer(t, st)

	for _, url := range []string{
		"/api/v1/metrics/m/data?from=not-a-time",
		"/api/v1/metrics/m/data?to=2026-13-99",
	} {
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", url, rec.Code)
		}
		var errResp map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
			t.Fatalf("error body not JSON: %v", err)
		}
		if errResp["error"] == "" {
			t.Errorf("%s: missing error message in body", url)
		}
	}
}

func TestMetricDataMethodNotAllowed(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	s := newTestServer(t, st)

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, httptest.NewRequest(method, "/api/v1/metrics/m/data", nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s: status %d, want 405", method, rec.Code)
		}
	}
}

func assertSourceHeader(t *testing.T, rec *httptest.ResponseRecorder, id string) {
	t.Helper()
	if got := rec.Header().Values("Yama-Source-ID"); !slices.Equal(got, []string{id}) {
		t.Errorf("Yama-Source-ID = %q, want one value %q", got, id)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
}

func TestSourceDiscoveryBeforeFirstPoint(t *testing.T) {
	st := &countingQueryStore{ScopedStore: scope(t, newTestDB(t), "db-a")}
	rec := httptest.NewRecorder()
	newTestServer(t, st).Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/source", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"source_id": st.Source().ID, "host": "db-a", "port": float64(5432), "database": "metrics"}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("descriptor = %v, want %v", body, want)
	}
	if st.queries != 0 {
		t.Errorf("discovery queried point storage %d times", st.queries)
	}
}

func TestSourceDiscoveryRejectsWriteMethods(t *testing.T) {
	handler := newTestServer(t, scope(t, newTestDB(t), "db-a")).Handler()
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(method, "/api/v1/source", nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s status = %d, want 405", method, rec.Code)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s Cache-Control = %q, want no-store", method, got)
		}
	}
}

type countingQueryStore struct {
	*store.ScopedStore
	queries int
}

func (s *countingQueryStore) VisitPoints(ctx context.Context, name string, from, to time.Time, visit func(store.Point) error) error {
	s.queries++
	return s.ScopedStore.VisitPoints(ctx, name, from, to, visit)
}

func TestMetricDataSourceSelection(t *testing.T) {
	db := newTestDB(t)
	current := &countingQueryStore{ScopedStore: scope(t, db, "db-a")}
	other := scope(t, db, "db-b")
	point := store.Point{Name: "orders", Type: "gauge", Value: 3.5, Timestamp: fixedNow.Add(-1234)}
	if err := current.Write(point); err != nil {
		t.Fatal(err)
	}
	point.Value = 8
	if err := other.Write(point); err != nil {
		t.Fatal(err)
	}
	point.Value = 13
	if err := db.Write(point); err != nil {
		t.Fatal(err)
	}

	const path = "/api/v1/metrics/orders/data"
	gotID, otherID := current.Source().ID, other.Source().ID
	handler := newTestServer(t, current).Handler()
	for _, tc := range []struct {
		name   string
		query  string
		status int
	}{
		{"omitted", "", http.StatusOK},
		{"matching", "?source=" + gotID, http.StatusOK},
		{"different", "?source=" + otherID, http.StatusConflict},
		{"empty", "?source=", http.StatusBadRequest},
		{"bad escape", "?source=%zz", http.StatusBadRequest},
		{"duplicate with bad escape", "?source=" + gotID + "&%73ource=%zz", http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := current.queries
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path+tc.query, nil))
			if tc.status != http.StatusOK && current.queries != before {
				t.Error("rejected selector performed a point query")
			}
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
			if tc.status == http.StatusOK || tc.status == http.StatusConflict {
				assertSourceHeader(t, rec, gotID)
			}
			if tc.status != http.StatusOK {
				var failure map[string]string
				if err := json.Unmarshal(rec.Body.Bytes(), &failure); err != nil || failure["error"] == "" || len(failure) != 1 {
					t.Errorf("response = %q, want a JSON error without observations", rec.Body)
				}
				return
			}
			var points []dataPoint
			if err := json.Unmarshal(rec.Body.Bytes(), &points); err != nil {
				t.Fatal(err)
			}
			want := []dataPoint{{Timestamp: "2026-09-15T14:59:59.999998766Z", Value: 3.5}}
			if !slices.Equal(points, want) {
				t.Errorf("points = %+v, want %+v", points, want)
			}
		})
	}
}
