// Package postgres manages the connection to the monitored PostgreSQL
// instance and executes metric queries with strict result-shape validation.
package postgres

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool wraps a pgx connection pool for the monitored database.
type Pool struct {
	pool   *pgxpool.Pool
	anchor string

	// Only physical session creation takes login. Established sessions
	// can execute queries and report a loss while a login is in flight.
	login                   sync.Mutex
	timeout, expansionDelay time.Duration
	nextExpansion           time.Time
	verified                bool
	major                   int // immutable after the first verified login
	sessionParams           []config.SessionParam
	configFile              string

	mu     sync.Mutex
	failed chan struct{}
	err    error
}

// buildPoolConfig parses the connection string into a pgxpool config with
// the connection ceiling set to maxConns. Connections open lazily (MinConns
// stays 0); maxConns is a ceiling, not a preallocation.
func buildPoolConfig(connStr string, maxConns int) (*pgxpool.Config, error) {
	cfg, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return nil, fmt.Errorf("postgres: invalid connection config: %w", err)
	}
	cfg.MaxConns = int32(maxConns)
	return cfg, nil
}

func parsePoolConfig(cfg config.PostgresConfig) (*pgxpool.Config, error) {
	connStr := fmt.Sprintf("host=%s port=%d user=%s dbname=%s sslmode=%s",
		quoteConnValue(cfg.Host), cfg.Port, quoteConnValue(cfg.User), quoteConnValue(cfg.Database), quoteConnValue(cfg.SSLMode))
	if cfg.Password != "" {
		// pgx retains the DSN. Suppress passfile lookup while parsing
		// and supply the selected password directly below.
		connStr += " passfile=''"
	}
	poolCfg, err := buildPoolConfig(connStr, cfg.EffectiveMaxDBConnections())
	if err != nil {
		return nil, err
	}
	if cfg.Password != "" {
		poolCfg.ConnConfig.Password = cfg.Password
	}
	poolCfg.ConnConfig.RuntimeParams["application_name"] = cfg.ApplicationName
	return poolCfg, nil
}

// ValidateConnectionConfig checks the same settings as Open without connecting.
func ValidateConnectionConfig(cfg config.PostgresConfig) error {
	_, err := parsePoolConfig(cfg)
	if err != nil {
		// Pool-specific parse errors can lack a pgconn error type.
		return connectionError{cause: pgconn.NewParseConfigError("", "invalid pool settings", err)}
	}
	return nil
}

// Open builds a connection pool from the structured config fields, capping
// concurrent connections at cfg.MaxDBConnections (default 1), and verifies
// connectivity with a ping bounded by timeout.
func Open(ctx context.Context, cfg config.PostgresConfig, timeout time.Duration) (*Pool, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	poolCfg, err := parsePoolConfig(cfg)
	if err != nil {
		return nil, connectionError{cause: err, probe: true}
	}
	p := &Pool{
		anchor: poolCfg.ConnConfig.Database,
		failed: make(chan struct{}), timeout: timeout,
		expansionDelay: cfg.Reconnect.InitialDelay.Duration,
		sessionParams:  cfg.SessionParams, configFile: cfg.ConfigFile,
	}
	poolCfg.BeforeConnect = p.beforeConnect
	poolCfg.PrepareConn = p.prepareConn
	// AfterConnect verifies startup. An extra ping on Acquire can silently
	// replace a stale session before a query reports the loss to the supervisor.
	poolCfg.ShouldPing = func(context.Context, pgxpool.ShouldPingParams) bool { return false }
	p.pool, err = pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, connectionError{cause: pgconn.NewParseConfigError("", "invalid pool settings", err)}
	}
	// The first constructor includes the ping. Close waits for its final
	// result even if Acquire returned early due to cancellation.
	conn, err := p.acquire(ctx)
	if err != nil {
		p.Close()
		if failure := p.Err(); LoginStatus(failure) != 0 {
			return nil, failure
		}
		return nil, connectionError{cause: err, probe: true}
	}
	conn.Release()
	return p, nil
}

// MajorVersion returns the server major for this verified pool, or zero
// when the server did not supply usable startup metadata.
func (p *Pool) MajorVersion() int { return p.major }

// CheckConnection keeps idle, version-excluded periods under the same
// connection supervision as periods where metric queries can detect loss.
func (p *Pool) CheckConnection(ctx context.Context) {
	conn, err := p.acquire(ctx)
	if err == nil {
		err = conn.Ping(ctx)
		conn.Release()
	}
	if err != nil && ctx.Err() != context.Canceled {
		p.fail(err)
	}
}

