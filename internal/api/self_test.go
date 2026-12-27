package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
)

type selfFixture struct{ err error }

type blockedRead struct {
	selfFixture
	started, cancelled, release chan struct{}
}

func (b *blockedRead) History(ctx context.Context, _, _ time.Time, _ []string) (selfmon.History, error) {
	close(b.started)
	<-ctx.Done()
	close(b.cancelled)
	<-b.release
	return selfmon.History{}, ctx.Err()
}

func TestSelfHistoryTimeoutResponse(t *testing.T) {
	s := newTestServer(t, scope(t, newTestDB(t), "host"))
	b := &blockedRead{started: make(chan struct{}), cancelled: make(chan struct{}), release: make(chan struct{})}
	close(b.release)
	s.SetSelfMonitoring(b)
	defer s.StopSelfMonitoring()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 50*time.Millisecond)
		defer cancel()
		s.Handler().ServeHTTP(w, r.WithContext(ctx))
	}))
	defer server.Close()

	resp, err := server.Client().Get(server.URL + "/api/v1/self-monitoring/history?from=2026-09-15T14:59:00Z&to=2026-09-15T15:00:00Z&series=jobs")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusRequestTimeout || body["error"] != "self-monitoring history timed out" {
		t.Fatalf("got %d %v", resp.StatusCode, body)
	}
}

func TestSelfShutdown(t *testing.T) {
	s := newTestServer(t, scope(t, newTestDB(t), "host"))
	b := &blockedRead{started: make(chan struct{}), cancelled: make(chan struct{}), release: make(chan struct{})}
	s.SetSelfMonitoring(b)
	url := "/api/v1/self-monitoring/history?from=2026-09-15T14:59:00Z&to=2026-09-15T15:00:00Z&series=jobs"
	done := make(chan struct{})
	go func() {
		s.Handler().ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, url, nil))
		close(done)
	}()
	<-b.started
	stopped := make(chan struct{})
	go func() { s.StopSelfMonitoring(); close(stopped) }()
	select {
	case <-b.cancelled:
	case <-time.After(time.Second):
		t.Fatal("no cancellation")
	}
	select {
	case <-stopped:
		t.Error("stopped before read finished")
	default:
	}
	close(b.release)
	<-done
	<-stopped
}

func (f *selfFixture) Status() selfmon.Status { return selfmon.Status{Agent: "bench", PID: 123} }
func (f *selfFixture) History(ctx context.Context, from, to time.Time, keys []string) (selfmon.History, error) {
	if f.err != nil {
		return selfmon.History{}, f.err
	}
	if len(keys) == 1 && keys[0] == "storage_by_source" {
		v := 1.5
		return selfmon.History{Times: []time.Time{to}, Series: map[string][]*float64{"self_monitoring": {&v}}}, nil
	}
	if !from.Equal(fixedNow.Add(-time.Minute)) || !to.Equal(fixedNow) || len(keys) != 1 || keys[0] != "cpu_total" {
		return selfmon.History{}, errors.New("wrong request")
	}
	return selfmon.History{Times: []time.Time{to}, Series: map[string][]*float64{"cpu_total": {nil}}}, nil
}

type housekeepingFixture struct{}

func (housekeepingFixture) Status() selfmon.Status {
	return selfmon.Status{Housekeeping: &selfmon.HousekeepingStatus{Enabled: true, LastCheck: fixedNow}}
}

func (housekeepingFixture) History(_ context.Context, from, to time.Time, keys []string) (selfmon.History, error) {
	h := selfmon.History{Times: []time.Time{from, to}, Series: make(map[string][]*float64)}
	for _, key := range keys {
		v := 1.25
		h.Series[key] = []*float64{nil, &v}
	}
	return h, nil
}

func TestHousekeepingAPI(t *testing.T) {
	s := newTestServer(t, scope(t, newTestDB(t), "host"))
	s.SetSelfMonitoring(housekeepingFixture{})
	defer s.StopSelfMonitoring()
	get := func(suffix string, target any) {
		t.Helper()
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/self-monitoring"+suffix, nil))
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), target) != nil {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
	}
	var st selfmon.Status
	get("", &st)
	if hk := st.Housekeeping; hk == nil || !hk.Enabled || !hk.LastCheck.Equal(fixedNow) {
		t.Errorf("housekeeping: %+v", hk)
	}
	for _, keys := range [][]string{
		{"lsm", "vlog", "memtable_wal", "badger_other", "size", "hk_limit", "hk_target"},
		{"hk_check_ms", "hk_rotation_ms", "hk_freed_age", "hk_freed_size", "hk_freed_both"},
		{"hk_active", "hk_closed", "hk_pending", "hk_history_days", "hk_retention_days"},
	} {
		var h selfmon.History
		get("/history?from=2026-09-15T14:59:00Z&to=2026-09-15T15:00:00Z&series="+strings.Join(keys, "&series="), &h)
		for _, key := range keys {
			if v := h.Series[key]; len(v) != 2 || v[0] != nil || v[1] == nil || *v[1] != 1.25 {
				t.Errorf("%s: %v", key, v)
			}
		}
	}
}

func TestSelfAPI(t *testing.T) {
	s := newTestServer(t, scope(t, newTestDB(t), "host"))
	const path = "/api/v1/self-monitoring"
	const interval = "?from=2026-09-15T14:59:00Z&to=2026-09-15T15:00:00Z"
	get := func(path string, status int) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != status || rec.Header().Get("Cache-Control") != "no-store" || strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
		}
		return rec
	}
	initial := get("/api/v1/source", 200)
	if initial.Header().Get("Yama-Self-Monitoring") != "disabled" {
		t.Error("missing disabled capability")
	}
	get(path, 404)
	get(path+"/history"+interval+"&series=cpu_total", 404)
	f := new(selfFixture)
	s.SetSelfMonitoring(f)
	enabled := get("/api/v1/source", 200)
	if enabled.Header().Get("Yama-Self-Monitoring") != "enabled" || initial.Body.String() != enabled.Body.String() {
		t.Fatal("source contract changed")
	}
	if !strings.Contains(get(path, 200).Body.String(), `"pid":123`) {
		t.Error("status missing")
	}
	if !strings.Contains(get(path+"/history"+interval+"&series=cpu_total", 200).Body.String(), `"cpu_total":[null]`) {
		t.Error("history missing")
	}
	if !strings.Contains(get(path+"/history"+interval+"&series=storage_by_source", 200).Body.String(), `"self_monitoring":[1.5]`) {
		t.Error("storage breakdown missing")
	}
	get(path+"/history"+interval+"&series=storage_by_source&series=cpu_total", 400)
	get(path+"/history"+interval+"&series=cpu_total&series=storage_by_source", 400)
	for _, q := range []string{"", interval, interval + "&series=oops", interval + "&series=jobs&series=jobs", interval + "&series=jobs&to=bad", "?series=jobs&from=2026-09-16T00:00:00Z&to=2026-09-15T00:00:00Z", "?series=jobs&from=x&to=y"} {
		get(path+"/history"+q, 400)
	}
	for err, code := range map[error]int{errors.New("secret"): 500, selfmon.ErrRangeLimit: 422, context.DeadlineExceeded: 408} {
		f.err = err
		get(path+"/history"+interval+"&series=cpu_total", code)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
	if rec.Code != 405 {
		t.Errorf("method %d", rec.Code)
	}
}
