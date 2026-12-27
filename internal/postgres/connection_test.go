package postgres

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgproto3"
)

// The peer counts actual StartupMessages separately from TLS probes and
// CancelRequests. A callback can hold a login past the acquiring job's deadline.
type loginPeer struct {
	startup  func(int) string
	database func(int, string)
	terminal string
	version  func(int) string
	setup    func(int, string, []string) string
	query    func() string
	role     func(int) (bool, string)
	ping     func(net.Conn)
	command  func(int, string)
	cancel   func(uint32)
	tls      *tls.Config
	starts   atomic.Int32
	probes   atomic.Int32
}

func (s *loginPeer) listen(t *testing.T, limit int) config.PostgresConfig {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			wg.Go(func() {
				defer c.Close()
				_ = c.SetDeadline(time.Now().Add(5 * time.Second))
				s.handle(c)
			})
		}
	})
	t.Cleanup(func() {
		ln.Close()
		wg.Wait()
	})
	return config.PostgresConfig{
		Host: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port, SSLMode: "disable",
		User: "monitor", Database: "metrics", ApplicationName: "yama test",
		MaxDBConnections: &limit, Reconnect: config.ReconnectConfig{
			InitialDelay: config.Duration{Duration: 2 * time.Second},
			MaxDelay:     config.Duration{Duration: 8 * time.Second},
		},
	}
}

func (s *loginPeer) handle(c net.Conn) {
	b := pgproto3.NewBackend(c, c)
	msg, err := b.ReceiveStartupMessage()
	if err != nil {
		return
	}
	switch m := msg.(type) {
	case *pgproto3.CancelRequest:
		if s.cancel != nil {
			s.cancel(m.ProcessID)
		}
		return
	case *pgproto3.SSLRequest:
		s.probes.Add(1)
		if s.tls != nil {
			_, _ = c.Write([]byte{'S'})
			_ = tls.Server(c, s.tls).Handshake()
			return
		}
		_, _ = c.Write([]byte{'N'})
		return
	case *pgproto3.StartupMessage:
		if m.Parameters["application_name"] != "yama test" {
			return
		}
	default:
		return
	}
	n := int(s.starts.Add(1))
	if s.database != nil {
		s.database(n, msg.(*pgproto3.StartupMessage).Parameters["database"])
	}
	if s.startup != nil {
		if code := s.startup(n); code != "" {
			b.Send(&pgproto3.ErrorResponse{Severity: "FATAL", Code: code, Message: "secret server text"})
			_ = b.Flush()
			return
		}
	}
	b.Send(&pgproto3.AuthenticationOk{})
	if s.version != nil {
		if version := s.version(n); version != "" {
			b.Send(&pgproto3.ParameterStatus{Name: "server_version", Value: version})
		}
	}
	b.Send(&pgproto3.BackendKeyData{ProcessID: uint32(n), SecretKey: []byte{1, 2, 3, 4}})
	b.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
	if b.Flush() != nil {
		return
	}
	var sql string
	var params []string
	var bound bool
	for {
		msg, err := b.Receive()
		if err != nil {
			return
		}
		switch m := msg.(type) {
		case *pgproto3.Query: // Ping
			if s.command != nil && m.String != "" && m.String != "-- ping" {
				s.command(n, m.String)
				b.Send(&pgproto3.CommandComplete{CommandTag: []byte(m.String)})
				break
			}
			if s.ping != nil {
				s.ping(c)
			}
			b.Send(&pgproto3.EmptyQueryResponse{})
		case *pgproto3.Parse:
			sql = m.Query
			continue
		case *pgproto3.Bind:
			bound = true
			for _, value := range m.Parameters {
				params = append(params, string(value))
			}
			continue
		case *pgproto3.Sync: // End of extended query or prepare
			if sql == "SELECT pg_catalog.pg_is_in_recovery()" && s.role != nil {
				replica, code := s.role(n)
				if code != "" {
					b.Send(&pgproto3.ErrorResponse{Severity: "ERROR", Code: code, Message: "secret role response"})
					break
				}
				value := "f"
				if replica {
					value = "t"
				}
				b.Send(&pgproto3.ParseComplete{})
				b.Send(&pgproto3.BindComplete{})
				b.Send(&pgproto3.RowDescription{Fields: []pgproto3.FieldDescription{{Name: []byte("pg_is_in_recovery"), DataTypeOID: 16, DataTypeSize: 1}}})
				b.Send(&pgproto3.DataRow{Values: [][]byte{[]byte(value)}})
				b.Send(&pgproto3.CommandComplete{CommandTag: []byte("SELECT 1")})
				break
			}
			if len(params) > 0 && s.setup != nil {
				code := s.setup(n, sql, params)
				params = nil
				b.Send(&pgproto3.ParseComplete{})
				b.Send(&pgproto3.BindComplete{})
				oid := uint32(25)
				if strings.Contains(sql, "pg_catalog.pg_extension") {
					oid = 20 // count(*) returns int8
				}
				b.Send(&pgproto3.RowDescription{Fields: []pgproto3.FieldDescription{{Name: []byte("result"), DataTypeOID: oid, DataTypeSize: -1}}})
				switch code {
				case "":
					b.Send(&pgproto3.DataRow{Values: [][]byte{[]byte("1")}})
					b.Send(&pgproto3.CommandComplete{CommandTag: []byte("SELECT 1")})
				case "missing":
					b.Send(&pgproto3.CommandComplete{CommandTag: []byte("SELECT 0")})
				case "drop":
					return
				default:
					b.Send(&pgproto3.ErrorResponse{Severity: "ERROR", Code: code, Message: "secret setup response"})
				}
				break
			}
			if s.terminal != "" {
				if !bound {
					b.Send(&pgproto3.ParseComplete{})
					b.Send(&pgproto3.ParameterDescription{})
					b.Send(&pgproto3.RowDescription{Fields: []pgproto3.FieldDescription{{Name: []byte("value"), DataTypeOID: 23}}})
				} else {
					b.Send(&pgproto3.BindComplete{})
					b.Send(&pgproto3.DataRow{Values: [][]byte{{0, 0, 0, 1}}})
					b.Send(&pgproto3.ErrorResponse{Severity: "FATAL", Code: s.terminal, Message: "secret cursor failure"})
					_ = b.Flush()
					return
				}
				break
			}
			if s.query == nil {
				return
			}
			code := s.query()
			if code == "" {
				return
			}
			b.Send(&pgproto3.ErrorResponse{Severity: "ERROR", Code: code, Message: "secret server text"})
		case *pgproto3.Terminate:
			return
		default:
			continue
		}
		b.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
		if b.Flush() != nil {
			return
		}
	}
}

