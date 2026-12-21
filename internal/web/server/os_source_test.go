package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	settings "github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

func TestOSNavigation(t *testing.T) {
	desc := fixtureSource(t)
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	var reads atomic.Int32
	ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Yama-OS-Metrics", "enabled")
		w.Header().Set("Yama-OS-Host-ID", b)
		w.Header().Set(source.IDHeader, desc.ID)
		switch r.URL.Path {
		case "/api/v1/source":
			json.NewEncoder(w).Encode(desc)
		case "/api/v1/metrics/cpu.user/data":
			sourcePoint(w, r, desc.ID, 42)
		case "/api/v1/os/history", "/api/v1/os/info", "/api/v1/os/info/host.kernel/history":
			reads.Add(1)
			if r.URL.Query().Get("source") != desc.ID {
				t.Error("missing source")
			}
			if r.URL.Query().Get("host_id") != b {
				w.WriteHeader(409)
				return
			}
			if r.URL.Query().Get("cursor") == "next" {
				fmt.Fprint(w, `{"at_start":null,"at_end":null,"records":[],"next":""}`)
				return
			}
			w.WriteHeader(404)
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	}, []config.Graph{
		{Name: "CPU", OS: true, Metric: config.MetricList{"cpu.user"}},
		{Name: "Info", OS: true, Table: true, Metric: config.MetricList{"host.kernel"}},
		{Name: "SQL", Metric: config.MetricList{"cpu.user"}},
	})
	h := ts.Config.Handler
	live := get(t, ts.URL+"/")
	if !strings.Contains(live, `data-follow-host="true"`) || !strings.Contains(live, "host_id="+b) ||
		strings.Contains(live, "Use current host") || reads.Load() != 0 {
		t.Error("missing live host, premature read or pinned notice")
	}
	for _, pin := range []string{a, b + "&host_id=" + a, b + "&%68ost_id=%zz", "bad"} {
		page := get(t, ts.URL+"/chart?panel=CPU&keep=a%20b&host_id="+pin+"&source="+desc.ID)
		if !strings.Contains(page, "Use current host") || !strings.Contains(page, "keep=a%20b") ||
			!strings.Contains(page, `data-source-id="`+desc.ID+`"`) || strings.Contains(page, "Backend unreachable") ||
			reads.Load() != 0 {
			t.Errorf("pin %q escaped OS isolation", pin)
		}
	}
	query := "?source=" + desc.ID + "&host_id="
	for _, name := range []string{"CPU", "Info"} {
		w := directoryRequest(h, "/panels/"+name+query+a)
		if w.Code != 409 || w.Header().Get("Yama-OS-Host-ID") != b || w.Header().Get(source.IDHeader) != desc.ID || w.Body.Len() != 0 {
			t.Errorf("missing host conflict %d %v", w.Code, w.Header())
		}
		w = directoryRequest(h, "/panels/"+name+query+b)
		if w.Code != 200 || w.Header().Get("Yama-OS-Host-ID") != b || !strings.Contains(w.Body.String(), "disabled") {
			t.Errorf("disabled group %d %v", w.Code, w.Header())
		}
	}
	if w := directoryRequest(h, "/banner"+query+a); w.Code != 200 || w.Header().Get("Yama-OS-Host-ID") != b ||
		strings.Contains(w.Body.String(), "Backend unreachable") {
		t.Error("host change lost in discovery")
	}
	if w := directoryRequest(h, "/panels/SQL"+query+a); !strings.Contains(w.Body.String(), "42.00") {
		t.Error("SQL reading blocked by host")
	}
	history := "/table-history?panel=Info&metric=host.kernel&source=" + desc.ID + "&from=2026-09-15T15:00:00Z&to=2026-09-15T15:01:00Z&cursor=next"
	if w := directoryRequest(h, history); w.Code != 400 {
		t.Errorf("history without host: %d", w.Code)
	}
	if w := directoryRequest(h, history+"&host_id="+b); w.Code != 200 || w.Header().Get("Yama-OS-Host-ID") != b ||
		!strings.Contains(w.Body.String(), "records") {
		t.Errorf("OS history %d %s", w.Code, w.Body.String())
	}
	if reads.Load() != 5 {
		t.Errorf("OS reads %d", reads.Load())
	}
}

