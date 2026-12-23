package postgres

import (
	"context"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// roleLeaseKey binds typed metric queries to the verified physical session.
type roleLeaseKey struct{ pool *Pool }

const roleCheckedKey = "yama.roleChecked"

// CheckRole refreshes the cycle decision, even on a previously verified session.
// Call release when dispatch has applied or invalidated the result, including
// on read errors. Only failure to acquire a session returns a nil release.
func (p *Pool) CheckRole(ctx context.Context) (config.MetricRole, func(), error) {
	conn, err := p.acquireRoleConn(ctx)
	if err != nil {
		return "", nil, err
	}
	role, err := readRole(ctx, conn)
	return role, conn.Release, err
}

// AcquireForRole leases a session until release. An empty observation means
// the session was verified earlier and the current cycle decision applies.
func (p *Pool) AcquireForRole(ctx context.Context) (context.Context, func(), config.MetricRole, error) {
	conn, err := p.acquireRoleConn(ctx)
	if err != nil {
		return nil, nil, "", err
	}
	var role config.MetricRole
	if _, checked := conn.Conn().PgConn().CustomData()[roleCheckedKey]; !checked {
		role, err = readRole(ctx, conn)
		if err != nil {
			conn.Release()
			return nil, nil, "", err
		}
	}
	return context.WithValue(ctx, roleLeaseKey{p}, conn), conn.Release, role, nil
}

func (p *Pool) acquireRoleConn(ctx context.Context) (*pgxpool.Conn, error) {
	if err := p.Err(); err != nil {
		return nil, err
	}
	conn, err := p.pool.Acquire(ctx)
	if err != nil {
		return nil, p.connectionError(err)
	}
	return conn, nil
}

func readRole(ctx context.Context, conn *pgxpool.Conn) (config.MetricRole, error) {
	var recovery bool
	err := conn.QueryRow(ctx, "SELECT pg_catalog.pg_is_in_recovery()", pgx.QueryExecModeExec).Scan(&recovery)
	if err != nil {
		return "", connectionError{cause: err}
	}
	conn.Conn().PgConn().CustomData()[roleCheckedKey] = true
	if recovery {
		return config.RoleReplica, nil
	}
	return config.RoleMaster, nil
}
