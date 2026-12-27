package postgres

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *dynamicResult) RawValues() [][]byte {
	row := r.data[r.cursor-1]
	raw := make([][]byte, len(row))
	for i, value := range row {
		if value != nil {
			raw[i] = []byte(value.(string))
		}
	}
	return raw
}

func TestGroupRows(t *testing.T) {
	outputs := []config.MetricOutput{
		{Name: "busy", Type: "gauge"},
		{Name: "commits", Type: "counter"},
		{Name: " Role ", Type: "text"},
		{Name: "stats", Type: "multi", Columns: map[string]config.MetricType{"active": "gauge", "total": "counter"}},
		{Name: "waits", Type: "dynamic", ValueType: "gauge"},
		{Name: "quiet", Type: "dynamic", ValueType: "counter"},
	}
	for _, tc := range []struct {
		name         string
		number, text uint32
	}{
		{"smallint", pgtype.Int2OID, pgtype.TextOID},
		{"integer", pgtype.Int4OID, pgtype.VarcharOID},
		{"bigint", pgtype.Int8OID, pgtype.BPCharOID},
		{"real", pgtype.Float4OID, pgtype.NameOID},
		{"double", pgtype.Float8OID, pgtype.TextOID},
		{"numeric", pgtype.NumericOID, pgtype.TextOID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := &dynamicResult{
				fields: []pgconn.FieldDescription{
					dynamicField("waits", pgtype.JSONBOID), dynamicField("stats", pgtype.JSONBOID),
					dynamicField(" Role ", tc.text), dynamicField("commits", tc.number),
					dynamicField("quiet", pgtype.JSONBOID), dynamicField("busy", pgtype.NumericOID),
				},
				data: [][]any{{`{" CPU ":1.5,"cpu":2}`, `{"active":0,"total":42}`, "  Réplica ☕ ", "12", "{}", "-0.125"}},
			}
			got, err := readGroupRows(rows, outputs)
			want := map[string]GroupValue{
				"busy":    {Number: -0.125},
				"commits": {Number: 12},
				" Role ":  {Text: "  Réplica ☕ "},
				"stats":   {Values: map[string]float64{"active": 0, "total": 42}},
				"waits":   {Values: map[string]float64{" CPU ": 1.5, "cpu": 2}},
				"quiet":   {Values: map[string]float64{}},
			}
			if err != nil || !reflect.DeepEqual(got, want) || !rows.closed {
				t.Errorf("result = %#v, error = %v, closed = %t, want %#v", got, err, rows.closed, want)
			}
		})
	}
}

func TestGroupAvailabilityEvidence(t *testing.T) {
	outputs := []config.MetricOutput{
		{Name: "sizes", Type: "dynamic", ValueType: "gauge", StatusMetric: "state"},
		{Name: "commits", Type: "counter"},
		{Name: "state", Type: "text"},
	}
	const zero = `{"db":0}`
	for _, tc := range []struct {
		state, family, peer any
		cause               string
	}{
		{"ok", zero, "42", ""},
		{"partial_privileges", zero, "42", ""},
		{"checksums_disabled", "{}", "42", ""},
		{"insufficient_privileges", "{}", "42", ""},
		{"unavailable", "{}", "42", ""},
		{"empty", "{}", "42", ""},
		{"private_text", "{}", "42", "status"},
		{"poll_failed", "{}", "42", "status"},
		{"missing_extension", "{}", "42", "status"},
		{"missing_extension", zero, "42", "status"},
		{"ok", "{}", "42", "status"},
		{"partial_privileges", "{}", "42", "status"},
		{"empty", zero, "42", "status"},
		{"checksums_disabled", zero, "42", "status"},
		{"insufficient_privileges", zero, "42", "status"},
		{"unavailable", zero, "42", "status"},
		{nil, "{}", "42", "NULL"},
		{"unavailable", nil, "42", "NULL"},
		{"unavailable", "null", "42", "NULL"},
		{"checksums_disabled", "{}", nil, "NULL"},
	} {
		t.Run(fmt.Sprint(tc.state, tc.family, tc.peer), func(t *testing.T) {
			rows := &dynamicResult{
				fields: []pgconn.FieldDescription{dynamicField("state", pgtype.TextOID), dynamicField("sizes", pgtype.JSONBOID), dynamicField("commits", pgtype.Int8OID)},
				data:   [][]any{{tc.state, tc.family, tc.peer}},
			}
			if tc.cause != "" {
				requireInvalidGroup(t, rows, outputs, tc.cause)
				return
			}
			row, err := readGroupRows(rows, outputs)
			if err != nil || row["commits"].Number != 42 || row["state"].Text != tc.state {
				t.Fatalf("group = %+v, error = %v", row, err)
			}
			if v, found := row["sizes"].Values["db"]; v != 0 || found != (tc.family == zero) {
				t.Errorf("family = %v, want %s", row["sizes"].Values, tc.family)
			}
		})
	}
}

