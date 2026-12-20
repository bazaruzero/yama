package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/web/config"
)

type statusResult struct {
	Status      string
	Source      string
	LastSuccess string `json:"last_success"`
}

func readStatus(t *testing.T, w *httptest.ResponseRecorder) statusResult {
	t.Helper()
	var got statusResult
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("expected non-cacheable JSON, got %d %v", w.Code, w.Header())
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestAgentStatusRetainsVerifiedSourcePerID(t *testing.T) {
	initial := testSource(t, "::1", "orders")
	replacement := testSource(t, "new-db", "billing")
	var mode atomic.Int32
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.RequestURI() != "/api/v1/source" {
			t.Errorf("unexpected upstream %s %s", r.Method, r.URL)
			w.WriteHeader(500)
			return
		}
		switch mode.Load() {
		case 0:
			json.NewEncoder(w).Encode(initial)
		case 1:
			w.WriteHeader(503)
		case 2:
			stale := initial
			stale.Database = "changed"
			json.NewEncoder(w).Encode(stale)
		case 3:
			fmt.Fprint(w, "not JSON")
		case 4:
			http.Redirect(w, r, "/unconfigured", 302)
		case 5:
			json.NewEncoder(w).Encode(replacement)
		}
	})
	agents := map[string]config.AgentConfig{"one": a, "two": a}
	h := directoryHandler(t, agents, nil)
	const path = "/agents/one/status"
	up := readStatus(t, directoryRequest(h, path+"?host=unconfigured"))
	if up.Status != "UP" || up.Source != "[::1]:5432/orders" {
		t.Fatalf("initial status %+v", up)
	}
	if _, err := time.Parse(time.RFC3339, up.LastSuccess); err != nil {
		t.Fatal(err)
	}
	down := up
	down.Status = "DOWN"
	for i := int32(1); i <= 4; i++ {
		mode.Store(i)
		if got := readStatus(t, directoryRequest(h, path)); got != down {
			t.Errorf("failure %d changed verified state: %+v", i, got)
		}
	}
	if got := readStatus(t, directoryRequest(h, "/agents/two/status")); got != (statusResult{Status: "DOWN"}) {
		t.Errorf("cross-agent leak: %+v", got)
	}
	if got := readStatus(t, directoryRequest(directoryHandler(t, agents, nil), path)); got != (statusResult{Status: "DOWN"}) {
		t.Errorf("state survived restart: %+v", got)
	}
	if page := directoryRequest(h, "/agents/one/").Body.String(); !strings.Contains(page, `data-source-id=""`) || strings.Contains(page, up.Source) {
		t.Error("dashboard trusted retained directory source")
	}
	mode.Store(5)
	if got := readStatus(t, directoryRequest(h, path)); got.Status != "UP" || got.Source != "new-db:5432/billing" || got.LastSuccess == up.LastSuccess {
		t.Errorf("did not recover: %+v", got)
	}
}

func TestAgentStatusRejectsLateDiscovery(t *testing.T) {
	older := testSource(t, "old", "db")
	newer := testSource(t, "new", "db")
	var calls atomic.Int32
	started, release := make(chan struct{}), make(chan struct{})
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		switch calls.Add(1) {
		case 1:
			close(started)
			select {
			case <-release:
				json.NewEncoder(w).Encode(older)
			case <-r.Context().Done():
			}
		case 2:
			json.NewEncoder(w).Encode(newer)
		default:
			w.WriteHeader(503)
		}
	})
	h := directoryHandler(t, map[string]config.AgentConfig{"same": a}, nil)
	const path = "/agents/same/status"
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- directoryRequest(h, path) }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first check never reached agent")
	}
	up := readStatus(t, directoryRequest(h, path))
	close(release)
	late := readStatus(t, <-done)
	down := readStatus(t, directoryRequest(h, path))
	if up.Status != "UP" || up.Source != "new:5432/db" || late != up || down.Status != "DOWN" || down.Source != up.Source || down.LastSuccess != up.LastSuccess {
		t.Errorf("late discovery replaced newer success: %+v %+v %+v", up, late, down)
	}
}

