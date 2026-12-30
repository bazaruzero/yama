package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/logname"
	"github.com/bazaruzero/yama/internal/source"
	webconfig "github.com/bazaruzero/yama/internal/web/config"
	webserver "github.com/bazaruzero/yama/internal/web/server"
)

func writeFile(t *testing.T, name, data string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestShutdownCancelsRunningExport(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		t.Run(method, func(t *testing.T) {
			cfg := config.LogConfig{Level: "error"}
			out, err := logging.OpenOutput(cfg, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			defer out.Close()
			events, _ := logging.New(cfg, "ops", out)
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			canceled := make(chan bool, 1)
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				stop()
				select {
				case <-r.Context().Done():
					canceled <- true
				case <-time.After(250 * time.Millisecond):
					canceled <- false
				}
			})
			done := make(chan int, 1)
			go func() { done <- serve(ctx, listener, nil, handler, events, out, func(err error) { t.Error(err) }) }()
			client := http.Client{Timeout: 5 * time.Second}
			path := "/agents/east/"
			if method == http.MethodPost {
				path += "export"
			}
			req, err := http.NewRequest(method, "http://"+listener.Addr().String()+path, nil)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if status := <-done; status != 0 || (<-canceled) != (method == http.MethodPost) {
				t.Fatalf("unexpected cancellation behavior for %s, status %d", method, status)
			}
		})
	}
}

