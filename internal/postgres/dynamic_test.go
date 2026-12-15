package postgres

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// dynamicResult supplies result metadata and protocol text from an offline
// fixture. It uses pgx's actual codecs to decode each non-NULL value.
type dynamicResult struct {
	fields   []pgconn.FieldDescription
	data     [][]any
	terminal error
	cursor   int
	closed   bool
}

func (r *dynamicResult) FieldDescriptions() []pgconn.FieldDescription { return r.fields }
func (r *dynamicResult) Close()                                       { r.closed = true }
func (r *dynamicResult) Next() bool {
	r.cursor++
	return r.cursor <= len(r.data)
}

func (r *dynamicResult) Err() error {
	if r.closed || r.cursor > len(r.data) {
		return r.terminal
	}
	return nil
}

func (r *dynamicResult) Values() ([]any, error) {
	m := pgtype.NewMap()
	line := r.data[r.cursor-1]
	result := make([]any, len(line))
	for i, raw := range line {
		if raw == nil {
			continue
		}
		field := r.fields[i]
		pgType, ok := m.TypeForOID(field.DataTypeOID)
		if !ok {
			return nil, fmt.Errorf("fixture has no codec for OID %d", field.DataTypeOID)
		}
		value, err := pgType.Codec.DecodeValue(m, field.DataTypeOID, field.Format, []byte(raw.(string)))
		if err != nil {
			return nil, err
		}
		result[i] = value
	}
	return result, nil
}

func dynamicField(name string, oid uint32) pgconn.FieldDescription {
	return pgconn.FieldDescription{Name: name, DataTypeOID: oid, Format: pgtype.TextFormatCode}
}

func TestReadDynamicRows(t *testing.T) {
	for _, tc := range []struct {
		name     string
		keyType  uint32
		numType  uint32
		number   string
		want     float64
		reversed bool
	}{
		{"text_smallint", pgtype.TextOID, pgtype.Int2OID, "12", 12, false},
		{"varchar_integer", pgtype.VarcharOID, pgtype.Int4OID, "32", 32, true},
		{"char_bigint", pgtype.BPCharOID, pgtype.Int8OID, "4500000000", 4500000000, false},
		{"name_real", pgtype.NameOID, pgtype.Float4OID, "2.25", 2.25, true},
		{"text_double", pgtype.TextOID, pgtype.Float8OID, "0", 0, false},
		{"varchar_numeric", pgtype.VarcharOID, pgtype.NumericOID, "-123.45", -123.45, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key, number := dynamicField(" Category ", tc.keyType), dynamicField("VAL", tc.numType)
			r := &dynamicResult{
				fields: []pgconn.FieldDescription{key, number},
				data:   [][]any{{" CPU ", tc.number}, {"cpu", tc.number}},
			}
			if tc.reversed {
				r.fields[0], r.fields[1] = r.fields[1], r.fields[0]
				for _, values := range r.data {
					values[0], values[1] = values[1], values[0]
				}
			}
			got, err := readDynamicRows(r, " Category ", "VAL")
			want := []dynamic.Observation{{Key: " CPU ", Value: tc.want}, {Key: "cpu", Value: tc.want}}
			if err != nil || !slices.Equal(got, want) || !r.closed {
				t.Errorf("result = %v, error = %v, cursor closed = %t, want %v and a closed cursor", got, err, r.closed, want)
			}
		})
	}

	t.Run("typed empty result", func(t *testing.T) {
		r := &dynamicResult{fields: []pgconn.FieldDescription{
			dynamicField("VAL", pgtype.NumericOID), dynamicField("Category", pgtype.TextOID),
		}}
		got, err := readDynamicRows(r, "Category", "VAL")
		if err != nil || got == nil || len(got) != 0 || !r.closed {
			t.Errorf("result = %#v, error = %v, cursor closed = %t, want a nonnil empty result and closed cursor", got, err, r.closed)
		}
	})
}