func (s *loginPeer) open(t *testing.T, limit int, timeout time.Duration) *Pool {
	t.Helper()
	p, err := Open(t.Context(), s.listen(t, limit), timeout)
	if err != nil {
		t.Fatalf("open failed: %+v", Diagnose(err))
	}
	t.Cleanup(p.Close)
	return p
}

func checkPoolFailure(t *testing.T, p *Pool, status int, code string) {
	t.Helper()
	select {
	case <-p.Failed():
	case <-time.After(time.Second):
		t.Fatal("pool failure never reported")
	}
	err := p.Err()
	if err == nil || LoginStatus(err) != status || Diagnose(err).SQLState != code || strings.Contains(err.Error(), "secret") {
		t.Errorf("pool status = %d, diagnostic = %+v, want status %d SQLSTATE %s without private text", LoginStatus(err), Diagnose(err), status, code)
	}
}

func checkPoolHealthy(t *testing.T, p *Pool) {
	t.Helper()
	select {
	case <-p.Failed():
		t.Fatalf("unexpected pool failure: %+v", Diagnose(p.Err()))
	default:
		if p.Err() != nil {
			t.Fatalf("unexpected pool error: %+v", Diagnose(p.Err()))
		}
	}
}

func TestLoginDenialStopsFallback(t *testing.T) {
	for _, mode := range []string{"disable", "allow"} {
		t.Run(mode, func(t *testing.T) {
			s := loginPeer{startup: func(int) string { return "28000" }}
			cfg := s.listen(t, 1)
			cfg.SSLMode = mode
			cfg.Host += "," + cfg.Host
			p, err := Open(t.Context(), cfg, time.Second)
			if p != nil {
				p.Close()
			}
			if d := Diagnose(err); d.SQLState != "28000" || s.starts.Load() != 1 || s.probes.Load() != 0 {
				t.Fatalf("denial = %+v, starts = %d, later SSL probes = %d", d, s.starts.Load(), s.probes.Load())
			}
		})
	}
}