func TestGroupOmissionSelection(t *testing.T) {
	outputs := []config.MetricOutput{
		{Name: "hits", Type: "dynamic", ValueType: "counter", MemberLimit: 256, OmittedMetric: "skipped"},
		{Name: "total", Type: "counter"},
		{Name: "skipped", Type: "gauge", ChangesOnly: true},
		{Name: "resets", Type: "dynamic", ValueType: "gauge"},
	}
	keys := make([]string, 257)
	for i := range keys {
		keys[i] = fmt.Sprintf(`"db%d":1`, i+1)
	}
	rows := func(members int) *dynamicResult {
		return &dynamicResult{
			fields: []pgconn.FieldDescription{
				dynamicField("skipped", pgtype.Int8OID), dynamicField("hits", pgtype.JSONBOID),
				dynamicField("resets", pgtype.JSONBOID), dynamicField("total", pgtype.Int8OID),
			},
			data: [][]any{{"1", "{" + strings.Join(keys[:members], ",") + "}", `{"db2":3}`, "257"}},
		}
	}
	got, err := readGroupRows(rows(256), outputs)
	if err != nil || len(got["hits"].Values) != 256 || got["hits"].Values["db256"] != 1 || got["skipped"].Number != 1 ||
		got["total"].Number != 257 || len(got["resets"].Values) != 1 {
		t.Errorf("lost bounded selection, sparse resets or full total: %v", err)
	}
	requireInvalidGroup(t, rows(257), outputs, "256")
	canceled := rows(256)
	canceled.terminal = context.Canceled
	if got, err := readGroupRows(canceled, outputs); got != nil || !errors.Is(err, context.Canceled) || !canceled.closed {
		t.Errorf("canceled group returned %d values, error %v, closed %t", len(got), err, canceled.closed)
	}
}