func TestOSChangeDuringStandalone(t *testing.T) {
	desc := fixtureSource(t)
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	for _, pin := range []bool{false, true} {
		var reads atomic.Int32
		ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(source.IDHeader, desc.ID)
			w.Header().Set("Yama-OS-Metrics", "enabled")
			w.Header().Set("Yama-OS-Host-ID", b)
			if r.URL.Path == "/api/v1/source" {
				if reads.Load() == 0 {
					w.Header().Set("Yama-OS-Host-ID", a)
				}
				json.NewEncoder(w).Encode(desc)
				return
			}
			reads.Add(1)
			if r.URL.Query().Get("host_id") != b {
				w.WriteHeader(409)
				return
			}
			fmt.Fprint(w, "[]")
		}, []config.Graph{{Name: "CPU", OS: true, Metric: config.MetricList{"cpu.user"}}})
		path := "/chart?panel=CPU"
		if pin {
			path += "&host_id=" + a
		}
		page := get(t, ts.URL+path)
		if pin {
			if reads.Load() != 1 || !strings.Contains(page, "Use current host") {
				t.Error("standalone pin silently followed a changed host")
			}
		} else if reads.Load() != 2 || !strings.Contains(page, "OS host changed") || !strings.Contains(page, "host_id="+b) {
			t.Error("missing change notice or updated standalone link")
		}
	}
}

func TestOSOfflinePin(t *testing.T) {
	ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}, []config.Graph{{Name: "CPU", OS: true, Metric: config.MetricList{"cpu.user"}}})
	for _, target := range []string{"/?host_id=%zz", "/chart?panel=CPU&host_id=%zz"} {
		page := get(t, ts.URL+target)
		if !strings.Contains(page, `data-host-id="invalid"`) || !strings.Contains(page, `data-follow-host="false"`) {
			t.Errorf("offline dashboard lost pin on %s", target)
		}
	}
}

func TestOSUnavailable(t *testing.T) {
	desc := fixtureSource(t)
	for _, state := range []string{"disabled", "unsupported", "unavailable", ""} {
		ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/v1/source" {
				t.Error(r.URL)
			}
			if state != "" {
				w.Header().Set("Yama-OS-Metrics", state)
			}
			json.NewEncoder(w).Encode(desc)
		}, []config.Graph{{Name: "Info", OS: true, Table: true, Metric: config.MetricList{"host.kernel"}}})
		page := get(t, ts.URL+"/chart?panel=Info")
		if state == "" {
			state = "unsupported"
		}
		if !strings.Contains(page, "OS metrics "+state) || strings.Contains(page, "Backend unreachable") {
			t.Errorf("missing panel state %q", state)
		}
	}
}

func TestOSDiagnostics(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		for _, level := range []string{"debug", "info", "error"} {
			var out bytes.Buffer
			logger, _ := logging.New(settings.LogConfig{Level: level, Format: format}, "ops", &out)
			f, err := newFrontend(logger)
			if err != nil {
				t.Fatal(err)
			}
			now := time.Unix(1800000000, 0)
			west := f.dashboard("west", config.SystemConfig{}, nil, nil)
			east := f.dashboard("east", config.SystemConfig{}, nil, nil)
			west.now = func() time.Time { return now }
			observe := func(s *Server, g string) func(error) {
				return s.observe(t.Context(), "os_history", g, "network.traffic")
			}
			fail := errors.New("SECRET 10.1.1.2")
			old := observe(west, "Traffic")
			observe(west, "Traffic")(fail)
			old(nil)
			observe(east, "Traffic")(nil)
			observe(west, "Other")(nil)
			observe(west, "Traffic")(fail)
			now = now.Add(time.Minute)
			observe(west, "Traffic")(fail)
			for _, err := range []error{
				context.Canceled, &agent.HostConflict{}, agent.ErrOSQueue, agent.HTTPStatusError(404), agent.HTTPStatusError(422),
			} {
				for _, op := range []string{"os_history", "os_info", "os_info_history"} {
					west.observe(t.Context(), op, "Traffic", "network.traffic")(err)
				}
			}
			observe(west, "Traffic")(nil)
			var incidents strings.Builder
			debug := 0
			for line := range strings.Lines(out.String()) {
				if strings.Contains(line, "DEBUG") {
					debug++
					continue
				}
				incidents.WriteString(line)
			}
			if strings.Contains(out.String(), "SECRET") || strings.Contains(out.String(), "10.1.1.2") || (level == "debug") != (debug > 0) {
				t.Error("unsafe fields or level filtering")
			}
			const base = "agent_id=west operation=os_history graph=Traffic family=network.traffic "
			want := []string{base + "event=agent_request_failed", base + "event=agent_failure_repeated repeats=2"}
			if level != "error" {
				want = append(want, base+"event=agent_recovered failed_attempts=3")
			}
			checkDiagnostics(t, incidents.String(), want...)
		}
	}
}
