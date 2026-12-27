package postgres

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/jackc/pgx/v5/pgconn"
)

var errUnregistered = errors.New("PostgreSQL session parameter is not registered")

var serverVersion = regexp.MustCompile(`^([1-9][0-9]*)(\.[0-9]+)*(beta[0-9]+|rc[0-9]+|devel)?($|[ -])`)

func serverMajor(value string) int {
	match := serverVersion.FindStringSubmatch(value)
	if match == nil {
		return 0
	}
	major, err := strconv.Atoi(match[1])
	if err != nil {
		return 0
	}
	return major
}

// Preserve the phase through pgconn.ConnectError without putting driver
// messages or parameter values in the error text.
type sessionError struct {
	file, field string
	cause       error
}

func (e sessionError) Error() string { return "PostgreSQL session setup failed" }
func (e sessionError) Unwrap() error { return e.cause }

func (e sessionError) rejected() bool {
	if errors.Is(e.cause, errUnregistered) {
		return true
	}
	// A canceled statement, outage or missing server reply cannot confirm
	// a bad setting. A permission denial here concerns SET, not login.
	pg, ok := errors.AsType[*pgconn.PgError](e.cause)
	return ok && !connectionLost(pg.Code) && pg.Code != "53300" && pg.Code != "57014"
}

// pgconn runs this hook under the login guard and its single deadline.
// Any error closes the socket before pgxpool can admit the session.
func (p *Pool) afterConnect(ctx context.Context, conn *pgconn.PgConn) error {
	major := serverMajor(conn.ParameterStatus("server_version"))
	if p.verified && major != p.major {
		// TraceConnectEnd will fail the period before the session is used.
		return errors.New("PostgreSQL major version changed")
	}
	for _, param := range p.sessionParams {
		if err := setSessionParam(ctx, conn, param); err != nil {
			return sessionError{file: p.configFile, field: "postgres.session_params." + param.Name, cause: err}
		}
	}
	if !p.verified {
		if err := conn.Ping(ctx); err != nil {
			return err
		}
		p.major = major
	}
	return nil
}

func setSessionParam(ctx context.Context, conn *pgconn.PgConn, param config.SessionParam) error {
	if strings.Contains(param.Name, ".") {
		// PostgreSQL accepts unregistered dotted names as placeholders.
		// Compare ASCII names independently of locale and search_path.
		const lookup = `SELECT 1 FROM pg_catalog.pg_settings WHERE pg_catalog.lower(name COLLATE pg_catalog."C") OPERATOR(pg_catalog.=) $1`
		rows := conn.ExecParams(ctx, lookup, [][]byte{[]byte(strings.ToLower(param.Name))}, nil, nil, nil)
		found := rows.NextRow()
		if _, err := rows.Close(); err != nil {
			return err
		}
		if !found {
			return errUnregistered
		}
	}
	const set = "SELECT pg_catalog.set_config($1, $2, false)"
	_, err := conn.ExecParams(ctx, set, [][]byte{[]byte(param.Name), []byte(param.Value)}, nil, nil, nil).Close()
	return err
}
