package api

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/store"
)

var (
	hostA   = strings.Repeat("a", 64)
	hostB   = strings.Repeat("b", 64)
	sourceA = strings.Repeat("c", 64)
	osIDs   = "&source=" + sourceA + "&host_id=" + hostA
)

const (
	osHistory = "/api/v1/os/history?" + historyBounds
	osCPU     = osHistory + "&series=cpu.user"
	osInfo    = "/api/v1/os/info?" + historyTo
	osPage    = "/api/v1/os/info/host.kernel/history?" + historyBounds
)

type osFixture struct {
	metricReader
	state, host, source, off string
	generation               uint64
	calls                    atomic.Int32
	failures, successes      atomic.Int32
	before                   func(context.Context) error
	frames                   func(func(osmetrics.Frame) error) error
}

func (f *osFixture) Source() source.Descriptor {
	return source.Descriptor{ID: f.source, Host: "db", Port: 5432, Database: "test"}
}
func (f *osFixture) State() (string, string, uint64) { return f.state, f.host, f.generation }
func (f *osFixture) switchTo(id string) {
	f.host = id
	f.generation++
}
func (f *osFixture) GroupEnabled(g string) bool { return g != f.off }
func (f *osFixture) HistoryResult(_ time.Time, err error) {
	if err != nil {
		f.failures.Add(1)
	} else {
		f.successes.Add(1)
	}
}
func (f *osFixture) read(ctx context.Context) error {
	f.calls.Add(1)
	if f.before != nil {
		return f.before(ctx)
	}
	return nil
}
func (f *osFixture) VisitOS(ctx context.Context, id, group string, from, to time.Time, visit func(osmetrics.Frame) error) error {
	if err := f.read(ctx); err != nil {
		return err
	}
	if f.frames != nil {
		return f.frames(visit)
	}
	return visit(osmetrics.Frame{Timestamp: to, Group: group, Values: map[string]float64{"cpu.user": 123456}})
}
func (f *osFixture) OSInfo(ctx context.Context, id string, to time.Time) (map[string]store.Point, error) {
	return map[string]store.Point{"host.kernel": {Name: "host.kernel", Type: "text", Timestamp: to, Text: "private"}}, f.read(ctx)
}
func (f *osFixture) OSInfoHistory(ctx context.Context, id, name string, from, to time.Time, cursor *store.HistoryCursor) (store.HistoryPage, error) {
	return store.HistoryPage{AtEnd: &store.Point{Name: name, Type: "text", Timestamp: to, Text: "private"}}, f.read(ctx)
}
func osServer(t *testing.T) (*Server, *osFixture) {
	f := &osFixture{host: hostA, source: sourceA, state: "enabled"}
	s := newTestServer(t, f)
	s.SetOSMetrics(f, f)
	t.Cleanup(s.StopOSMetrics)
	return s, f
}
func serveOS(h http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w
}
func TestOSDiscovery(t *testing.T) {
	s, f := osServer(t)
	h := s.Handler()
	for state, status := range map[string]int{"enabled": 200, "disabled": 404, "unsupported": 404, "unavailable": 503} {
		f.state = state
		f.host = ""
		if state == "enabled" {
			f.host = hostA
		}
		w := serveOS(h, "/api/v1/source")
		var got source.Descriptor
		if w.Code != 200 || w.Header().Get("Yama-OS-Metrics") != state || w.Header().Get("Yama-OS-Host-ID") != f.host ||
			w.Header().Get("Yama-Self-Monitoring") != "disabled" || json.Unmarshal(w.Body.Bytes(), &got) != nil ||
			got != f.Source() || strings.Contains(w.Body.String(), hostA) {
			t.Errorf("source %s %v %s", state, w.Header(), w.Body)
		}
		for _, route := range []string{osCPU, osInfo, osPage} {
			w := serveOS(h, route+osIDs)
			if w.Code != status || w.Header().Get("Cache-Control") != "no-store" ||
				w.Header().Get(source.IDHeader) != sourceA || w.Header().Get("Yama-OS-Host-ID") != f.host ||
				w.Header().Get("Yama-OS-Metrics") != state {
				t.Errorf("%s %s %d %v", state, route, w.Code, w.Header())
			}
			w = httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", route+osIDs, nil))
			if w.Code != 405 || w.Header().Get(source.IDHeader) != sourceA || w.Header().Get("Yama-OS-Host-ID") != f.host {
				t.Errorf("mutation %d", w.Code)
			}
		}
	}
	h = newTestServer(t, f).Handler()
	if w := serveOS(h, "/api/v1/source"); w.Header().Get("Yama-OS-Metrics") != "disabled" {
		t.Errorf("no default state %v", w.Header())
	}
}