func TestShutdownInterruptsStalledExportBody(t *testing.T) {
	cfg := config.LogConfig{Level: "error"}
	out, err := logging.OpenOutput(cfg, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	events, _ := logging.New(cfg, "ops", out)
	directory, err := webserver.NewDirectory(webconfig.SystemConfig{Agents: map[string]webconfig.AgentConfig{"east": {}}}, nil, events)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	done := make(chan int, 1)
	go func() {
		done <- serve(ctx, listener, nil, directory.Handler(), events, out, func(err error) { t.Error(err) })
	}()
	conn, err := net.DialTimeout("tcp", listener.Addr().String(), 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	// Wait until the real export handler starts reading the body, then
	// leave the socket open with the promised bytes still outstanding.
	_, err = io.WriteString(conn, "POST /agents/east/export HTTP/1.1\r\nHost: localhost\r\nContent-Type: application/json\r\nContent-Length: 50\r\nExpect: 100-continue\r\n\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if line, err := bufio.NewReader(conn).ReadString('\n'); err != nil || line != "HTTP/1.1 100 Continue\r\n" {
		t.Fatalf("export did not request the body: %q %v", line, err)
	}
	stop()
	select {
	case status := <-done:
		if status != 0 {
			t.Fatalf("shutdown status %d", status)
		}
	case <-time.After(2 * time.Second):
		conn.Close()
		t.Fatalf("shutdown waited for the stalled upload, status after disconnect %d", <-done)
	}
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

const dashboard = "ui: {name: ops, listen: '127.0.0.1:0'}\nagents: {local: {host: localhost, description: private}}\n"

func TestDashboardOutput(t *testing.T) {
	t.Setenv("YAMA_WEB_LOG_LEVEL", "")
	for _, tc := range []struct{ name, log, override string }{
		{"defaults", "", ""},
		{"file", "log: {output: file, dir: logs}", ""},
		{"both", "log: {output: both, dir: logs, format: json, level: error}", "debug"},
		{"quiet", "log: {output: both, dir: logs}", "error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			t.Setenv("YAMA_WEB_LOG_LEVEL", tc.override)
			writeFile(t, "webui.yaml", dashboard+tc.log)
			writeFile(t, "graphs.yaml", "graphs: []")
			ctx, stop := context.WithCancel(t.Context())
			stop() // A shutdown signal received during startup.
			var stderr bytes.Buffer
			if status := run(ctx, "webui.yaml", "graphs.yaml", &stderr); status != 0 {
				t.Fatalf("status=%d stderr=%s", status, &stderr)
			}
			got := stderr.String()
			if tc.name == "defaults" {
				if entries, err := os.ReadDir("."); err != nil || len(entries) != 2 {
					t.Fatalf("unexpected files: %v %v", entries, err)
				}
			} else {
				files, err := filepath.Glob("logs/yama-web-ops-*-1.log")
				if err != nil || len(files) != 1 {
					t.Fatalf("expected one active log, got %v %v", files, err)
				}
				got = readFile(t, files[0])
				if tc.name == "file" && stderr.Len() != 0 || tc.name != "file" && stderr.String() != got {
					t.Fatalf("unexpected destinations: stderr=%s file=%s", &stderr, got)
				}
			}
			if tc.name == "quiet" {
				if got != "" {
					t.Fatalf("expected silent lifecycle at error, got %s", got)
				}
				return
			}
			want := []string{"startup", "ready", "shutdown_requested", "shutdown_completed"}
			lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
			if len(lines) != len(want) || strings.Count(got, "yama-web") != 1 ||
				!strings.Contains(lines[1], "dashboard listening") || strings.Contains(got, "private") {
				t.Fatalf("unexpected lifecycle: %s", got)
			}
			for i, event := range want {
				if tc.name == "both" {
					var rec map[string]any
					if err := json.Unmarshal([]byte(lines[i]), &rec); err != nil || rec["event"] != event ||
						rec["instance"] != "ops" || rec["component"] == nil || rec["level"] != "INFO" ||
						i == 0 && (rec["program"] != "yama-web" || rec["api"] != "v1" || rec["version"] == nil || rec["commit"] == nil || rec["dirty"] == nil) {
						t.Errorf("expected JSON %s record: %v %s", event, err, lines[i])
					}
				} else if !strings.Contains(lines[i], "event="+event+" ") || !strings.Contains(lines[i], "instance=ops ") ||
					!strings.Contains(lines[i], "level=INFO ") || !strings.Contains(lines[i], "component=") {
					t.Errorf("expected text %s record: %s", event, lines[i])
				}
			}
		})
	}
}

func TestDashboardStartupFailures(t *testing.T) {
	t.Setenv("YAMA_WEB_LOG_LEVEL", "error")
	for _, tc := range []struct{ name, settings, graphs, file, field string }{
		{"bad level", "log: {level: private}", "", "webui.yaml", "log.level"},
		{"bad host", "agent: {host: 'http://user:private@host/'}", "", "webui.yaml", "agent.host"},
		{"bad duration", "agent: {timeout: 'http://user:private@host/'}", "", "webui.yaml", "agent.timeout"},
		{"bad ID", "agents: {'user:private@host': {host: localhost}}", "", "webui.yaml", "agent ID"},
		{"bad key", "ui: {'http://user:private@host/': false}", "", "webui.yaml", "ui"},
		{"bad alias", "agent: *private", "", "webui.yaml", "YAML"},
		{"bad listen", "ui: {name: ops, listen: 'private'}", "graphs: []", "webui.yaml", "ui.listen"},
		{"bad identity port", "ui: {listen: 'user:private@host'}", "graphs: []", "webui.yaml", "ui.listen"},
		{"unsafe stderr name", "ui: {name: 'https://user:private@host/'}", "", "webui.yaml", "ui.name"},
		{"missing graphs", dashboard, "", "graphs.yaml", "local"},
		{"bad graph", dashboard, "graphs: [{name: Activity, metric: sessions, rate: private}]", "graphs.yaml", "rate"},
		{"unsafe graph", dashboard, "graphs: [{name: 'https://user:private@host/', metric: sessions, rate: bad}]", "graphs.yaml", "graph #1"},
		{"duplicate unsafe graph", dashboard, "graphs: [{name: 'user:private@host', metric: a}, {name: 'user:private@host', metric: b}]", "graphs.yaml", "graph #2"},
		{"duplicate unsafe metric", dashboard, "graphs: [{name: Activity, metric: ['https://user:private@host/', {name: 'https://user:private@host/'}]}]", "graphs.yaml", "metric entry 2"},
		{"duplicate token", dashboard, "graphs: [{name: Activity, metric: ['token=private', 'token=private']}]", "graphs.yaml", "metric entry 2"},
		{"bad graph type", dashboard, "graphs: [private]", "graphs.yaml", "graphs"},
		{"bad graph key", dashboard, "graphs: [{name: Activity, metric: sessions, 'user:private@host': true}]", "graphs.yaml", "graphs"},
		{"bad metric key", dashboard, "graphs: [{name: Activity, metric: [{'user:private@host': true}]}]", "graphs.yaml", "metric entry 1"},
		{"bad threshold key", dashboard, "graphs: [{name: Activity, metric: sessions, thresholds: [{'user:private@host': true}]}]", "graphs.yaml", "thresholds entry 1"},
		{"aliased metric key", dashboard, "graphs: [{name: Activity, description: &key private, metric: [{*key : true}]}]", "graphs.yaml", "metric entry 1"},
		{"aliased threshold key", dashboard, "graphs: [{name: Activity, description: &key private, metric: sessions, thresholds: [{*key : true}]}]", "graphs.yaml", "thresholds entry 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			settings := tc.settings
			if tc.graphs != "" {
				writeFile(t, "graphs.yaml", tc.graphs)
			}
			if tc.file == "graphs.yaml" {
				settings += "log: {output: file, dir: ., format: json}"
			}
			writeFile(t, "webui.yaml", settings)
			var stderr bytes.Buffer
			ctx, stop := context.WithTimeout(t.Context(), 3*time.Second)
			defer stop()
			if status := run(ctx, "webui.yaml", "graphs.yaml", &stderr); status != 1 {
				t.Fatalf("status=%d stderr=%s", status, &stderr)
			}
			got := stderr.String()
			if tc.file == "graphs.yaml" {
				files, err := filepath.Glob("yama-web-ops-*.log")
				if err != nil || len(files) != 1 || stderr.Len() != 0 {
					t.Fatalf("files=%v err=%v stderr=%s", files, err, &stderr)
				}
				got = readFile(t, files[0])
				var rec map[string]any
				if err := json.Unmarshal([]byte(got), &rec); err != nil || rec["event"] != "startup_failed" ||
					rec["program"] != "yama-web" || rec["level"] != "ERROR" || rec["instance"] != "ops" || rec["component"] != "config" {
					t.Fatalf("expected one structured failure: %v %s", err, got)
				}
			} else if strings.Count(got, "event=startup_failed ") != 1 || !strings.Contains(got, "program=yama-web ") || !strings.Contains(got, "level=ERROR ") {
				t.Errorf("missing startup error or identity: %s", got)
			}
			if strings.Count(got, "\n") != 1 || !strings.Contains(got, tc.file) || !strings.Contains(got, tc.field) || strings.Contains(got, "private") {
				t.Fatalf("expected safe error naming %s and %s: %s", tc.file, tc.field, got)
			}
		})
	}
}

func TestDashboardGraphOverrideFailure(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("YAMA_WEB_LOG_LEVEL", "error")
	writeFile(t, "webui.yaml", "agents: {local: {host: localhost}, west: {host: db, graphs: west.yaml}}\nlog: {format: json}")
	writeFile(t, "graphs.yaml", "graphs: []")
	var stderr bytes.Buffer
	ctx, stop := context.WithTimeout(t.Context(), 3*time.Second)
	defer stop()
	if status := run(ctx, "webui.yaml", "graphs.yaml", &stderr); status != 1 {
		t.Fatalf("status=%d stderr=%s", status, &stderr)
	}
	var rec map[string]any
	if err := json.Unmarshal(stderr.Bytes(), &rec); err != nil || rec["event"] != "startup_failed" ||
		rec["agent_id"] != "west" || !strings.Contains(stderr.String(), "west.yaml") {
		t.Fatalf("expected a failure for west and its override: %v %s", err, &stderr)
	}
}

func TestDashboardPrivatePaths(t *testing.T) {
	t.Setenv("YAMA_WEB_LOG_LEVEL", "error")
	const url = "https://user:PRIVATE@example.invalid/graphs.yaml"
	for _, format := range []string{"text", "json"} {
		for _, tc := range []struct{ field, path string }{
			{"--graphs", url},
			{"override", url},
			{"--graphs", "user:PRIVATE@example.invalid/graphs.yaml"},
			{"override", "https://example.invalid/PRIVATE/graphs.yaml"},
			{"--graphs", "graphs.yaml?access_token=PRIVATE"},
			{"override", "https://example.invalid/graphs.yaml?key=PRIVATE"},
			{"log.dir", "blocked/" + url},
		} {
			t.Run(format+"/"+tc.field, func(t *testing.T) {
				t.Chdir(t.TempDir())
				writeFile(t, "blocked", "a file")
				writeFile(t, "graphs.yaml", "graphs: []")
				graphs, override, dir := "graphs.yaml", "", "logs"
				switch tc.field {
				case "--graphs":
					graphs = tc.path
				case "override":
					override = tc.path
				case "log.dir":
					dir = tc.path
				}
				writeFile(t, "webui.yaml", "ui: {name: ops, listen: '127.0.0.1:0'}\n"+
					"agents: {east: {host: localhost, graphs: '"+override+"'}}\n"+
					"log: {output: file, dir: '"+dir+"', format: "+format+"}")
				var stderr bytes.Buffer
				ctx, stop := context.WithCancel(t.Context())
				stop()
				if status := run(ctx, "webui.yaml", graphs, &stderr); status != 1 {
					t.Fatalf("status=%d, want startup failure", status)
				}
				got := stderr.String()
				event, field := "logging_failed", "log.dir"
				if tc.field != "log.dir" {
					files, err := filepath.Glob("logs/yama-web-ops-*.log")
					if err != nil || len(files) != 1 || stderr.Len() != 0 {
						t.Fatalf("logs=%v err=%v stderr bytes=%d", files, err, stderr.Len())
					}
					got = readFile(t, files[0])
					event, field = "startup_failed", "graphs"
				}
				if strings.Contains(got, "PRIVATE") || strings.Contains(got, "example.invalid") {
					t.Fatal("sensitive path disclosed in dashboard diagnostics")
				}
				if strings.Count(got, "\n") != 1 || !strings.Contains(got, field) {
					t.Fatalf("expected one error identifying %s: %s", field, got)
				}
				if format == "json" {
					var rec map[string]any
					if err := json.Unmarshal([]byte(got), &rec); err != nil || rec["event"] != event ||
						tc.field != "log.dir" && rec["agent_id"] != "east" {
						t.Fatalf("missing JSON failure context: %v %s", err, got)
					}
				} else if !strings.Contains(got, "event="+event+" ") ||
					tc.field != "log.dir" && !strings.Contains(got, "agent_id=east ") {
					t.Fatalf("missing text failure context: %s", got)
				}
			})
		}
	}
}

func TestDashboardPrivateConfigPath(t *testing.T) {
	t.Setenv("YAMA_WEB_LOG_LEVEL", "error")
	for _, tc := range []struct{ name, settings, field string }{
		{"read", "", "system config"},
		{"parse", "ui: {name: 42}", "ui.name"},
		{"bind", "ui: {name: ops, listen: invalid}", "ui.listen"},
		{"logging", "log: {output: file, dir: graphs.yaml/logs}", "log.dir"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			path := "https://user:PRIVATE@example.invalid/webui.yaml"
			if tc.settings != "" {
				if runtime.GOOS == "windows" {
					t.Skip("Windows does not allow ? in local filenames")
				}
				path = "webui.yaml?access_token=PRIVATE"
				writeFile(t, path, tc.settings)
				writeFile(t, "graphs.yaml", "graphs: []")
			}
			var stderr bytes.Buffer
			ctx, stop := context.WithCancel(t.Context())
			stop()
			status := run(ctx, path, "graphs.yaml", &stderr)
			got := stderr.String()
			if status != 1 || strings.Contains(got, "PRIVATE") || !strings.Contains(got, tc.field) {
				t.Fatalf("expected a safe %s diagnostic, status=%d, private=%t", tc.field, status, strings.Contains(got, "PRIVATE"))
			}
		})
	}
}

