package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/store"
)

const historyPath = "/api/v1/dynamic/snapshots"

func TestDynamicHistoryEndpoint(t *testing.T) {
	db := newTestDB(t)
	current := scope(t, db, "db-a")
	other := scope(t, db, "db-b")
	const family = " old wait /?#&;+% 🔍 "
	from, to := fixedNow.Add(-1234*time.Nanosecond), fixedNow
	write := func(st *store.ScopedStore, name string, ts time.Time, kind dynamic.ValueType, values ...dynamic.Observation) {
		t.Helper()
		if err := st.WriteSnapshot(context.Background(), name, dynamic.Snapshot{
			Timestamp: ts, ValueType: kind, Observations: values,
		}); err != nil {
			t.Fatal(err)
		}
	}
	write(current, family, from.Add(-1), dynamic.Gauge, dynamic.Observation{Key: "outside", Value: 1})
	write(current, family, from, dynamic.Gauge, dynamic.Observation{Key: "Lock/LW", Value: 8}, dynamic.Observation{Key: "CPU", Value: 2})
	write(current, family, from.Add(123), dynamic.Gauge)
	write(current, family, to, dynamic.Counter, dynamic.Observation{Key: "CPU", Value: 0})
	write(current, family, to.Add(1), dynamic.Gauge, dynamic.Observation{Key: "outside", Value: 1})
	write(current, strings.TrimSpace(family), to, dynamic.Gauge, dynamic.Observation{Key: "trimmed", Value: 1})
	write(other, family, to, dynamic.Counter, dynamic.Observation{Key: "other source", Value: 9})
	var reads int
	reader := &historyReader{ScopedStore: current, visit: func(ctx context.Context, family string, from, to time.Time, visit func(dynamic.Snapshot) error) error {
		reads++
		return current.VisitSnapshots(ctx, family, from, to, visit)
	}}
	handler := newTestServer(t, reader).Handler()
	q := url.Values{"family": {family}, "source": {current.Source().ID}, "from": {from.Format(time.RFC3339Nano)}, "to": {to.Format(time.RFC3339Nano)}}
	const want = `[
		{"timestamp":"2026-09-15T14:59:59.999998766Z","value_type":"gauge","observations":[{"key":"CPU","value":2},{"key":"Lock/LW","value":8}]},
		{"timestamp":"2026-09-15T14:59:59.999998889Z","value_type":"gauge","observations":[]},
		{"timestamp":"2026-09-15T15:00:00Z","value_type":"counter","observations":[{"key":"CPU","value":0}]}
	]`
	for _, tc := range []struct {
		name, query, family, snapshots string
	}{
		{"exact range", q.Encode(), family, want},
		{"omitted bounds and source", "family=" + url.QueryEscape(family), family, `[
			{"timestamp":"2026-09-15T14:59:59.999998765Z","value_type":"gauge","observations":[{"key":"outside","value":1}]},
			{"timestamp":"2026-09-15T14:59:59.999998766Z","value_type":"gauge","observations":[{"key":"CPU","value":2},{"key":"Lock/LW","value":8}]},
			{"timestamp":"2026-09-15T14:59:59.999998889Z","value_type":"gauge","observations":[]},
			{"timestamp":"2026-09-15T15:00:00Z","value_type":"counter","observations":[{"key":"CPU","value":0}]}
		]`},
		{"unknown family", "family=missing", "missing", "[]"},
		{"empty range", "family=" + url.QueryEscape(family) + "&to=2026-09-15T14:00:00Z", family, "[]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := historyRequest(handler, http.MethodGet, tc.query)
			if rec.Code != http.StatusOK {
				t.Fatalf("history status = %d, want 200", rec.Code)
			}
			assertSourceHeader(t, rec, current.Source().ID)
			var body struct {
				Family    string          `json:"family"`
				Snapshots json.RawMessage `json:"snapshots"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Family != tc.family {
				t.Fatalf("history body = %s, error = %v", rec.Body, err)
			}
			var got, want any
			if err := json.Unmarshal(body.Snapshots, &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tc.snapshots), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("snapshots = %s, want %s", body.Snapshots, tc.snapshots)
			}
		})
	}
	for _, tc := range []struct {
		name, method, query string
		status              int
	}{
		{"missing family", "GET", "", 400},
		{"empty family", "GET", "family=", 400},
		{"invalid family escape", "GET", "family=%zz", 400},
		{"invalid family UTF-8", "GET", "family=%ff", 400},
		{"repeated family", "GET", "family=f&%66amily=f", 400},
		{"repeated malformed family", "GET", "family=f&family=%zz", 400},
		{"invalid source", "GET", "family=f&source=%zz", 400},
		{"repeated source", "GET", "family=f&source=" + current.Source().ID + "&%73ource=%zz", 400},
		{"invalid from", "GET", "family=f&from=yesterday", 400},
		{"invalid to", "GET", "family=f&to=tomorrow", 400},
		{"wrong source", "GET", "family=f&source=" + other.Source().ID, 409},
		{"write method", "POST", "family=f", 405},
		{"update method", "PUT", "family=f", 405},
		{"delete method", "DELETE", "family=f", 405},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := reads
			rec := historyRequest(handler, tc.method, tc.query)
			if rec.Code != tc.status {
				t.Errorf("status = %d, want %d", rec.Code, tc.status)
			}
			if reads != before {
				t.Error("rejected request read history")
			}
			if tc.status == 409 && rec.Code == tc.status {
				assertHistoryError(t, rec, current.Source().ID, "")
			}
		})
	}
}

func TestDynamicHistoryEndpointRange(t *testing.T) {
	current := scope(t, newTestDB(t), "db-a")
	reader := &historyReader{ScopedStore: current, visit: func(_ context.Context, family string, from, to time.Time, visit func(dynamic.Snapshot) error) error {
		if err := visit(dynamic.Snapshot{Timestamp: from, ValueType: dynamic.Gauge}); err != nil {
			return err
		}
		if family == "large" {
			return fmt.Errorf("after first result: %w", dynamic.ErrRangeLimit)
		}
		if family == "corrupt" {
			return fmt.Errorf("unreadable remaining record")
		}
		return nil
	}}
	h := newTestServer(t, reader).Handler()
	for _, tc := range []struct {
		family, code string
		status       int
	}{
		{"large", "dynamic_range_too_large", 422},
		{"corrupt", "", 500},
		{"short", "", 200},
	} {
		t.Run(tc.family, func(t *testing.T) {
			rec := historyRequest(h, "GET", "family="+tc.family)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
			if tc.status == 422 {
				assertHistoryError(t, rec, current.Source().ID, tc.code)
			}
			if tc.status == 500 && strings.Contains(rec.Body.String(), "snapshots") {
				t.Fatalf("storage failure emitted successful history: %s", rec.Body)
			}
			if tc.status == 200 && !strings.Contains(rec.Body.String(), `"observations":[]`) {
				t.Fatalf("successful empty snapshot = %s", rec.Body)
			}
		})
	}
}

func TestDynamicHistoryEndpointAdmission(t *testing.T) {
	current := scope(t, newTestDB(t), "db-a")
	seed(t, current)
	queryStarted := make(chan struct{})
	queryCanceled := make(chan struct{})
	var reads atomic.Int32
	reader := &historyReader{ScopedStore: current, visit: func(ctx context.Context, f string, from, to time.Time, visit func(dynamic.Snapshot) error) error {
		reads.Add(1)
		if f == "block-query" {
			if d, ok := ctx.Deadline(); !ok || time.Until(d) < 25*time.Second || time.Until(d) > 30*time.Second {
				t.Errorf("history context deadline = %v, present = %v", d, ok)
			}
			close(queryStarted)
			<-ctx.Done()
			close(queryCanceled)
			return ctx.Err()
		}
		return visit(dynamic.Snapshot{Timestamp: from, ValueType: dynamic.Gauge})
	}}
	server := newTestServer(t, reader)
	handler := server.Handler()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	queryDone := make(chan struct{})
	go func() {
		defer close(queryDone)
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", historyPath+"?family=block-query", nil).WithContext(ctx))
	}()
	select {
	case <-queryStarted:
	case <-queryDone:
		t.Fatal("dynamic handler returned before entering storage")
	case <-time.After(3 * time.Second):
		t.Fatal("dynamic handler did not enter storage")
	}

	writer := &historyBlockingWriter{
		ResponseRecorder: httptest.NewRecorder(),
		writing:          make(chan struct{}),
		release:          make(chan struct{}),
	}
	writeDone := make(chan struct{})
	t.Cleanup(func() {
		close(writer.release)
		<-writeDone
	})
	go func() {
		defer close(writeDone)
		// A separate Handler call still belongs to the same agent server.
		server.Handler().ServeHTTP(writer, httptest.NewRequest("GET", historyPath+"?family=block-write", nil))
	}()
	select {
	case <-writer.writing:
		if remaining := time.Until(writer.deadline); remaining < 25*time.Second || remaining > 30*time.Second {
			t.Errorf("write deadline remaining = %s, want about 30 seconds", remaining)
		}
	case <-writeDone:
		t.Fatal("history handler returned before writing")
	case <-time.After(3 * time.Second):
		t.Fatal("history handler did not start writing")
	}
	id := current.Source().ID
	rec := historyRequest(handler, "GET", "family=test&source="+id)
	if rec.Code != 503 {
		t.Fatalf("saturated history status = %d, want 503", rec.Code)
	}
	assertHistoryError(t, rec, id, "dynamic_history_busy")
	rec = historyRequest(handler, "GET", "family=test&source="+strings.Repeat("a", 64))
	if rec.Code != 409 {
		t.Fatalf("saturated history with wrong source = %d, want 409", rec.Code)
	}
	assertHistoryError(t, rec, id, "")
	if reads.Load() != 2 {
		t.Errorf("history storage read %d times during saturation, want 2", reads.Load())
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/metrics/select_1/data?source="+id, nil))
	if rec.Code != 200 {
		t.Fatalf("ordinary point request during history saturation = %d, want 200", rec.Code)
	}
	assertSourceHeader(t, rec, id)
	var points []dataPoint
	if err := json.Unmarshal(rec.Body.Bytes(), &points); err != nil || len(points) != 4 {
		t.Errorf("ordinary history during saturation = %s, error = %v", rec.Body, err)
	}
	cancel()
	for _, done := range []chan struct{}{queryCanceled, queryDone} {
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("canceled history did not return")
		}
	}
	rec = historyRequest(handler, "GET", "family=retry")
	if rec.Code != 200 {
		t.Fatalf("history status after cancellation = %d, want 200", rec.Code)
	}
}

func TestDynamicHistoryEndpointCancellationInterruptsEmission(t *testing.T) {
	current := scope(t, newTestDB(t), "db-a")
	handler := newTestServer(t, current).Handler()
	writer := &historyCancelableWriter{
		ResponseRecorder: httptest.NewRecorder(),
		flushing:         make(chan struct{}),
		interrupted:      make(chan struct{}),
		release:          make(chan struct{}),
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	t.Cleanup(func() {
		close(writer.release)
		<-done
	})
	go func() {
		defer close(done)
		handler.ServeHTTP(writer, httptest.NewRequest("GET", historyPath+"?family=flush", nil).WithContext(ctx))
	}()
	select {
	case <-writer.flushing:
	case <-done:
		t.Fatal("history handler returned without flushing the response")
	case <-time.After(3 * time.Second):
		t.Fatal("history handler did not start flushing")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("cancellation did not interrupt the history response flush")
	}
}

func TestDynamicHistoryResponseByteBoundary(t *testing.T) {
	const exact = `{"family":"f","snapshots":[{"timestamp":"2026-09-15T15:00:00Z","value_type":"gauge","observations":[]}]}`
	var visits int
	reader := &historyReader{visit: func(_ context.Context, _ string, from, to time.Time, visit func(dynamic.Snapshot) error) error {
		visits++
		return visit(dynamic.Snapshot{Timestamp: from, ValueType: dynamic.Gauge})
	}}
	result, err := encodeHistory(context.Background(), reader, "f", fixedNow, fixedNow, len(exact))
	if err != nil || string(result) != exact {
		t.Fatalf("exact limit result = %q, error = %v", result, err)
	}
	result, err = encodeHistory(context.Background(), reader, "f", fixedNow, fixedNow, len(exact)-1)
	if !errors.Is(err, dynamic.ErrRangeLimit) || result != nil || visits != 2 {
		t.Fatalf("one byte over limit result = %q, visits = %d, error = %v", result, visits, err)
	}
}

type historyReader struct {
	*store.ScopedStore
	visit func(context.Context, string, time.Time, time.Time, func(dynamic.Snapshot) error) error
}

func (s *historyReader) VisitSnapshots(ctx context.Context, family string, from, to time.Time, visit func(dynamic.Snapshot) error) error {
	return s.visit(ctx, family, from, to, visit)
}

type historyBlockingWriter struct {
	*httptest.ResponseRecorder
	writing  chan struct{}
	release  chan struct{}
	deadline time.Time
}

func (w *historyBlockingWriter) SetWriteDeadline(deadline time.Time) error {
	w.deadline = deadline
	return nil
}

func (w *historyBlockingWriter) Write(p []byte) (int, error) {
	close(w.writing)
	<-w.release
	return w.ResponseRecorder.Write(p)
}

type historyCancelableWriter struct {
	*httptest.ResponseRecorder
	flushing    chan struct{}
	interrupted chan struct{}
	release     chan struct{}
}

func (w *historyCancelableWriter) SetWriteDeadline(deadline time.Time) error {
	if !deadline.After(time.Now()) {
		close(w.interrupted)
	}
	return nil
}

func (w *historyCancelableWriter) FlushError() error {
	close(w.flushing)
	select {
	case <-w.interrupted:
		return context.Canceled
	case <-w.release:
		return nil
	}
}

func historyRequest(h http.Handler, method, query string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, historyPath+"?"+query, nil))
	return rec
}

func assertHistoryError(t *testing.T, rec *httptest.ResponseRecorder, id, code string) {
	t.Helper()
	assertSourceHeader(t, rec, id)
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["error"] == "" || body["code"] != code {
		t.Fatalf("invalid history error body %s, want code %q", rec.Body, code)
	}
	if _, partial := body["snapshots"]; partial {
		t.Fatal("history error included partial snapshots")
	}
}