func TestOSSourceConflictPrecedesAvailability(t *testing.T) {
	for state, status := range map[string]int{"disabled": 404, "unsupported": 404, "unavailable": 503, "no monitor": 404, "no service": 404} {
		t.Run(state, func(t *testing.T) {
			f := &osFixture{source: sourceA, state: state}
			s := newTestServer(t, f)
			switch state {
			case "no service":
			case "no monitor":
				s.SetOSMetrics(nil, f)
			default:
				s.SetOSMetrics(f, f)
			}
			t.Cleanup(s.StopOSMetrics)
			h := s.Handler()
			for _, route := range []string{osCPU, osInfo, osPage} {
				for id, want := range map[string]int{sourceA: status, hostB: 409} {
					w := serveOS(h, route+"&source="+id+"&host_id="+hostA)
					if w.Code != want || w.Header().Get(source.IDHeader) != sourceA {
						t.Errorf("%s got %d, want %d with current source", route, w.Code, want)
					}
				}
			}
			if f.calls.Load() != 0 {
				t.Error("read storage without an available host")
			}
		})
	}
}

func TestOSSelectors(t *testing.T) {
	s, f := osServer(t)
	h := s.Handler()
	for _, route := range []string{osCPU, osInfo, osPage} {
		for _, ids := range []string{
			"",
			"&source=" + sourceA,
			"&host_id=" + hostA,
			"&host_id=z&source=" + sourceA,
			"&source=A&host_id=" + hostA,
			osIDs + "&host_id=" + hostA,
			osIDs + "&source=" + sourceA,
			osIDs + "&" + historyTo,
			osIDs + "&junk=x",
			osIDs + "&junk=%zz",
		} {
			if w := serveOS(h, route+ids); w.Code != 400 {
				t.Errorf("%s%s status %d", route, ids, w.Code)
			}
		}
		for _, ids := range []string{"&source=" + sourceA + "&host_id=" + hostB, "&source=" + hostB + "&host_id=" + hostA} {
			if w := serveOS(h, route+ids); w.Code != 409 || w.Header().Get(source.IDHeader) != sourceA || w.Header().Get("Yama-OS-Host-ID") != hostA {
				t.Errorf("conflict %d %v", w.Code, w.Header())
			}
		}
		f.off = "host_info"
		if route == osCPU {
			f.off = "cpu"
		}
		if w := serveOS(h, route+osIDs); w.Code != 404 || w.Header().Get("Yama-OS-Host-ID") != hostA || w.Header().Get(source.IDHeader) != sourceA {
			t.Errorf("disabled %s %d", route, w.Code)
		}
		f.off = ""
	}
	for _, route := range []string{
		osHistory,
		osCPU + "&series=cpu.user",
		osCPU + "&series=",
		osCPU + "&series=swap.in",
		osCPU + "&family=io.latency",
		osHistory + "&series=host.cpu",
		osHistory + "&series=network.traffic",
		osHistory + "&family=cpu.user",
		osHistory + "&family=io.latency&family=io.iops",
		osHistory + "&family=unknown",
		osCPU + "&" + historyFrom,
		strings.Replace(osCPU, historyFrom, "from=2026-09-15T15:00:01Z", 1),
		strings.Replace(osCPU, historyFrom, "from=bad", 1),
		strings.Replace(osCPU, historyFrom, "", 1),
		strings.Replace(osPage, "host.kernel", "cpu.user", 1),
		strings.Replace(osPage, historyFrom, "from=2026-09-15T15:00:00Z", 1),
		osPage + "&cursor=",
		osPage + "&cursor=x",
		osInfo + "&" + historyFrom,
		"/api/v1/os/info?",
		"/api/v1/os/info?to=2026-09-15T15:00:00%2B25:00",
	} {
		if w := serveOS(h, route+osIDs); w.Code != 400 {
			t.Errorf("invalid %s status %d", route, w.Code)
		}
	}
	if f.calls.Load() != 0 {
		t.Fatalf("read storage %d times", f.calls.Load())
	}
}

