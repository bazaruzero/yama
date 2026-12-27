package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	settings "github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

// Compare a subset of fields on each line, in order. Text fixtures use
// single-word fields. JSON fixtures also exercise the wire encoding.
func checkDiagnostics(t *testing.T, output string, want ...string) {
	t.Helper()
	for _, private := range []string{"SECRET", "197845", "http://", "/api/v1", fixtureSource(t).ID} {
		if strings.Contains(output, private) {
			t.Errorf("private data in diagnostics: %s", output)
		}
	}
	i := 0
	for line := range strings.Lines(output) {
		if i >= len(want) {
			t.Fatalf("unexpected record %d: %s", i+1, line)
		}
		fields := make(map[string]string)
		if strings.HasPrefix(line, "{") {
			var record map[string]any
			if err := json.Unmarshal([]byte(line), &record); err != nil {
				t.Fatal(err)
			}
			for k, v := range record {
				fields[k] = fmt.Sprint(v)
			}
		} else {
			for _, pair := range strings.Fields(line) {
				k, v, _ := strings.Cut(pair, "=")
				fields[k] = v
			}
		}
		for _, pair := range strings.Fields("instance=ops " + want[i]) {
			k, v, _ := strings.Cut(pair, "=")
			if fields[k] != v {
				t.Errorf("want %s in record %d: %s", pair, i+1, line)
			}
		}
		i++
	}
	if i < len(want) {
		t.Errorf("missing records %v after %q", want[i:], output)
	}
}

func TestSelfSharedDiagnostics(t *testing.T) {
	closed := httptest.NewServer(http.NotFoundHandler())
	addr := closed.Listener.Addr().(*net.TCPAddr)
	closed.Close()
	var out bytes.Buffer
	log, _ := logging.New(settings.LogConfig{Level: "info", Format: "text"}, "ops", &out)
	f, err := newFrontend(log)
	if err != nil {
		t.Fatal(err)
	}
	s := f.dashboard("east", config.SystemConfig{}, nil, agent.NewClient(addr.IP.String(), addr.Port, time.Second))
	s.prefix = "/agents/east"
	h := s.Handler()
	directoryRequest(h, s.prefix+"/banner")
	directoryRequest(h, s.prefix+"/self-monitoring")
	s.observe(t.Context(), "source", "", "")(nil)
	checkDiagnostics(t, out.String(),
		"event=agent_request_failed agent_id=east scope=connection",
		"event=agent_recovered agent_id=east scope=connection failed_attempts=2")
}

func TestDashboardDiagnostics(t *testing.T) {
	desc := fixtureSource(t)
	up := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(desc)
	})
	closed := httptest.NewServer(http.NotFoundHandler())
	addr := closed.Listener.Addr().(*net.TCPAddr)
	closed.Close()
	for _, format := range []string{"text", "json"} {
		for _, level := range []string{"error", "info", "debug"} {
			t.Run(format+"/"+level, func(t *testing.T) {
				var out bytes.Buffer
				log, _ := logging.New(settings.LogConfig{Level: level, Format: format}, "ops", &out)
				graphs := []config.Graph{{Name: "Load", Metric: config.MetricList{"cpu"}}}
				client := agent.NewClient(addr.IP.String(), addr.Port, time.Second)
				s, err := NewServer(config.SystemConfig{}, graphs, client, log)
				if err != nil {
					t.Fatal(err)
				}
				now := time.Unix(1_800_000_000, 0)
				s.now = func() time.Time { return now }
				h := s.Handler()
				var tabs sync.WaitGroup
				for i := range 6 {
					path := []string{"/banner?password=SECRET", "/panels/Load?source=" + desc.ID}[i%2]
					tabs.Go(func() { directoryRequest(h, path) })
				}
				tabs.Wait()
				now = now.Add(59 * time.Second)
				directoryRequest(h, "/banner")
				now = now.Add(time.Second)
				directoryRequest(h, "/banner")
				s.client = agent.NewClient(up.Host, up.Port, time.Second)
				directoryRequest(h, "/banner")
				directoryRequest(h, "/banner")

				const base = "component=agent agent_id=default "
				var incidents, traces strings.Builder
				for line := range strings.Lines(out.String()) {
					if strings.Contains(line, "DEBUG") {
						traces.WriteString(line)
					} else {
						incidents.WriteString(line)
					}
				}
				want := []string{
					base + "level=ERROR event=agent_request_failed scope=connection cause=connection_refused",
					base + "level=ERROR event=agent_failure_repeated scope=connection cause=connection_refused repeats=7",
				}
				if level != "error" {
					want = append(want, base+"level=INFO event=agent_recovered scope=connection failed_attempts=8")
				}
				checkDiagnostics(t, incidents.String(), want...)
				var debug []string
				if level == "debug" {
					for i := range 10 {
						result := "result=failure cause=connection_refused"
						if i >= 8 {
							result = "result=success operation=source"
						}
						debug = append(debug, base+"level=DEBUG event=agent_request duration_ms=0 "+result)
					}
				}
				checkDiagnostics(t, traces.String(), debug...)
			})
		}
	}
}

