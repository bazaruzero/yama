package collect

import (
	"bytes"
	"context"
	"math"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/postgres"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgproto3"
)

func TestSessionUnregisteredParameterLog(t *testing.T) {
	// A successful lookup with no rows has no PostgreSQL error or SQLSTATE.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(2 * time.Second))
		b := pgproto3.NewBackend(conn, conn)
		if _, err := b.ReceiveStartupMessage(); err != nil {
			return
		}
		b.Send(&pgproto3.AuthenticationOk{})
		b.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
		if b.Flush() != nil {
			return
		}
		for {
			msg, err := b.Receive()
			if err != nil {
				return
			}
			if _, ok := msg.(*pgproto3.Sync); ok {
				break
			}
		}
		b.Send(&pgproto3.ParseComplete{})
		b.Send(&pgproto3.BindComplete{})
		b.Send(&pgproto3.RowDescription{Fields: []pgproto3.FieldDescription{{Name: []byte("?column?"), DataTypeOID: 23, DataTypeSize: 4}}})
		b.Send(&pgproto3.CommandComplete{CommandTag: []byte("SELECT 0")})
		b.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
		b.Flush()
	}()
	cfg := config.PostgresConfig{
		Host: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port, SSLMode: "disable",
		User: "secret_role", Database: "metrics", ConfigFile: "test source.yaml",
		SessionParams: []config.SessionParam{{Name: "My_Ext.Typo", Value: "secret_value"}},
	}
	p, err := postgres.Open(t.Context(), cfg, time.Second)
	if p != nil {
		p.Close()
		t.Fatal("unexpected success")
	}
	var buf bytes.Buffer
	events, _ := logging.New(config.LogConfig{Level: "error", Format: "json"}, "test", &buf)
	if status := LogTerminalLogin(events, "startup_failed", err, time.Second); status != 78 || strings.Contains(buf.String(), "secret") {
		t.Fatalf("status=%d events=%s", status, &buf)
	}
	checkRecords(t, records(t, &buf), record{
		"level": "ERROR", "component": "postgres", "event": "startup_failed", "sqlstate": nil,
		"config_file": "test source.yaml", "field": "postgres.session_params.My_Ext.Typo", "retryable": false,
		"exit_status": 78.0, "cause": "PostgreSQL session parameter is not registered",
	})
}

func TestConcurrentJobsShareSourceErrorAtDebug(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metrics.yaml")
	if err := os.WriteFile(path, []byte(`metrics:
  - {name: a, type: gauge, query: SELECT secret}
  - {name: b, type: gauge, query: {file: example.sql}, query_timeout: 500ms}
`), 0600); err != nil {
		t.Fatal(err)
	}
	metrics, err := config.LoadMetrics(path)
	if err != nil {
		t.Fatal(err)
	}
	metrics.Metrics[1].Query = "SELECT secret FROM file"
	synctest.Test(t, func(t *testing.T) {
		loss := &pgconn.PgError{Code: "57P01", Message: "secret server response"}
		q := &fakeQuerier{sleep: 3 * time.Millisecond, err: loss}
		r, buf := testReporter(config.LogConfig{Level: "debug", Stats: config.LogStatsConfig{Enabled: true}})
		r.sourceErr = func() error { return loss }
		s := NewScheduler(NewCollector(q, timedStore{}, time.Second), metrics.Metrics, time.Minute, 2, r.events)
		tel := NewTelemetry(time.Now())
		s.SetTelemetry(tel)
		r.telemetry = tel
		tel.connected(nil)
		failed := make(chan struct{})
		// Deliver the pool notification after both in-flight jobs finish.
		time.AfterFunc(5*time.Millisecond, func() { close(failed) })
		s.runPeriod(t.Context(), metrics.Metrics, r, failed)
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"suspended": 2, "failed": 0, "connected": 0})
		r.connectionLost(loss, 5*time.Second, 2*time.Second)
		r.report(true)
		if strings.Contains(buf.String(), "secret") || strings.Count(buf.String(), "57P01") != 1 || strings.Count(buf.String(), `"level":"ERROR"`) != 1 {
			t.Fatal(buf.String())
		}
		jobs := map[any]record{}
		var rest []record
		for _, rec := range records(t, buf) {
			switch rec["event"] {
			case "collection_interrupted":
				jobs[rec["metric"]] = rec
			case "cycle_started":
			default:
				rest = append(rest, rec)
			}
		}
		checkRecords(t, rest, record{"event": "connection_lost", "sqlstate": "57P01", "affected_metrics": 2.0},
			record{"event": "stats", "failed": 2.0, "final": true})
		if len(jobs) != 2 || q.maxConcurrent() != 2 {
			t.Fatalf("missing per-job debug details for concurrent failures: %v", jobs)
		}
		checkRecords(t, []record{jobs["a"], jobs["b"]},
			record{"component": "collector", "level": "DEBUG", "query_ms": 3.0, "collection_ms": 3.0, "query_timeout_ms": 1000.0, "query_source": "inline"},
			record{"component": "collector", "level": "DEBUG", "query_ms": 3.0, "collection_ms": 3.0, "query_timeout_ms": 500.0, "query_source": "file", "file": "example.sql"})
	})
}

