package agent

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
)

var (
	historyFrom = time.Date(2026, 9, 15, 15, 0, 0, 123, time.UTC)
	historyTo   = historyFrom.Add(time.Second)
	historyID   = strings.Repeat("b", 64)
)

func TestDynamicHistoryClient(t *testing.T) {
	const family = " exact wait /?#&;+% �🔍 "
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		want := url.Values{"family": {family}, "source": {historyID}, "from": {"2026-09-15T15:00:00.000000123Z"}, "to": {"2026-09-15T15:00:01.000000123Z"}}
		if r.Method != "GET" || r.URL.Path != "/api/v1/dynamic/snapshots" || !reflect.DeepEqual(r.URL.Query(), want) {
			t.Errorf("request = %s %s %v, want exact family, source and bounds %v", r.Method, r.URL.Path, r.URL.Query(), want)
		}
		w.Header().Set(source.IDHeader, historyID)
		fmt.Fprint(w, `{"snapshots":[
			{"timestamp":"2026-09-15T15:00:00.000000123Z","value_type":"gauge","observations":[{"key":"Lock","value":-8},{"key":"鍵","value":5}]},
			{"timestamp":"2026-09-15T15:00:00.5Z","value_type":"gauge","observations":[]},
			{"timestamp":"2026-09-15T18:00:01.000000123+03:00","value_type":"counter","observations":[{"key":"CPU","value":0}]}
		],"family":" exact wait /?#&;+% \ufffd\ud83d\udd0d "}`)
	}))
	defer server.Close()
	got, err := clientFor(t, server.URL, 2*time.Second).DynamicHistory(context.Background(), historyID, family, historyFrom, historyTo)
	if err != nil || len(got) != 3 {
		t.Fatalf("history = %v, error = %v", got, err)
	}
	want := []dynamic.Snapshot{
		{Timestamp: historyFrom, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "Lock", Value: -8}, {Key: "鍵", Value: 5}}},
		{Timestamp: time.Date(2026, 9, 15, 15, 0, 0, 500_000_000, time.UTC), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{}},
		{Timestamp: historyTo, ValueType: dynamic.Counter, Observations: []dynamic.Observation{{Key: "CPU", Value: 0}}},
	}
	for i, snapshot := range got {
		if !snapshot.Timestamp.Equal(want[i].Timestamp) || snapshot.ValueType != want[i].ValueType ||
			snapshot.Observations == nil || !slices.Equal(snapshot.Observations, want[i].Observations) {
			t.Errorf("snapshot[%d] = %+v, want %+v", i, snapshot, want[i])
		}
	}
}

func TestDynamicHistoryClientRejectsIncompleteOrInvalidHistory(t *testing.T) {
	snapshot := func(ts, kind, obs string) string {
		return fmt.Sprintf(`{"timestamp":%q,"value_type":%q,"observations":%s}`, ts, kind, obs)
	}
	body := func(snapshots string) string { return `{"family":"f","snapshots":[` + snapshots + `]}` }
	const first = "2026-09-15T15:00:00.000000123Z"
	const last = "2026-09-15T15:00:01.000000123Z"
	const validObs = `[{"key":"A","value":0}]`
	valid := snapshot(first, "gauge", validObs)
	for _, tc := range []struct{ name, body string }{
		{"outer array", `[]`},
		{"wrong family", `{"family":"F","snapshots":[]}`},
		{"missing family", `{"snapshots":[]}`},
		{"missing snapshots", `{"family":"f"}`},
		{"null snapshots", `{"family":"f","snapshots":null}`},
		{"duplicate family", `{"family":"f","family":"f","snapshots":[]}`},
		{"duplicate snapshots", `{"family":"f","snapshots":[],"snapshots":[]}`},
		{"unsupported field spelling", `{"Family":"f","snapshots":[]}`},
		{"truncated body", `{"family":"f","snapshots":[` + valid},
		{"trailing JSON", body(valid) + `{}`},
		{"trailing garbage", body(valid) + `xyz`},
		{"reversed timestamps", body(snapshot(last, "gauge", validObs) + "," + valid)},
		{"duplicate timestamp", body(valid + "," + valid)},
		{"time before inclusive start", body(snapshot("2026-09-15T15:00:00.000000122Z", "gauge", validObs))},
		{"time beyond inclusive end", body(snapshot("2026-09-15T15:00:01.000000124Z", "gauge", validObs))},
		{"precision beyond inclusive end", body(snapshot("2026-09-15T15:00:01.0000001231Z", "gauge", validObs))},
		{"malformed timestamp", body(snapshot("yesterday", "gauge", validObs))},
		{"bad base type", body(snapshot(first, "summary", validObs))},
		{"missing base type", body(`{"timestamp":"` + first + `","observations":[]}`)},
		{"missing observations", body(`{"timestamp":"` + first + `","value_type":"gauge"}`)},
		{"null observations", body(snapshot(first, "gauge", "null"))},
		{"unpaired surrogate", body(snapshot(first, "gauge", `[{"key":"\ud800","value":0}]`))},
		{"unpaired low surrogate", body(snapshot(first, "gauge", `[{"key":"\udc00","value":0}]`))},
		{"invalid UTF-8", body(snapshot(first, "gauge", `[{"key":"`+string([]byte{0xff})+`","value":0}]`))},
		{"invalid category", body(snapshot(first, "gauge", `[{"key":"   ","value":0}]`))},
		{"oversized category", body(snapshot(first, "gauge", `[{"key":"`+strings.Repeat("a", 257)+`","value":0}]`))},
		{"reordered categories", body(snapshot(first, "gauge", `[{"key":"B","value":0},{"key":"A","value":0}]`))},
		{"duplicate category", body(snapshot(first, "gauge", `[{"key":"A","value":0},{"key":"A","value":1}]`))},
		{"missing value", body(valid + "," + snapshot(last, "gauge", `[{"key":"A"}]`))},
		{"null value", body(snapshot(first, "gauge", `[{"key":"A","value":null}]`))},
		{"string value", body(snapshot(first, "gauge", `[{"key":"A","value":"0"}]`))},
		{"nonfinite value", body(snapshot(first, "gauge", `[{"key":"A","value":1e400}]`))},
		{"duplicate value", body(snapshot(first, "gauge", `[{"key":"A","value":0,"value":1}]`))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set(source.IDHeader, historyID)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			got, err := clientFor(t, server.URL, time.Second).DynamicHistory(context.Background(), historyID, "f", historyFrom, historyTo)
			if err == nil || got != nil {
				t.Fatalf("invalid history returned snapshots = %v, error = %v", got, err)
			}
		})
	}
}