func TestOSChangesDuringRead(t *testing.T) {
	for _, route := range []string{osCPU, osInfo, osPage} {
		for _, hostChange := range []bool{true, false} {
			s, f := osServer(t)
			f.before = func(context.Context) error {
				if hostChange {
					f.host = hostB
				} else {
					f.source = hostB
				}
				return nil
			}
			w := serveOS(s.Handler(), route+osIDs)
			if w.Code != 409 || strings.Contains(w.Body.String(), "private") || strings.Contains(w.Body.String(), "123456") ||
				w.Header().Get(source.IDHeader) != f.source || w.Header().Get("Yama-OS-Host-ID") != f.host ||
				f.successes.Load() != 0 {
				t.Errorf("leaked stale data %s %d %v %s", route, w.Code, w.Header(), w.Body)
			}
		}
	}
}

func TestOSHostReturnsDuringRead(t *testing.T) {
	for _, route := range []string{osCPU, osInfo, osPage} {
		for _, temporary := range []string{hostB, ""} {
			s, f := osServer(t)
			h := s.Handler()
			f.before = func(context.Context) error { f.switchTo(temporary); f.switchTo(hostA); return nil }
			w := serveOS(h, route+osIDs)
			if w.Code != 409 || w.Header().Get("Yama-OS-Host-ID") != hostA || strings.Contains(w.Body.String(), "private") || strings.Contains(w.Body.String(), "123456") {
				t.Errorf("host returned during %s, got %d %s", route, w.Code, w.Body)
			}
			f.before = nil
			if w := serveOS(h, route+osIDs); w.Code != 200 {
				t.Errorf("fresh request %d", w.Code)
			}
		}
	}
}

