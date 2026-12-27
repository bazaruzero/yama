package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/source"
	"github.com/jackc/pgx/v5/pgproto3"
)

// Replies can be held or refused at login and during ordinary statements.
// Count physical startup messages separately from cancellation requests.
type servicePeer struct {
	login           func(int) string
	session         func(*pgproto3.Backend, string)
	password        func(string)
	param           string
	setup           func(int) string
	query           func(int) string
	cancel          func()
	logins, queries atomic.Int32
}

func (p *servicePeer) configure(t *testing.T, level, format, delay, interval string) int {
	t.Helper()
	dir, err := os.MkdirTemp(t.TempDir(), "agent-")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	t.Setenv("YAMA_LOG_LEVEL", "")
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			wg.Go(func() {
				defer conn.Close()
				conn.SetDeadline(time.Now().Add(5 * time.Second))
				p.serve(conn)
			})
		}
	})
	t.Cleanup(func() { listener.Close(); wg.Wait() })
	port := listener.Addr().(*net.TCPAddr).Port
	var settings, policy string
	if p.param != "" {
		settings = "  session_params: {" + p.param + ": secret_setting}\n"
		// Keep login error counts independent of platform allocation support.
		policy = "housekeeping: {retention_max_size: 0}\n"
	}
	writeFile(t, "config.yaml", fmt.Sprintf(`agent: {name: monitor}
postgres:
  host: 127.0.0.1
  port: %d
  user: secret_role
  password: secret_password
  sslmode: disable
  max_db_connections: 2
%s  connect_timeout: 3s
  reconnect: {initial_delay: %s, max_delay: 1h, jitter: false}
collector: {interval: %s, query_timeout: 150ms}
api: {listen: "127.0.0.1:0"}
log: {level: %s, format: %s, stats: {report_interval: 20ms}}
`, port, settings, delay, interval, level, format)+policy)
	writeFile(t, "metrics.yaml", "metrics: [{name: active, type: gauge, query: SELECT secret_value}]\n")
	return port
}

func (p *servicePeer) serve(conn net.Conn) {
	b := pgproto3.NewBackend(conn, conn)
	start, err := b.ReceiveStartupMessage()
	if _, ok := start.(*pgproto3.CancelRequest); ok && p.cancel != nil {
		p.cancel()
		return
	}
	if _, ok := start.(*pgproto3.StartupMessage); err != nil || !ok {
		return
	}
	n := int(p.logins.Add(1))
	if p.session != nil {
		p.session(b, start.(*pgproto3.StartupMessage).Parameters["database"])
		return
	}
	if p.password != nil {
		b.Send(&pgproto3.AuthenticationCleartextPassword{})
		if b.Flush() != nil {
			return
		}
		msg, err := b.Receive()
		reply, ok := msg.(*pgproto3.PasswordMessage)
		if err != nil || !ok {
			return
		}
		p.password(reply.Password)
	}
	if p.login != nil {
		if code := p.login(n); code != "" {
			b.Send(&pgproto3.ErrorResponse{Severity: "FATAL", Code: code, Message: "secret server text"})
			b.Flush()
			return
		}
	}
	b.Send(&pgproto3.AuthenticationOk{})
	b.Send(&pgproto3.BackendKeyData{ProcessID: uint32(n), SecretKey: []byte{1, 2, 3, 4}})
	b.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
	if b.Flush() != nil {
		return
	}
	var setup bool
	for {
		msg, err := b.Receive()
		if err != nil {
			return
		}
		switch m := msg.(type) {
		case *pgproto3.Query: // startup ping
			b.Send(&pgproto3.EmptyQueryResponse{})
		case *pgproto3.Parse:
			b.Send(&pgproto3.ParseComplete{})
			continue
		case *pgproto3.Describe:
			if setup {
				b.Send(&pgproto3.RowDescription{Fields: []pgproto3.FieldDescription{{Name: []byte("set_config"), DataTypeOID: 25, DataTypeSize: -1}}})
				continue
			}
			if m.ObjectType == 'S' {
				b.Send(&pgproto3.ParameterDescription{})
			}
			b.Send(&pgproto3.RowDescription{Fields: []pgproto3.FieldDescription{{Name: []byte("value"), DataTypeOID: 23, DataTypeSize: 4}}})
			continue
		case *pgproto3.Bind:
			setup = p.setup != nil && len(m.Parameters) > 0
			b.Send(&pgproto3.BindComplete{})
			continue
		case *pgproto3.Execute:
			if setup {
				if code := p.setup(n); code != "" {
					b.Send(&pgproto3.ErrorResponse{Severity: "ERROR", Code: code, Message: "secret setup error", Detail: "SELECT secret"})
				} else {
					b.Send(&pgproto3.DataRow{Values: [][]byte{[]byte("secret_setting")}})
					b.Send(&pgproto3.CommandComplete{CommandTag: []byte("SELECT 1")})
				}
				continue
			}
			n := int(p.queries.Add(1))
			if p.query != nil {
				if code := p.query(n); code != "" {
					b.Send(&pgproto3.ErrorResponse{Severity: "ERROR", Code: code, Message: "secret query text"})
					continue
				}
			}
			b.Send(&pgproto3.DataRow{Values: [][]byte{{0, 1, 2, 3}}})
			b.Send(&pgproto3.CommandComplete{CommandTag: []byte("SELECT 1")})
			continue
		case *pgproto3.Close:
			b.Send(&pgproto3.CloseComplete{})
			continue
		case *pgproto3.Terminate:
			return
		case *pgproto3.Sync:
			setup = false
		default:
			continue
		}
		b.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
		if b.Flush() != nil {
			return
		}
	}
}