func TestDashboardListenConflict(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("YAMA_WEB_LOG_LEVEL", "error")
	owner, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	address := owner.Addr().String()
	writeFile(t, "webui.yaml", "ui: {name: ops, listen: '"+address+"'}\nlog: {format: json}")
	writeFile(t, "graphs.yaml", "graphs: []")
	var stderr bytes.Buffer
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if status := run(ctx, "webui.yaml", "graphs.yaml", &stderr); status != 1 {
		t.Fatalf("status=%d stderr=%s", status, &stderr)
	}
	var rec map[string]any
	if err := json.Unmarshal(stderr.Bytes(), &rec); err != nil || rec["event"] != "startup_failed" ||
		rec["address"] != address || !strings.Contains(stderr.String(), "ui.listen") {
		t.Fatalf("expected a failure naming the busy listener: %v %s", err, &stderr)
	}
}

func TestDashboardLogConflicts(t *testing.T) {
	t.Setenv("YAMA_WEB_LOG_LEVEL", "")
	for _, target := range []string{"busy", "override", "common", "system"} {
		t.Run(target, func(t *testing.T) {
			t.Chdir(t.TempDir())
			const logName = "yama-web-ops-2026-12-15-1.log"
			system, common, override := "webui.yaml", "graphs.yaml", "other.yaml"
			want := "conflicts with input"
			switch target {
			case "busy":
				want = "busy"
				writeFile(t, logName, "existing\n")
			case "override":
				override = logName
			case "common":
				common = logName
			case "system":
				system = logName
			}
			writeFile(t, system, "agents: {local: {host: localhost, graphs: "+override+"}}\n"+
				"ui: {name: ops, listen: '127.0.0.1:0'}\nlog: {output: file, dir: ., rotation: {enabled: false}}")
			writeFile(t, common, "graphs: []")
			writeFile(t, override, "graphs: []")
			if target == "busy" {
				cfg, err := webconfig.LoadSystem(system)
				if err != nil {
					t.Fatal(err)
				}
				owner, err := logging.OpenOutput(cfg.Log, io.Discard)
				if err != nil {
					t.Fatal(err)
				}
				defer owner.Close()
			}
			before := readFile(t, logName)
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			var stderr bytes.Buffer
			status := run(ctx, system, common, &stderr)
			got := stderr.String()
			if status != 1 || strings.Count(got, "\n") != 1 || !strings.Contains(got, want) ||
				!strings.Contains(got, "event=logging_failed ") || !strings.Contains(got, "program=yama-web ") ||
				!strings.Contains(got, "instance=ops ") || readFile(t, logName) != before {
				t.Fatalf("expected %s without modifying the file, status=%d stderr=%s", want, status, got)
			}
		})
	}
}