func TestGroupOmissionValidation(t *testing.T) {
	outputs := []config.MetricOutput{
		{Name: "hits", Type: "dynamic", ValueType: "counter", MemberLimit: 1, OmittedMetric: "skipped"},
		{Name: "skipped", Type: "gauge", ChangesOnly: true},
		{Name: "reads", Type: "dynamic", ValueType: "counter", MemberLimit: 1, OmittedMetric: "skipped"},
		{Name: "total", Type: "counter"},
	}
	const hits, reads = `{"private_db":1}`, `{"private_db":0}`
	for _, tc := range []struct {
		name                      string
		oid                       uint32
		count, hits, reads, total any
		want                      float64
		cause                     string
	}{
		{"smallint", pgtype.Int2OID, "1", hits, reads, "42", 1, ""},
		{"integer", pgtype.Int4OID, "0", "{}", "{}", "0", 0, ""},
		{"bigint", pgtype.Int8OID, "9007199254740991", hits, reads, "42", 9007199254740991, ""},
		{"large", pgtype.Int8OID, "9007199254740992", hits, reads, "42", 0, "omission"},
		{"negative", pgtype.Int8OID, "-1", hits, reads, "42", 0, "omission"},
		{"float", pgtype.Float8OID, "1", hits, reads, "42", 0, "integer"},
		{"rounded numeric", pgtype.NumericOID, "1.00000000000000001", hits, reads, "42", 0, "integer"},
		{"null", pgtype.Int8OID, nil, hits, reads, "42", 0, "NULL"},
		{"unfilled", pgtype.Int8OID, "1", "{}", "{}", "42", 0, "selection"},
		{"oversize", pgtype.Int8OID, "0", `{"a":1,"b":2}`, reads, "42", 0, "selection"},
		{"different keys", pgtype.Int8OID, "1", hits, `{"private_other":0}`, "42", 0, "keys"},
		{"different sizes", pgtype.Int8OID, "0", "{}", reads, "42", 0, "keys"},
		{"invalid peer", pgtype.Int8OID, "1", hits, reads, nil, 0, "NULL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := &dynamicResult{
				fields: []pgconn.FieldDescription{
					dynamicField("skipped", tc.oid), dynamicField("reads", pgtype.JSONBOID),
					dynamicField("hits", pgtype.JSONBOID), dynamicField("total", pgtype.Int8OID),
				},
				data: [][]any{{tc.count, tc.reads, tc.hits, tc.total}},
			}
			if tc.cause != "" {
				requireInvalidGroup(t, rows, outputs, tc.cause)
				return
			}
			got, err := readGroupRows(rows, outputs)
			if err != nil || len(got) != 4 || got["skipped"].Number != tc.want {
				t.Errorf("got %v, error %v", got, err)
			}
		})
	}
}

func TestGroupRowsPreserveReplacementCharacter(t *testing.T) {
	outputs := []config.MetricOutput{
		{Name: "waits", Type: "dynamic", ValueType: "gauge"},
		{Name: "n", Type: "gauge"},
	}
	rows := &dynamicResult{
		fields: []pgconn.FieldDescription{
			{Name: "n", DataTypeOID: pgtype.Int2OID, Format: pgtype.BinaryFormatCode},
			{Name: "waits", DataTypeOID: pgtype.JSONBOID, Format: pgtype.BinaryFormatCode},
		},
		data: [][]any{{"\xff\xff", "\x01{\"\ufffd\":2}"}},
	}
	got, err := readGroupRows(rows, outputs)
	if err != nil || got["n"].Number != -1 || got["waits"].Values["\ufffd"] != 2 {
		t.Fatalf("result = %#v, error = %v, want -1 and a valid U+FFFD key", got, err)
	}
}