func TestReconnectDelays(t *testing.T) {
	b := backoff{cfg: config.ReconnectConfig{
		InitialDelay: config.Duration{Duration: 2 * time.Second},
		MaxDelay:     config.Duration{Duration: 30 * time.Second},
	}}
	for range 2 {
		for n, seconds := range []int{2, 4, 8, 16, 30, 30} {
			if got := b.next(); got != time.Duration(seconds)*time.Second {
				t.Errorf("retry %d = %v, want %ds", n+1, got, seconds)
			}
		}
		b.reset()
	}
	b.cfg.InitialDelay.Duration = math.MaxInt64/2 + 1
	b.cfg.MaxDelay.Duration = math.MaxInt64
	for _, want := range []time.Duration{math.MaxInt64/2 + 1, math.MaxInt64, math.MaxInt64} {
		if got := b.next(); got != want {
			t.Errorf("retry delay = %v, want %v", got, want)
		}
	}
}

func TestReconnectJitter(t *testing.T) {
	for _, delay := range []time.Duration{1, 3, time.Second, math.MaxInt64} {
		b := backoff{cfg: config.ReconnectConfig{
			InitialDelay: config.Duration{Duration: delay},
			MaxDelay:     config.Duration{Duration: delay},
			Jitter:       true,
		}}
		var varied bool
		for range 100 {
			got := b.next()
			if got < delay-delay/2 || got > delay {
				t.Fatalf("jitter %v outside half to full %v", got, delay)
			}
			varied = varied || got != delay
		}
		if delay > 1 && !varied {
			t.Errorf("jitter never shortened %v", delay)
		}
	}
}

