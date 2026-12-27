package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type databaseKey struct{}

// WithDatabase selects one startup database for a job and its role lease.
// An empty name uses the configured anchor.
func WithDatabase(ctx context.Context, database string) context.Context {
	return context.WithValue(ctx, databaseKey{}, database)
}

func (p *Pool) database(ctx context.Context) string {
	if name, _ := ctx.Value(databaseKey{}).(string); name != "" {
		return name
	}
	return p.anchor
}

var errDatabaseMismatch = errors.New("postgres: different startup database")

// Rejecting the connection hands it to pgxpool's bounded destructor. The
// slot remains occupied until cleanup finishes. Return a specific error so
// concurrent replacements cannot exhaust pgxpool's internal retry limit.
func (p *Pool) prepareConn(ctx context.Context, c *pgx.Conn) (bool, error) {
	if c.Config().Database != p.database(ctx) {
		return false, errDatabaseMismatch
	}
	return true, nil
}

func (p *Pool) acquire(ctx context.Context) (*pgxpool.Conn, error) {
	for {
		if err := p.Err(); err != nil {
			return nil, err
		}
		conn, err := p.pool.Acquire(ctx)
		if err == errDatabaseMismatch {
			continue
		}
		if err != nil {
			return nil, p.connectionError(ctx, err)
		}
		return conn, nil
	}
}

// A failed alternate lease cannot decide the role of the whole source.
type databaseError struct{ connectionError }

func (e databaseError) Error() string { return "postgres: " + Diagnose(e).Cause }

// IsDatabaseError reports failures confined to one job's database.
func IsDatabaseError(err error) bool {
	_, ok := errors.AsType[databaseError](err)
	return ok
}

// Only database-specific startup refusals and target termination are
// isolated. A rejected SET, authentication failure or transport outage
// still belongs to the shared connection supervisor.
func targetFailure(err error) bool {
	pg, ok := errors.AsType[*pgconn.PgError](err)
	if !ok {
		return false
	}
	switch pg.Code {
	case "57P01", "57P04":
		return true
	case "3D000", "42501", "55000":
		_, login := errors.AsType[*pgconn.ConnectError](err)
		_, setup := errors.AsType[sessionError](err)
		return login && !setup
	}
	return false
}

// The protocol can report a loss after returning metadata or a full row.
type targetRows struct{ pgx.Rows }

func (r targetRows) Err() error {
	err := r.Rows.Err()
	if err != nil && targetFailure(err) {
		return databaseError{connectionError{cause: err}}
	}
	return err
}
