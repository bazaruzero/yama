package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/source"
)

func clientFor(t testing.TB, srvURL string, timeout time.Duration) *Client {
	t.Helper()
	u, err := url.Parse(srvURL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	return NewClient(u.Hostname(), port, timeout)
}

func BenchmarkSourcePoints(b *testing.B) {
	id := strings.Repeat("a", 64)
	end := time.Date(2026, 9, 15, 15, 0, 0, 0, time.UTC)
	var payload strings.Builder
	payload.WriteByte('[')
	for i := range 10000 {
		if i > 0 {
			payload.WriteByte(',')
		}
		ts := end.Add(-time.Duration(9999-i) * time.Second)
		fmt.Fprintf(&payload, `{"timestamp":"%s","value":%g}`, ts.Format(time.RFC3339Nano), float64(i)/10)
	}
	payload.WriteString("]\n")
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, id)
		io.WriteString(w, payload.String())
	}))
	defer ts.Close()
	c := clientFor(b, ts.URL, 10*time.Second)
	for b.Loop() {
		points, err := c.SourcePoints(b.Context(), id, "load", end.Add(-3*time.Hour), end)
		if err != nil || len(points) != 10000 {
			b.Fatalf("%d points, %v", len(points), err)
		}
	}
}

func TestSourcePointsSuccess(t *testing.T) {
	id := strings.Repeat("a", 64)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, id)
		fmt.Fprint(w, `[{"timestamp":"2026-10-02T12:00:00Z","value":1},{"timestamp":"2026-10-02T12:00:02Z","value":2.5}]`)
	}))
	defer ts.Close()

	points, err := clientFor(t, ts.URL, 2*time.Second).SourcePoints(context.Background(), id, "select_1", time.Now().Add(-time.Hour), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 2 {
		t.Fatalf("points = %d, want 2", len(points))
	}
	if !points[0].Timestamp.Equal(time.Date(2026, 10, 2, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("points[0].timestamp = %s", points[0].Timestamp)
	}
	if points[0].Value != 1 || points[1].Value != 2.5 {
		t.Errorf("values = %v, %v", points[0].Value, points[1].Value)
	}
}

func TestSourcePointsSendsExplicitRangeParams(t *testing.T) {
	id := strings.Repeat("a", 64)
	var gotFrom, gotTo, gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, id)
		gotPath = r.URL.Path
		gotFrom = r.URL.Query().Get("from")
		gotTo = r.URL.Query().Get("to")
		fmt.Fprint(w, "[]")
	}))
	defer ts.Close()

	from := time.Date(2026, 10, 2, 11, 0, 0, 0, time.UTC)
	to := time.Date(2026, 10, 2, 12, 0, 0, 0, time.UTC)
	if _, err := clientFor(t, ts.URL, 2*time.Second).SourcePoints(context.Background(), id, "select_1", from, to); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/api/v1/metrics/select_1/data" {
		t.Errorf("path = %q", gotPath)
	}
	if gotFrom != "2026-10-02T11:00:00Z" {
		t.Errorf("from = %q, want RFC3339 2026-10-02T11:00:00Z", gotFrom)
	}
	if gotTo != "2026-10-02T12:00:00Z" {
		t.Errorf("to = %q, want RFC3339 2026-10-02T12:00:00Z", gotTo)
	}
}

func TestSourcePointsNon2xx(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer ts.Close()

	_, err := clientFor(t, ts.URL, 2*time.Second).SourcePoints(context.Background(), strings.Repeat("a", 64), "m", time.Now().Add(-time.Hour), time.Now())
	var aerr *Error
	if !errors.As(err, &aerr) {
		t.Fatalf("err = %v, want *agent.Error", err)
	}
	if aerr.Metric != "m" {
		t.Errorf("metric = %q, want m", aerr.Metric)
	}
}

func TestSourcePointsTimeout(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		fmt.Fprint(w, "[]")
	}))
	defer ts.Close()

	_, err := clientFor(t, ts.URL, 20*time.Millisecond).SourcePoints(context.Background(), strings.Repeat("a", 64), "m", time.Now().Add(-time.Hour), time.Now())
	var aerr *Error
	if !errors.As(err, &aerr) {
		t.Fatalf("err = %v, want *agent.Error", err)
	}
}