func TestReconnectReminders(t *testing.T) {
	for _, level := range []string{"error", "info"} {
		t.Run(level, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				r, buf := testReporter(config.LogConfig{Level: level})
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				go r.run(ctx)
				m := metric("one", config.MetricTypeCounter)
				r.observe(m, jobResult{err: &pgconn.PgError{Code: "42501", Message: "secret"}})
				loss := &pgconn.PgError{Code: "57P03", Message: "secret", Detail: "SELECT secret"}
				start := time.Now()
				advanceTo := func(offset time.Duration) {
					time.Sleep(time.Until(start.Add(offset)))
					synctest.Wait()
				}
				read := func() []record {
					t.Helper()
					if strings.Contains(buf.String(), "secret") {
						t.Fatal(buf.String())
					}
					got := records(t, buf)
					for _, rec := range got {
						if _, present := rec["retry_in_ms"]; present && rec["event"] == "connection_unavailable" {
							t.Fatalf("unexpected relative delay in %v", rec)
						}
					}
					return got
				}

				r.connectionLost(loss, 5*time.Second, 29*time.Second)
				advanceTo(29_125_400 * time.Microsecond)
				r.connectionLost(loss, 5*time.Second, 29_874_600*time.Microsecond)
				// The retry scheduled for 59s is still running at the first reminder.
				advanceTo(time.Minute)
				checkRecords(t, read(),
					record{"event": "collection_failed", "sqlstate": "42501", "metric": "one"},
					record{"event": "connection_lost", "component": "postgres", "retryable": true, "retry_in_ms": 29000.0, "affected_metrics": 2.0},
					record{"event": "connection_unavailable", "component": "postgres", "level": "ERROR",
						"cause": "PostgreSQL connection unavailable", "sqlstate": "57P03", "retryable": true,
						"affected_metrics": 2.0, "connect_timeout_ms": 5000.0,
						"repeats": 1.0, "failed_attempts": 2.0, "outage_ms": 60000.0,
						"last_attempt_at": "2000-01-01T00:00:29.125Z", "next_attempt_at": "2000-01-01T00:00:59.000Z"})

				// The new cause starts a fresh minute without resetting the outage.
				advanceTo(64 * time.Second)
				r.connectionLost(context.DeadlineExceeded, 5*time.Second, 27*time.Second)
				advanceTo(96 * time.Second)
				r.connectionLost(context.DeadlineExceeded, 5*time.Second, 30*time.Second)
				advanceTo(124 * time.Second)
				checkRecords(t, read(),
					record{"event": "connection_lost", "retry_in_ms": 27000.0, "connect_timeout_ms": 5000.0, "query_timeout_ms": nil},
					record{"event": "connection_unavailable", "cause": "PostgreSQL connection timeout", "sqlstate": nil,
						"connect_timeout_ms": 5000.0, "query_timeout_ms": nil,
						"repeats": 1.0, "failed_attempts": 4.0, "outage_ms": 124000.0,
						"last_attempt_at": "2000-01-01T00:01:36.000Z", "next_attempt_at": "2000-01-01T00:02:06.000Z"})

				advanceTo(131 * time.Second)
				r.connectionLost(context.DeadlineExceeded, 5*time.Second, 26*time.Second)
				advanceTo(162 * time.Second)
				r.connectionLost(context.DeadlineExceeded, 5*time.Second, 25_375*time.Millisecond)
				advanceTo(184 * time.Second)
				checkRecords(t, read(),
					record{"event": "connection_unavailable",
						"repeats": 2.0, "failed_attempts": 6.0, "outage_ms": 184000.0,
						"last_attempt_at": "2000-01-01T00:02:42.000Z", "next_attempt_at": "2000-01-01T00:03:07.375Z"})

				advanceTo(188 * time.Second)
				r.connectionRestored()
				r.observe(m, jobResult{})
				if level == "error" {
					checkRecords(t, read())
				} else {
					checkRecords(t, read(),
						record{"event": "connection_restored", "failed_attempts": 6.0, "outage_ms": 188000.0, "affected_metrics": 2.0},
						record{"event": "collection_recovered", "metric": "one", "failed_attempts": 1.0})
				}

				r.connectionLost(loss, 5*time.Second, 30*time.Second)
				advanceTo(219 * time.Second)
				r.connectionLost(loss, 5*time.Second, 30*time.Second)
				advanceTo(248 * time.Second)
				checkRecords(t, read(), record{"event": "connection_lost", "retry_in_ms": 30000.0},
					record{"event": "connection_unavailable", "repeats": 1.0, "failed_attempts": 2.0, "outage_ms": 60000.0,
						"last_attempt_at": "2000-01-01T00:03:39.000Z", "next_attempt_at": "2000-01-01T00:04:09.000Z"})
			})
		})
	}
}