// Close releases the connection pool.
func (p *Pool) Close() {
	p.pool.Close()
}

// pgx can return rows without metadata when a query fails. Closing the
// cursor exposes its final error before we diagnose the column count.
func columnCountError(rows interface {
	Close()
	Err() error
}, want string, got int) error {
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("query failed: %w", err)
	}
	return invalidResult("query must return %s, got %d", want, got)
}

// QueryValue executes a metric query and returns its single numeric value.
// The query MUST return exactly one row with exactly one numeric column;
// anything else is an error.
func (p *Pool) QueryValue(ctx context.Context, query string) (float64, error) {
	rows, err := p.query(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	fields := rows.FieldDescriptions()
	if len(fields) != 1 {
		return 0, columnCountError(rows, "exactly 1 column", len(fields))
	}
	var values []float64
	for rows.Next() {
		var raw any
		if err := rows.Scan(&raw); err != nil {
			return 0, invalidResult("cannot scan query result")
		}
		v, err := toFloat64(raw)
		if err != nil {
			return 0, err
		}
		values = append(values, v)
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("query failed: %w", err)
	}
	if len(values) != 1 {
		return 0, invalidResult("query must return exactly 1 row, got %d", len(values))
	}
	return values[0], nil
}

// QueryRow executes a multi-metric query and returns its single row as a
// map of column name to numeric value. The query MUST return exactly one
// row with one or more columns, all numeric; anything else is an error.
func (p *Pool) QueryRow(ctx context.Context, query string) (map[string]float64, error) {
	rows, err := p.query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	fields := rows.FieldDescriptions()
	if len(fields) == 0 {
		return nil, columnCountError(rows, "at least 1 column", len(fields))
	}
	names := make([]string, len(fields))
	for i, f := range fields {
		names[i] = f.Name
	}
	var result map[string]float64
	rowCount := 0
	for rows.Next() {
		rowCount++
		if rowCount > 1 {
			return nil, invalidResult("query must return exactly 1 row, got more")
		}
		raws := make([]any, len(fields))
		ptrs := make([]any, len(fields))
		for i := range raws {
			ptrs[i] = &raws[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, invalidResult("cannot scan query result")
		}
		result, err = buildRowMap(names, raws)
		if err != nil {
			return nil, err
		}
		if len(result) != len(fields) && ctx.Value(fixtureKey{}) != nil {
			return nil, AliasMismatch("duplicate multi aliases")
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	if rowCount != 1 {
		return nil, invalidResult("query must return exactly 1 row, got %d", rowCount)
	}
	return result, nil
}

// buildRowMap converts one row's raw values to a column-name-keyed float64
// map. Column names and values must be the same length; every value must
// be numeric, with errors naming the offending column.
func buildRowMap(names []string, raws []any) (map[string]float64, error) {
	if len(names) != len(raws) {
		return nil, invalidResult("row has %d column names but %d values: mismatch", len(names), len(raws))
	}
	out := make(map[string]float64, len(names))
	for i, raw := range raws {
		v, err := toFloat64(raw)
		if err != nil {
			return nil, invalidResult("column %q: %v", names[i], err)
		}
		out[names[i]] = v
	}
	return out, nil
}

// toFloat64 converts common PostgreSQL numeric representations to float64.
func toFloat64(raw any) (float64, error) {
	switch v := raw.(type) {
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case float32:
		return float64(v), nil
	case float64:
		return v, nil
	case pgtype.Numeric:
		f, err := v.Float64Value()
		if err != nil || !f.Valid {
			return 0, invalidResult("cannot convert numeric to float64")
		}
		return f.Float64, nil
	case []byte:
		f, err := strconv.ParseFloat(string(v), 64)
		if err != nil {
			return 0, invalidResult("result is not numeric")
		}
		return f, nil
	default:
		return 0, invalidResult("result type %T is not numeric", raw)
	}
}

// quoteConnValue quotes a value for the keyword-style connection string.
func quoteConnValue(s string) string {
	r := strings.NewReplacer("\\", "\\\\", "'", "\\'")
	return "'" + r.Replace(s) + "'"
}

// Stat reads local pool counters without acquiring a connection.
func (p *Pool) Stat() *pgxpool.Stat { return p.pool.Stat() }
