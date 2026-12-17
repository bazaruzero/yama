package postgres

import (
	"context"
	"errors"
	"net"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestSessionSetupOncePerPhysicalConnection(t *testing.T) {
	const set = "SELECT pg_catalog.set_config($1, $2, false)"
	const lookup = `SELECT 1 FROM pg_catalog.pg_settings WHERE pg_catalog.lower(name COLLATE pg_catalog."C") OPERATOR(pg_catalog.=) $1`
	type call struct {
		session int
		sql     string
		params  []string
	}
	var mu sync.Mutex
	var got []call
	record := func(c call) {
		mu.Lock()
		defer mu.Unlock()
		got = append(got, c)
	}
	s := loginPeer{
		setup: func(n int, sql string, params []string) string {
			record(call{n, sql, params})
			return ""
		},
		ping: func(net.Conn) { record(call{sql: "ping"}) },
		query: func() string {
			record(call{sql: "metric"})
			return "42501" // A statement error leaves the session usable.
		},
	}
	cfg := s.listen(t, 2)
	cfg.SessionParams = []config.SessionParam{
		{Name: "search_path", Value: `"team's data", public, pg_catalog`},
		{Name: "max_parallel_workers_per_gather", Value: "0"},
		{Name: "default_transaction_read_only", Value: "on"},
		{Name: "Extension.Item", Value: "  'quoted'  "},
	}
	p, err := Open(t.Context(), cfg, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	metric := func() {
		t.Helper()
		if _, err := p.QueryValue(t.Context(), "select 1"); Diagnose(err).SQLState != "42501" {
			t.Errorf("metric did not reach an initialized session: %v", err)
		}
		checkPoolHealthy(t, p)
	}
	metric()
	metric()
	first, err := p.pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	func() {
		defer first.Release()
		metric() // expansion
	}()
	p.pool.Reset()
	metric() // replacement

	var want []call
	for n := 1; n <= 3; n++ {
		want = append(want,
			call{n, set, []string{"search_path", `"team's data", public, pg_catalog`}},
			call{n, set, []string{"max_parallel_workers_per_gather", "0"}},
			call{n, set, []string{"default_transaction_read_only", "on"}},
			call{n, lookup, []string{"extension.item"}},
			call{n, set, []string{"Extension.Item", "  'quoted'  "}},
		)
		if n == 1 {
			want = append(want, call{sql: "ping"}, call{sql: "metric"})
		}
		want = append(want, call{sql: "metric"})
	}
	mu.Lock()
	defer mu.Unlock()
	if s.starts.Load() != 3 || !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected session setup, logins=%d calls=%+v", s.starts.Load(), got)
	}
}

func TestSessionSetupFailure(t *testing.T) {
	for _, tc := range []struct {
		name, reply, sqlstate string
		status                int
		rejectionCause        string
	}{
		{"NoSuch.Setting", "missing", "", 78, "PostgreSQL session parameter is not registered"},
		{"maxx_parallel_workers_per_gather", "42704", "42704", 78, "unknown PostgreSQL session parameter"},
		{"work_mem", "22023", "22023", 78, "invalid PostgreSQL session parameter value"},
		{"max_connections", "55P02", "55P02", 78, "PostgreSQL parameter cannot be changed in this session"},
		{"log_statement", "42501", "42501", 78, "insufficient privilege to set PostgreSQL session parameter"},
		{"Extension.Denied", "42501", "42501", 78, "insufficient privilege to set PostgreSQL session parameter"},
		{"jit", "57014", "57014", 0, ""},
		{"jit", "53300", "53300", 0, ""},
		{"jit", "57P01", "57P01", 0, ""},
		{"jit", "08006", "08006", 0, ""},
		{"Extension.Item", "drop", "", 0, ""},
	} {
		t.Run(tc.name+"/"+tc.reply, func(t *testing.T) {
			var calls atomic.Int32
			s := loginPeer{setup: func(int, string, []string) string {
				if calls.Add(1) == 1 {
					return ""
				}
				return tc.reply
			}}
			cfg := s.listen(t, 2)
			cfg.ConfigFile = "local.yaml"
			cfg.SessionParams = []config.SessionParam{
				{Name: "lock_timeout", Value: "2s"},
				{Name: tc.name, Value: "secret setting"},
				{Name: "search_path", Value: "public"},
			}
			p, err := Open(t.Context(), cfg, time.Second)
			if p != nil {
				p.Close()
				t.Fatal("admitted a session with failed setup")
			}
			d := Diagnose(err)
			if _, ok := errors.AsType[*pgconn.ConnectError](err); !ok || LoginStatus(err) != tc.status || d.SQLState != tc.sqlstate ||
				strings.Contains(err.Error(), "secret") || strings.Contains(d.Cause, "secret") || s.starts.Load() != 1 || calls.Load() != 2 {
				t.Errorf("status=%d diagnostic=%+v starts=%d setup calls=%d", LoginStatus(err), d, s.starts.Load(), calls.Load())
			}
			if tc.status == 78 && (!d.Connection || d.ConfigFile != "local.yaml" || d.Field != "postgres.session_params."+tc.name) {
				t.Errorf("missing rejected parameter context: %+v", d)
			}
			if tc.status == 78 && d.Cause != tc.rejectionCause {
				t.Errorf("cause = %q, want %q", d.Cause, tc.rejectionCause)
			}
		})
	}
}

func TestSessionSetupUsesRemainingConnectBudget(t *testing.T) {
	// Force an expansion so Open's outer deadline cannot mask an extra
	// setup budget. Each step fits individually, but their sum does not.
	delay := func(n int) string {
		if n > 1 {
			time.Sleep(200 * time.Millisecond)
		}
		return ""
	}
	s := loginPeer{
		startup: delay,
		setup:   func(n int, _ string, _ []string) string { return delay(n) },
	}
	cfg := s.listen(t, 2)
	cfg.SessionParams = []config.SessionParam{{Name: "jit", Value: "off"}}
	p, err := Open(t.Context(), cfg, 300*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	first, err := p.pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer first.Release()
	job, stop := context.WithTimeout(t.Context(), 2*time.Second)
	defer stop()
	_, err = p.QueryValue(job, "select 1")
	if d := Diagnose(err); !d.Timeout || job.Err() != nil || s.starts.Load() != 2 {
		t.Errorf("setup did not respect connection budget: %+v, job error=%v starts=%d", d, job.Err(), s.starts.Load())
	}
	checkPoolFailure(t, p, 0, "")
}

func TestSessionLateRejectionStopsWaitingLogins(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	reject := make(chan struct{})
	s := loginPeer{setup: func(n int, _ string, _ []string) string {
		if n == 1 {
			return ""
		}
		select {
		case <-reject:
		case <-ctx.Done():
		}
		return "42501"
	}}
	cfg := s.listen(t, 4)
	cfg.SessionParams = []config.SessionParam{{Name: "log_statement", Value: "secret"}}
	p, err := Open(ctx, cfg, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	first, err := p.pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Release()
	job, stop := context.WithTimeout(ctx, 100*time.Millisecond)
	defer stop()
	if _, err := p.QueryValue(job, "select 1"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected job to time out during setup: %v", err)
	}
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() { _, _ = p.QueryValue(ctx, "select 1") })
	}
	for p.pool.Stat().ConstructingConns() != 3 && ctx.Err() == nil {
		time.Sleep(time.Millisecond)
	}
	close(reject)
	wg.Wait()
	checkPoolFailure(t, p, 78, "42501")
	_, err = p.QueryValue(ctx, "select 1")
	if ctx.Err() != nil || s.starts.Load() != 2 || Diagnose(err).SQLState != "42501" {
		t.Errorf("expected one late denial and no further logins: %+v, starts=%d", Diagnose(err), s.starts.Load())
	}
}
