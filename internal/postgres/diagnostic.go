package postgres

import (
	"context"
	"errors"
	"fmt"
	"net"
	"regexp"
	"syscall"

	"github.com/jackc/pgx/v5/pgconn"
)

// Diagnostic contains only fields safe to log. Connection indicates a
// confirmed source outage. A timeout on its own never establishes one.
type Diagnostic struct {
	Cause, SQLState     string
	Connection, Timeout bool
}

var sqlState = regexp.MustCompile("^[0-9A-Z]{5}$")

// Diagnose classifies wrapped driver errors without exposing the driver's
// free-form messages, connection parameters or query data.
func Diagnose(err error) Diagnostic {
	d := Diagnostic{Cause: "query failed"}
	pg, server := errors.AsType[*pgconn.PgError](err)
	if server && sqlState.MatchString(pg.Code) {
		d.SQLState = pg.Code
	}
	netErr, network := errors.AsType[net.Error](err)
	_, connect := errors.AsType[*pgconn.ConnectError](err)
	_, parse := errors.AsType[*pgconn.ParseConfigError](err)
	result, invalid := errors.AsType[resultError](err)
	switch {
	case errors.Is(err, context.Canceled):
		d.Cause = "query canceled"
	case errors.Is(err, context.DeadlineExceeded) || pgconn.Timeout(err) || network && netErr.Timeout():
		d.Cause, d.Timeout = "query timeout", true
	case parse:
		d.Cause = "invalid PostgreSQL connection settings"
	case server:
		d.Cause = "PostgreSQL error"
		// The same server code may come from a metric query or from
		// startup. A failed connection attempt independently confirms
		// an outage even when the SQLSTATE is not connection-specific.
		d.Connection = connect
		switch d.SQLState {
		case "08000", "08001", "08003", "08004", "08006", "57P01", "57P02", "57P03":
			d.Cause, d.Connection = "PostgreSQL connection unavailable", true
		case "42501":
			d.Cause = "insufficient privilege"
		case "28P01", "28000":
			d.Cause = "authentication failed"
		case "57014":
			d.Cause = "query canceled"
		}
	case connect, errors.Is(err, pgconn.ErrConnClosed),
		errors.Is(err, syscall.ECONNREFUSED), errors.Is(err, syscall.ECONNRESET),
		errors.Is(err, syscall.EPIPE), errors.Is(err, syscall.ENETUNREACH), errors.Is(err, syscall.EHOSTUNREACH):
		d.Cause, d.Connection = "PostgreSQL connection unavailable", true
	case invalid:
		d.Cause = result.Error()
	}
	return d
}

// Only validation errors constructed from schema metadata, counts and
// known-safe conversion errors may be included in a diagnostic.
type resultError string

func (e resultError) Error() string { return string(e) }
func invalidResult(format string, args ...any) error {
	return resultError(fmt.Sprintf(format, args...))
}
