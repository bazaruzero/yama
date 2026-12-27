package config

import (
	"fmt"
	"strings"
	"testing"
)

func TestRecordsAnchorPrivacy(t *testing.T) {
	const prefix = "metrics: [{query: &sql SELECT private_sql, "
	t.Run("standalone records", func(t *testing.T) {
		path := writeTemp(t, prefix+"name: *sql, type: records}]")
		_, err := LoadMetrics(path)
		if err != nil && strings.Contains(err.Error(), "private_sql") {
			t.Fatal("standalone records diagnostic exposed SQL")
		}
		requireStartupError(t, err, path, "metric #1", "name")
	})
	const standalone = prefix + "name: *sql, type: text"
	for _, field := range []string{"fields", "record_key"} {
		t.Run(field, func(t *testing.T) {
			path := writeTemp(t, standalone+", "+field+": null}]")
			_, err := LoadMetrics(path)
			requireStartupError(t, err, path, field)
			if strings.Contains(err.Error(), "private_sql") {
				t.Fatalf("standalone %s diagnostic exposed SQL", field)
			}
		})
	}
	// Keep legacy standalone aliases and ordinary field aliases working.
	if _, err := LoadMetrics(writeTemp(t, standalone+"}]")); err != nil {
		t.Fatal("unrelated standalone alias rejected")
	}
	const group = prefix + "name: progress, type: group, outputs: [{type: records, "
	for _, tc := range []struct{ settings, field string }{
		{"name: work, record_key: *sql, fields: {id: text}", "record_key"},
		{"name: work, record_key: *sql, fields: {*sql : text}", "fields"},
		{"name: *sql, record_key: id, fields: {id: text}", "name"},
		{"name: work, record_key: &id id, fields: {*id : text}", ""},
	} {
		path := writeTemp(t, group+tc.settings+"}]}]")
		_, err := LoadMetrics(path)
		if tc.field == "" {
			if err != nil {
				t.Fatal(err)
			}
			continue
		}
		requireStartupError(t, err, path, "progress", tc.field)
		if strings.Contains(err.Error(), "private_sql") {
			t.Fatalf("records %s diagnostic exposed SQL", tc.field)
		}
	}
}

func TestRecordsDeclarations(t *testing.T) {
	const group = "metrics: [{name: progress, enabled: false, type: group, query: &sql private_sql, outputs: [{name: work, "
	const records = "type: records, "
	const keyed = records + "record_key: id, fields: "
	columns := []string{"id: text"}
	for i := range 32 {
		columns = append(columns, fmt.Sprintf("n%d: number", i))
	}
	longest := strings.Repeat("é", 128)
	for i, tc := range []struct{ output, field string }{
		{keyed + "{id: text}", ""},
		{keyed + "{id: text, " + longest + ": number}", ""},
		{keyed + "{" + strings.Join(columns[:32], ", ") + "}", ""},
		{keyed + "{" + strings.Join(columns, ", ") + "}", "fields"},
		{keyed + "{id: text, " + longest + "x: number}", "fields"},
		{keyed + "{id: text, id: text}", "fields"},
		{keyed + "{id: text, ' ': text}", "fields"},
		{keyed + `{id: text, "bad\0name": number}`, "fields"},
		{keyed + "{id: text, *sql : text}", "fields"},
		{keyed + "{id: text, 3: number}", "fields"},
		{keyed + "{id: text, n: null}", "fields"},
		{keyed + "{id: text, n: gauge}", "fields"},
		{keyed + "{}", "fields"},
		{keyed + "null", "fields"},
		{keyed + "[id]", "fields"},
		{records + "record_key: id", "fields"},
		{records + "fields: {id: text}", "record_key"},
		{records + "record_key: null, fields: {id: text}", "record_key"},
		{keyed + "{id: number}", "record_key"},
		{keyed + "{ID: text}", "record_key"},
		{"type: text, record_key: id", "record_key"},
		{"type: gauge, fields: {id: text}", "fields"},
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			path := writeTemp(t, group+tc.output+"}]}]")
			_, err := LoadMetrics(path)
			if tc.field == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			requireStartupError(t, err, path, "progress", tc.field)
			if strings.Contains(err.Error(), "private_sql") {
				t.Fatal("exposed aliased SQL")
			}
		})
	}
	for _, field := range []string{"fields", "record_key"} {
		path := writeTemp(t, "metrics: [{name: standalone, type: text, query: SELECT 1, "+field+": null}]")
		_, err := LoadMetrics(path)
		requireStartupError(t, err, path, "standalone", field)
	}
}