func TestSourcePointsMalformedBody(t *testing.T) {
	id := strings.Repeat("a", 64)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, id)
		fmt.Fprint(w, "not json")
	}))
	defer ts.Close()

	_, err := clientFor(t, ts.URL, 2*time.Second).SourcePoints(context.Background(), id, "m", time.Now().Add(-time.Hour), time.Now())
	var aerr *Error
	if !errors.As(err, &aerr) {
		t.Fatalf("err = %v, want *agent.Error", err)
	}
}

func TestSourcePointsRejectsBadPointBeforeEndOfArray(t *testing.T) {
	id := strings.Repeat("a", 64)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, id)
		io.WriteString(w, `[{"timestamp":"invalid","value":1},`)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer ts.Close()
	c := clientFor(t, ts.URL, 2*time.Second)
	now := time.Now()
	got, err := c.SourcePoints(t.Context(), id, "load", now.Add(-time.Hour), now)
	var parseErr *time.ParseError
	if got != nil || !errors.As(err, &parseErr) {
		t.Fatalf("points = %v, error = %v, want timestamp error before timeout", got, err)
	}
}

func TestSourcePointsUnreachable(t *testing.T) {
	// A closed server simulates an agent that is down.
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	ts.Close()

	_, err := clientFor(t, ts.URL, 100*time.Millisecond).SourcePoints(context.Background(), strings.Repeat("a", 64), "m", time.Now().Add(-time.Hour), time.Now())
	var aerr *Error
	if !errors.As(err, &aerr) {
		t.Fatalf("err = %v, want *agent.Error", err)
	}
}

func TestCurrentSourceDiscovery(t *testing.T) {
	desc, err := source.New("db.example.com", 5433, "db/name")
	if err != nil {
		t.Fatal(err)
	}
	valid, err := json.Marshal(desc)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		status int
		body   string
		valid  bool
	}{
		{"verified descriptor", http.StatusOK, string(valid), true},
		{"legacy agent", http.StatusNotFound, "404 page not found", false},
		{"error despite valid descriptor", http.StatusBadGateway, string(valid), false},
		{"malformed JSON", http.StatusOK, "{", false},
		{"incomplete descriptor", http.StatusOK, `{"source_id":"` + desc.ID + `","host":"db.example.com","port":5433}`, false},
		{"mismatched ID", http.StatusOK, strings.Replace(string(valid), desc.ID, strings.Repeat("a", 64), 1), false},
		{"trailing object", http.StatusOK, string(valid) + "{}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.RequestURI() != "/api/v1/source" {
					t.Errorf("request = %s %s, want GET /api/v1/source", r.Method, r.URL.RequestURI())
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer ts.Close()
			got, err := clientFor(t, ts.URL, time.Second).CurrentSource(context.Background())
			if tc.valid {
				if err != nil || got != desc {
					t.Fatalf("discovery returned (%+v, %v), want %+v", got, err, desc)
				}
			} else if err == nil || got != (source.Descriptor{}) {
				t.Fatalf("discovery returned (%+v, %v), want empty descriptor and error", got, err)
			}
		})
	}
}

func TestCurrentSourceThroughIPv6AgentEndpoint(t *testing.T) {
	listener, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		t.Skipf("IPv6 loopback unavailable: %v", err)
	}
	desc, err := source.New("db.example.com", 5432, "metrics")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/source" || r.Host != listener.Addr().String() {
			t.Errorf("discovery request = %s %s, want %s /api/v1/source", r.Host, r.URL.Path, listener.Addr())
		}
		json.NewEncoder(w).Encode(desc)
	}))
	ts.Listener.Close()
	ts.Listener = listener
	ts.Start()
	defer ts.Close()

	for _, host := range []string{"::1", "[::1]"} {
		client := NewClient(host, listener.Addr().(*net.TCPAddr).Port, time.Second)
		if got, err := client.CurrentSource(context.Background()); err != nil || got != desc {
			t.Errorf("IPv6 host %q: discovery = (%+v, %v), want %+v", host, got, err, desc)
		}
	}
}

