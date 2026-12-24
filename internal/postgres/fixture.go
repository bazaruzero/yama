package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/jackc/pgx/v5"
)

type fixtureKey struct{}

// One fixture job executes a single metric statement on its leased session.
type fixtureResult struct{ rows pgx.Rows }

// CheckFixture runs a version-selected job on one read-only session. An
// excluded role does not execute the job. A rollback failure prevents success.
func (p *Pool) CheckFixture(ctx context.Context, m config.Metric, timeout time.Duration, check func(context.Context) error) (excluded bool, err error) {
	ctx, cancel := context.WithTimeout(WithDatabase(ctx, m.Database), m.EffectiveQueryTimeout(timeout))
	defer cancel()
	conn, err := p.acquire(ctx)
	if err != nil {
		return false, err
	}
	defer conn.Release()
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return false, err
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), time.Second)
		defer stop()
		if rollback := tx.Rollback(cleanup); err == nil {
			err = rollback
		}
		if err == nil {
			err = ctx.Err()
		}
	}()
	if m.Role != config.RoleAny {
		role, err := readRole(ctx, conn)
		if err != nil {
			return false, err
		}
		if role != m.Role {
			return true, nil
		}
	}
	ctx = context.WithValue(ctx, roleLeaseKey{p}, conn)
	var result fixtureResult
	err = check(context.WithValue(ctx, fixtureKey{}, &result))
	// The decoder closes its cursor even on an early metadata or value
	// rejection. Draining it can reveal a later server error with SQLSTATE.
	if result.rows != nil {
		if terminal := result.rows.Err(); terminal != nil {
			return false, p.connectionError(ctx, terminal)
		}
	}
	return false, err
}

// FixtureDiagnostic hides column names returned by unverified SQL.
func FixtureDiagnostic(err error) Diagnostic {
	d := Diagnose(err)
	if _, mismatch := errors.AsType[AliasMismatch](err); mismatch {
		d.Cause = "result alias mismatch"
	} else if _, invalid := errors.AsType[resultError](err); invalid {
		d.Cause = "invalid result type, shape or value"
	}
	return d
}
