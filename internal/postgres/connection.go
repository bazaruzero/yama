package postgres

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Keep driver details available to errors.As without putting them in
// error text. A refused expansion can leave other sessions usable.
type connectionError struct {
	cause   error
	partial bool
	probe   bool
}

func (e connectionError) Error() string { return "postgres: " + Diagnose(e).Cause }
func (e connectionError) Unwrap() error { return e.cause }

// Failed closes when the supervisor needs to stop this collection period.
func (p *Pool) Failed() <-chan struct{} { return p.failed }

// Err returns the failure that ended this collection period, or nil. Read
// it again after Close, since an in-flight login can confirm a rejection.
func (p *Pool) Err() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.err
}

func (p *Pool) fail(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.err == nil {
		p.err = connectionError{cause: err}
		close(p.failed)
		return
	}
	if status := LoginStatus(err); status == 77 || (status == 78 && LoginStatus(p.err) == 0) {
		p.err = connectionError{cause: err}
	}
}

// LoginStatus returns the agent exit status for an Open or pool failure,
// or zero if the source can be retried. Do not use it for statement errors.
func LoginStatus(err error) int {
	switch e := err.(type) {
	case databaseError:
		return 0
	case sessionError:
		if e.rejected() {
			return 78
		}
		return 0
	case *pgconn.PgError:
		if e.Code == "42501" || (strings.HasPrefix(e.Code, "28") && sqlState.MatchString(e.Code)) {
			return 77
		}
		if e.Code == "53300" || connectionLost(e.Code) {
			return 0
		}
		return 78
	case *pgconn.ParseConfigError, *tls.CertificateVerificationError,
		x509.CertificateInvalidError, x509.HostnameError, x509.UnknownAuthorityError,
		x509.SystemRootsError, x509.UnhandledCriticalExtension:
		return 78
	case interface{ Unwrap() []error }:
		// pgx joins failures from multiple addresses. A transient error
		// must never hide a later refusal or certificate failure.
		var status int
		for _, cause := range e.Unwrap() {
			switch LoginStatus(cause) {
			case 77:
				return 77
			case 78:
				status = 78
			}
		}
		return status
	case interface{ Unwrap() error }:
		return LoginStatus(e.Unwrap())
	}
	return 0
}

// pgxpool invokes BeforeConnect on a private copy of the config. The
// constructor outlives the acquiring job. Its context ends at pool close.
func (p *Pool) beforeConnect(ctx context.Context, cfg *pgx.ConnConfig) error {
	p.login.Lock()
	if wait := time.Until(p.nextExpansion); wait > 0 {
		select {
		case <-time.After(wait):
		case <-p.failed:
		case <-ctx.Done():
		}
	}
	if err := p.Err(); err != nil {
		p.login.Unlock()
		return err
	}
	if err := ctx.Err(); err != nil {
		p.login.Unlock()
		return err
	}

	// TraceConnectEnd releases login after observing the actual outcome.
	cfg.Database = p.database(ctx)
	a := &attempt{pool: p, alternate: cfg.Database != p.anchor}
	cfg.Tracer = a
	cfg.ConnectTimeout = 0 // the tracer supplies one deadline across all addresses
	cfg.AfterConnect = p.afterConnect
	// pgx may try another address or SSL mode even after SQLSTATE 28000.
	// Preserve its default handling of fatal errors on every connection.
	onError := cfg.OnPgError
	cfg.OnPgError = func(c *pgconn.PgConn, err *pgconn.PgError) bool {
		a.phase.CompareAndSwap(loginPending, loginRejected)
		return onError(c, err)
	}
	cfg.AfterNetConnect = func(ctx context.Context, _ *pgconn.Config, conn net.Conn) (net.Conn, error) {
		if secured, ok := conn.(*tls.Conn); ok {
			// Verify before sending the startup message so that pgx cannot
			// silently continue to a different endpoint on verification failure.
			if err := secured.HandshakeContext(ctx); err != nil {
				if LoginStatus(err) == 78 {
					a.phase.Store(loginRejected)
				}
				return conn, err
			}
		}
		return conn, nil
	}
	dial := cfg.DialFunc
	cfg.DialFunc = func(ctx context.Context, network, address string) (net.Conn, error) {
		switch a.phase.Load() {
		case loginRejected:
			return nil, errors.New("postgres: login already rejected")
		case loginPending:
			if err := p.Err(); err != nil {
				return nil, err
			}
		}
		return dial(ctx, network, address)
	}
	return nil
}

// After login pgx reuses DialFunc asynchronously for CancelRequest. A
// failed pool must still allow established sessions to cancel their work.
const (
	loginPending uint32 = iota
	loginRejected
	loginSucceeded
)

type attempt struct {
	pool      *Pool
	alternate bool
	cancel    context.CancelFunc
	phase     atomic.Uint32
}

func (a *attempt) TraceConnectStart(ctx context.Context, _ pgx.TraceConnectStartData) context.Context {
	ctx, a.cancel = context.WithTimeout(ctx, a.pool.timeout)
	return ctx
}

func (a *attempt) TraceConnectEnd(ctx context.Context, data pgx.TraceConnectEndData) {
	p := a.pool
	defer p.login.Unlock()
	canceled := ctx.Err() == context.Canceled
	a.cancel()
	a.cancel = nil
	if data.Err == nil {
		a.phase.Store(loginSucceeded)
		p.verified = true
		return
	}
	if canceled && LoginStatus(data.Err) == 0 {
		return
	}
	if a.alternate && targetFailure(data.Err) {
		return
	}
	if pg, ok := errors.AsType[*pgconn.PgError](data.Err); ok && pg.Code == "53300" {
		stats := p.pool.Stat()
		if stats.IdleConns()+stats.AcquiredConns() > 0 {
			p.nextExpansion = time.Now().Add(p.expansionDelay)
			return
		}
	}
	p.fail(data.Err)
}

func (a *attempt) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	return ctx
}

// pgx calls TraceQueryEnd on immediate errors and on cursor close, including
// failures while consuming any of the three metric result shapes.
func (a *attempt) TraceQueryEnd(_ context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	if data.Err != nil && !(a.alternate && targetFailure(data.Err)) && Diagnose(data.Err).Connection {
		a.pool.fail(data.Err)
	}
}

func (p *Pool) query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if err := p.Err(); err != nil {
		return nil, err
	}
	// Force a single prepared statement for fixture SQL, even when the
	// connection defaults are supplied by a local service definition.
	fixture, _ := ctx.Value(fixtureKey{}).(*fixtureResult)
	if len(args) == 0 && fixture != nil {
		args = []any{pgx.QueryExecModeCacheStatement}
	} else {
		fixture = nil // parameterized extension checks use their own error path
	}
	query := p.pool.Query
	if lease, ok := ctx.Value(roleLeaseKey{p}).(*pgxpool.Conn); ok {
		query = lease.Query
	}
	for {
		rows, err := query(ctx, sql, args...)
		if err == errDatabaseMismatch {
			continue
		}
		if err != nil {
			return nil, p.connectionError(ctx, err)
		}
		if fixture != nil {
			fixture.rows = rows
		}
		if p.database(ctx) != p.anchor {
			return targetRows{rows}, nil
		}
		return rows, nil
	}
}

func (p *Pool) connectionError(ctx context.Context, err error) error {
	if p.database(ctx) != p.anchor && targetFailure(err) {
		return databaseError{connectionError{cause: err}}
	}
	pg, server := errors.AsType[*pgconn.PgError](err)
	partial := server && pg.Code == "53300" && p.Err() == nil
	return connectionError{cause: err, partial: partial}
}
