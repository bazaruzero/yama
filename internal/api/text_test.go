package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/store"
)

func TestTextHistorySparseWindows(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	seedVersions(t, st)
	h := newTestServer(t, st).Handler()
	for _, tc := range []struct{ query, want string }{
		{"&from=2026-09-15T12:00:00Z&to=2026-09-15T13:00:00Z", "[]"},
		{"&from=2026-09-15T14:00:00Z&to=2026-09-15T15:00:00Z", "[]"},
		{"", `[{"timestamp":"2026-09-15T13:00:00.000000001Z","value":"16"}]`},
		{"&from=2026-09-15T11:00:00Z&to=2026-09-15T13:00:00.000000001Z", `[
			{"timestamp":"2026-09-15T11:00:00Z","value":"15"},
			{"timestamp":"2026-09-15T13:00:00.000000001Z","value":"16"}
		]`},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/metrics/server_version/data?type=text"+tc.query, nil))
		assertSourceHeader(t, rec, st.Source().ID)
		var got, want any
		if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/json" ||
			json.Unmarshal(rec.Body.Bytes(), &got) != nil || json.Unmarshal([]byte(tc.want), &want) != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: status=%d body=%s", tc.query, rec.Code, rec.Body)
		}
	}
}

func TestTextHistoryEncodedLimit(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	prefix := strings.Repeat("a", (64<<10)-1)
	p := store.Point{Name: "state", Timestamp: fixedNow, Type: "text", Text: prefix + "🌍\"<&>\u2028\u2029\n\\"}
	if err := st.Write(p); err != nil {
		t.Fatal(err)
	}
	want := `[{"timestamp":"2026-09-15T15:00:00Z","value":"` + prefix + `🌍\"\u003c\u0026\u003e\u2028\u2029\n\\"}]`
	got, err := encodeTextHistory(t.Context(), st, p.Name, fixedNow, fixedNow, len(want))
	if err != nil || string(got) != want {
		t.Fatalf("exact fit: got %d bytes, want %d, err=%v", len(got), len(want), err)
	}
	got, err = encodeTextHistory(t.Context(), st, p.Name, fixedNow, fixedNow, len(want)-1)
	if !errors.Is(err, dynamic.ErrRangeLimit) || got != nil {
		t.Fatalf("one byte over: got %d bytes, err=%v", len(got), err)
	}
}

func TestTextHistoryMixedTypes(t *testing.T) {
	db := newTestDB(t)
	st, other := scope(t, db, "db-a"), scope(t, db, "db-b")
	const value = " \n\"<β>\\ "
	for _, p := range []store.Point{
		{Name: "state", Timestamp: fixedNow.Add(-2), Type: "text"},
		{Name: "state", Timestamp: fixedNow.Add(-1), Type: "gauge", Value: 42},
		{Name: "state", Timestamp: fixedNow, Type: "text", Text: value},
		{Name: "state", Timestamp: fixedNow.Add(1), Type: "text", Text: "future"},
	} {
		if err := st.Write(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := other.Write(store.Point{Name: "state", Type: "text", Text: "secret", Timestamp: fixedNow}); err != nil {
		t.Fatal(err)
	}
	s := newTestServer(t, st)
	const path = "/api/v1/metrics/state/data"
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", path+"?type=text&source="+st.Source().ID, nil))
	assertSourceHeader(t, rec, st.Source().ID)
	var got []map[string]string
	want := []map[string]string{
		{"timestamp": "2026-09-15T14:59:59.999999998Z", "value": ""},
		{"timestamp": "2026-09-15T15:00:00Z", "value": value},
	}
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &got) != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("status=%d body=%s", rec.Code, rec.Body)
	}
	if code, points := getData(t, s, path); code != 200 || len(points) != 1 || points[0].Value != 42 {
		t.Errorf("numeric history: status=%d points=%v", code, points)
	}
	for _, query := range []string{
		"type", "type=", "type=gauge", "type=%zz", "type=text&type=text", "type=text&%74ype=%zz",
		"type=text&source=%zz", "type=text&to=invalid", "type=text&to=%zz", "type=text&from=%zz",
		"type=text&to=2026-09-15T15:00:00-00:60", "type=text&from=2026-09-15T1:00:00Z",
	} {
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", path+"?"+query, nil))
		var body map[string]string
		if rec.Code != 400 || json.Unmarshal(rec.Body.Bytes(), &body) != nil || body["error"] == "" {
			t.Errorf("%s: status=%d body=%s", query, rec.Code, rec.Body)
		}
	}
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", path+"?type=text&source="+other.Source().ID, nil))
	assertSourceHeader(t, rec, st.Source().ID)
	if rec.Code != 409 || strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("conflict: status=%d body=%s", rec.Code, rec.Body)
	}
}

type partialTextReader struct {
	*store.ScopedStore
	oversized bool
}

func (s partialTextReader) VisitText(_ context.Context, _ string, _, _ time.Time, visit func(store.Point) error) error {
	p := store.Point{Type: "text", Text: "private value", Timestamp: fixedNow}
	if err := visit(p); err != nil {
		return err
	}
	if !s.oversized {
		return errors.New("secret error")
	}
	// JSON escaping doubles the quotes to 32 MiB before array and object framing.
	p.Text = strings.Repeat("\"", 64<<10)
	for i := range 256 {
		p.Timestamp = fixedNow.Add(time.Duration(i + 1))
		if err := visit(p); err != nil {
			return err
		}
	}
	return nil
}

func TestTextHistoryDiscardsPartialResults(t *testing.T) {
	st := scope(t, newTestDB(t), "db-a")
	for _, status := range []int{500, 422, 408} {
		var out bytes.Buffer
		log, _ := logging.New(config.LogConfig{Level: "debug", Format: "json"}, "test", &out)
		h := NewServer(partialTextReader{st, status == 422}, log).Handler()
		req := httptest.NewRequest("GET", "/api/v1/metrics/private/data?type=text", nil)
		if status == 408 {
			ctx, cancel := context.WithCancel(req.Context())
			cancel()
			req = req.WithContext(ctx)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var body map[string]string
		if rec.Code != status || json.Unmarshal(rec.Body.Bytes(), &body) != nil || body["error"] == "" ||
			strings.Contains(rec.Body.String()+out.String(), "private") || strings.Contains(rec.Body.String()+out.String(), "secret") {
			t.Errorf("want %d, got %d, response bytes=%d, logs=%s", status, rec.Code, rec.Body.Len(), &out)
		}
		if status == 422 {
			assertSourceHeader(t, rec, st.Source().ID)
			if !strings.Contains(body["error"], "/latest?to=") {
				t.Errorf("missing fallback for a single oversized sample: %s", body["error"])
			}
		}
		if status == 500 {
			var event map[string]any
			if json.Unmarshal(out.Bytes(), &event) != nil || event["event"] != "metric_read_failed" || event["level"] != "ERROR" || event["cause"] == nil {
				t.Errorf("missing safe failure event: %s", &out)
			}
		} else if out.Len() > 0 {
			t.Errorf("unexpected failure event: %s", &out)
		}
	}
}