func TestGroupRowsRejectInvalidShape(t *testing.T) {
	outputs := []config.MetricOutput{{Name: "private_alias", Type: "text"}, {Name: "count", Type: "counter"}}
	label, count := dynamicField("private_alias", pgtype.TextOID), dynamicField("count", pgtype.Int8OID)
	pair := []pgconn.FieldDescription{label, count}
	row := []any{"private_value", "1"}
	for _, tc := range []struct {
		name, cause string
		fields      []pgconn.FieldDescription
		data        [][]any
	}{
		{"no columns", "column", nil, nil},
		{"missing", "column", []pgconn.FieldDescription{label}, nil},
		{"extra", "column", []pgconn.FieldDescription{label, count, count}, nil},
		{"duplicate", "column", []pgconn.FieldDescription{label, label}, nil},
		{"wrong case", "column", []pgconn.FieldDescription{dynamicField("Private_alias", pgtype.TextOID), count}, nil},
		{"whitespace", "column", []pgconn.FieldDescription{dynamicField("private_alias ", pgtype.TextOID), count}, nil},
		{"unrecognized", "column", []pgconn.FieldDescription{dynamicField("private_other", pgtype.TextOID), count}, nil},
		{"no rows", "row", pair, nil},
		{"extra row", "row", pair, [][]any{row, row}},
		{"short row", "value", pair, [][]any{{"private_value"}}},
		{"null text", "NULL", pair, [][]any{{nil, "1"}}},
		{"null number", "NULL", pair, [][]any{{"private_value", nil}}},
		{"invalid UTF-8", "UTF-8", pair, [][]any{{"private_value\xff", "1"}}},
		{"decode failure", "decode", pair, [][]any{{"private_value", "private_number"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := &dynamicResult{fields: tc.fields, data: tc.data}
			requireInvalidGroup(t, rows, outputs, tc.cause)
		})
	}
}

func TestGroupRowsRejectInvalidValues(t *testing.T) {
	num := config.MetricOutput{Name: "n", Type: "gauge"}
	label := config.MetricOutput{Name: "label", Type: "text"}
	multi := config.MetricOutput{Name: "multi", Type: "multi", Columns: map[string]config.MetricType{"a": "gauge"}}
	replacement := config.MetricOutput{Name: "multi", Type: "multi", Columns: map[string]config.MetricType{"\ufffd": "gauge"}}
	family := config.MetricOutput{Name: "family", Type: "dynamic", ValueType: "gauge"}
	for _, tc := range []struct {
		name  string
		out   config.MetricOutput
		oid   uint32
		raw   any
		cause string
	}{
		{"text number", num, pgtype.TextOID, "1", "type"},
		{"bytea number", num, pgtype.ByteaOID, "1", "type"},
		{"jsonb number", num, pgtype.JSONBOID, "1", "type"},
		{"array", num, pgtype.Int4ArrayOID, "{1}", "type"},
		{"floating NaN", num, pgtype.Float4OID, "NaN", "finite"},
		{"floating infinity", num, pgtype.Float8OID, "-Infinity", "finite"},
		{"numeric NaN", num, pgtype.NumericOID, "NaN", "finite"},
		{"numeric infinity", num, pgtype.NumericOID, "Infinity", "finite"},
		{"numeric overflow", num, pgtype.NumericOID, "1" + strings.Repeat("0", 500), "numeric"},
		{"jsonb text", label, pgtype.JSONBOID, `"private_text"`, "type"},
		{"number as text", label, pgtype.Int4OID, "1", "type"},
		{"text object", multi, pgtype.TextOID, `{"a":1}`, "type"},
		{"json object", family, pgtype.JSONOID, `{"a":1}`, "type"},
		{"null object", multi, pgtype.JSONBOID, nil, "NULL"},
		{"json null", family, pgtype.JSONBOID, "null", "NULL"},
		{"json scalar", family, pgtype.JSONBOID, "1", "object"},
		{"json array", multi, pgtype.JSONBOID, "[]", "object"},
		{"broken object", family, pgtype.JSONBOID, `{"private_key":`, "decode"},
		{"missing child", multi, pgtype.JSONBOID, `{}`, "keys"},
		{"extra child", multi, pgtype.JSONBOID, `{"a":1,"private_key":1}`, "keys"},
		{"wrong child", multi, pgtype.JSONBOID, `{"private_key":1}`, "keys"},
		{"null child", multi, pgtype.JSONBOID, `{"a":null}`, "number"},
		{"nested object", family, pgtype.JSONBOID, `{"private_key":{"a":1}}`, "number"},
		{"nested array", family, pgtype.JSONBOID, `{"private_key":[1]}`, "number"},
		{"boolean", family, pgtype.JSONBOID, `{"private_key":true}`, "number"},
		{"numeric string", multi, pgtype.JSONBOID, `{"a":"1"}`, "number"},
		{"overflow", family, pgtype.JSONBOID, `{"private_key":1e999}`, "decode"},
		{"blank key", family, pgtype.JSONBOID, `{" ":1}`, "key"},
		{"malformed dynamic keys", family, pgtype.JSONBOID, "{\"private_\xe9\":1,\"private_\xe8\":2}", "UTF-8"},
		{"malformed multi key", replacement, pgtype.JSONBOID, "{\"\xff\":1}", "UTF-8"},
		{"NUL key", family, pgtype.JSONBOID, `{"private_key\u0000":1}`, "key"},
		{"oversize key", family, pgtype.JSONBOID, `{"` + strings.Repeat("é", 129) + `":1}`, "key"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := &dynamicResult{
				fields: []pgconn.FieldDescription{dynamicField("ok", pgtype.TextOID), dynamicField(tc.out.Name, tc.oid)},
				data:   [][]any{{"private_value", tc.raw}},
			}
			requireInvalidGroup(t, rows, []config.MetricOutput{{Name: "ok", Type: "text"}, tc.out}, tc.cause)
		})
	}
}