type failingSink struct {
	bytes.Buffer
	event string
}

func (s *failingSink) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte("event="+s.event+" ")) {
		return 0, io.ErrShortWrite
	}
	return s.Buffer.Write(p)
}

func TestDashboardFatalWrite(t *testing.T) {
	t.Setenv("YAMA_WEB_LOG_LEVEL", "")
	for _, event := range []string{"startup", "ready", "shutdown_completed"} {
		t.Run(event, func(t *testing.T) {
			t.Chdir(t.TempDir())
			writeFile(t, "webui.yaml", dashboard)
			writeFile(t, "graphs.yaml", "graphs: []")
			ctx, stop := context.WithTimeout(t.Context(), 2*time.Second)
			defer stop()
			if event == "shutdown_completed" {
				stop()
			}
			sink := &failingSink{event: event}
			status := run(ctx, "webui.yaml", "graphs.yaml", sink)
			got := sink.String()
			if status != 1 || ctx.Err() == context.DeadlineExceeded || strings.Count(got, "event=logging_failed ") != 1 ||
				!strings.Contains(got, "write stderr") || strings.Contains(got, "private") {
				t.Fatalf("failed write: status=%d ctx=%v logs=%s", status, ctx.Err(), got)
			}
		})
	}
}

func TestDashboardHTTPDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name, failEvent string
		status          int
	}{
		{"redacted panic", "", 0},
		{"fatal write while serving", "server_error", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var fallback bytes.Buffer
			defer log.SetOutput(log.Writer())
			log.SetOutput(&fallback)
			sink := &failingSink{event: tc.failEvent}
			cfg := config.LogConfig{Level: "error"}
			out, err := logging.OpenOutput(cfg, sink)
			if err != nil {
				t.Fatal(err)
			}
			defer out.Close()
			events, _ := logging.New(cfg, "ops", out)
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			ctx, stop := context.WithTimeout(t.Context(), 3*time.Second)
			defer stop()
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic(r.RequestURI) })
			var fatal error
			done := make(chan int, 1)
			go func() {
				done <- serve(ctx, listener, nil, handler, events, out, func(err error) { fatal = err })
			}()
			client := &http.Client{Timeout: 2 * time.Second}
			resp, err := client.Get("http://" + listener.Addr().String() + "/?token=private")
			if err == nil {
				resp.Body.Close()
				t.Error("expected the server to close the connection")
			}
			if tc.failEvent == "" {
				stop()
			}
			status := <-done
			got := sink.String()
			if status != tc.status || ctx.Err() == context.DeadlineExceeded || fallback.Len() != 0 || strings.Contains(got, "private") {
				t.Fatalf("status=%d timeout=%v raw bytes=%d logs=%s", status, ctx.Err(), fallback.Len(), got)
			}
			if tc.failEvent == "" {
				if fatal != nil || strings.Count(got, "\n") != 1 || !strings.Contains(got, "event=server_error ") ||
					!strings.Contains(got, "component=http ") || !strings.Contains(got, "instance=ops ") {
					t.Fatalf("expected one safe HTTP error: %v %s", fatal, got)
				}
			} else if fatal == nil || !strings.Contains(fatal.Error(), "write stderr") {
				t.Fatalf("expected fatal output error, got %v", fatal)
			}
		})
	}
}