func TestOSUnreadHTTPBody(t *testing.T) {
	s, f := osServer(t)
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	for _, framing := range []string{"Content-Length: 10", "Transfer-Encoding: chunked"} {
		conn, err := net.DialTimeout("tcp", srv.Listener.Addr().String(), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(2 * time.Second))
		if _, err := conn.Write([]byte("GET " + osCPU + osIDs + " HTTP/1.1\r\nHost: localhost\r\n" + framing + "\r\n\r\n")); err != nil {
			t.Fatal(err)
		}
		resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
		if err != nil {
			t.Fatalf("stalled request body blocked HTTP response: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != 400 || !resp.Close || f.calls.Load() != 0 {
			t.Errorf("body reached storage: %d close %v calls %d", resp.StatusCode, resp.Close, f.calls.Load())
		}
	}
	s.StopOSMetrics()
}

func TestOSCPUTotalFromStoredModes(t *testing.T) {
	db, err := store.OpenSegments(t.TempDir(), config.HousekeepingConfig{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for i, values := range []map[string]float64{
		{"cpu.user": 1, "cpu.nice": 2, "cpu.system": 3, "cpu.iowait": 4, "cpu.irq": 5, "cpu.softirq": 6, "cpu.steal": 7, "load.avg1": 10},
		{"cpu.user": 0, "cpu.nice": 0, "cpu.system": 0, "cpu.iowait": 0, "cpu.irq": 0, "cpu.softirq": 0, "cpu.steal": 0},
		{"cpu.user": 1, "cpu.nice": 2, "cpu.system": 3, "cpu.iowait": 4, "cpu.irq": 5, "cpu.softirq": 6},
		{},
	} {
		at := fixedNow.Add(time.Duration(i-3) * time.Millisecond)
		if err := db.WriteOS(t.Context(), osmetrics.Batch{Host: osmetrics.Identity{ID: hostA}, Timestamp: at,
			Frames: []osmetrics.Frame{{Group: "cpu", Timestamp: at, Values: values}}}); err != nil {
			t.Fatal(err)
		}
	}
	f := &osFixture{host: hostA, source: sourceA, state: "enabled"}
	s := newTestServer(t, f)
	s.SetOSMetrics(f, db)
	defer s.StopOSMetrics()
	h := s.Handler()
	for extra, want := range map[string][]map[string]float64{
		"":                 {{"cpu.total": 28}, {"cpu.total": 0}, {}, {}},
		"&series=cpu.user": {{"cpu.total": 28, "cpu.user": 1}, {"cpu.total": 0, "cpu.user": 0}, {"cpu.user": 1}, {}},
	} {
		w := serveOS(h, osHistory+"&series=cpu.total"+extra+osIDs)
		var samples []osmetrics.Sample
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &samples) != nil || len(samples) != len(want) {
			t.Errorf("cpu.total%s: %d %s", extra, w.Code, w.Body)
			continue
		}
		for i, sample := range samples {
			if sample.Values == nil || !maps.Equal(sample.Values, want[i]) {
				t.Errorf("cpu.total%s sample %d: got %v, want %v", extra, i, sample.Values, want[i])
			}
		}
	}
}

func TestOSTypedHistory(t *testing.T) {
	db, err := store.OpenSegments(t.TempDir(), config.HousekeepingConfig{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for i := range 27 {
		at := fixedNow.Add(-time.Second + time.Duration(i)*time.Millisecond)
		b := osmetrics.Batch{Host: osmetrics.Identity{ID: hostA}, Timestamp: at,
			Info: map[string]osmetrics.Field{"host.kernel": {Text: "<release>" + strconv.Itoa(i)}, "host.cpu": {Value: 8}}}
		if i < 3 {
			b.Frames = []osmetrics.Frame{{Group: "network", Timestamp: at},
				{Group: "cpu", Timestamp: at,
					Values: map[string]float64{"cpu.user": 0, "cpu.system": 1, "cpu.nice": 2}}}
			if i == 1 {
				b.Frames[0].Families = map[string]map[string]float64{"network.traffic": {"eth0 OUT": 20, "eth0 IN": 0}, "network.packets": {"eth0 OUT": 2}}
			}
		}
		if err := db.WriteOS(t.Context(), b); err != nil {
			t.Fatal(err)
		}
	}
	f := &osFixture{host: hostA, source: sourceA, state: "enabled"}
	s := newTestServer(t, f)
	s.SetOSMetrics(f, db)
	defer s.StopOSMetrics()
	h := s.Handler()
	w := serveOS(h, osHistory+"&family=network.traffic"+osIDs)
	var samples []osmetrics.Sample
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &samples) != nil || len(samples) != 3 ||
		samples[0].Values == nil || len(samples[0].Values) != 0 || len(samples[1].Values) != 2 ||
		samples[1].Values["eth0 OUT"] != 20 || samples[1].Values["eth0 IN"] != 0 ||
		samples[2].Values == nil || len(samples[2].Values) != 0 || !samples[0].Timestamp.Equal(fixedNow.Add(-time.Second)) {
		t.Fatalf("family %d %s", w.Code, w.Body)
	}
	w = serveOS(h, strings.Replace(osCPU, historyTo, "to=2026-09-15T14:59:59Z", 1)+"&series=cpu.system"+osIDs)
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &samples) != nil || len(samples) != 1 ||
		len(samples[0].Values) != 2 || samples[0].Values["cpu.system"] != 1 ||
		!strings.Contains(w.Body.String(), `"cpu.user":0`) {
		t.Errorf("equal bounds %d %s", w.Code, w.Body)
	}
	w = serveOS(h, "/api/v1/os/info?to=2026-09-15T14:59:59.001Z"+osIDs)
	var info map[string]map[string]any
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &info) != nil || len(info) != 2 ||
		info["host.kernel"]["value"] != "<release>1" || info["host.kernel"]["type"] != "text" ||
		info["host.cpu"]["type"] != "gauge" || info["host.cpu"]["value"] != 8.0 ||
		info["host.cpu"]["timestamp"] != "2026-09-15T14:59:59Z" {
		t.Errorf("as of %d %s", w.Code, w.Body)
	}
	first := getMetricHistory(t, h, osPage+osIDs, sourceA)
	next := first["next"].(string)
	if len(first["records"].([]any)) != 25 || first["at_start"].(map[string]any)["value"] != "<release>0" ||
		first["at_end"].(map[string]any)["value"] != "<release>26" || next == "" {
		t.Fatalf("page %v", first)
	}
	path := osPage + osIDs + "&cursor=" + next
	second := getMetricHistory(t, h, path, sourceA)
	if len(second["records"].([]any)) != 1 || second["next"] != "" {
		t.Errorf("second %v", second)
	}
	for _, bad := range []string{
		strings.Replace(path, "host.kernel", "host.fqdn", 1),
		strings.Replace(path, "14:59:59", "14:59:58", 1),
		strings.Replace(path, "15:00:00", "15:00:01", 1), path + "x", path + "&cursor=" + next,
	} {
		if w := serveOS(h, bad); w.Code != 400 {
			t.Errorf("cursor %s: %d", bad, w.Code)
		}
	}
	f.host = hostB
	if w := serveOS(h, strings.Replace(path, hostA, hostB, 1)); w.Code != 400 {
		t.Errorf("foreign cursor %d", w.Code)
	}
	f.host = hostA
	f.source = hostB
	if w := serveOS(h, strings.Replace(osCPU+osIDs, sourceA, hostB, 1)); w.Code != 200 || !strings.Contains(w.Body.String(), "cpu.user") {
		t.Errorf("changed database %d %s", w.Code, w.Body)
	}
}

func TestOSLimits(t *testing.T) {
	for _, tc := range []struct {
		name           string
		samples, keys  int
		long, changing bool
	}{
		{"samples", 100001, 0, false, false}, {"values", 1001, 500, false, false}, {"members", 513, 1, false, true}, {"bytes", 300, 500, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, f := osServer(t)
			f.frames = func(visit func(osmetrics.Frame) error) error {
				values := map[string]float64{}
				prefix := ""
				if tc.long {
					prefix = strings.Repeat("x", 240)
				}
				for i := range tc.keys {
					values[prefix+strconv.Itoa(i)+" IN"] = 0
				}
				for i := range tc.samples {
					if tc.changing {
						values = map[string]float64{strconv.Itoa(i) + " IN": 1}
					}
					if err := visit(osmetrics.Frame{Group: "network", Timestamp: fixedNow.Add(-time.Second + time.Duration(i)),
						Families: map[string]map[string]float64{"network.traffic": values}}); err != nil {
						return err
					}
				}
				return nil
			}
			if w := serveOS(s.Handler(), osHistory+"&family=network.traffic"+osIDs); w.Code != 422 ||
				strings.Contains(w.Body.String(), "timestamp") || f.failures.Load() != 0 {
				t.Errorf("limit %d %d bytes", w.Code, w.Body.Len())
			}
		})
	}
}