func requireInvalidGroup(t *testing.T, rows *dynamicResult, outputs []config.MetricOutput, cause string) {
	t.Helper()
	got, err := readGroupRows(rows, outputs)
	d := Diagnose(err)
	if err == nil || got != nil || !rows.closed || !strings.Contains(d.Cause, cause) {
		t.Fatalf("result = %#v, error = %v, diagnostic = %+v, closed = %t, want rejection for %q", got, err, d, rows.closed, cause)
	}
	if strings.Contains(strings.ToLower(err.Error()+d.Cause), "private") {
		t.Errorf("private data exposed in %v or %+v", err, d)
	}
}

func TestGroupRowsDynamicLimits(t *testing.T) {
	outputs := []config.MetricOutput{{Name: "waits", Type: "dynamic", ValueType: "gauge"}}
	key := strings.Repeat("é", 128)
	entries := []string{fmt.Sprintf("%q:1", key)}
	for i := 1; i <= 256; i++ {
		entries = append(entries, fmt.Sprintf(`"k%d":0`, i))
	}
	rows := func(n int) *dynamicResult {
		return &dynamicResult{
			fields: []pgconn.FieldDescription{dynamicField("waits", pgtype.JSONBOID)},
			data:   [][]any{{"{" + strings.Join(entries[:n], ",") + "}"}},
		}
	}
	got, err := readGroupRows(rows(256), outputs)
	if err != nil || len(got["waits"].Values) != 256 || got["waits"].Values[key] != 1 {
		t.Errorf("got %d values and error %v, want 256 values including the 256-byte key", len(got["waits"].Values), err)
	}
	requireInvalidGroup(t, rows(257), outputs, "256")
}

func TestGroupRowsCursorFailure(t *testing.T) {
	outputs := []config.MetricOutput{{Name: "label", Type: "text"}}
	fields := []pgconn.FieldDescription{dynamicField("label", pgtype.TextOID)}
	terminal := &pgconn.PgError{Code: "42501", Message: "private driver error"}
	for _, rows := range []*dynamicResult{
		{terminal: terminal},
		{fields: fields, terminal: terminal},
		{fields: fields, data: [][]any{{"private_value"}}, terminal: terminal},
		{fields: fields, data: [][]any{{nil}}, terminal: terminal},
	} {
		got, err := readGroupRows(rows, outputs)
		d := Diagnose(err)
		if got != nil || !errors.Is(err, terminal) || !rows.closed || d.SQLState != "42501" || d.Cause != "insufficient privilege" || strings.Contains(err.Error(), "private") {
			t.Errorf("result = %#v, error = %v, diagnostic = %+v, closed = %t, want safe cursor failure", got, err, d, rows.closed)
		}
	}
}

func TestQueryGroupStatementFailure(t *testing.T) {
	var calls atomic.Int32
	peer := loginPeer{query: func() string { calls.Add(1); return "42501" }}
	p := peer.open(t, 1, 2*time.Second)
	outputs := []config.MetricOutput{{Name: "a", Type: "gauge"}, {Name: "b", Type: "text"}}
	got, err := p.QueryGroup(t.Context(), "SELECT private_query", outputs)
	d := Diagnose(err)
	if got != nil || err == nil || d.SQLState != "42501" || d.Cause != "insufficient privilege" || strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), "secret") {
		t.Errorf("result = %#v, error = %v, diagnostic = %+v, want a safe statement failure", got, err, d)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	got, err = p.QueryGroup(ctx, "SELECT private_query", outputs)
	if got != nil || !errors.Is(err, context.Canceled) || calls.Load() != 1 {
		t.Errorf("result = %#v, error = %v, calls = %d, want cancellation before a second query", got, err, calls.Load())
	}
}