func TestPreferCanFallBackWhenTLSUnavailable(t *testing.T) {
	s := loginPeer{}
	cfg := s.listen(t, 1)
	cfg.SSLMode = "prefer"
	p, err := Open(t.Context(), cfg, time.Second)
	if err != nil {
		t.Fatalf("open failed: %+v", Diagnose(err))
	}
	p.Close()
	if s.starts.Load() != 1 || s.probes.Load() != 1 {
		t.Errorf("starts = %d, SSL probes = %d", s.starts.Load(), s.probes.Load())
	}
}

func TestConcurrentExpansionStopsAtFirstDenial(t *testing.T) {
	reject := make(chan struct{})
	s := loginPeer{startup: func(n int) string {
		if n == 1 {
			return ""
		}
		<-reject
		return "28P01"
	}}
	p := s.open(t, 4, 2*time.Second)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	first, err := p.pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Release()
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			if _, err := p.QueryValue(ctx, "select 1"); err == nil {
				t.Error("unexpected success after login denial")
			}
		})
	}
	for p.pool.Stat().ConstructingConns() != 3 && ctx.Err() == nil {
		time.Sleep(time.Millisecond)
	}
	close(reject)
	wg.Wait()
	if ctx.Err() != nil || s.starts.Load() != 2 {
		t.Fatalf("expected one verified and one rejected startup, got %d, context error = %v", s.starts.Load(), ctx.Err())
	}
	checkPoolFailure(t, p, 77, "28P01")
}

func TestLateLoginDenialAfterJobTimeout(t *testing.T) {
	reject := make(chan struct{})
	s := loginPeer{startup: func(n int) string {
		if n == 1 {
			return ""
		}
		<-reject
		return "28P01"
	}}
	p := s.open(t, 2, time.Second)
	first, err := p.pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer first.Release()
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	_, err = p.QueryValue(ctx, "select 1")
	close(reject)
	if !errors.Is(err, context.DeadlineExceeded) || s.starts.Load() != 2 {
		t.Fatalf("job did not time out during expansion: %+v, starts = %d", Diagnose(err), s.starts.Load())
	}
	checkPoolFailure(t, p, 77, "28P01")
	_, err = p.QueryValue(t.Context(), "select 1")
	if got := s.starts.Load(); got != 2 || Diagnose(err).SQLState != "28P01" {
		t.Fatalf("lost late failure: %+v, starts = %d", Diagnose(err), got)
	}
}

func TestLoginDenialOverridesConcurrentDisconnect(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	statement, login, reject := make(chan struct{}), make(chan struct{}), make(chan struct{})
	s := loginPeer{
		startup: func(n int) string {
			if n == 1 {
				return ""
			}
			close(login)
			select {
			case <-reject:
			case <-ctx.Done():
			}
			return "28000"
		},
		query: func() string {
			close(statement)
			select {
			case <-login:
			case <-ctx.Done():
			}
			return "57P01"
		},
	}
	p := s.open(t, 2, 3*time.Second)
	var wg sync.WaitGroup
	query := func() { _, _ = p.QueryValue(ctx, "select 1") }
	wg.Go(query)
	select {
	case <-statement:
	case <-ctx.Done():
		t.Fatal("first session never started a query")
	}
	wg.Go(query)
	checkPoolFailure(t, p, 0, "57P01")
	close(reject)
	wg.Wait()
	p.Close()
	checkPoolFailure(t, p, 77, "28000")
}