func TestAgentStatusTimeoutAndCancellation(t *testing.T) {
	desc := fixtureSource(t)
	started, stopped := make(chan struct{}, 2), make(chan struct{}, 2)
	var calls atomic.Int32
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			json.NewEncoder(w).Encode(desc)
			return
		}
		started <- struct{}{}
		<-r.Context().Done()
		stopped <- struct{}{}
	})
	short := a
	short.Timeout = &config.Duration{Duration: 100 * time.Millisecond}
	h := directoryHandler(t, map[string]config.AgentConfig{"slow": short, "cancel": a}, nil)
	up := readStatus(t, directoryRequest(h, "/agents/slow/status"))
	begin := time.Now()
	got := readStatus(t, directoryRequest(h, "/agents/slow/status"))
	if time.Since(begin) > 700*time.Millisecond || got.Status != "DOWN" || got.Source != up.Source || got.LastSuccess != up.LastSuccess {
		t.Fatalf("timeout did not preserve state: %+v", got)
	}
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("deadline did not stop upstream")
	}
	<-started
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, "GET", "/agents/cancel/status", nil))
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("check did not start")
	}
	cancel()
	select {
	case <-stopped:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("cancellation did not stop upstream")
	}
	<-done
}

func TestAgentStatusLimitsAllChecksIncludingQueue(t *testing.T) {
	started := make(chan struct{}, 13)
	release := make(chan struct{})
	defer close(release)
	slow := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	slow.Timeout = &config.Duration{Duration: 3 * time.Second}
	fast := slow
	fast.Timeout = &config.Duration{Duration: 100 * time.Millisecond}
	h := directoryHandler(t, map[string]config.AgentConfig{"a": slow, "b": slow, "c": fast}, nil)
	for i := range 12 {
		go directoryRequest(h, []string{"/agents/a/status", "/agents/b/status"}[i%2])
	}
	for range 12 {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("could not run 12 simultaneous checks")
		}
	}
	begin := time.Now()
	queued := readStatus(t, directoryRequest(h, "/agents/c/status"))
	if time.Since(begin) > 700*time.Millisecond || queued.Status != "DOWN" {
		t.Errorf("queued check exceeded configured timeout: %+v", queued)
	}
	select {
	case <-started:
		t.Error("13th concurrent check reached upstream")
	default:
	}
}

func TestAgentStatusSelfMonitoring(t *testing.T) {
	desc := fixtureSource(t)
	checks := []struct {
		header, want string
		down         bool
	}{
		{"enabled", "enabled", false},
		{"enabled", "unavailable", true},
		{"enabled", "enabled", false},
		{"disabled", "disabled", false},
		{"", "unsupported", false},
		{"unknown", "unsupported", false},
	}
	var calls atomic.Int32
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		i := int(calls.Add(1)) - 1
		if i >= len(checks) || r.URL.RequestURI() != "/api/v1/source" {
			t.Errorf("unexpected request %s", r.URL)
			w.WriteHeader(404)
			return
		}
		check := checks[i]
		if check.header != "" {
			w.Header().Set("Yama-Self-Monitoring", check.header)
		}
		if check.down {
			w.WriteHeader(503)
			return
		}
		json.NewEncoder(w).Encode(desc)
	})
	h := directoryHandler(t, map[string]config.AgentConfig{"one": a}, nil)
	for i, check := range checks {
		var result struct {
			SelfMonitoring string `json:"self_monitoring"`
			Status         string
		}
		if err := json.Unmarshal(directoryRequest(h, "/agents/one/status").Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.SelfMonitoring != check.want || (result.Status == "DOWN") != check.down || int(calls.Load()) != i+1 {
			t.Errorf("check %d: got %+v after %d calls, want %+v", i, result, calls.Load(), check)
		}
	}
}