func TestSourcePointsSendsSelectorMetricAndRange(t *testing.T) {
	id := strings.Repeat("a", 64)
	start := time.Date(2026, 10, 2, 11, 0, 0, 123, time.UTC)
	end := time.Date(2026, 10, 2, 12, 0, 0, 456, time.UTC)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.EscapedPath() != "/api/v1/metrics/a%2Fb%20%3F/data" {
			t.Errorf("request = %s %s, want GET /api/v1/metrics/a%%2Fb%%20%%3F/data", r.Method, r.URL.EscapedPath())
		}
		want := url.Values{
			"source": {id},
			"from":   {"2026-10-02T11:00:00.000000123Z"},
			"to":     {"2026-10-02T12:00:00.000000456Z"},
		}
		if got := r.URL.Query(); !reflect.DeepEqual(got, want) {
			t.Errorf("query = %v, want %v", got, want)
		}
		w.Header().Set("Yama-Source-ID", id)
		fmt.Fprint(w, `[{"timestamp":"2026-10-02T12:00:00.000000456Z","value":2.5}]`)
	}))
	defer ts.Close()

	points, err := clientFor(t, ts.URL, time.Second).SourcePoints(context.Background(), id, "a/b ?", start, end)
	want := []Point{{Timestamp: end, Value: 2.5}}
	if err != nil || !reflect.DeepEqual(points, want) {
		t.Fatalf("points = (%+v, %v), want %+v", points, err, want)
	}
}

func TestSourcePointsRejectsUnverifiedResponses(t *testing.T) {
	id, other := strings.Repeat("a", 64), strings.Repeat("b", 64)
	for _, tc := range []struct {
		name     string
		status   int
		headers  []string
		body     string
		conflict bool
		ok       bool
	}{
		{name: "verified empty array", status: http.StatusOK, headers: []string{id}, ok: true},
		{name: "legacy point response", status: http.StatusOK, body: `[{"timestamp":"2026-10-02T12:00:00Z","value":1}]`},
		{name: "duplicate success", status: http.StatusOK, headers: []string{id, id}},
		{name: "wrong success", status: http.StatusOK, headers: []string{other}},
		{name: "null array", status: http.StatusOK, headers: []string{id}, body: "null"},
		{name: "trailing object", status: http.StatusOK, headers: []string{id}, body: "[]{}"},
		{name: "valid conflict", status: http.StatusConflict, headers: []string{other}, conflict: true},
		{name: "missing conflict header", status: http.StatusConflict},
		{name: "same ID conflict", status: http.StatusConflict, headers: []string{id}},
		{name: "malformed conflict", status: http.StatusConflict, headers: []string{strings.ToUpper(other)}},
		{name: "duplicate conflict", status: http.StatusConflict, headers: []string{other, other}},
		{name: "combined conflict headers", status: http.StatusConflict, headers: []string{other + ", " + other}},
		{name: "different ID on non-conflict error", status: http.StatusBadGateway, headers: []string{other}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				for _, id := range tc.headers {
					w.Header().Add("Yama-Source-ID", id)
				}
				w.WriteHeader(tc.status)
				if tc.body == "" {
					fmt.Fprint(w, "[]")
					return
				}
				fmt.Fprint(w, tc.body)
			}))
			defer ts.Close()
			points, err := clientFor(t, ts.URL, time.Second).SourcePoints(context.Background(), id, "series", time.Now().Add(-time.Hour), time.Now())
			if tc.ok {
				if err != nil || points == nil || len(points) != 0 {
					t.Fatalf("points = (%+v, %v), want empty array", points, err)
				}
				return
			}
			if err == nil || points != nil {
				t.Fatalf("points = (%+v, %v), want nil points and error", points, err)
			}
			var conflict *SourceConflict
			if got := errors.As(err, &conflict); got != tc.conflict {
				t.Fatalf("conflict = %t, want %t (error: %v)", got, tc.conflict, err)
			}
			if tc.status == http.StatusConflict && !tc.conflict && !errors.Is(err, ErrSourceMismatch) {
				t.Fatalf("unverified conflict must invalidate combined histories: %v", err)
			}
			if tc.conflict {
				if conflict.CurrentID != other {
					t.Errorf("current ID = %q, want %q", conflict.CurrentID, other)
				}
			} else {
				var requestError *Error
				if !errors.As(err, &requestError) || requestError.Metric != "series" {
					t.Errorf("error = %v, want *agent.Error for series", err)
				}
			}
		})
	}
}

func TestSourcePointsRejectsInvalidSelectorLocally(t *testing.T) {
	var requests atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		fmt.Fprint(w, "[]")
	}))
	defer ts.Close()
	client := clientFor(t, ts.URL, time.Second)
	for _, id := range []string{"", "bad"} {
		points, err := client.SourcePoints(context.Background(), id, "m", time.Now().Add(-time.Hour), time.Now())
		if err == nil || points != nil {
			t.Errorf("source %q returned (%+v, %v), want nil points and error", id, points, err)
		}
	}
	if got := requests.Load(); got != 0 {
		t.Errorf("sent %d requests with invalid selectors", got)
	}
}