func diagnosticDirectory(t *testing.T, out *bytes.Buffer, level string, a config.AgentConfig, graphs ...config.Graph) *Directory {
	t.Helper()
	log, _ := logging.New(settings.LogConfig{Level: level, Format: "json"}, "ops", out)
	cfg := config.SystemConfig{Agents: map[string]config.AgentConfig{"east": a, "west": a}}
	set := config.GraphsConfig{Graphs: graphs}
	d, err := NewDirectory(cfg, map[string]config.GraphsConfig{"east": set, "west": set}, log)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestIncidentPerSeriesAndAgent(t *testing.T) {
	desc := fixtureSource(t)
	other := testSource(t, "other", "SECRET")
	var status atomic.Int32
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/source":
			json.NewEncoder(w).Encode(desc)
		case strings.Contains(r.URL.Path, "/idle/") || status.Load() == 200:
			sourcePoint(w, r, desc.ID, 197845)
		case status.Load() == 409:
			w.Header().Set(source.IDHeader, other.ID)
			w.WriteHeader(409)
		case status.Load() == 0:
			w.Header().Set(source.IDHeader, desc.ID)
			fmt.Fprint(w, `[{"timestamp":"SECRET","value":197845}]`)
		default:
			http.Error(w, "SECRET", int(status.Load()))
		}
	})
	var out bytes.Buffer
	d := diagnosticDirectory(t, &out, "info", a, config.Graph{Name: "Load", Metric: config.MetricList{"busy", "idle"}})
	path := "/agents/east/panels/Load?source=" + desc.ID + "&token=SECRET"
	for _, code := range []int32{503, 503, 502, 0, 409} {
		status.Store(code)
		got := directoryRequest(d.Handler(), path)
		if code == 409 && got.Code != 409 {
			t.Errorf("source change returned %d", got.Code)
		}
	}
	status.Store(200)
	directoryRequest(d.Handler(), "/agents/east/status")
	directoryRequest(d.Handler(), strings.Replace(path, "east", "west", 1))
	directoryRequest(d.Handler(), path+"&p.Load.series=idle")
	const fields = "component=agent agent_id=east scope=operation operation=series graph=Load metric=busy "
	const failure = fields + "level=ERROR event=agent_request_failed "
	want := []string{
		failure + "cause=http_status http_status=503",
		failure + "cause=http_status http_status=502",
		failure + "cause=invalid_response",
	}
	checkDiagnostics(t, out.String(), want...)
	directoryRequest(d.Handler(), path)
	checkDiagnostics(t, out.String(), append(want, fields+"level=INFO event=agent_recovered failed_attempts=4")...)
}

func TestIncidentRequiresCompleteFamily(t *testing.T) {
	desc := fixtureSource(t)
	var calls atomic.Int32
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, desc.ID)
		switch calls.Add(1) {
		case 1, 4: // initial failure, then a failure in the second half
			http.Error(w, "SECRET", 502)
		case 2, 5:
			refuseDynamicHistory(w)
		default:
			writeDynamicHistory(w, r, desc.ID, `[{"key":"SECRET","value":197845}]`)
		}
	})
	var out bytes.Buffer
	d := diagnosticDirectory(t, &out, "info", a, config.Graph{Name: "Waits", Family: "locks"})
	path := "/agents/east/panels/Waits?source=" + desc.ID
	directoryRequest(d.Handler(), path)
	directoryRequest(d.Handler(), path)
	const fields = "component=agent agent_id=east scope=operation operation=family graph=Waits family=locks "
	const failure = fields + "level=ERROR event=agent_request_failed cause=http_status http_status=502"
	checkDiagnostics(t, out.String(), failure)
	directoryRequest(d.Handler(), path)
	checkDiagnostics(t, out.String(), failure, fields+"level=INFO event=agent_recovered failed_attempts=2")
}