func TestLoginDenialAllowsCancelRequestOnExistingSession(t *testing.T) {
	started, canceled := make(chan struct{}), make(chan struct{})
	var cancels atomic.Int32
	s := loginPeer{
		startup: func(n int) string {
			if n == 1 {
				return ""
			}
			return "28P01"
		},
		query: func() string {
			close(started)
			select {
			case <-canceled:
				return "57014"
			case <-time.After(time.Second):
				return ""
			}
		},
		cancel: func(pid uint32) {
			if pid == 1 && cancels.Add(1) == 1 {
				close(canceled)
			}
		},
	}
	p := s.open(t, 2, time.Second)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var wg sync.WaitGroup
	wg.Go(func() { _, _ = p.QueryValue(ctx, "select 1") })
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first session never started a query")
	}
	_, _ = p.QueryValue(t.Context(), "select 2")
	checkPoolFailure(t, p, 77, "28P01")
	cancel()
	wg.Wait()
	p.Close()
	if cancels.Load() != 1 || s.starts.Load() != 2 {
		t.Fatalf("got %d cancellations of the active session and %d startups", cancels.Load(), s.starts.Load())
	}
}

func TestSlotExhaustionThrottlesOnlyExpansion(t *testing.T) {
	s := loginPeer{startup: func(n int) string {
		if n == 1 {
			return ""
		}
		return "53300"
	}}
	p := s.open(t, 2, time.Second)
	first, err := p.pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	_, err = p.QueryValue(ctx, "select 1")
	if d := Diagnose(err); d.SQLState != "53300" || d.Connection {
		t.Errorf("expected slot refusal, got %+v", d)
	}
	_, _ = p.QueryValue(ctx, "select 1")
	first.Release()
	if err := p.pool.Ping(t.Context()); err != nil {
		t.Errorf("original session is unusable: %+v", Diagnose(err))
	}
	checkPoolHealthy(t, p)
	start := time.Now()
	p.Close()
	if s.starts.Load() != 2 || time.Since(start) > time.Second {
		t.Errorf("expected one expansion and prompt shutdown, starts = %d, close took %s", s.starts.Load(), time.Since(start))
	}
}

func TestExpansionUsesConnectBudget(t *testing.T) {
	s := loginPeer{startup: func(n int) string {
		if n > 1 {
			time.Sleep(600 * time.Millisecond)
			return "28P01"
		}
		return ""
	}}
	p := s.open(t, 2, 100*time.Millisecond)
	first, err := p.pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer first.Release()
	start := time.Now()
	_, err = p.QueryValue(t.Context(), "select 1")
	if d := Diagnose(err); !d.Timeout || !strings.Contains(d.Cause, "connection") || time.Since(start) > 500*time.Millisecond {
		t.Errorf("constructor exceeded connect budget: %+v, duration %s", d, time.Since(start))
	}
	checkPoolFailure(t, p, 0, "")
}

func TestOpenBoundsStartupAndPingTogether(t *testing.T) {
	s := loginPeer{
		startup: func(int) string { time.Sleep(80 * time.Millisecond); return "" },
		ping:    func(net.Conn) { time.Sleep(600 * time.Millisecond) },
	}
	start := time.Now()
	p, err := Open(t.Context(), s.listen(t, 1), 150*time.Millisecond)
	if p != nil {
		p.Close()
	}
	if d := Diagnose(err); !d.Timeout || time.Since(start) > 500*time.Millisecond {
		t.Errorf("startup and ping exceeded budget: %+v, duration %s", d, time.Since(start))
	} else if !strings.Contains(d.Cause, "connection") || !strings.Contains(err.Error(), d.Cause) {
		t.Errorf("inconsistent connection timeout diagnostic: %+v", d)
	}
}

func TestPingGetsOnlyRemainingTime(t *testing.T) {
	s := loginPeer{
		startup: func(int) string { time.Sleep(100 * time.Millisecond); return "" },
		ping:    func(net.Conn) { time.Sleep(100 * time.Millisecond) },
	}
	p, err := Open(t.Context(), s.listen(t, 1), 150*time.Millisecond)
	if p != nil {
		p.Close()
	}
	if d := Diagnose(err); !d.Timeout || s.starts.Load() != 1 {
		t.Errorf("ping received a fresh time budget: %+v, starts = %d", d, s.starts.Load())
	}
}

