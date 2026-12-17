package postgres

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestQueryTextReportsStatementFailure(t *testing.T) {
	peer := loginPeer{query: func() string { return "42501" }}
	p := peer.open(t, 1, 2*time.Second)
	query := "SELECT 'private result'"
	got, err := p.QueryText(t.Context(), query)
	d := Diagnose(err)
	if err == nil || got != "" || d.SQLState != "42501" || d.Cause != "insufficient privilege" {
		t.Errorf("got %q, error %v, diagnostic %+v, want rejection with safe cause and SQLSTATE", got, err, d)
	}
	for _, private := range []string{query, "private result", "secret server text"} {
		if (err != nil && strings.Contains(err.Error(), private)) || strings.Contains(d.Cause, private) {
			t.Errorf("private value leaked in error %v or diagnostic %+v", err, d)
		}
	}
}

func TestReadTextRowsPreservesValue(t *testing.T) {
	for _, tc := range []struct {
		name string
		oid  uint32
		want string
	}{
		{"text", pgtype.TextOID, " Replica "},
		{"varchar", pgtype.VarcharOID, " Replica "},
		{"bpchar", pgtype.BPCharOID, " Replica "},
		{"name", pgtype.NameOID, " Replica "},
		{"empty", pgtype.TextOID, ""},
		{"Unicode", pgtype.TextOID, "  Café ☕  "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := &dynamicResult{
				fields: []pgconn.FieldDescription{dynamicField("state", tc.oid)},
				data:   [][]any{{tc.want}},
			}
			got, err := readTextRows(rows)
			if err != nil || got != tc.want || !rows.closed {
				t.Errorf("got %q, error %v, closed %t, want %q and a closed cursor", got, err, rows.closed, tc.want)
			}
		})
	}
}

func TestReadTextRowsRejectsInvalidResult(t *testing.T) {
	const privateValue = "private_value"
	field := dynamicField(privateValue, pgtype.TextOID)
	textFields := []pgconn.FieldDescription{field}
	for _, tc := range []struct {
		name, cause string
		fields      []pgconn.FieldDescription
		data        [][]any
		decode      error
	}{
		{name: "no fields", cause: "exactly 1 column"},
		{name: "two fields", cause: "exactly 1 column", fields: []pgconn.FieldDescription{field, field}},
		{name: "wrong OID", cause: "PostgreSQL type", fields: []pgconn.FieldDescription{dynamicField(privateValue, pgtype.Int4OID)}, data: [][]any{{"42"}}},
		{name: "no rows", cause: "exactly 1 row", fields: textFields},
		{name: "row without values", cause: "exactly 1 value", fields: textFields, data: [][]any{{}}},
		{name: "two rows", cause: "more than 1 row", fields: textFields, data: [][]any{{privateValue}, {privateValue}}},
		{name: "null", cause: "NULL", fields: textFields, data: [][]any{{nil}}},
		{name: "invalid UTF-8", cause: "UTF-8", fields: textFields, data: [][]any{{privateValue + "\xff"}}},
		{name: "decode error", cause: "decode", fields: textFields, data: [][]any{{privateValue}}, decode: errors.New(privateValue)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cursor := &dynamicResult{fields: tc.fields, data: tc.data}
			var rows valueRows = cursor
			if tc.decode != nil {
				rows = textDecodeFailure{cursor, tc.decode}
			}
			got, err := readTextRows(rows)
			diagnostic := Diagnose(err)
			if got != "" || err == nil || !strings.Contains(diagnostic.Cause, tc.cause) || !cursor.closed {
				t.Errorf("got %q, error %v, diagnostic %+v, closed %t, want rejection for %q", got, err, diagnostic, cursor.closed, tc.cause)
			}
			if (err != nil && strings.Contains(err.Error(), privateValue)) || strings.Contains(diagnostic.Cause, privateValue) {
				t.Errorf("private value leaked in error %v or diagnostic %+v", err, diagnostic)
			}
		})
	}
}

type textDecodeFailure struct {
	*dynamicResult
	err error
}

func (r textDecodeFailure) Values() ([]any, error) { return nil, r.err }

func TestReadTextRowsReportsFinalCursorError(t *testing.T) {
	terminal := &pgconn.PgError{Code: "42501", Message: "private SQL and result"}
	for _, tc := range []struct {
		name   string
		fields []pgconn.FieldDescription
		data   [][]any
	}{
		{name: "before metadata"},
		{name: "before a row", fields: []pgconn.FieldDescription{dynamicField("state", pgtype.TextOID)}},
		{name: "after a valid row", fields: []pgconn.FieldDescription{dynamicField("state", pgtype.TextOID)}, data: [][]any{{"private result"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := &dynamicResult{fields: tc.fields, data: tc.data, terminal: terminal}
			got, err := readTextRows(rows)
			if got != "" || !errors.Is(err, terminal) || !rows.closed {
				t.Errorf("got %q, error %v, closed %t, want a final cursor failure and no result", got, err, rows.closed)
			}
			if d := Diagnose(err); d.SQLState != "42501" || d.Cause != "insufficient privilege" {
				t.Errorf("diagnostic = %+v, want safe cause and SQLSTATE", d)
			}
		})
	}
}