func TestIncidentStaleCompletions(t *testing.T) {
	desc := fixtureSource(t)
	for _, tc := range []struct {
		name          string
		failure, last int
	}{
		{"earlier success finishes late", 1, 0},
		{"later success started before failure", 0, 1},
		{"failure predates success", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			started := make(chan struct{}, 2)
			release := [2]chan struct{}{make(chan struct{}), make(chan struct{})}
			a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
				i := int(calls.Add(1)) - 1
				if i < 2 {
					started <- struct{}{}
					select {
					case <-release[i]:
					case <-r.Context().Done():
						return
					}
				}
				if i == tc.failure {
					http.Error(w, "SECRET", 500)
				} else {
					json.NewEncoder(w).Encode(desc)
				}
			})
			var out bytes.Buffer
			d := diagnosticDirectory(t, &out, "info", a)
			const path = "/agents/east/status"
			done := make(chan struct{}, 2)
			for range 2 {
				go func() {
					directoryRequest(d.Handler(), path)
					done <- struct{}{}
				}()
				select {
				case <-started:
				case <-time.After(time.Second):
					t.Fatal("request did not reach fixture")
				}
			}
			for _, i := range []int{1 - tc.last, tc.last} {
				close(release[i])
				<-done
			}
			if tc.failure == tc.last {
				checkDiagnostics(t, out.String())
				return
			}
			const failure = "event=agent_request_failed agent_id=east operation=source cause=http_status http_status=500"
			checkDiagnostics(t, out.String(), failure)
			directoryRequest(d.Handler(), path)
			checkDiagnostics(t, out.String(), failure, "event=agent_recovered agent_id=east operation=source failed_attempts=1")
		})
	}
}

func TestIncidentStaleMixedCauses(t *testing.T) {
	for _, tc := range []struct {
		name     string
		repeat   bool
		recovery string
	}{
		{"both failures count", false, "event=agent_recovered failed_attempts=2"},
		{"in-flight success and one repeat", true, "event=agent_recovered failed_attempts=3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			log, _ := logging.New(settings.LogConfig{Level: "info"}, "ops", &out)
			now := time.Unix(1_800_000_000, 0)
			s := &Server{frontend: &frontend{log: log.With("agent_id", "east")}, requests: new(agentRequests), now: func() time.Time { return now }}
			begin := func() func(error) { return s.observe(t.Context(), "series", "Load", "cpu") }
			older := begin()
			begin()(agent.HTTPStatusError(503))
			delayed := begin()
			older(agent.HTTPStatusError(502))
			delayed(nil)

			want := []string{"event=agent_request_failed operation=series metric=cpu http_status=503"}
			if tc.repeat {
				checkDiagnostics(t, out.String(), want...)
				now = now.Add(time.Minute)
				begin()(agent.HTTPStatusError(503))
				want = append(want, "event=agent_failure_repeated http_status=503 repeats=1")
			}
			begin()(nil)
			checkDiagnostics(t, out.String(), append(want, tc.recovery)...)
		})
	}
}

func TestDiagnosticsQueueAndCancellation(t *testing.T) {
	desc := fixtureSource(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/source" {
			cancel()
		}
		<-r.Context().Done()
	})
	a.Timeout = &config.Duration{Duration: 100 * time.Millisecond}
	var out bytes.Buffer
	d := diagnosticDirectory(t, &out, "debug", a, config.Graph{Name: "Load", Metric: config.MetricList{"cpu"}})
	for range cap(d.checkSlots) {
		d.checkSlots <- struct{}{}
	}
	const path = "/agents/east/status"
	if got := readStatus(t, directoryRequest(d.Handler(), path)); got.Status != "DOWN" {
		t.Fatalf("expected DOWN in queue, got %+v", got)
	}
	checkDiagnostics(t, out.String())
	<-d.checkSlots
	directoryRequest(d.Handler(), path)
	outStr := out.String()
	if !strings.Contains(outStr, `"cause":"timeout"`) || !strings.Contains(outStr, `"scope":"operation"`) {
		t.Errorf("missing source-specific timeout: %s", outStr)
	}
	out.Reset()
	req := httptest.NewRequestWithContext(ctx, "GET", "/agents/east/panels/Load?source="+desc.ID, nil)
	d.Handler().ServeHTTP(httptest.NewRecorder(), req)
	checkDiagnostics(t, out.String(), "level=DEBUG component=agent agent_id=east operation=series result=canceled")
}