func TestReadDynamicRowsRejectsWrongMetadataBeforeReading(t *testing.T) {
	key := dynamicField("Category", pgtype.TextOID)
	number := dynamicField("VAL", pgtype.Int8OID)
	for _, tc := range []struct {
		name   string
		fields []pgconn.FieldDescription
	}{
		{"missing", []pgconn.FieldDescription{key}},
		{"extra", []pgconn.FieldDescription{key, number, dynamicField("other", pgtype.TextOID)}},
		{"duplicate", []pgconn.FieldDescription{key, key}},
		{"wrong case", []pgconn.FieldDescription{dynamicField("category", pgtype.TextOID), number}},
		{"wrong whitespace", []pgconn.FieldDescription{key, dynamicField(" VAL", pgtype.Int8OID)}},
		{"bytea key", []pgconn.FieldDescription{dynamicField("Category", pgtype.ByteaOID), number}},
		{"numeric key", []pgconn.FieldDescription{dynamicField("Category", pgtype.Int8OID), number}},
		{"text value", []pgconn.FieldDescription{key, dynamicField("VAL", pgtype.TextOID)}},
		{"boolean value", []pgconn.FieldDescription{key, dynamicField("VAL", pgtype.BoolOID)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &dynamicResult{fields: tc.fields}
			got, err := readDynamicRows(r, "Category", "VAL")
			if err == nil || got != nil || r.cursor != 0 || !r.closed {
				t.Errorf("result = %#v, error = %v, row advances = %d, cursor closed = %t", got, err, r.cursor, r.closed)
			}
		})
	}
}

func TestReadDynamicRowsRejectsWholeInvalidResult(t *testing.T) {
	for _, tc := range []struct {
		name     string
		key      any
		value    any
		valueOID uint32
		wantErr  string
	}{
		{"null key", nil, "1", pgtype.Int4OID, "NULL"},
		{"null value", "key", nil, pgtype.NumericOID, "NULL"},
		{"blank key", " \t\u00a0", "1", pgtype.Int4OID, "non-whitespace"},
		{"NUL key", "bad\x00key", "1", pgtype.Int4OID, "NUL"},
		{"invalid UTF-8 key", "\xff", "1", pgtype.Int4OID, "UTF-8"},
		{"oversize key", strings.Repeat("界", 86), "1", pgtype.Int4OID, "256 bytes"},
		{"duplicate key", "CPU", "2", pgtype.Int4OID, "duplicate"},
		{"double NaN", "key", "NaN", pgtype.Float8OID, "non-finite"},
		{"real infinity", "key", "Infinity", pgtype.Float4OID, "non-finite"},
		{"numeric NaN", "key", "NaN", pgtype.NumericOID, "non-finite"},
		{"numeric negative infinity", "key", "-Infinity", pgtype.NumericOID, "non-finite"},
		{"numeric overflow", "key", "1" + strings.Repeat("0", 500), pgtype.NumericOID, "float64"},
		{"malformed numeric payload", "key", "garbage", pgtype.NumericOID, "decode"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &dynamicResult{
				fields: []pgconn.FieldDescription{dynamicField("Category", pgtype.TextOID), dynamicField("VAL", tc.valueOID)},
				data:   [][]any{{"CPU", "1"}, {tc.key, tc.value}},
			}
			got, err := readDynamicRows(r, "Category", "VAL")
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) || got != nil || !r.closed {
				t.Errorf("result = %v, error = %v, cursor closed = %t, want no result and error containing %q", got, err, r.closed, tc.wantErr)
			}
		})
	}
}

func TestReadDynamicRowsLimits(t *testing.T) {
	fields := []pgconn.FieldDescription{dynamicField("Category", pgtype.TextOID), dynamicField("VAL", pgtype.Int4OID)}
	data := make([][]any, 257)
	for i := range data {
		data[i] = []any{fmt.Sprintf("key%d", i), "0"}
	}
	key256 := strings.Repeat("é", 128)
	data[0][0] = key256

	atLimit := &dynamicResult{fields: fields, data: data[:256]}
	got, err := readDynamicRows(atLimit, "Category", "VAL")
	if err != nil || len(got) != 256 || got[0] != (dynamic.Observation{Key: key256, Value: 0}) {
		t.Errorf("boundary result has %d rows, error = %v, want all 256 rows including the unmodified 256-byte key", len(got), err)
	}
	aboveLimit := &dynamicResult{fields: fields, data: data}
	got, err = readDynamicRows(aboveLimit, "Category", "VAL")
	if err == nil || got != nil || !strings.Contains(err.Error(), "256") {
		t.Errorf("oversize result has %d rows, error = %v, want no result and a row-limit error", len(got), err)
	}
}

func TestReadDynamicRowsReportsFinalCursorFailure(t *testing.T) {
	terminal := errors.New("stream interrupted after a complete row")
	r := &dynamicResult{
		fields:   []pgconn.FieldDescription{dynamicField("Category", pgtype.TextOID), dynamicField("VAL", pgtype.Int8OID)},
		data:     [][]any{{"CPU", "1"}},
		terminal: terminal,
	}
	got, err := readDynamicRows(r, "Category", "VAL")
	if !errors.Is(err, terminal) || got != nil || !r.closed {
		t.Errorf("result = %v, error = %v, cursor closed = %t, want complete rejection with terminal error", got, err, r.closed)
	}
}