func TestOSReadFailures(t *testing.T) {
	for _, route := range []string{osCPU, osInfo, osPage} {
		s, f := osServer(t)
		h := s.Handler()
		for _, tc := range []struct {
			err  error
			code int
		}{{dynamic.ErrRangeLimit, 422}, {context.DeadlineExceeded, 408}, {context.Canceled, 408}, {errors.New("secret"), 500}, {nil, 200}} {
			f.before = func(ctx context.Context) error {
				if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > 30*time.Second {
					t.Error("missing deadline")
				}
				return tc.err
			}
			w := serveOS(h, route+osIDs)
			if w.Code != tc.code || tc.err != nil && strings.Contains(w.Body.String(), "private") || strings.Contains(w.Body.String(), "secret") {
				t.Errorf("%s %v %d %s", route, tc.err, w.Code, w.Body)
			}
		}
		if f.failures.Load() != 1 || f.successes.Load() != 1 {
			t.Errorf("incidents %d %d", f.failures.Load(), f.successes.Load())
		}
	}
	s, f := osServer(t)
	f.frames = func(visit func(osmetrics.Frame) error) error {
		for i, v := range []float64{123456, math.Inf(1)} {
			if err := visit(osmetrics.Frame{Timestamp: fixedNow.Add(-time.Second + time.Duration(i)), Group: "cpu",
				Values: map[string]float64{"cpu.user": v}}); err != nil {
				return err
			}
		}
		return nil
	}
	if w := serveOS(s.Handler(), osCPU+osIDs); w.Code != 500 || strings.Contains(w.Body.String(), "123456") {
		t.Errorf("partial %d %s", w.Code, w.Body)
	}
}

