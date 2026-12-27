package postgres

import (
	"context"
	"fmt"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
)

// QueryText returns exactly one non-null UTF-8 string from a text metric query.
func (p *Pool) QueryText(ctx context.Context, query string) (string, error) {
	rows, err := p.query(ctx, query)
	if err != nil {
		return "", fmt.Errorf("query failed: %w", err)
	}
	return readTextRows(rows)
}

func readTextRows(rows valueRows) (string, error) {
	defer rows.Close()

	fields := rows.FieldDescriptions()
	if len(fields) != 1 {
		return "", columnCountError(rows, "exactly 1 column", len(fields))
	}
	switch fields[0].DataTypeOID {
	case pgtype.TextOID, pgtype.VarcharOID, pgtype.BPCharOID, pgtype.NameOID:
	default:
		return "", invalidResult("text column has incompatible PostgreSQL type (OID %d)", fields[0].DataTypeOID)
	}
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return "", fmt.Errorf("query failed: %w", err)
		}
		return "", invalidResult("query must return exactly 1 row, got 0")
	}
	values, err := rows.Values()
	if err != nil {
		return "", invalidResult("cannot decode text result")
	}
	if len(values) != 1 {
		return "", invalidResult("text row must contain exactly 1 value, got %d", len(values))
	}
	value, ok := values[0].(string)
	if !ok {
		return "", invalidResult("expected text, got NULL or a non-text value")
	}
	if !utf8.ValidString(value) {
		return "", invalidResult("text result is not valid UTF-8")
	}
	if rows.Next() {
		return "", invalidResult("query returned more than 1 row")
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("query failed: %w", err)
	}
	return value, nil
}
