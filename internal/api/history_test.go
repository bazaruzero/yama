package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/store"
)

const (
	metricHistoryPath = "/api/v1/metrics/private/history?"
	historyFrom       = "from=2026-09-15T14:59:59Z"
	historyTo         = "to=2026-09-15T15:00:00Z"
	historyBounds     = historyFrom + "&" + historyTo
)

func getMetricHistory(t *testing.T, h http.Handler, path, id string) map[string]any {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	assertSourceHeader(t, rec, id)
	var got map[string]any
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/json" ||
		json.Unmarshal(rec.Body.Bytes(), &got) != nil || len(got) != 4 {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
	}
	return got
}

func TestMetricHistoryPages(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	const name = " db/reads β "
	const opening = "  <ready>\n\\\" "
	for _, p := range []store.Point{
		{Name: name, Type: "text", Text: opening, Timestamp: fixedNow.Add(-25)},
		{Name: name, Type: "counter", Value: 42, Timestamp: fixedNow.Add(-24)},
		{Name: name, Type: "text", Timestamp: fixedNow.Add(-24)},
		{Name: name, Type: "text", Text: "later", Timestamp: fixedNow.Add(1)},
	} {
		if err := st.Write(p); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 24 {
		if err := st.Write(store.Point{Name: name, Type: "gauge", Timestamp: fixedNow.Add(-time.Duration(i))}); err != nil {
			t.Fatal(err)
		}
	}
	id := st.Source().ID
	h := newTestServer(t, st).Handler()
	path := "/api/v1/metrics/" + url.PathEscape(name) + "/history?"
	bounds := "from=2026-09-15T17:59:59.999999975%2B03:00&" + historyTo + "&source=" + id
	first := getMetricHistory(t, h, path+bounds, id)
	next, ok := first["next"].(string)
	if !ok || next == "" || url.QueryEscape(next) != next {
		t.Fatalf("missing or unsafe continuation: %v", first["next"])
	}
	second := getMetricHistory(t, h, path+bounds+"&cursor="+next, id)
	open := map[string]any{"timestamp": "2026-09-15T14:59:59.999999975Z", "type": "text", "value": opening}
	close := map[string]any{"timestamp": "2026-09-15T15:00:00Z", "type": "gauge", "value": 0.0}
	for _, page := range []map[string]any{first, second} {
		if !reflect.DeepEqual(page["at_start"], open) || !reflect.DeepEqual(page["at_end"], close) {
			t.Errorf("wrong endpoints: %+v", page)
		}
	}
	records, ok := first["records"].([]any)
	if !ok || len(records) != 25 || !reflect.DeepEqual(records[0], close) ||
		!reflect.DeepEqual(records[24], map[string]any{"timestamp": "2026-09-15T14:59:59.999999976Z", "type": "text", "value": ""}) {
		t.Errorf("wrong first page: %+v", first)
	}
	want := []any{map[string]any{"timestamp": "2026-09-15T14:59:59.999999976Z", "type": "counter", "value": 42.0}}
	if !reflect.DeepEqual(second["records"], want) || second["next"] != "" {
		t.Errorf("wrong second page: %+v", second)
	}
	for _, query := range []string{
		"from=2026-09-15T14:59:59.999999976Z&" + historyTo,
		historyFrom + "&to=2026-09-15T14:59:59.999999975Z",
		bounds + "&cursor=" + next,
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path+query+"&cursor="+next, nil))
		assertMetricHistoryError(t, rec, 400)
	}
}

func TestMetricHistorySparseWindows(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	if err := st.Write(store.Point{Name: "private", Type: "text", Timestamp: fixedNow}); err != nil {
		t.Fatal(err)
	}
	h := newTestServer(t, st).Handler()
	state := map[string]any{"timestamp": "2026-09-15T15:00:00Z", "type": "text", "value": ""}
	for _, tc := range []struct {
		bounds      string
		open, close any
		records     []any
	}{
		{"from=0001-01-01T00:00:00Z&to=2026-09-15T14:59:59Z", nil, nil, []any{}},
		{historyBounds, nil, state, []any{state}},
		{"from=2026-09-15T16:00:00Z&to=9999-12-31T00:00:00Z", state, state, []any{}},
	} {
		want := map[string]any{"at_start": tc.open, "at_end": tc.close, "records": tc.records, "next": ""}
		got := getMetricHistory(t, h, metricHistoryPath+tc.bounds, st.Source().ID)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", tc.bounds, got, want)
		}
	}
}

func assertMetricHistoryError(t *testing.T, rec *httptest.ResponseRecorder, status int) {
	t.Helper()
	var body map[string]string
	if rec.Code != status || rec.Header().Get("Content-Type") != "application/json" ||
		rec.Header().Get("Cache-Control") != "no-store" || json.Unmarshal(rec.Body.Bytes(), &body) != nil ||
		len(body) != 1 || body["error"] == "" || strings.Contains(body["error"], "private") {
		t.Errorf("want JSON error %d, got %d, response bytes=%d", status, rec.Code, rec.Body.Len())
	}
}