func TestVerifiedSourceRequestsRejectRedirects(t *testing.T) {
	desc, err := source.New("db.example.com", 5432, "metrics")
	if err != nil {
		t.Fatal(err)
	}
	var discoveryRedirects, pointRedirects atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/source":
			http.Redirect(w, r, "/other-source-endpoint", http.StatusTemporaryRedirect)
		case "/other-source-endpoint":
			discoveryRedirects.Add(1)
			json.NewEncoder(w).Encode(desc)
		case "/api/v1/metrics/orders/data":
			http.Redirect(w, r, "/api/v1/metrics/errors/data", http.StatusFound)
		case "/api/v1/metrics/errors/data":
			pointRedirects.Add(1)
			w.Header().Set("Yama-Source-ID", desc.ID)
			fmt.Fprint(w, `[{"timestamp":"2026-10-02T12:00:00Z","value":4}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()
	client := clientFor(t, ts.URL, time.Second)
	now := time.Now()

	if got, err := client.CurrentSource(context.Background()); err == nil || got != (source.Descriptor{}) {
		t.Errorf("redirected discovery returned (%+v, %v), want empty descriptor and error", got, err)
	}
	if got, err := client.SourcePoints(context.Background(), desc.ID, "orders", now.Add(-time.Hour), now); err == nil || got != nil {
		t.Errorf("redirected scoped read returned (%+v, %v), want nil points and error", got, err)
	}
	if discoveryRedirects.Load() != 0 || pointRedirects.Load() != 0 {
		t.Errorf("verified calls followed redirects: discovery=%d, points=%d", discoveryRedirects.Load(), pointRedirects.Load())
	}

}

func TestSourcePointsRequiresNumericValue(t *testing.T) {
	id := strings.Repeat("a", 64)
	const first = `[{"timestamp":"2026-10-02T12:00:00Z","value":1}`
	for _, tc := range []struct {
		name string
		body string
		ok   bool
	}{
		{"missing", `[{"timestamp":"2026-10-02T12:00:00Z"}]`, false},
		{"null", `[{"timestamp":"2026-10-02T12:00:00Z","value":null}]`, false},
		{"zero", `[{"timestamp":"2026-10-02T12:00:00Z","value":0}]`, true},
		{"missing second value", first + `,{"timestamp":"2026-10-02T12:00:01Z"}]`, false},
		{"missing second timestamp", first + `,{"value":2}]`, false},
		{"unterminated array", first, false},
		{"truncated point", first + `,{"timestamp":`, false},
		{"trailing comma", first + ",]", false},
		{"trailing garbage", first + "] @", false},
		{"trailing value", first + "] null", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Yama-Source-ID", id)
				fmt.Fprint(w, tc.body)
			}))
			defer ts.Close()
			client := clientFor(t, ts.URL, time.Second)
			now := time.Now()
			got, err := client.SourcePoints(context.Background(), id, "orders", now.Add(-time.Hour), now)
			if tc.ok {
				if err != nil || len(got) != 1 || got[0].Value != 0 {
					t.Errorf("scoped points returned (%+v, %v), want one point with value 0", got, err)
				}
			} else if err == nil || got != nil {
				t.Errorf("scoped points returned (%+v, %v), want nil points and error", got, err)
			}
		})
	}
}

func TestSourceRequestsUseAgentTimeoutAndCallerCancellation(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer ts.Close()
	id := strings.Repeat("a", 64)
	for _, request := range []struct {
		name string
		call func(context.Context, *Client) error
	}{
		{"discovery", func(ctx context.Context, client *Client) error {
			_, err := client.CurrentSource(ctx)
			return err
		}},
		{"points", func(ctx context.Context, client *Client) error {
			_, err := client.SourcePoints(ctx, id, "m", time.Now().Add(-time.Hour), time.Now())
			return err
		}},
	} {
		t.Run(request.name, func(t *testing.T) {
			if err := request.call(context.Background(), clientFor(t, ts.URL, 20*time.Millisecond)); !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("error = %v, want agent timeout", err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if err := request.call(ctx, clientFor(t, ts.URL, time.Second)); !errors.Is(err, context.Canceled) {
				t.Errorf("error = %v, want caller cancellation", err)
			}
		})
	}
}
