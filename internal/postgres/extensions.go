package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrMissingExtension means a completed catalog read confirmed absence.
var ErrMissingExtension = errors.New("required PostgreSQL extension missing")

// AcquireForExtensions checks the job's distinct names on its selected session.
// Run the metric with the returned context. A non-nil release owns a new lease
// and must be called after consuming the result. An existing role lease stays
// with its caller, including on error.
func (p *Pool) AcquireForExtensions(ctx context.Context, names []string) (context.Context, func(), error) {
	if len(names) == 0 {
		return ctx, nil, nil
	}
	var release func()
	if _, ok := ctx.Value(roleLeaseKey{p}).(*pgxpool.Conn); !ok {
		conn, err := p.acquire(ctx)
		if err != nil {
			return nil, nil, err
		}
		ctx = context.WithValue(ctx, roleLeaseKey{p}, conn)
		release = conn.Release
	}
	if err := p.checkExtensions(ctx, names); err != nil {
		if release != nil {
			release()
		}
		return nil, nil, err
	}
	return ctx, release, nil
}

func (p *Pool) checkExtensions(ctx context.Context, names []string) error {
	// Compare exact text even with a non-default search_path or collation.
	const sql = `SELECT pg_catalog.count(*) FROM pg_catalog.pg_extension
WHERE extname::pg_catalog.text COLLATE pg_catalog."C" OPERATOR(pg_catalog.=) ANY($1::pg_catalog.text[])`
	rows, err := p.query(ctx, sql, pgx.QueryExecModeExec, names)
	if err != nil {
		return err
	}
	count, err := pgx.CollectExactlyOneRow(rows, pgx.RowTo[int64])
	if err != nil {
		return p.connectionError(ctx, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if count < 0 || count > int64(len(names)) {
		return invalidResult("invalid PostgreSQL extension count")
	}
	if count != int64(len(names)) {
		return ErrMissingExtension
	}
	return nil
}
