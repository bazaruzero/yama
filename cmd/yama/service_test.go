package main

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/store"
	"github.com/jackc/pgx/v5/pgproto3"
)

// The agent pings once. Empty metrics exercise the real scheduler without
// requiring a running PostgreSQL server or a database account.
func pingServer(t *testing.T, reject bool) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(5 * time.Second))
		pg := pgproto3.NewBackend(conn, conn)
		if _, err := pg.ReceiveStartupMessage(); err != nil {
			return
		}
		if reject {
			pg.Send(&pgproto3.ErrorResponse{Severity: "FATAL", Code: "28P01", Message: "private"})
			pg.Flush()
			return
		}
		pg.Send(&pgproto3.AuthenticationOk{})
		pg.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
		if pg.Flush() != nil {
			return
		}
		if _, err := pg.Receive(); err != nil {
			return
		}
		pg.Send(&pgproto3.EmptyQueryResponse{})
		pg.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
		if pg.Flush() != nil {
			return
		}
		pg.Receive() // terminate
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

type eventSink struct {
	bytes.Buffer
	trigger string
	onEvent func()
}

func (s *eventSink) Write(p []byte) (int, error) {
	n, err := s.Buffer.Write(p)
	if s.onEvent != nil && bytes.Contains(p, []byte("event="+s.trigger+" ")) {
		s.onEvent()
	}
	return n, err
}

func TestServiceLifecycle(t *testing.T) {
	t.Setenv("YAMA_LOG_LEVEL", "")
	for _, tc := range []struct {
		name, level, interval, trigger string
		failOutput                     bool
		status                         int
	}{
		{"normal", "info", "1h", "ready", false, 0},
		{"quiet", "error", "20ms", "stats", false, 0},
		{"runtime failure", "info", "20ms", "ready", true, 1},
		{"last write failure", "info", "1h", "stats", true, 1},
		{"listen failure", "info", "1h", "", false, 1},
		{"connection failure", "info", "1h", "", false, 77},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			address := "127.0.0.1:0"
			if tc.name == "listen failure" {
				address = "private"
			}
			writeFile(t, "config.yaml", fmt.Sprintf(`agent: {name: test-agent}
postgres: {host: 127.0.0.1, port: %d, user: private, sslmode: disable}
api: {listen: %q}
housekeeping: {retention_max_size: 0}
log:
  level: %s
  output: both
  dir: .
  stats: {report_interval: %s}
  rotation: {max_size: 1B, compress: false}
`, pingServer(t, tc.name == "connection failure"), address, tc.level, tc.interval))
			writeFile(t, "metrics.yaml", "metrics: []\n")
			timeout, cancelTimeout := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancelTimeout()
			ctx, cancel := context.WithCancel(timeout)
			defer cancel()
			sink := &eventSink{trigger: tc.trigger}
			sink.onEvent = func() {
				if tc.failOutput {
					if err := os.Remove(".yama-test-agent.yama-start"); err != nil {
						t.Error(err)
					}
				} else {
					cancel()
				}
			}
			if tc.name == "last write failure" {
				sink.trigger = "ready"
				breakFile := sink.onEvent
				sink.onEvent = func() {
					sink.trigger = "stats"
					sink.onEvent = breakFile
					cancel()
				}
			}
			status := runAgent(ctx, sink)
			got := sink.String()
			if timeout.Err() != nil || status != tc.status || strings.Contains(got, "private") {
				t.Fatalf("unexpected status=%d timeout=%v logs=%s", status, timeout.Err(), got)
			}
			switch {
			case tc.failOutput:
				if strings.Count(got, "event=logging_failed ") != 1 || !strings.Contains(got, "rotate log") {
					t.Errorf("fatal log error: %s", got)
				}
			case tc.status != 0:
				if !strings.Contains(got, "event=startup_failed ") || strings.Contains(got, "event=ready ") || strings.Contains(got, "event=stats ") {
					t.Errorf("startup failure: %s", got)
				}
				if tc.name == "connection failure" {
					for _, field := range []string{"sqlstate=28P01", "retryable=false", "exit_status=77", "authentication", "password"} {
						if !strings.Contains(got, field) {
							t.Errorf("missing %s: %s", field, got)
						}
					}
				}
			case tc.level == "error":
				if strings.Count(got, "final=true") != 1 || strings.Count(got, "event=stats ") != strings.Count(got, "\n") {
					t.Errorf("quiet: %s", got)
				}
			default:
				for _, event := range []string{"startup", "connected", "listening", "ready", "shutdown_requested", "stats", "shutdown_completed"} {
					if strings.Count(got, "event="+event+" ") != 1 {
						t.Errorf("missing %s: %s", event, got)
					}
				}
				if strings.Count(got, "program=yama ") != 1 || strings.Index(got, "final=true") < 0 || strings.Index(got, "final=true") > strings.Index(got, "event=shutdown_completed") {
					t.Errorf("order: %s", got)
				}
			}
			dir := filepath.Join("data", "yama-test-agent")
			if _, err := os.Stat(filepath.Join(dir, "catalog")); err != nil {
				t.Fatalf("missing store before reopen: %v", err)
			}
			db, err := store.OpenSegments(dir, config.HousekeepingConfig{})
			if err != nil {
				t.Fatalf("storage still held: %v", err)
			}
			db.Close()
		})
	}
}