func TestMetricHistorySelectors(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	id := st.Source().ID
	h := newTestServer(t, st).Handler()
	for _, query := range []string{
		"", historyFrom, historyTo, "from=&" + historyTo, historyFrom + "&to=",
		historyBounds + "&" + historyFrom, historyBounds + "&t%6F=private",
		"from=2026-09-15T1:00:00Z&" + historyTo, historyFrom + "&to=2026-09-15T15:00:00,1Z",
		"from=2026-09-15T15:00:00Z&" + historyTo, "from=2026-09-15T15:00:00.000000001Z&" + historyTo,
		historyFrom + "&to=%zz", historyBounds + "&source=", historyBounds + "&source=private",
		historyBounds + "&source=" + id + "&source=" + id, historyBounds + "&source=" + id + "&source=%zz",
		historyBounds + "&cursor=", historyBounds + "&cursor=private", historyBounds + "&cursor=%zz",
		historyBounds + "&cursor=AAAAAAAAAAAA", historyBounds + "&type=text",
	} {
		t.Run(query, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("GET", metricHistoryPath+query, nil))
			assertMetricHistoryError(t, rec, 400)
		})
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", metricHistoryPath+historyBounds+"&source="+strings.Repeat("a", 64), nil))
	assertMetricHistoryError(t, rec, 409)
	assertSourceHeader(t, rec, id)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", metricHistoryPath+historyBounds, nil))
	if rec.Code != 405 {
		t.Errorf("POST: got %d, want 405", rec.Code)
	}
}

type failedScalarHistory struct {
	*store.ScopedStore
	deadline time.Time
}

func (s *failedScalarHistory) ScalarHistory(ctx context.Context, _ string, _, _ time.Time, _ *store.HistoryCursor) (store.HistoryPage, error) {
	s.deadline, _ = ctx.Deadline()
	p := store.Point{Type: "text", Text: "private reading", Timestamp: fixedNow}
	return store.HistoryPage{AtEnd: &p, Records: []store.Point{p}}, errors.New("private storage error")
}

func TestMetricHistoryDiscardsFailedReads(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	for _, p := range []store.Point{
		{Name: "private", Type: "text", Text: "private reading", Timestamp: fixedNow},
		{Name: "private", Type: "gauge", Value: math.NaN(), Timestamp: fixedNow.Add(-1)},
		{Name: "private", Type: "counter", Value: math.Inf(1), Timestamp: fixedNow.Add(-time.Second)},
	} {
		if err := st.Write(p); err != nil {
			t.Fatal(err)
		}
	}
	failed := &failedScalarHistory{ScopedStore: st}
	for _, tc := range []struct {
		name, bounds string
		reader       metricReader
		status       int
	}{
		{"read failed", historyBounds, failed, 500},
		{"invalid opening", historyBounds, st, 500},
		{"invalid closing", "from=2026-09-15T14:59:59.5Z&to=2026-09-15T14:59:59.999999999Z", st, 500},
		{"invalid record", "from=2026-09-15T14:59:59.5Z&" + historyTo, st, 500},
		{"canceled", historyBounds, st, 408},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			log, _ := logging.New(config.LogConfig{Level: "debug", Format: "json"}, "test", &out)
			h := NewServer(tc.reader, log.With("component", "api")).Handler()
			req := httptest.NewRequest("GET", metricHistoryPath+tc.bounds, nil)
			if tc.status == 408 {
				ctx, cancel := context.WithCancel(req.Context())
				cancel()
				req = req.WithContext(ctx)
			}
			rec := httptest.NewRecorder()
			before := time.Now()
			h.ServeHTTP(rec, req)
			assertMetricHistoryError(t, rec, tc.status)
			if tc.reader == failed && (failed.deadline.Before(before.Add(30*time.Second)) || failed.deadline.After(time.Now().Add(30*time.Second))) {
				t.Errorf("expected a 30-second deadline, got %v", failed.deadline)
			}
			if tc.status == 408 {
				if out.Len() != 0 {
					t.Errorf("logged cancellation: %s", &out)
				}
				return
			}
			var event map[string]any
			if json.Unmarshal(out.Bytes(), &event) != nil || event["event"] != "metric_read_failed" ||
				event["component"] != "api" || event["level"] != "ERROR" || event["cause"] == nil {
				t.Errorf("missing read failure: %s", &out)
			}
			for _, secret := range []string{"private", "NaN", "Inf", "from=", "to=", "2026-09-15T14:59:59"} {
				if strings.Contains(out.String()+rec.Body.String(), secret) {
					t.Errorf("exposed %q", secret)
				}
			}
		})
	}
}

func TestMetricHistoryEncodedLimit(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	// The raw values fit, but JSON escaping expands each half MiB to three MiB.
	value := strings.Repeat("<", 512<<10)
	for i := range 10 {
		if err := st.Write(store.Point{Name: "private", Type: "text", Text: value, Timestamp: fixedNow.Add(-time.Duration(i))}); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	log, _ := logging.New(config.LogConfig{Level: "debug", Format: "text"}, "test", &out)
	rec := httptest.NewRecorder()
	NewServer(st, log).Handler().ServeHTTP(rec, httptest.NewRequest("GET", metricHistoryPath+historyBounds, nil))
	assertMetricHistoryError(t, rec, 422)
	assertSourceHeader(t, rec, st.Source().ID)
	if out.Len() != 0 {
		t.Errorf("logged a size refusal: %s", &out)
	}
}