func TestSlowStartupVerifiesOnce(t *testing.T) {
	t.Parallel()
	var pings atomic.Int32
	s := loginPeer{
		startup: func(n int) string {
			if n == 1 {
				// pgxpool counts construction time toward its one-second idle threshold.
				time.Sleep(1100 * time.Millisecond)
			}
			return ""
		},
		ping: func(c net.Conn) {
			if pings.Add(1) > 1 {
				c.Close()
			}
		},
	}
	p := s.open(t, 1, 4*time.Second)
	if s.starts.Load() != 1 || pings.Load() != 1 {
		t.Fatalf("expected one verified login, got %d startups and %d pings", s.starts.Load(), pings.Load())
	}
	checkPoolHealthy(t, p)
}

func TestIdleDisconnectSignalsFailureBeforeAnotherLogin(t *testing.T) {
	t.Parallel()
	session := make(chan net.Conn, 1)
	s := loginPeer{
		ping: func(c net.Conn) {
			select {
			case session <- c:
			default:
			}
		},
		query: func() string { return "42501" }, // A new session would reach the statement.
	}
	p := s.open(t, 1, 4*time.Second)
	select {
	case c := <-session:
		c.Close()
	default:
		t.Fatal("missing startup ping")
	}
	time.Sleep(1100 * time.Millisecond) // Cross pgxpool's default idle ping threshold.
	_, err := p.QueryValue(t.Context(), "select 1")
	if d := Diagnose(err); !d.Connection || s.starts.Load() != 1 {
		t.Fatalf("expected idle session loss without another login, got %+v, starts = %d", d, s.starts.Load())
	}
	checkPoolFailure(t, p, 0, "")
}

func TestOpenCancellationInterruptsAuthentication(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	release := make(chan struct{})
	s := loginPeer{startup: func(int) string {
		cancel()
		select {
		case <-release:
		case <-time.After(time.Second):
		}
		return ""
	}}
	start := time.Now()
	p, err := Open(ctx, s.listen(t, 1), 5*time.Second)
	close(release)
	if p != nil {
		p.Close()
	}
	if !errors.Is(err, context.Canceled) || LoginStatus(err) != 0 || time.Since(start) > 500*time.Millisecond {
		t.Errorf("startup did not stop promptly: %+v, duration %s", Diagnose(err), time.Since(start))
	}
}

func TestOpenErrorRedactsLoginDetails(t *testing.T) {
	for _, mode := range []string{"disable", "invalid"} {
		t.Run(mode, func(t *testing.T) {
			s := loginPeer{startup: func(int) string { return "28P01" }}
			cfg := s.listen(t, 1)
			cfg.User, cfg.Password, cfg.SSLMode = "secret role", "fake' secret", mode
			p, err := Open(t.Context(), cfg, time.Second)
			if p != nil {
				p.Close()
			}
			want := 77
			if mode == "invalid" {
				want = 78
			}
			if err == nil || LoginStatus(err) != want || strings.Contains(err.Error(), "secret") || strings.Contains(Diagnose(err).Cause, "secret") {
				t.Fatal("login error missing or includes private text")
			}
		})
	}
}

func TestLoginStatus(t *testing.T) {
	for _, tc := range []struct {
		code string
		want int
	}{
		{"28P01", 77}, {"28000", 77}, {"28ABC", 77}, {"42501", 77},
		{"3D000", 78}, {"XX000", 78}, {"0A000", 78},
		{"57P01", 0}, {"57P02", 0}, {"57P03", 0}, {"53300", 0}, {"08006", 0},
	} {
		t.Run(tc.code, func(t *testing.T) {
			s := loginPeer{startup: func(int) string { return tc.code }}
			cfg := s.listen(t, 1)
			cfg.Host += "," + cfg.Host
			p, err := Open(t.Context(), cfg, time.Second)
			if p != nil {
				p.Close()
			}
			d := Diagnose(err)
			if LoginStatus(err) != tc.want || d.SQLState != tc.code || s.starts.Load() != 1 || strings.Contains(d.Cause, "secret") {
				t.Errorf("status = %d, diagnostic = %+v, starts = %d", LoginStatus(err), d, s.starts.Load())
			}
		})
	}
}

