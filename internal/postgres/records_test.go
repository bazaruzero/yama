package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/records"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestRecordsGroup(t *testing.T) {
	outputs := []config.MetricOutput{
		{Name: "count", Type: "gauge"},
		{Name: "work", Type: "records", RecordKey: "id", Fields: []records.Field{
			{Name: "n", Type: "number"}, {Name: "id", Type: "text"}, {Name: "state", Type: "text"},
		}},
	}
	row := func(raw any) *dynamicResult {
		return &dynamicResult{
			fields: []pgconn.FieldDescription{dynamicField("work", pgtype.JSONBOID), dynamicField("count", pgtype.Int8OID)},
			data:   [][]any{{raw, "42"}},
		}
	}
	const prefix = `{"format":"yama.records.v1","key":"id","fields":[{"name":"n","type":"number"},{"name":"id","type":"text"},{"name":"state","type":"text"}],"rows":`
	const a = `{"id":" A ","n":0,"state":""}`
	const b = `{"state":"β","n":-2.75,"id":"A"}`
	const want = prefix + `[[0," A ",""],[-2.75,"A","β"]]}`
	for _, tc := range []struct{ raw, want string }{
		{"[" + a + "," + b + "]", want}, {"[" + b + "," + a + "]", want},
		{"[]", prefix + "[]}"},
		{strings.Repeat(" ", 256*1024-2) + "[]", prefix + "[]}"},
	} {
		got, err := readGroupRows(row(tc.raw), outputs)
		if err != nil || got["work"].Text != tc.want || got["count"].Number != 42 {
			t.Errorf("got %v, %v, want %q and count 42", got, err, tc.want)
		}
	}
	binary := row("\x01[]")
	binary.fields[0].Format = pgtype.BinaryFormatCode
	if got, err := readGroupRows(binary, outputs); err != nil || got["work"].Text != prefix+"[]}" {
		t.Errorf("binary JSONB: %v, %v", got, err)
	}
	canceled := row("[]")
	canceled.terminal = context.Canceled
	if got, err := readGroupRows(canceled, outputs); got != nil || !errors.Is(err, context.Canceled) || !canceled.closed {
		t.Errorf("canceled after row: %v, %v", got, err)
	}
	other := row("[]")
	other.fields[0].DataTypeOID = pgtype.JSONOID
	requireInvalidGroup(t, other, outputs, "type")
	requireInvalidGroup(t, row(nil), outputs, "NULL")
	requireInvalidGroup(t, row("[]"+strings.Repeat(" ", 256*1024-1)), outputs, "256 KiB")
	requireInvalidGroup(t, row(strings.Repeat("x", 256*1024+1)), outputs, "256 KiB")
	for _, raw := range []string{"{}", "null", `"private"`, "[null]", "[true]", "[[1]]", "[" + a + "," + a + "]", `[{"id":"a","id":"b","n":1,"state":"ok"}]`, `[{"id":"\ud800","n":1,"state":"ok"}]`} {
		requireInvalidGroup(t, row(raw), outputs, "records")
	}
	for _, bad := range []string{
		`{"id":"private","state":""}`,
		`{"id":"private","n":0,"state":"","x":1}`,
		`{"id":"private","n":0,"State":""}`,
		`{"id":2,"n":0,"state":""}`,
		`{"id":" ","n":0,"state":""}`,
		`{"id":"private\u0000","n":0,"state":""}`,
		`{"id":"` + strings.Repeat("é", 129) + `","n":1,"state":""}`,
		`{"id":"private","n":null,"state":""}`,
		`{"id":"private","n":"0","state":""}`,
		`{"id":"private","n":true,"state":""}`,
		`{"id":"private","n":[],"state":""}`,
		`{"id":"private","n":{},"state":""}`,
		`{"id":"private","n":0,"state":null}`,
	} {
		requireInvalidGroup(t, row("["+a+","+bad+"]"), outputs, "records")
	}
	requireInvalidGroup(t, row(`[{"id":"private","n":1e999,"state":""}]`), outputs, "decode")
	requireInvalidGroup(t, row("[\"\xff\"]"), outputs, "UTF-8")
	entries := []string{`{"id":"` + strings.Repeat("é", 128) + `","n":1,"state":""}`}
	for i := 1; i <= 256; i++ {
		entries = append(entries, fmt.Sprintf(`{"id":"%d","n":1,"state":""}`, i))
	}
	if _, err := readGroupRows(row("["+strings.Join(entries[:256], ",")+"]"), outputs); err != nil {
		t.Fatal(err)
	}
	requireInvalidGroup(t, row("["+strings.Join(entries, ",")+"]"), outputs, "records")
	const overhead = prefix + `[[0,"a",""]]}`
	fill := strings.Repeat("x", 64*1024-len(overhead))
	payload := func(text string) string { return `[{"id":"a","n":0,"state":"` + text + `"}]` }
	if got, err := readGroupRows(row(payload(fill)), outputs); err != nil || len(got["work"].Text) != 64*1024 {
		t.Errorf("64 KiB snapshot, %v", err)
	}
	requireInvalidGroup(t, row(payload(fill+"x")), outputs, "records")
}
