package postgres

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgproto3"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDiagnose(t *testing.T) {
	for _, tc := range []struct {
		name                string
		err                 error
		code                string
		connection, timeout bool
	}{
		{"socket", openWithMissingSocket(t, "secret", ""), "", true, false},
		{"refused", &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}, "", true, false},
		{"timeout", errors.Join(syscall.ECONNREFUSED, context.DeadlineExceeded), "", false, true},
		{"dial timeout", &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ETIMEDOUT}, "", false, true},
		{"ambiguous", errors.New("secret connection refused"), "", false, false},
		{"lost", &pgconn.PgError{Code: "08006", Message: "secret"}, "08006", true, false},
		{"shutdown", &pgconn.PgError{Code: "57P01", Message: "secret"}, "57P01", true, false},
		{"permission", &pgconn.PgError{Code: "42501", Message: "secret", Detail: "secret"}, "42501", false, false},
		{"query password", &pgconn.PgError{Code: "28P01", Message: "secret"}, "28P01", false, false},
		{"query authorization", &pgconn.PgError{Code: "28000", Message: "secret"}, "28000", false, false},
		{"query connection limit", &pgconn.PgError{Code: "53300", Message: "secret"}, "53300", false, false},
		{"invalid code", &pgconn.PgError{Code: "secret"}, "", false, false},
		{"cancelled", &pgconn.PgError{Code: "57014", Message: "secret"}, "57014", false, false},
		{"malformed DSN", pgconn.NewParseConfigError("secret", "secret", nil), "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := Diagnose(fmt.Errorf("failure secret: %w", tc.err))
			if d.Cause == "" || strings.Contains(d.Cause, "secret") || d.SQLState != tc.code || d.Connection != tc.connection || d.Timeout != tc.timeout {
				t.Errorf("diagnosis = %+v", d)
			}
		})
	}
}

func TestDiagnoseReconnectFailure(t *testing.T) {
	for _, code := range []string{"28P01", "28000", "53300"} {
		t.Run(code, func(t *testing.T) {
			cfg, err := pgconn.ParseConfig("host=127.0.0.1 user=monitor sslmode=disable")
			if err != nil {
				t.Fatal(err)
			}
			client, server := net.Pipe()
			defer client.Close()
			defer server.Close()
			cfg.DialFunc = func(context.Context, string, string) (net.Conn, error) { return client, nil }
			go func() {
				backend := pgproto3.NewBackend(server, server)
				if _, err := backend.ReceiveStartupMessage(); err == nil {
					backend.Send(&pgproto3.ErrorResponse{Severity: "FATAL", Code: code, Message: "secret"})
					_ = backend.Flush()
				}
				server.Close()
			}()
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			_, err = pgconn.ConnectConfig(ctx, cfg)
			var connect *pgconn.ConnectError
			d := Diagnose(err)
			if !errors.As(err, &connect) || d.SQLState != code || !d.Connection || d.Timeout || strings.Contains(d.Cause, "secret") {
				t.Fatalf("reconnect failure = %+v", d)
			}
			for _, cause := range []error{context.Canceled, context.DeadlineExceeded} {
				if d := Diagnose(errors.Join(err, cause)); d.Connection || d.Timeout != (cause == context.DeadlineExceeded) {
					t.Errorf("reconnect interrupted by %v = %+v", cause, d)
				}
			}
		})
	}
}

func TestSafeResultDiagnostic(t *testing.T) {
	_, err := buildRowMap([]string{"reading"}, []any{[]byte("secret")})
	if err == nil || strings.Contains(err.Error(), "secret") || !strings.Contains(Diagnose(err).Cause, "reading") {
		t.Errorf("numeric conversion: %v", err)
	}
	for _, tc := range []struct {
		data   [][]any
		reason string
	}{
		{[][]any{{"secret", "1"}, {"secret", "2"}}, "duplicate"},
		{[][]any{{"secret", "NaN"}}, "non-finite"},
		{[][]any{{"secret", "secret"}}, "decode"},
	} {
		rows := &dynamicResult{fields: []pgconn.FieldDescription{dynamicField("k", pgtype.TextOID), dynamicField("v", pgtype.Float8OID)}, data: tc.data}
		_, err := readDynamicRows(rows, "k", "v")
		d := Diagnose(err)
		if !strings.Contains(d.Cause, tc.reason) || strings.Contains(d.Cause, "secret") {
			t.Errorf("dynamic diagnostic = %+v, want %s", d, tc.reason)
		}
	}
}

// pgx may return rows with no fields and a server error available only
// after Close. Exercise the actual pool and cursor for all three readers.
func TestLateQueryErrors(t *testing.T) {
	for _, kind := range []string{"scalar", "multi", "dynamic"} {
		t.Run(kind, func(t *testing.T) {
			cfg, err := pgxpool.ParseConfig("host=127.0.0.1 user=monitor sslmode=disable")
			if err != nil {
				t.Fatal(err)
			}
			cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeExec
			client, server := net.Pipe()
			defer client.Close()
			defer server.Close()
			cfg.ConnConfig.DialFunc = func(context.Context, string, string) (net.Conn, error) { return client, nil }
			go func() {
				defer server.Close()
				backend := pgproto3.NewBackend(server, server)
				if _, err := backend.ReceiveStartupMessage(); err != nil {
					return
				}
				backend.Send(&pgproto3.AuthenticationOk{})
				backend.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
				if backend.Flush() != nil {
					return
				}
				for {
					msg, err := backend.Receive()
					if err != nil {
						return
					}
					if _, ok := msg.(*pgproto3.Sync); ok {
						break
					}
				}
				backend.Send(&pgproto3.ErrorResponse{Severity: "ERROR", Code: "42501", Message: "secret"})
				backend.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
				_ = backend.Flush()
			}()
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			raw, err := pgxpool.NewWithConfig(ctx, cfg)
			if err != nil {
				t.Fatal(err)
			}
			p := &Pool{pool: raw}
			defer p.Close()
			switch kind {
			case "scalar":
				_, err = p.QueryValue(ctx, "select 1")
			case "multi":
				_, err = p.QueryRow(ctx, "select 1")
			case "dynamic":
				_, err = p.QueryDynamic(ctx, "select 1", "k", "v")
			}
			if d := Diagnose(err); d.SQLState != "42501" || strings.Contains(d.Cause, "secret") {
				t.Errorf("missing safe server error: %+v", d)
			}
		})
	}
}

func TestLateCursorFailure(t *testing.T) {
	for _, terminal := range []error{context.DeadlineExceeded, context.Canceled, syscall.ECONNRESET, nil} {
		rows := &dynamicResult{terminal: terminal}
		_, err := readDynamicRows(rows, "k", "v")
		if terminal == nil {
			if !strings.Contains(Diagnose(err).Cause, "two columns") {
				t.Errorf("expected shape failure, got %v", err)
			}
		} else if !errors.Is(err, terminal) || Diagnose(err) != Diagnose(terminal) {
			t.Errorf("expected %v after close, got %v", terminal, err)
		}
	}
}
