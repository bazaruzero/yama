package postgres

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"maps"
	"math"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/records"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// GroupValue holds a numeric scalar, text scalar or numeric object according
// to the declared type of a group output.
type GroupValue struct {
	Number float64
	Text   string
	Values map[string]float64
}

// QueryGroup executes a shared query and validates the complete observation.
func (p *Pool) QueryGroup(ctx context.Context, query string, outputs []config.MetricOutput) (map[string]GroupValue, error) {
	rows, err := p.query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	result, err := readGroupRows(rows, outputs)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

type groupRows interface {
	valueRows
	RawValues() [][]byte
}

func readGroupRows(rows groupRows, outputs []config.MetricOutput) (result map[string]GroupValue, err error) {
	// A server error can arrive on close, even without metadata or after a
	// complete row. Keep its SQLSTATE and cause without rendering driver text.
	defer func() {
		rows.Close()
		if terminal := rows.Err(); terminal != nil {
			result, err = nil, connectionError{cause: terminal}
		}
	}()

	fields := rows.FieldDescriptions()
	columns, err := groupColumns(fields, outputs)
	if err != nil {
		return nil, err
	}
	if !rows.Next() {
		return nil, invalidResult("group query must return exactly 1 row, got 0")
	}
	raw := rows.RawValues()
	if len(raw) != len(fields) {
		return nil, invalidResult("group row must contain %d values, got %d", len(fields), len(raw))
	}
	// Bound the raw column before asking pgx to decode any part of the row.
	for i, out := range outputs {
		if out.Type != config.MetricTypeRecords {
			continue
		}
		col := columns[i]
		data := raw[col]
		if len(data) > 256<<10 {
			return nil, invalidResult("group records column exceeds 256 KiB")
		}
		if data != nil {
			if fields[col].Format == pgtype.BinaryFormatCode && len(data) > 0 {
				data = data[1:] // pgx checks the JSONB protocol version.
			}
			// The default pgx codec otherwise merges duplicate object names
			// and replaces invalid Unicode with the replacement character.
			if !jsontext.Value(data).IsValid() {
				return nil, invalidResult("group records must be valid UTF-8 JSON")
			}
		}
	}
	// JSON decoding replaces invalid UTF-8 with U+FFFD, which can merge distinct keys.
	for i, field := range fields {
		if field.DataTypeOID == pgtype.JSONBOID && !utf8.Valid(raw[i]) {
			return nil, invalidResult("group JSONB must be valid UTF-8")
		}
	}
	values, err := rows.Values()
	if err != nil {
		return nil, invalidResult("cannot decode group row")
	}
	if len(values) != len(outputs) {
		return nil, invalidResult("group row must contain %d values, got %d", len(outputs), len(values))
	}
	result = make(map[string]GroupValue, len(outputs))
	for i, out := range outputs {
		value, err := decodeGroupValue(out, values[columns[i]])
		if err != nil {
			return nil, err
		}
		result[out.Name] = value
	}
	if err := validateGroupFamilies(outputs, result); err != nil {
		return nil, err
	}
	if rows.Next() {
		return nil, invalidResult("group query returned more than 1 row")
	}
	return result, nil
}

func validateGroupFamilies(outputs []config.MetricOutput, result map[string]GroupValue) error {
	selected := make(map[string]map[string]float64)
	for _, out := range outputs {
		values := result[out.Name].Values
		if out.StatusMetric != "" && !dynamic.MatchesSnapshot(result[out.StatusMetric].Text, len(values)) {
			return invalidResult("invalid or inconsistent group status")
		}
		name := out.OmittedMetric
		if name == "" {
			continue
		}
		count := result[name].Number
		if !dynamic.ValidOmissionCount(count) {
			return invalidResult("invalid group omission count")
		}
		if len(values) > out.MemberLimit || count > 0 && len(values) != out.MemberLimit {
			return invalidResult("group selection inconsistent with member_limit or omission count")
		}
		// Sharing a count requires identical keys, irrespective of their values.
		if peer, ok := selected[name]; ok && !maps.EqualFunc(peer, values, func(float64, float64) bool { return true }) {
			return invalidResult("group selection keys differ for a shared omission count")
		}
		selected[name] = values
	}
	return nil
}

// Match each output once before asking pgx to decode any values.
func groupColumns(fields []pgconn.FieldDescription, outputs []config.MetricOutput) ([]int, error) {
	if len(outputs) == 0 || len(fields) != len(outputs) {
		return nil, invalidResult("group query must return one column per output")
	}
	byName := make(map[string]int, len(fields))
	for i, field := range fields {
		byName[field.Name] = i
	}
	// A floating-point or numeric result could round to an integer on decode.
	for _, out := range outputs {
		if out.OmittedMetric == "" {
			continue
		}
		col, ok := byName[out.OmittedMetric]
		if !ok {
			return nil, invalidResult("missing group omission column")
		}
		switch fields[col].DataTypeOID {
		case pgtype.Int2OID, pgtype.Int4OID, pgtype.Int8OID:
		default:
			return nil, invalidResult("group omission count must have a PostgreSQL integer type")
		}
	}
	columns := make([]int, len(outputs))
	for i, out := range outputs {
		col, ok := byName[out.Name]
		if !ok {
			return nil, invalidResult("group column aliases must match all outputs exactly once")
		}
		delete(byName, out.Name)
		if !groupColumnType(out.Type, fields[col].DataTypeOID) {
			return nil, invalidResult("group column %d has incompatible PostgreSQL type", col+1)
		}
		columns[i] = col
	}
	return columns, nil
}

func groupColumnType(kind config.MetricType, oid uint32) bool {
	switch kind {
	case config.MetricTypeCounter, config.MetricTypeGauge:
		switch oid {
		case pgtype.Int2OID, pgtype.Int4OID, pgtype.Int8OID, pgtype.Float4OID, pgtype.Float8OID, pgtype.NumericOID:
			return true
		}
	case config.MetricTypeText:
		switch oid {
		case pgtype.TextOID, pgtype.VarcharOID, pgtype.BPCharOID, pgtype.NameOID:
			return true
		}
	case config.MetricTypeMulti, config.MetricTypeDynamic, config.MetricTypeRecords:
		return oid == pgtype.JSONBOID
	}
	return false
}

func decodeGroupValue(out config.MetricOutput, raw any) (GroupValue, error) {
	if raw == nil {
		if out.Type == config.MetricTypeRecords {
			return GroupValue{}, invalidResult("unexpected NULL in group records")
		}
		return GroupValue{}, invalidResult("unexpected NULL in group result")
	}
	switch out.Type {
	case config.MetricTypeGauge, config.MetricTypeCounter:
		if small, ok := raw.(int16); ok {
			raw = int32(small)
		}
		number, err := toFloat64(raw)
		if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
			return GroupValue{}, invalidResult("numeric group result must be finite")
		}
		return GroupValue{Number: number}, nil
	case config.MetricTypeText:
		text, ok := raw.(string)
		if !ok || !utf8.ValidString(text) {
			return GroupValue{}, invalidResult("group text must be valid UTF-8")
		}
		return GroupValue{Text: text}, nil
	case config.MetricTypeRecords:
		text, err := records.Encode(out.RecordKey, out.Fields, raw)
		if err != nil {
			return GroupValue{}, invalidResult("group records: %v", err)
		}
		return GroupValue{Text: text}, nil
	default:
		return decodeGroupObject(out, raw)
	}
}