func logField(format string) func(string, any) string {
	return func(key string, value any) string {
		if format == "json" {
			b, _ := json.Marshal(value)
			return fmt.Sprintf("%q:%s", key, b)
		}
		return fmt.Sprintf("%s=%v", key, value)
	}
}

func TestSessionSetupRejectionLog(t *testing.T) {
	for _, tc := range []struct {
		event, name, code, cause string
		attempt                  int32
	}{
		{"startup_failed", "maxx_parallel_workers_per_gather", "42704", "unknown PostgreSQL session parameter", 1},
		{"connection_failed", "Log_Statement", "42501", "insufficient privilege to set PostgreSQL session parameter", 2},
	} {
		for _, level := range []string{"error", "info", "debug"} {
			for _, format := range []string{"text", "json"} {
				t.Run(tc.event+"/"+level+"/"+format, func(t *testing.T) {
					peer := servicePeer{param: tc.name, setup: func(n int) string {
						if n < int(tc.attempt) {
							return "57P03"
						}
						return tc.code
					}}
					peer.configure(t, level, format, "5ms", "1h")
					var buf bytes.Buffer
					ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
					defer cancel()
					status := runAgent(ctx, &buf)
					got := buf.String()
					field := logField(format)
					if status != 78 || peer.logins.Load() != tc.attempt || peer.queries.Load() != 0 ||
						strings.Contains(got, "secret") || strings.Contains(got, "SELECT") || strings.Contains(got, "password") ||
						strings.Count(got, field("event", tc.event)) != 1 || strings.Count(got, field("level", "ERROR")) != int(tc.attempt) ||
						strings.Contains(got, field("event", "connection_restored")) || strings.Contains(got, field("failed", 1)) ||
						(tc.attempt == 1 && strings.Contains(got, field("event", "listening"))) {
						t.Fatalf("status=%d logins=%d metrics=%d events=%s", status, peer.logins.Load(), peer.queries.Load(), got)
					}
					for line := range strings.SplitSeq(got, "\n") {
						if !strings.Contains(line, field("event", tc.event)) {
							continue
						}
						for _, want := range []string{
							field("level", "ERROR"), field("component", "postgres"), field("config_file", "config.yaml"),
							field("field", "postgres.session_params."+tc.name), field("sqlstate", tc.code),
							field("retryable", false), field("exit_status", 78), tc.cause,
						} {
							if !strings.Contains(line, want) {
								t.Errorf("missing %q in %s", want, line)
							}
						}
					}
				})
			}
		}
	}
}

