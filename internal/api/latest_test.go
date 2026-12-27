package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/store"
)

func TestLatestStoredValues(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	s := newTestServer(t, st)
	old := time.Date(2025, 1, 1, 3, 0, 0, 123, time.FixedZone("east", 10800))
	for _, tc := range []struct {
		point store.Point
		want  any
	}{
		{store.Point{Name: "empty", Type: "text"}, ""},
		{store.Point{Name: "state", Type: "text", Text: "  \"ready\"\n"}, "  \"ready\"\n"},
		{store.Point{Name: "db.reads", Type: "counter", Value: 42}, 42.0},
		{store.Point{Name: "load", Type: "gauge", Value: -0.25}, -0.25},
	} {
		p := tc.point
		p.Timestamp = old
		if err := st.Write(p); err != nil {
			t.Fatal(err)
		}
		path := "/api/v1/metrics/" + p.Name
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", path+"/latest?from=2026-01-01T00:00:00Z&source="+st.Source().ID, nil))
		assertSourceHeader(t, rec, st.Source().ID)
		var got map[string]any
		want := map[string]any{"timestamp": "2025-01-01T00:00:00.000000123Z", "type": p.Type, "value": tc.want}
		if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/json" ||
			json.Unmarshal(rec.Body.Bytes(), &got) != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: status=%d body=%s", p.Name, rec.Code, rec.Body)
		}
		code, points := getData(t, s, path+"/data?from=2024-01-01T00:00:00Z")
		if code != 200 || (p.Type == "text" && len(points) != 0) ||
			(p.Type != "text" && (len(points) != 1 || points[0].Value != p.Value)) {
			t.Errorf("%s: range status=%d points=%v", p.Name, code, points)
		}
	}
}

func seedVersions(t *testing.T, st *store.ScopedStore) {
	t.Helper()
	for _, p := range []store.Point{
		{Name: "server_version", Type: "text", Text: "15", Timestamp: fixedNow.Add(-4 * time.Hour)},
		{Name: "server_version", Type: "text", Text: "15", Timestamp: fixedNow.Add(-3 * time.Hour)},
		{Name: "server_version", Type: "text", Text: "16", Timestamp: fixedNow.Add(-2*time.Hour + 1)},
	} {
		if err := st.WriteIfChanged(p); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLatestAsOf(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	seedVersions(t, st)
	for _, p := range []store.Point{
		{Name: "db.reads", Type: "counter", Value: 42, Timestamp: fixedNow},
		{Name: "db.reads", Type: "text", Text: "future", Timestamp: fixedNow.Add(1)},
	} {
		if err := st.Write(p); err != nil {
			t.Fatal(err)
		}
	}
	h := newTestServer(t, st).Handler()
	for _, tc := range []struct {
		name, query, timestamp, kind string
		value                        any
	}{
		{"server_version", "from=2026-09-15T12:00:00Z&to=2026-09-15T13:00:00Z", "2026-09-15T11:00:00Z", "text", "15"},
		{"server_version", "from=2026-09-15T14:00:00Z&to=2026-09-15T15:00:00Z", "2026-09-15T13:00:00.000000001Z", "text", "16"},
		{"server_version", "from=ignored&to=2026-09-15T16:00:00.000000001%2B03:00", "2026-09-15T13:00:00.000000001Z", "text", "16"},
		{"db.reads", "to=2026-09-15T15:00:00Z", "2026-09-15T15:00:00Z", "counter", 42.0},
		{"db.reads", "from=%zz&to=2026-09-15T15:00:00Z", "2026-09-15T15:00:00Z", "counter", 42.0},
		{"db.reads", "", "2026-09-15T15:00:00.000000001Z", "text", "future"},
		{"db.reads", "to=9999-12-31T23:59:59Z", "2026-09-15T15:00:00.000000001Z", "text", "future"},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/metrics/"+tc.name+"/latest?"+tc.query, nil))
		assertSourceHeader(t, rec, st.Source().ID)
		var got map[string]any
		want := map[string]any{"timestamp": tc.timestamp, "type": tc.kind, "value": tc.value}
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &got) != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s?%s: status=%d body=%s", tc.name, tc.query, rec.Code, rec.Body)
		}
	}
}