func decodeGroupObject(out config.MetricOutput, raw any) (GroupValue, error) {
	object, ok := raw.(map[string]any)
	if !ok || object == nil {
		return GroupValue{}, invalidResult("expected a JSONB object")
	}
	if out.Type == config.MetricTypeMulti && len(object) != len(out.Columns) {
		return GroupValue{}, invalidResult("multi object keys must match declared columns")
	}
	if out.Type == config.MetricTypeDynamic && len(object) > dynamic.MaxRows {
		return GroupValue{}, invalidResult("dynamic object exceeds %d keys", dynamic.MaxRows)
	}
	values := make(map[string]float64, len(object))
	for key, rawValue := range object {
		if out.Type == config.MetricTypeMulti {
			if _, ok := out.Columns[key]; !ok {
				return GroupValue{}, invalidResult("multi object keys must match declared columns")
			}
		} else if err := dynamic.ValidateKey(key); err != nil {
			return GroupValue{}, invalidResult("dynamic object: %v", err)
		}
		value, ok := rawValue.(float64)
		if !ok || math.IsNaN(value) || math.IsInf(value, 0) {
			return GroupValue{}, invalidResult("JSONB object values must be finite numbers")
		}
		values[key] = value
	}
	return GroupValue{Values: values}, nil
}