func TestSessionSetupRecovery(t *testing.T) {
	peer := servicePeer{param: "work_mem", setup: func(n int) string {
		if n <= 2 {
			return "57014"
		}
		return ""
	}}
	peer.configure(t, "debug", "text", "5ms", "1h")
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	sink := &eventSink{trigger: "collection_completed", onEvent: cancel}
	status := runAgent(ctx, sink)
	got := sink.String()
	if status != 0 || peer.logins.Load() != 3 || peer.queries.Load() != 1 || strings.Contains(got, "secret") ||
		strings.Count(got, "event=connection_lost ") != 2 || strings.Count(got, "sqlstate=57014") != 2 ||
		strings.Count(got, "event=connection_restored ") != 1 || !strings.Contains(got, "failed_attempts=2") ||
		strings.Count(got, "event=collection_completed ") != 1 || strings.Count(got, "success=1 ") != 1 ||
		strings.Contains(got, "failed=1") || strings.Contains(got, "timeouts=1") {
		t.Fatalf("status=%d logins=%d metrics=%d events=%s", status, peer.logins.Load(), peer.queries.Load(), got)
	}
}

func TestLoginFailureAtStartup(t *testing.T) {
	for _, tc := range []struct {
		code   string
		status int
		hints  []string
	}{
		{"28000", 77, []string{"authorization", "role", "pg_hba.conf"}},
		{"42501", 77, []string{"authorization", "role"}},
		{"3D000", 78, []string{"database"}},
		{"XX000", 78, []string{"PostgreSQL"}},
	} {
		t.Run(tc.code, func(t *testing.T) {
			peer := servicePeer{login: func(int) string { return tc.code }}
			peer.configure(t, "error", "json", "20ms", "1h")
			var buf bytes.Buffer
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			status := runAgent(ctx, &buf)
			var event map[string]any
			if status != tc.status || peer.logins.Load() != 1 || strings.Contains(buf.String(), "secret") ||
				json.Unmarshal(buf.Bytes(), &event) != nil || event["event"] != "startup_failed" || event["component"] != "postgres" ||
				event["program"] != "yama" || event["sqlstate"] != tc.code || event["exit_status"] != float64(tc.status) || event["retryable"] != false {
				t.Fatalf("status=%d logins=%d output=%s", status, peer.logins.Load(), &buf)
			}
			for _, hint := range tc.hints {
				if !strings.Contains(buf.String(), hint) {
					t.Errorf("missing %q in %s", hint, &buf)
				}
			}
		})
	}
}

func TestReconnectDecisions(t *testing.T) {
	for _, level := range []string{"error", "info", "debug"} {
		for _, format := range []string{"text", "json"} {
			t.Run(level+"/"+format, func(t *testing.T) {
				peer := servicePeer{
					login: func(n int) string {
						switch n {
						case 1, 2:
							return "57P03"
						case 3:
							return "53300"
						case 4:
							return ""
						default:
							return "28P01"
						}
					},
					query: func(int) string { return "57P01" },
				}
				peer.configure(t, level, format, "30ms", "1h")
				var buf bytes.Buffer
				ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
				defer cancel()
				status := runAgent(ctx, &buf)
				got := buf.String()
				if status != 77 || peer.logins.Load() != 5 || peer.queries.Load() != 1 || strings.Contains(got, "secret") || strings.Contains(got, "SELECT") {
					t.Fatalf("status=%d logins=%d queries=%d events=%s", status, peer.logins.Load(), peer.queries.Load(), got)
				}
				field := logField(format)
				count := func(key string, value any, want int) {
					t.Helper()
					match := field(key, value)
					if n := strings.Count(got, match); n != want {
						t.Errorf("%s count=%d want %d in %s", match, n, want, got)
					}
				}
				firstLosses, recoveries, interrupted := 1, 1, 0
				if level == "debug" {
					firstLosses, interrupted = 2, 1
				}
				retries := []struct{ number, delay int }{{1, 30}, {2, 60}, {3, 120}, {1, 30}}
				if level == "error" {
					recoveries = 0
					retries = nil
				}
				var starts []string
				for line := range strings.SplitSeq(got, "\n") {
					if strings.Contains(line, field("event", "reconnecting")) {
						starts = append(starts, line)
					}
				}
				if len(starts) != len(retries) {
					t.Fatalf("got %d retry events for %d logins, want %d", len(starts), peer.logins.Load(), len(retries))
				}
				for i, want := range retries {
					line := starts[i]
					if !strings.Contains(line, field("level", "INFO")) || !strings.Contains(line, field("component", "postgres")) ||
						!strings.Contains(line, field("retry_attempt", want.number)) || !strings.Contains(line, field("planned_delay_ms", want.delay)) ||
						!strings.Contains(line, "actual_delay_ms") || strings.Contains(line, "retry_in_ms") {
						t.Errorf("want INFO retry %d after %d ms, got %s", want.number, want.delay, line)
					}
				}
				count("event", "connection_lost", firstLosses+2)
				count("event", "connection_restored", recoveries)
				count("sqlstate", "57P03", firstLosses)
				count("sqlstate", "53300", 1)
				count("sqlstate", "57P01", 1)
				count("retry_in_ms", 30, 2)
				count("retry_in_ms", 60, firstLosses-1)
				count("retry_in_ms", 120, 1)
				count("retryable", true, firstLosses+2)
				count("connect_timeout_ms", 3000, firstLosses+3)
				count("failed_attempts", 3, recoveries)
				count("event", "connection_failed", 1)
				count("sqlstate", "28P01", 1)
				count("retryable", false, 1)
				count("exit_status", 77, 1)
				count("event", "collection_failed", 0)
				count("event", "collection_interrupted", interrupted)
				count("final", true, 1)
				count("failed", 1, 1)
				if !strings.Contains(got, "password") || strings.Count(got, "final") < 3 {
					t.Errorf("missing hint or periodic stats: %s", got)
				}
			})
		}
	}
}