func TestOSAdmissionAndDrain(t *testing.T) {
	s, f := osServer(t)
	h := s.Handler()
	entered := make(chan struct{}, 4)
	done := make(chan int, 4)
	f.before = func(ctx context.Context) error {
		entered <- struct{}{}
		<-ctx.Done()
		return ctx.Err()
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	start := func(ctx context.Context, path string) {
		go func() {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequestWithContext(ctx, "GET", path+osIDs, nil))
			done <- w.Code
		}()
		select {
		case <-entered:
		case code := <-done:
			t.Fatalf("rejected %d", code)
		case <-time.After(2 * time.Second):
			t.Fatal("not admitted")
		}
	}
	start(ctx, osPage)
	start(t.Context(), osCPU)
	if w := serveOS(h, osCPU+osIDs); w.Code != 503 {
		t.Errorf("busy %d", w.Code)
	}
	cancel()
	if code := <-done; code != 408 {
		t.Errorf("cancel %d", code)
	}
	start(t.Context(), osCPU)
	start(t.Context(), osInfo)
	s.StopOSMetrics()
	for range 3 {
		if code := <-done; code != 408 {
			t.Errorf("stop %d", code)
		}
	}
	if w := serveOS(h, osInfo+osIDs); w.Code != 408 || f.calls.Load() != 4 {
		t.Errorf("post-stop read %d calls %d", w.Code, f.calls.Load())
	}
}

func TestOSCancelResponseFlush(t *testing.T) {
	s, f := osServer(t)
	h := s.Handler()
	w := &historyCancelableWriter{ResponseRecorder: httptest.NewRecorder(),
		flushing: make(chan struct{}), interrupted: make(chan struct{}), release: make(chan struct{})}
	done := make(chan struct{})
	defer close(w.release)
	go func() {
		defer close(done)
		h.ServeHTTP(w, httptest.NewRequest("GET", osCPU+osIDs, nil))
	}()
	select {
	case <-w.flushing:
	case <-done:
		t.Fatal("returned before flushing history")
	case <-time.After(time.Second):
		t.Fatal("no flush")
	}
	go s.StopOSMetrics()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("blocked response did not drain")
	}
	if f.successes.Load() != 0 {
		t.Error("premature success")
	}
}

type badOSInfo struct{ *osFixture }

func (f badOSInfo) OSInfo(context.Context, string, time.Time) (map[string]store.Point, error) {
	return map[string]store.Point{"host.cpu": {Type: "text", Text: "private"}}, nil
}
func (f badOSInfo) OSInfoHistory(context.Context, string, string, time.Time, time.Time, *store.HistoryCursor) (store.HistoryPage, error) {
	return store.HistoryPage{Records: []store.Point{{Type: "counter", Value: 123456}}}, nil
}
func TestOSRejectWrongFieldType(t *testing.T) {
	f := &osFixture{host: hostA, source: sourceA, state: "enabled"}
	s := newTestServer(t, f)
	s.SetOSMetrics(f, badOSInfo{f})
	defer s.StopOSMetrics()
	for _, route := range []string{osInfo, osPage} {
		if w := serveOS(s.Handler(), route+osIDs); w.Code != 500 || strings.Contains(w.Body.String(), "private") ||
			strings.Contains(w.Body.String(), "123456") {
			t.Errorf("unexpected scalar %d %s", w.Code, w.Body)
		}
	}
}