func TestDynamicHistoryClientSourceProof(t *testing.T) {
	otherID := strings.Repeat("a", 64)
	const success = `{"family":"f","snapshots":[]}`
	const rangeError = `{"error":"Narrow the range","code":"dynamic_range_too_large"}`
	const busyError = `{"error":"Try again","code":"dynamic_history_busy"}`
	for _, tc := range []struct {
		name, body string
		expected   error
		headers    []string
		status     int
	}{
		{"empty results", success, nil, []string{historyID}, 200},
		{"missing proof", success, malformedHistory, nil, 200},
		{"duplicate proof", success, malformedHistory, []string{historyID, historyID}, 200},
		{"wrong proof", success, malformedHistory, []string{otherID}, 200},
		{"verified conflict", `{}`, &SourceConflict{CurrentID: otherID}, []string{otherID}, 409},
		{"unverified conflict", `{}`, malformedHistory, []string{historyID}, 409},
		{"malformed conflict proof", `{}`, malformedHistory, []string{"bad"}, 409},
		{"verified range", rangeError, ErrDynamicRange, []string{historyID}, 422},
		{"range lacks proof", rangeError, malformedHistory, nil, 422},
		{"range from wrong source", rangeError, malformedHistory, []string{otherID}, 422},
		{"wrong range code", busyError, malformedHistory, []string{historyID}, 422},
		{"unexplained range error", `{"code":"dynamic_range_too_large"}`, malformedHistory, []string{historyID}, 422},
		{"verified busy", busyError, ErrDynamicBusy, []string{historyID}, 503},
		{"busy lacks proof", busyError, malformedHistory, nil, 503},
		{"duplicate busy proof", busyError, malformedHistory, []string{historyID, historyID}, 503},
		{"wrong busy code", rangeError, malformedHistory, []string{historyID}, 503},
		{"busy code on wrong status", busyError, malformedHistory, []string{historyID}, 500},
		{"duplicate busy code", `{"error":"Try again","code":"fake","code":"dynamic_history_busy"}`, malformedHistory, []string{historyID}, 503},
		{"older route", "404 page not found\n", ErrDynamicUnsupported, nil, 404},
		{"wrong proof on 404", "404 page not found\n", malformedHistory, []string{otherID}, 404},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				for _, id := range tc.headers {
					w.Header().Add(source.IDHeader, id)
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			got, err := clientFor(t, server.URL, time.Second).DynamicHistory(context.Background(), historyID, "f", historyFrom, historyTo)
			var conflict *SourceConflict
			switch tc.expected {
			case nil:
				if err != nil || got == nil || len(got) != 0 {
					t.Fatalf("empty history = %v, error = %v", got, err)
				}
			case malformedHistory:
				if err == nil || got != nil || errors.As(err, &conflict) || errors.Is(err, ErrDynamicRange) ||
					errors.Is(err, ErrDynamicBusy) || errors.Is(err, ErrDynamicUnsupported) {
					t.Fatalf("history = %v, expected validation error, got %v", got, err)
				}
			default:
				if wantConflict, ok := tc.expected.(*SourceConflict); ok {
					if !errors.As(err, &conflict) || conflict.CurrentID != wantConflict.CurrentID || got != nil {
						t.Fatalf("history = %v, expected verified conflict identifying %q, got %v", got, wantConflict.CurrentID, err)
					}
				} else if !errors.Is(err, tc.expected) || got != nil {
					t.Fatalf("history = %v, expected wrapped %v, got %v", got, tc.expected, err)
				}
			}
		})
	}
}