func TestRuntimeOutageKeepsHistoryAndResumes(t *testing.T) {
	peer := servicePeer{query: func(n int) string {
		if n == 2 {
			return "57P01"
		}
		return ""
	}}
	port := peer.configure(t, "debug", "text", "40ms", "200ms")
	desc, err := source.New("127.0.0.1", port, "postgres")
	if err != nil {
		t.Fatal(err)
	}
	timeout, stop := context.WithTimeout(t.Context(), 3*time.Second)
	defer stop()
	ctx, cancel := context.WithCancel(timeout)
	defer cancel()
	sink := &eventSink{trigger: "connection_lost"}
	read := false
	sink.onEvent = func() {
		defer func() { sink.trigger = "collection_completed"; sink.onEvent = cancel }()
		_, address, _ := strings.Cut(sink.String(), "address=")
		address, _, _ = strings.Cut(address, "\n")
		client := &http.Client{Timeout: time.Second}
		resp, err := client.Get("http://" + address + "/api/v1/metrics/active/data")
		if err != nil {
			t.Error(err)
			return
		}
		defer resp.Body.Close()
		var data []struct{ Value float64 }
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil || resp.StatusCode != 200 || len(data) != 1 || data[0].Value != 66051 || resp.Header.Get(source.IDHeader) != desc.ID {
			t.Errorf("history: status=%d data=%v source=%s err=%v", resp.StatusCode, data, resp.Header.Get(source.IDHeader), err)
		}
		read = true
	}
	status := runAgent(ctx, sink)
	got := sink.String()
	if status != 0 || timeout.Err() != nil || !read || peer.logins.Load() != 2 || peer.queries.Load() != 3 || strings.Contains(got, "66051") ||
		strings.Count(got, "event=connection_restored ") != 1 || strings.Count(got, "event=collection_completed ") != 2 ||
		strings.Count(got, "final=true") != 1 || strings.Contains(got, "secret") {
		t.Fatalf("status=%d logins=%d queries=%d history=%v logs=%s", status, peer.logins.Load(), peer.queries.Load(), read, got)
	}
}

func TestAccessErrorsDuringStatementsStayLocal(t *testing.T) {
	peer := servicePeer{query: func(n int) string {
		switch n {
		case 1:
			return "42501"
		case 2:
			return "28P01"
		default:
			return ""
		}
	}}
	peer.configure(t, "info", "text", "1h", "160ms")
	timeout, stop := context.WithTimeout(t.Context(), 3*time.Second)
	defer stop()
	ctx, cancel := context.WithCancel(timeout)
	defer cancel()
	sink := &eventSink{trigger: "collection_recovered", onEvent: cancel}
	status := runAgent(ctx, sink)
	got := sink.String()
	if status != 0 || timeout.Err() != nil || peer.logins.Load() != 1 || peer.queries.Load() != 3 ||
		strings.Count(got, "event=collection_failed ") != 2 || !strings.Contains(got, "sqlstate=42501") ||
		!strings.Contains(got, "sqlstate=28P01") || !strings.Contains(got, "failed_attempts=2") ||
		strings.Contains(got, "event=connection_") || strings.Contains(got, "secret") {
		t.Fatalf("status=%d logins=%d queries=%d logs=%s", status, peer.logins.Load(), peer.queries.Load(), got)
	}
}

