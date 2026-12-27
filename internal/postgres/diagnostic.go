package postgres

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"regexp"
	"strings"
	"syscall"

	"github.com/jackc/pgx/v5/pgconn"
)

// Diagnostic contains only fields safe to log. Connection indicates a
// confirmed source outage. A timeout on its own never establishes one.
type Diagnostic struct {
	Cause, SQLState     string
	ConfigFile, Field   string
	Connection, Timeout bool
}

var sqlState = regexp.MustCompile("^[0-9A-Z]{5}$")

func connectionLost(code string) bool {
	switch code {
	case "08000", "08001", "08003", "08004", "08006", "57P01", "57P02", "57P03":
		return true
	}
	return false
}

// Diagnose classifies wrapped driver errors without exposing the driver's
// free-form messages, connection parameters or query data.
func Diagnose(err error) Diagnostic {
	d := Diagnostic{Cause: "query failed"}
	pg, server := errors.AsType[*pgconn.PgError](err)
	if server && sqlState.MatchString(pg.Code) {
		d.SQLState = pg.Code
	}
	if setup, ok := errors.AsType[sessionError](err); ok && !IsDatabaseError(err) && setup.rejected() {
		d.ConfigFile, d.Field, d.Connection = setup.file, setup.field, true
		switch d.SQLState {
		case "42704":
			d.Cause = "unknown PostgreSQL session parameter"
		case "22023":
			d.Cause = "invalid PostgreSQL session parameter value"
		case "55P02":
			d.Cause = "PostgreSQL parameter cannot be changed in this session"
		case "42501":
			d.Cause = "insufficient privilege to set PostgreSQL session parameter"
		default:
			d.Cause = "PostgreSQL rejected the session parameter"
			if errors.Is(setup, errUnregistered) {
				d.Cause = errUnregistered.Error()
			}
		}
		return d
	}
	netErr, network := errors.AsType[net.Error](err)
	_, connect := errors.AsType[*pgconn.ConnectError](err)
	_, parse := errors.AsType[*pgconn.ParseConfigError](err)
	failure, _ := errors.AsType[connectionError](err)
	result, invalid := errors.AsType[resultError](err)
	switch {
	case errors.Is(err, context.Canceled):
		d.Cause = "query canceled"
		if connect || failure.probe {
			d.Cause = "PostgreSQL connection canceled"
		}
	case errors.Is(err, context.DeadlineExceeded) || pgconn.Timeout(err) || network && netErr.Timeout():
		d.Cause, d.Timeout = "query timeout", true
		if connect || failure.probe {
			d.Cause = "PostgreSQL connection timeout"
		}
	case parse:
		d.Cause = "invalid PostgreSQL connection settings"
	case errors.Is(err, ErrMissingExtension):
		d.Cause = ErrMissingExtension.Error()
	case server:
		d.Cause = "PostgreSQL error"
		// The same server code may come from a metric query or from
		// startup. A failed connection attempt independently confirms
		// an outage even when the SQLSTATE is not connection-specific.
		d.Connection = connect && !failure.partial
		switch {
		case connectionLost(d.SQLState):
			d.Cause, d.Connection = "PostgreSQL connection unavailable", true
		case d.SQLState == "42501":
			d.Cause = "insufficient privilege"
		case strings.HasPrefix(d.SQLState, "28"):
			d.Cause = "authentication failed"
		case d.SQLState == "57014":
			d.Cause = "query canceled"
		case d.SQLState == "53300":
			d.Cause = "PostgreSQL connection limit reached"
		case d.SQLState == "3D000":
			d.Cause = "PostgreSQL database does not exist"
		}
		if IsDatabaseError(err) {
			d.Connection = false
		}
	case LoginStatus(err) == 78: // parse and server errors were handled above
		d.Cause = "PostgreSQL TLS certificate verification failed"
	case connect, errors.Is(err, pgconn.ErrConnClosed),
		errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF), errors.Is(err, net.ErrClosed),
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

// AliasMismatch marks a result error whose details can include untrusted
// column names. Keep the collector's diagnostic and redact it during checks.
type AliasMismatch string

func (e AliasMismatch) Error() string { return string(e) }
func (e AliasMismatch) Unwrap() error { return resultError(e) }