func TestDiagnosticsRedactUnsafeNames(t *testing.T) {
	desc := fixtureSource(t)
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, desc.ID)
		switch r.URL.Path {
		case dynamicTestRoute:
			w.WriteHeader(503)
			fmt.Fprint(w, `{"code":"dynamic_history_busy","error":"SECRET"}`)
		default:
			fmt.Fprint(w, `[{"timestamp":"SECRET","value":197845}]`)
		}
	})
	var out bytes.Buffer
	d := diagnosticDirectory(t, &out, "debug", a,
		config.Graph{Name: "user:SECRET", Metric: config.MetricList{"token=SECRET"}},
		config.Graph{Name: "History", Family: "password=SECRET"})
	for _, graph := range []string{"user:SECRET", "History"} {
		directoryRequest(d.Handler(), "/agents/east/panels/"+graph+"?source="+desc.ID+"&token=SECRET")
	}
	checkDiagnostics(t, out.String(),
		"event=agent_request operation=series cause=invalid_response",
		"event=agent_request_failed operation=series cause=invalid_response",
		"event=agent_request operation=family graph=History cause=dynamic_busy http_status=503",
		"event=agent_request_failed operation=family graph=History cause=dynamic_busy http_status=503")
}

type failedResponse struct{ *httptest.ResponseRecorder }

func (failedResponse) Write([]byte) (int, error) { return 0, errors.New("SECRET") }

func TestDiagnosticsResponseErrors(t *testing.T) {
	desc := fixtureSource(t)
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(desc)
	})
	var out bytes.Buffer
	d := diagnosticDirectory(t, &out, "info", a)
	for _, path := range []string{"/", "/agents/east/", "/agents/east/status"} {
		d.Handler().ServeHTTP(failedResponse{httptest.NewRecorder()}, httptest.NewRequest("GET", path, nil))
	}
	checkDiagnostics(t, out.String(),
		"level=ERROR event=render_failed component=dashboard template=agents.tmpl",
		"level=ERROR event=render_failed component=dashboard agent_id=east template=dashboard.tmpl",
		"level=ERROR event=response_failed component=http agent_id=east operation=status")
}

func TestDiagnosticsZoomEncodingFailure(t *testing.T) {
	desc := fixtureSource(t)
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, desc.ID)
		fmt.Fprint(w, "[]")
	})
	var out bytes.Buffer
	d := diagnosticDirectory(t, &out, "info", a, config.Graph{Name: "Load", Metric: config.MetricList{"cpu"}})
	// Valid RFC3339 inputs with a UTC upper bound outside JSON's year range.
	path := "/agents/east/panels/Load?source=" + desc.ID + "&from=9999-12-31T22:00:00Z&to=9999-12-31T23:59:00-01:00"
	directoryRequest(d.Handler(), path)
	checkDiagnostics(t, out.String(), "level=ERROR event=zoom_encoding_failed component=dashboard agent_id=east graph=Load")
}

func TestIncidentInterruptedConnection(t *testing.T) {
	var out bytes.Buffer
	log, _ := logging.New(settings.LogConfig{Level: "debug"}, "ops", &out)
	now := time.Unix(1_800_000_000, 0)
	s := &Server{frontend: &frontend{log: log.With("agent_id", "east")}, requests: new(agentRequests), now: func() time.Time { return now }}
	// Inject the transport error at the observation boundary so the OS cannot
	// turn the reset into a plain EOF or transparently retry a reused socket.
	reset := &net.OpError{Op: "read", Net: "tcp", Err: fmt.Errorf("SECRET: %w", syscall.ECONNRESET)}
	first := s.observe(t.Context(), "series", "Load", "cpu")
	now = now.Add(25 * time.Millisecond)
	first(reset)
	s.observe(t.Context(), "source", "", "")(reset)
	s.observe(t.Context(), "source", "", "")(nil)
	checkDiagnostics(t, out.String(),
		"event=agent_request result=failure operation=series duration_ms=25 cause=connection_failed",
		"event=agent_request_failed scope=connection cause=connection_failed",
		"event=agent_request result=failure operation=source cause=connection_failed",
		"event=agent_request result=success operation=source",
		"event=agent_recovered scope=connection failed_attempts=2")
}