func TestLoginClassificationAcrossWrappedErrors(t *testing.T) {
	denied := &pgconn.PgError{Code: "28000"}
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{"config", pgconn.NewParseConfigError("secret", "secret", nil), 78},
		{"malformed SQLSTATE", &pgconn.PgError{Code: "28secret"}, 78},
		{"certificate chain", x509.UnknownAuthorityError{}, 78},
		{"certificate host", x509.HostnameError{Certificate: &x509.Certificate{}}, 78},
		{"certificate invalid", x509.CertificateInvalidError{}, 78},
		{"certificate critical extension", x509.UnhandledCriticalExtension{}, 78},
		{"refusal", syscall.ECONNREFUSED, 0},
		{"timeout", context.DeadlineExceeded, 0},
		{"cancel", context.Canceled, 0},
		{"cancel with denial", errors.Join(context.Canceled, denied), 77},
		{"timeout with denial", errors.Join(context.DeadlineExceeded, denied), 77},
		{"server restart then denial", errors.Join(&pgconn.PgError{Code: "57P03"}, denied), 77},
		{"configuration and denial", errors.Join(&pgconn.PgError{Code: "3D000"}, denied), 77},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := LoginStatus(fmt.Errorf("wrapped: %w", tc.err)); got != tc.want {
				t.Errorf("got status %d, want %d", got, tc.want)
			}
		})
	}
}

func TestCertificateFailurePreventsAnotherTransport(t *testing.T) {
	server := httptest.NewTLSServer(nil)
	defer server.Close()
	s := loginPeer{tls: server.TLS}
	cfg := s.listen(t, 1)
	cfg.SSLMode = "verify-full"
	cfg.Host += "," + cfg.Host
	p, err := Open(t.Context(), cfg, 2*time.Second)
	if p != nil {
		p.Close()
	}
	if LoginStatus(err) != 78 || !strings.Contains(Diagnose(err).Cause, "certificate") || s.probes.Load() != 1 {
		t.Errorf("certificate status = %d, diagnostic = %+v, probes = %d", LoginStatus(err), Diagnose(err), s.probes.Load())
	}
}

func TestStatementFailuresStayLocal(t *testing.T) {
	for _, code := range []string{"28P01", "28000", "42501", "53300", "57014"} {
		t.Run(code, func(t *testing.T) {
			s := loginPeer{query: func() string { return code }}
			p := s.open(t, 1, time.Second)
			_, err := p.QueryValue(t.Context(), "select 1")
			if d := Diagnose(err); d.SQLState != code || d.Connection {
				t.Fatalf("wrong statement diagnostic: %+v", d)
			}
			checkPoolHealthy(t, p)
			if err := p.pool.Ping(t.Context()); err != nil || s.starts.Load() != 1 {
				t.Errorf("statement cost the session: %+v, starts = %d", Diagnose(err), s.starts.Load())
			}
		})
	}
}

func TestQueriesReportSourceLoss(t *testing.T) {
	for _, kind := range []string{"scalar", "multi", "dynamic"} {
		for _, code := range []string{"57P01", ""} {
			t.Run(kind+"/"+code, func(t *testing.T) {
				s := loginPeer{query: func() string { return code }}
				p := s.open(t, 1, time.Second)
				var err error
				switch kind {
				case "scalar":
					_, err = p.QueryValue(t.Context(), "select 1")
				case "multi":
					_, err = p.QueryRow(t.Context(), "select 1")
				case "dynamic":
					_, err = p.QueryDynamic(t.Context(), "select 1", "k", "v")
				}
				if d := Diagnose(err); !d.Connection || d.SQLState != code {
					t.Fatalf("missing source diagnostic: %+v", d)
				}
				checkPoolFailure(t, p, 0, code)
			})
		}
	}
}