func TestServiceExpansionDenial(t *testing.T) {
	for _, late := range []bool{false, true} {
		t.Run(fmt.Sprintf("late=%v", late), func(t *testing.T) {
			timeout, stop := context.WithTimeout(t.Context(), 3*time.Second)
			defer stop()
			reject := make(chan struct{})
			canceled := make(chan struct{})
			peer := servicePeer{
				login: func(n int) string {
					if n == 1 {
						return ""
					}
					if late {
						select {
						case <-reject:
						case <-timeout.Done():
						}
					}
					return "28000"
				},
				query: func(int) string {
					// Keep the first connection busy so another login is required.
					select {
					case <-canceled:
					case <-timeout.Done():
					}
					return "57014"
				},
				cancel: sync.OnceFunc(func() { close(canceled) }),
			}
			peer.configure(t, "debug", "text", "1h", "1h")
			writeFile(t, "metrics.yaml", "metrics: [{name: a, type: gauge, query: SELECT 1}, {name: b, type: gauge, query: SELECT 2}]\n")
			sink := &eventSink{trigger: "collection_failed"}
			sink.onEvent = func() {
				if strings.Count(sink.String(), "event=collection_failed ") == 2 {
					close(reject)
				}
			}
			status := runAgent(timeout, sink)
			got := sink.String()
			if status != 77 || timeout.Err() != nil || peer.logins.Load() != 2 || strings.Count(got, "sqlstate=28000") != 1 ||
				strings.Count(got, "event=connection_failed ") != 1 || strings.Contains(got, "event=connection_lost ") ||
				strings.Count(got, "final=true") != 1 || strings.Contains(got, "secret") {
				t.Fatalf("status=%d logins=%d logs=%s", status, peer.logins.Load(), got)
			}
			if late && strings.Count(got, "cause=\"query timeout\"") != 2 {
				t.Errorf("expected two metric timeouts before the rejected login: %s", got)
			}
		})
	}
}

type failOnEvent struct {
	bytes.Buffer
	trigger string
}

func (s *failOnEvent) Write(p []byte) (int, error) {
	n, err := s.Buffer.Write(p)
	if bytes.Contains(p, []byte(s.trigger)) {
		return n, io.ErrClosedPipe
	}
	return n, err
}

func TestReconnectShutdown(t *testing.T) {
	for _, scenario := range []string{"first attempt", "retry attempt", "backoff", "log during backoff", "log on denial"} {
		t.Run(scenario, func(t *testing.T) {
			timeout, stop := context.WithTimeout(t.Context(), 2*time.Second)
			defer stop()
			ctx, cancel := context.WithCancel(timeout)
			defer cancel()
			peer := servicePeer{login: func(n int) string {
				if scenario == "first attempt" || scenario == "retry attempt" && n == 2 {
					cancel()
					<-timeout.Done()
				}
				if scenario == "log on denial" && n == 2 {
					return "28P01"
				}
				return "57P03"
			}}
			delay := "20ms"
			if strings.Contains(scenario, "backoff") {
				delay = "1h"
			}
			peer.configure(t, "info", "text", delay, "1h")
			sink := &eventSink{trigger: "stats", onEvent: cancel}
			var log io.Writer = sink
			want, logins := 0, int32(1)
			if scenario == "first attempt" || scenario == "retry attempt" {
				sink.onEvent = nil
			}
			if scenario == "retry attempt" {
				logins = 2
			}
			if scenario == "log during backoff" {
				log = &failOnEvent{trigger: "event=stats "}
				want = 1
			}
			if scenario == "log on denial" {
				log = &failOnEvent{trigger: "event=connection_failed "}
				want, logins = 77, 2
			}
			status := runAgent(ctx, log)
			got := fmt.Sprint(log)
			if status != want || timeout.Err() != nil || peer.logins.Load() != logins || strings.Contains(got, "secret") || strings.Contains(got, "canceled") || strings.Contains(got, "failed=1") {
				t.Fatalf("status=%d timeout=%v logins=%d logs=%s", status, timeout.Err(), peer.logins.Load(), got)
			}
			if want != 0 && strings.Count(got, "event=logging_failed ") != 1 {
				t.Errorf("missing log failure: %s", got)
			}
			if retries := strings.Count(got, "event=reconnecting "); retries != int(logins)-1 {
				t.Errorf("got %d retry events for %d logins", retries, logins)
			}
		})
	}
}