func TestReconnectAttemptLogging(t *testing.T) {
	for _, level := range []string{"info", "error", "debug"} {
		t.Run(level, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var buf bytes.Buffer
				cfg := config.LogConfig{Level: level, Format: "text"}
				events, stats := logging.New(cfg, "test", &buf)
				r := newReporter(cfg, events, stats, 2)
				loss := &pgconn.PgError{Code: "57P03", Message: "secret"}
				r.connectionLost(loss, 5*time.Second, 30*time.Second)
				time.Sleep(30_250 * time.Millisecond)
				r.connectionLost(loss, 5*time.Second, 30*time.Second)
				time.Sleep(29_750 * time.Millisecond)
				r.reminders()
				lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
				if strings.Contains(buf.String(), "secret") || len(lines) != 2 ||
					!strings.Contains(lines[0], "event=connection_lost") || !strings.Contains(lines[0], "retry_in_ms=30000") {
					t.Fatal(buf.String())
				}
				if level == "debug" {
					if !strings.Contains(lines[1], "event=connection_lost") || !strings.Contains(lines[1], "retry_in_ms=30000") {
						t.Fatal(buf.String())
					}
					return
				}
				if strings.Contains(lines[1], "retry_in_ms") {
					t.Fatalf("unexpected relative delay in %s", lines[1])
				}
				for _, field := range []string{"event=connection_unavailable", "repeats=1", "failed_attempts=2", "outage_ms=60000",
					"last_attempt_at=2000-01-01T00:00:30.250Z", "next_attempt_at=2000-01-01T00:01:00.250Z"} {
					if !strings.Contains(lines[1], field) {
						t.Fatalf("want %s in %s", field, lines[1])
					}
				}
			})
		})
	}
}

func TestReconnectReminderWithoutSchedule(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r, buf := testReporter(config.LogConfig{Level: "info"})
		m := metric("one", config.MetricTypeCounter)
		for range 2 {
			r.observe(m, jobResult{err: &pgconn.PgError{Code: "08006"}, queryEnd: time.Now()})
		}
		time.Sleep(time.Minute)
		r.reminders()
		checkRecords(t, records(t, buf), record{"event": "connection_lost"},
			record{"event": "connection_unavailable", "repeats": 1.0, "failed_attempts": 2.0, "outage_ms": 60000.0,
				"last_attempt_at": nil, "next_attempt_at": nil, "retry_in_ms": nil})
	})
}

type slowLossLog struct{ bytes.Buffer }

func (w *slowLossLog) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte("connection_lost")) {
		time.Sleep(750 * time.Millisecond)
	}
	return w.Buffer.Write(p)
}

func TestReconnectDeadlineIncludesLoggingTime(t *testing.T) {
	for _, tc := range []struct {
		level   string
		initial time.Duration
		jitter  bool
	}{
		{"debug", 2 * time.Second, true},        // The 750 ms write fits inside any sampled wait.
		{"info", 500 * time.Millisecond, false}, // The write outlasts the wait.
	} {
		t.Run(tc.level, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var buf slowLossLog
				logCfg := config.LogConfig{Level: tc.level, Format: "json"}
				events, stats := logging.New(logCfg, "test", &buf)
				s := NewScheduler(nil, nil, time.Minute, 1, events)
				s.ConfigureLogging(logCfg, stats)
				// Invalid SSL mode stops the first retry locally, before any network I/O.
				cfg := config.PostgresConfig{Host: "127.0.0.1", Port: 5432, SSLMode: "invalid",
					ConnectTimeout: config.Duration{Duration: 5 * time.Second},
					Reconnect:      config.ReconnectConfig{InitialDelay: config.Duration{Duration: tc.initial}, Jitter: tc.jitter}}
				start := time.Now()
				tel := NewTelemetry(start)
				s.SetTelemetry(tel)
				if status := s.RunManaged(t.Context(), cfg, nil, context.DeadlineExceeded); status != 78 {
					t.Fatalf("status = %d, want 78", status)
				}
				checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"retries": 1, "connected": 0})
				got := records(t, &buf.Buffer)
				checkRecords(t, got, record{"event": "connection_lost"}, record{"event": "reconnecting"}, record{"event": "connection_failed"})
				delay, ok := got[0]["retry_in_ms"].(float64)
				if !ok || tc.jitter && (delay < 1000 || delay > 2000) || !tc.jitter && delay != 500 {
					t.Fatalf("invalid planned delay: %v", got[0])
				}
				elapsed := max(delay, 750)
				if math.Abs(float64(time.Since(start))/float64(time.Millisecond)-elapsed) > 0.001 {
					t.Fatalf("retry after %v, want %v ms", time.Since(start), elapsed)
				}
				checkRecords(t, got[1:2], record{"level": "INFO", "component": "postgres", "retry_attempt": 1.0,
					"planned_delay_ms": delay, "actual_delay_ms": elapsed, "retry_in_ms": nil})
			})
		})
	}
}