func TestLatestInvalidOrEarlyCutoff(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	seedVersions(t, st)
	h := newTestServer(t, st).Handler()
	const valid = "to=2026-09-15T15:00:00Z"
	for _, tc := range []struct {
		query  string
		status int
	}{
		{"to", 400}, {"to=", 400}, {"to=ignored", 400}, {"to=%zz", 400},
		{"to=2026-09-15T1:00:00Z", 400}, {"to=2026-09-15T15:00:00,1Z", 400},
		{"to=2026-09-15T15:00:00%2B24:00", 400}, {"to=2026-09-15T15:00:00-00:60", 400},
		{valid + "&" + valid, 400}, {valid + "&t%6F=%zz", 400},
		{"to=0001-01-01T00:00:00Z", 404}, {"to=2026-09-15T10:59:59.999999999Z", 404},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/metrics/server_version/latest?"+tc.query, nil))
		var body map[string]string
		if rec.Code != tc.status || json.Unmarshal(rec.Body.Bytes(), &body) != nil || body["error"] == "" || len(body) != 1 {
			t.Errorf("%s: status=%d body=%s", tc.query, rec.Code, rec.Body)
		}
		if tc.status == 404 {
			assertSourceHeader(t, rec, st.Source().ID)
		}
	}
}

func TestLatestSelection(t *testing.T) {
	db := newTestDB(t)
	current, other := scope(t, db, "db-a"), scope(t, db, "db-b")
	if err := other.Write(store.Point{Name: "state", Type: "text", Text: "secret", Timestamp: fixedNow}); err != nil {
		t.Fatal(err)
	}
	id := current.Source().ID
	h := newTestServer(t, current).Handler()
	for _, tc := range []struct {
		method, query string
		status        int
	}{
		{"GET", "", 404},
		{"GET", "?source=", 400},
		{"GET", "?source=bad", 400},
		{"GET", "?source=" + id + "&source=" + id, 400},
		{"GET", "?source=" + other.Source().ID, 409},
		{"POST", "", 405},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(tc.method, "/api/v1/metrics/state/latest"+tc.query, nil))
		if rec.Code != tc.status || rec.Header().Get("Cache-Control") != "no-store" || strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("%+v: status=%d body=%s", tc, rec.Code, rec.Body)
		}
		if tc.status == 404 || tc.status == 409 {
			assertSourceHeader(t, rec, id)
		}
		if tc.status != 405 {
			var got map[string]string
			if json.Unmarshal(rec.Body.Bytes(), &got) != nil || got["error"] == "" || len(got) != 1 {
				t.Errorf("expected JSON error, got %s", rec.Body)
			}
		}
	}
}

type failedLatest struct{ *store.ScopedStore }

func (failedLatest) LatestContext(context.Context, string, *time.Time) (store.Point, bool, error) {
	return store.Point{}, false, errors.New("secret")
}

func TestLatestSafeErrors(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	for _, tc := range []struct {
		reader metricReader
		value  float64
	}{
		{failedLatest{st}, 0}, {st, math.NaN()}, {st, math.Inf(1)}, {st, math.Inf(-1)},
	} {
		if err := st.Write(store.Point{Name: "private", Timestamp: fixedNow, Type: "gauge", Value: tc.value}); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		log, _ := logging.New(config.LogConfig{Level: "debug", Format: "json"}, "test", &out)
		rec := httptest.NewRecorder()
		NewServer(tc.reader, log).Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/metrics/private/latest", nil))
		var body map[string]string
		var event map[string]any
		if rec.Code != 500 || rec.Header().Get("Content-Type") != "application/json" ||
			json.Unmarshal(rec.Body.Bytes(), &body) != nil || body["error"] == "" || len(body) != 1 ||
			json.Unmarshal(out.Bytes(), &event) != nil || event["event"] != "metric_read_failed" ||
			event["level"] != "ERROR" || event["cause"] == nil {
			t.Errorf("value=%v status=%d body=%s logs=%s", tc.value, rec.Code, rec.Body, &out)
		}
		for _, private := range []string{"secret", "private", "NaN", "+Inf", "-Inf"} {
			if strings.Contains(out.String()+rec.Body.String(), private) {
				t.Errorf("exposed %q", private)
			}
		}
	}
}