func TestDashboardClientDiagnostics(t *testing.T) {
	if os.Getenv("YAMA_WEB_TEST_CHILD") == "1" {
		main()
		return
	}
	// Run main in a child so a library writing to the process's stderr
	// cannot bypass this check by ignoring the configured destination.
	t.Chdir(t.TempDir())
	deadline := time.Now().Add(10 * time.Second)
	ctx, cancel := context.WithDeadline(t.Context(), deadline)
	defer cancel()
	desc, err := source.New("fixture.pg", 5432, "db")
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(desc)
	if err != nil {
		t.Fatal(err)
	}
	closed := make(chan error, 1)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			defer conn.Close()
			conn.SetDeadline(deadline)
			_, err = fmt.Fprintf(conn, "HTTP/1.1 200 OK\r\nContent-Length: %d\r\n\r\n%sPRIVATE", len(body), body)
		}
		if err == nil {
			// Wait for the transport to handle the unsolicited bytes and
			// close its idle connection before checking the logs.
			_, err = conn.Read(make([]byte, 1))
		}
		closed <- err
	}))
	defer upstream.Close()
	writeFile(t, "webui.yaml", fmt.Sprintf("ui: {name: ops, listen: '127.0.0.1:0'}\n"+
		"agents: {east: {host: 127.0.0.1, port: %d}}\n"+
		"log: {output: file, dir: ., format: json}", upstream.Listener.Addr().(*net.TCPAddr).Port))
	writeFile(t, "graphs.yaml", "graphs: []")
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDashboardClientDiagnostics$")
	cmd.Env = append(os.Environ(), "YAMA_WEB_TEST_CHILD=1", "YAMA_WEB_LOG_LEVEL=debug")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		cmd.Wait()
		if stderr.Len() != 0 {
			t.Errorf("file-only dashboard wrote %d bytes to process stderr (private=%t)", stderr.Len(), strings.Contains(stderr.String(), "PRIVATE"))
		}
	}()
	var address, file string
	for address == "" {
		if ctx.Err() != nil {
			t.Fatal("dashboard did not announce readiness")
		}
		time.Sleep(10 * time.Millisecond)
		files, err := filepath.Glob("yama-web-ops-*.log")
		if err != nil || len(files) != 1 {
			continue
		}
		file = files[0]
		for line := range strings.Lines(readFile(t, file)) {
			var rec struct{ Event, Address string }
			if json.Unmarshal([]byte(line), &rec) == nil && rec.Event == "ready" {
				address = rec.Address
			}
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+address+"/agents/east/status", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var status struct{ Status string }
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil || status.Status != "UP" {
		t.Fatalf("valid source response should still succeed: %v %+v", err, status)
	}
	if err := <-closed; err != io.EOF {
		t.Fatalf("expected client to close connection: %v", err)
	}
	if got := readFile(t, file); strings.Contains(got, "PRIVATE") || !strings.Contains(got, `"event":"agent_request"`) {
		t.Fatal("expected safe debug diagnostics in the managed log")
	}
}

func TestDashboardExamples(t *testing.T) {
	t.Setenv("YAMA_LOG_LEVEL", "")
	t.Setenv("YAMA_WEB_LOG_LEVEL", "")
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir("../..")
	cfg, err := webconfig.LoadSystem("configs/webui.yaml.example")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.UI.Listen != ":19269" || cfg.HTTPS != nil {
		t.Errorf("unexpected dashboard transport or listener %q", cfg.UI.Listen)
	}
	agent, err := config.LoadAgent("configs/config.yaml.example")
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Agents["local"]; len(cfg.Agents) != 1 || got.Host != "localhost" || got.Port != 19260 || agent.API.Listen != ":19260" {
		t.Error("expected one local agent at localhost:19260 matching API listener :19260")
	}
	if got, want := cfg.InstanceName(), host+":19269"; cfg.UI.Name != "" || got != want {
		t.Errorf("ui.name = %q, instance = %q, want empty name and instance %q", cfg.UI.Name, got, want)
	}
	log := cfg.Log
	if log.Level != "info" || log.Output != "file" || log.Dir != "./logs" || log.Format != "text" {
		t.Errorf("log level=%q output=%q dir=%q format=%q, want level=info output=file dir=./logs format=text",
			log.Level, log.Output, webconfig.DiagnosticPath(log.Dir), log.Format)
	}
	wantRotation := config.LogRotationConfig{
		Enabled: true, Interval: 24 * time.Hour, MaxSize: 100_000_000,
		Retention: 7 * 24 * time.Hour, MaxTotalSize: 1_000_000_000, Compress: true,
	}
	if log.Rotation != wantRotation {
		t.Errorf("log.rotation = %+v, want %+v", log.Rotation, wantRotation)
	}
	wantFile := "yama-web-" + host + "-19269-2026-12-15-1.log"
	if log.FileMask == nil {
		t.Fatalf("log.file_mask is nil, want a mask rendering %q", wantFile)
	}
	if got := log.FileMask.Render(logname.Key{Date: "2026-12-15", Seq: 1}); got != wantFile {
		t.Errorf("rendered log filename = %q, want %q", got, wantFile)
	}
}