var malformedHistory = errors.New("malformed history response")

func TestDynamicHistoryClientBodyBudget(t *testing.T) {
	const body = `{"family":"f","snapshots":[]}`
	padding := strings.Repeat(" ", dynamic.MaxHistoryBytes-len(body))
	for _, tc := range []struct {
		name, tail string
		ok         bool
	}{
		{"exact budget", "", true},
		{"one byte over", " ", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The encoded byte budget applies to all input, including JSON whitespace.
			input := io.MultiReader(strings.NewReader(body), strings.NewReader(padding), strings.NewReader(tc.tail))
			got, err := decodeHistory(context.Background(), input, "f", historyFrom, historyTo)
			if tc.ok {
				if err != nil || got == nil || len(got) != 0 {
					t.Fatalf("exact limit returned snapshots = %v, error = %v", got, err)
				}
			} else if err == nil || got != nil {
				t.Fatalf("oversized body returned snapshots = %v, error = %v", got, err)
			}
		})
	}
}

func TestDynamicHistoryClientCategoryAndRowLimits(t *testing.T) {
	rows := func(start, end int) string {
		var values []string
		for n := start; n < end; n++ {
			values = append(values, fmt.Sprintf(`{"key":"category-%03d","value":1}`, n))
		}
		return strings.Join(values, ",")
	}
	snapshot := func(ts time.Time, values string) string {
		return fmt.Sprintf(`{"timestamp":%q,"value_type":"gauge","observations":[%s]}`, ts.Format(time.RFC3339Nano), values)
	}
	first := snapshot(historyFrom, rows(0, 256))
	second := snapshot(historyFrom.Add(time.Nanosecond), rows(256, 512))
	for _, tc := range []struct {
		name, snapshots string
		want            int
	}{
		{"exact row and distinct limits", first + "," + second, 2},
		{"too many rows", snapshot(historyFrom, rows(0, 257)), 0},
		{"too many distinct keys", first + "," + second + "," + snapshot(historyTo, rows(512, 513)), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.NewReader(`{"family":"f","snapshots":[` + tc.snapshots + `]}`)
			got, err := decodeHistory(context.Background(), input, "f", historyFrom, historyTo)
			if tc.want == 0 {
				if err == nil || got != nil {
					t.Fatalf("over-budget history returned %d snapshots, error = %v", len(got), err)
				}
			} else if err != nil || len(got) != tc.want {
				t.Fatalf("exact limit returned %d snapshots, error = %v", len(got), err)
			}
		})
	}
}

func TestDynamicHistoryClientBodyCancellation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		timeout time.Duration
		cancel  bool
		want    error
	}{
		{"caller cancellation", time.Second, true, context.Canceled},
		{"agent timeout", 100 * time.Millisecond, false, context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			flushed := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set(source.IDHeader, historyID)
				fmt.Fprint(w, `{"family":"f","snapshots":[`)
				w.(http.Flusher).Flush()
				close(flushed)
				<-r.Context().Done()
			}))
			defer server.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.cancel {
				go func() {
					select {
					case <-flushed:
						cancel()
					case <-ctx.Done():
					}
				}()
			}
			got, err := clientFor(t, server.URL, tc.timeout).DynamicHistory(ctx, historyID, "f", historyFrom, historyTo)
			if !errors.Is(err, tc.want) || got != nil {
				t.Fatalf("interrupted request returned snapshots = %v, error = %v, want %v", got, err, tc.want)
			}
		})
	}
}

func TestDynamicHistoryClientDoesNotFollowRedirects(t *testing.T) {
	var redirected atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, historyID)
		if r.URL.Path == "/api/v1/dynamic/snapshots" {
			http.Redirect(w, r, "/redirect", http.StatusTemporaryRedirect)
			return
		}
		redirected.Store(true)
		fmt.Fprint(w, `{"family":"f","snapshots":[]}`)
	}))
	defer server.Close()
	got, err := clientFor(t, server.URL, time.Second).DynamicHistory(context.Background(), historyID, "f", historyFrom, historyTo)
	if err == nil || got != nil || redirected.Load() {
		t.Fatalf("redirected = %v, snapshots = %v, error = %v", redirected.Load(), got, err)
	}
}

func TestDynamicHistoryClientRejectsInvalidSelectorsLocally(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set(source.IDHeader, historyID)
		fmt.Fprint(w, `{"family":"f","snapshots":[]}`)
	}))
	defer server.Close()
	client := clientFor(t, server.URL, time.Second)
	for _, selector := range []struct{ id, family string }{
		{"malformed", "f"}, {historyID, ""}, {historyID, string([]byte{0xff})},
	} {
		got, err := client.DynamicHistory(context.Background(), selector.id, selector.family, historyFrom, historyTo)
		if err == nil || got != nil {
			t.Errorf("invalid selectors returned snapshots = %v, error = %v", got, err)
		}
	}
	if calls.Load() != 0 {
		t.Errorf("requests = %d, want no requests for malformed selectors", calls.Load())
	}
}
