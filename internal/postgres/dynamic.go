package postgres

import (
	"context"
	"fmt"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// QueryDynamic returns the complete result of a category/value query after
// verifying its column metadata and every row.
func (p *Pool) QueryDynamic(ctx context.Context, query, keyColumn, valueColumn string) ([]dynamic.Observation, error) {
	rows, err := p.query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	return readDynamicRows(rows, keyColumn, valueColumn)
}

type valueRows interface {
	FieldDescriptions() []pgconn.FieldDescription
	Next() bool
	Values() ([]any, error)
	Err() error
	Close()
}

func readDynamicRows(rows valueRows, keyColumn, valueColumn string) ([]dynamic.Observation, error) {
	defer rows.Close()

	fields := rows.FieldDescriptions()
	if len(fields) != 2 {
		return nil, columnCountError(rows, "exactly two columns", len(fields))
	}
	keyIndex, valueIndex := 0, 1
	if fields[0].Name == valueColumn {
		keyIndex, valueIndex = 1, 0
	}
	keyField, valueField := fields[keyIndex], fields[valueIndex]
	if keyColumn == valueColumn || keyField.Name != keyColumn || valueField.Name != valueColumn {
		return nil, AliasMismatch(fmt.Sprintf("query must return exact aliases %q and %q once each, got %q and %q",
			keyColumn, valueColumn, fields[0].Name, fields[1].Name))
	}
	switch keyField.DataTypeOID {
	case pgtype.TextOID, pgtype.VarcharOID, pgtype.BPCharOID, pgtype.NameOID:
	default:
		return nil, invalidResult("key column %q has incompatible PostgreSQL type (OID %d)", keyColumn, keyField.DataTypeOID)
	}
	switch valueField.DataTypeOID {
	case pgtype.Int2OID, pgtype.Int4OID, pgtype.Int8OID, pgtype.Float4OID, pgtype.Float8OID, pgtype.NumericOID:
	default:
		return nil, invalidResult("value column %q has incompatible PostgreSQL type (OID %d)", valueColumn, valueField.DataTypeOID)
	}

	observations := make([]dynamic.Observation, 0)
	for rows.Next() {
		if len(observations) == dynamic.MaxRows {
			return nil, invalidResult("query returned more than %d rows", dynamic.MaxRows)
		}
		n := len(observations) + 1
		values, err := rows.Values()
		if err != nil {
			return nil, invalidResult("cannot decode row %d", n)
		}
		key, ok := values[keyIndex].(string)
		if !ok {
			return nil, invalidResult("row %d key column %q: expected text, got NULL or %T", n, keyColumn, values[keyIndex])
		}
		if err := dynamic.ValidateKey(key); err != nil {
			return nil, invalidResult("row %d key column %q: %v", n, keyColumn, err)
		}
		raw := values[valueIndex]
		if raw == nil {
			return nil, invalidResult("row %d value column %q: unexpected NULL", n, valueColumn)
		}
		// The smallint codec yields int16. Use the shared conversion for the
		// other numeric representations.
		if small, ok := raw.(int16); ok {
			raw = int32(small)
		}
		value, err := toFloat64(raw)
		if err != nil {
			return nil, invalidResult("row %d value column %q: %v", n, valueColumn, err)
		}
		observations = append(observations, dynamic.Observation{Key: key, Value: value})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	if err := dynamic.ValidateObservations(observations); err != nil {
		return nil, resultError(err.Error())
	}
	return observations, nil
}
