package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgproto3"
)

func TestCheckTemplateAutoBytesAndDurations(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, "config.yaml", testAgent)
	writeFile(t, "metrics.yaml", `metrics:
  - {name: size, type: gauge, query: SELECT 1}
  - {name: io, type: multi, columns: {read: counter, write: counter}, query: SELECT 1}
  - {name: writes, type: dynamic, value_type: counter, key_column: id, value_column: n, query: SELECT 1}
`)
	for _, tc := range []struct{ fields, want string }{
		{"metric: [io.read, io.write], column_chart: true, rate: true, convert: {from: bytes, to: auto_iec}", ""},
		{"metric: [io.read, size], rate: true, convert: {from: bytes, to: auto_iec}", "metric"},
		{"family: writes, chart: stacked_area, delta: true, convert: {from: milliseconds, to: auto_duration}", ""},
		{"family: writes, chart: line, rate: true, sum_members: true, convert: {from: milliseconds, to: auto_duration}", ""},
		{"metric: size, convert: {from: microseconds, to: auto_duration}, unit: ''", "unit"},
		{"metric: size, convert: {from: bytes, to: auto_duration}", "options"},
		{"metric: size, rate: true, convert: {from: seconds, to: auto_duration}", "metric"},
		{"family: writes, chart: line, rate: true, sum_members: true, convert: {from: bytes, to: auto_si}", ""},
		{"metric: size, convert: {from: bytes, to: auto_si}, unit: ''", "unit"},
		{"metric: size, rate: true, convert: {from: bytes, to: auto_iec}", "metric"},
		{"family: writes, chart: line, change: {lookback: 1m}, convert: {from: bytes, to: auto_si}", "family"},
	} {
		writeFile(t, "graphs.yaml", `graphs:
  - {name: Size, metric: size, convert: {from: bytes, to: auto_iec}}
  - {name: Other, `+tc.fields+"}")
		var out, diagnostic bytes.Buffer
		code := checkMonitoring(t.Context(), "config.yaml", "metrics.yaml", "graphs.yaml", false, &out, &diagnostic)
		if tc.want == "" {
			if code != 0 || !strings.Contains(out.String(), "graphs=2 enabled=3 disabled=0 executed=0") {
				t.Errorf("offline check failed: %s %s", out.String(), diagnostic.String())
			}
		} else if code != 78 || !strings.Contains(diagnostic.String(), "file=graphs graph=2 field="+tc.want) {
			t.Errorf("%s: want %s diagnostic, got %d %s", tc.fields, tc.want, code, diagnostic.String())
		}
	}
}

func TestCheckCommand(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "yama.exe")
	if data, err := exec.Command("go", "build", "-buildvcs=false", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build yama: %v: %s", err, data)
	}
	run := func(t *testing.T, success bool, want string, args ...string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, binary, args...)
		var out, diagnostic bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &diagnostic
		err := cmd.Run()
		got := diagnostic.String()
		if success {
			got = out.String()
		}
		if (err == nil) != success || ctx.Err() != nil || !strings.Contains(got, want) ||
			success && diagnostic.Len() != 0 || strings.Contains(out.String()+diagnostic.String(), "secret") {
			t.Fatalf("%v: exit %v, want %q, stdout %q, stderr %q", args, err, want, out.String(), diagnostic.String())
		}
	}
	t.Run("mode conflicts", func(t *testing.T) {
		t.Chdir(t.TempDir())
		for _, args := range [][]string{
			{"--graphs", "graphs.yaml"}, {"--graphs="}, {"--check-template", "--check-fixture"},
			{"--version", "--check-template"}, {"--check-fixture", "--version"}, {"--check-template", "unexpected"},
		} {
			run(t, false, "invalid", args...)
		}
		run(t, true, "yama ", "--version", "--config", "missing")
		run(t, false, "startup_failed", "--config", "missing")
	})
	t.Run("tracked examples", func(t *testing.T) {
		t.Chdir("../..")
		run(t, true, "mode=template status=ok", "--check-template", "--config", "configs/config.yaml.example",
			"--metrics", "configs/metrics.yaml.example", "--graphs", "configs/graphs.yaml.example")
	})
	t.Run("group and SQL directory", func(t *testing.T) {
		t.Chdir(t.TempDir())
		if err := os.Mkdir("sql", 0700); err != nil {
			t.Fatal(err)
		}
		writeFile(t, "config.yaml", "postgres: {host: localhost, user: monitor}\nsql_dir: ./sql\n")
		writeFile(t, "sql/activity.sql", "SELECT 1 AS sessions")
		writeFile(t, "metrics.yaml", `metrics:
  - name: activity
    type: group
    query: {file: activity.sql}
    outputs: [{name: sessions, type: gauge}]
`)
		writeFile(t, "graphs.yaml", "graphs: [{name: Sessions, metric: sessions}]")
		run(t, true, "graphs=1 enabled=1 disabled=0 executed=0", "--check-template")
	})
	t.Run("safe YAML location", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeFile(t, "config.yaml", testAgent)
		writeFile(t, "metrics.yaml", "metrics: []")
		for _, option := range []string{"config", "metrics", "graphs"} {
			writeFile(t, "bad", "# comment\nsecret_field: secret_value")
			run(t, false, "file="+option+" line=2", "--check-template", "--"+option, "bad")
		}
		writeFile(t, "bad", "graphs:\n  - name: secret_graph\n    metric: secret_metric\n    secret_field: secret_value")
		run(t, false, "file=graphs line=4", "--check-template", "--graphs", "bad")
		writeFile(t, "bad", "graphs:\n  - name: secret_graph\n    metric: ]")
		// The decoder reports where the malformed mapping began.
		run(t, false, "file=graphs line=2", "--check-fixture", "--graphs", "bad")
	})
	t.Run("category diagnostics", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeFile(t, "config.yaml", testAgent)
		writeFile(t, "metrics.yaml", "metrics: []")
		for _, tc := range []struct {
			name, yaml string
			line       int
		}{
			{"wrong container", "graphs: []\ncategories: {secret: value}", 2},
			{"wrong item", "categories:\n  - valid\n  - {secret: value}", 3},
			{"duplicate", "categories:\n  - secret\n  - ' secret '", 3},
		} {
			t.Run(tc.name, func(t *testing.T) {
				writeFile(t, "graphs.yaml", tc.yaml)
				run(t, false, fmt.Sprintf("file=graphs line=%d field=categories", tc.line), "--check-template")
			})
		}
	})
	t.Run("declared outputs", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeFile(t, "config.yaml", testAgent)
		writeFile(t, "metrics.yaml", `metrics:
  - {name: disabled, enabled: false, type: gauge, query: {file: missing.sql}}
  - {name: pair, type: multi, columns: {limit: gauge, events: counter}, query: SELECT secret_sql}
  - {name: resets, type: dynamic, value_type: gauge, key_column: id, value_column: t, query: SELECT secret_sql}
  - name: group_label
    type: group
    query: SELECT secret_sql
    outputs:
      - {name: counts, type: multi, columns: {first: counter, last: gauge}}
      - {name: family, type: dynamic, value_type: counter, status_metric: health, member_limit: 32, omitted_metric: omitted}
      - {name: other, type: dynamic, value_type: counter}
      - {name: health, type: text}
      - {name: unrelated, type: text}
      - {name: omitted, type: gauge, changes_only: true}
      - {name: rows, type: records, fields: {id: text}, record_key: id}
`)
		writeFile(t, "graphs.yaml", `graphs:
  - {name: summary, format: table, metric: [counts.last, health, pair.events]}
  - {name: progress, format: records, metric: rows}
  - {name: totals, metric: [counts.first, pair.events], rate: true, thresholds: [{metric: pair.limit}]}
  - {name: rate, family: family, rate: true, reset_family: resets, status_metric: health, omitted_metric: omitted}
  - {name: growth, family: resets, chart: line, change: {lookback: 1m}}
  - {name: share, family: family, chart: line, ratio: {denominator: other, mode: sum, numerator_unit: x, denominator_unit: x}}
  - {name: host, source: os, metric: memory.utilization}
`)
		run(t, true, "graphs=7 enabled=3 disabled=1 executed=0", "--check-template")
		for _, tc := range []struct{ graph, field string }{
			{"metric: disabled", "metric"}, {"metric: group_label", "metric"},
			{"metric: pair", "metric"}, {"metric: counts", "metric"},
			{"metric: [pair.limit, health]", "metric"}, {"metric: family", "metric"},
			{"metric: rows", "metric"}, {"metric: rows, format: table", "metric"},
			{"metric: health, format: records", "metric"}, {"metric: family, format: table", "metric"},
			{"family: pair.events", "family"}, {"family: resets, rate: true", "family"},
			{"metric: [pair.events, counts.last], delta: true", "metric"},
			{"metric: counts.first, change: {lookback: 1h}", "metric"},
			{"family: family, chart: line, change: {lookback: 1h}", "family"},
			{"family: family, status_metric: unrelated", "status_metric"},
			{"family: family, omitted_metric: pair.limit", "omitted_metric"},
			{"family: family, delta: true, reset_family: other", "reset_family"},
			{"metric: pair.limit, thresholds: [{value: 1}, {metric: pair.events}]", "thresholds"},
			{"family: family, thresholds: [{metric: resets}]", "thresholds"},
			{"metric: pair.events, ratio: {denominator: health, mode: total, numerator_unit: x, denominator_unit: x}", "ratio.denominator"},
			{"family: family, chart: line, ratio: {denominator: pair.events, mode: sum, numerator_unit: x, denominator_unit: x}", "ratio.denominator"},
			{"metric: pair.events, ratio: {denominator: counts.first, mode: sum, numerator_unit: x, denominator_unit: y}", "unit"},
			{"metric: pair.limit, convert: {from: bytes, to: GB}, unit: MB", "unit"},
			{"metric: pair.limit, change: {lookback: 1m, per: 1h}, unit: rows/s", "unit"},
		} {
			t.Run(tc.graph, func(t *testing.T) {
				writeFile(t, "graphs.yaml", "graphs: [{name: valid, metric: pair.limit}, {name: secret_graph, "+tc.graph+"}]")
				run(t, false, "graph=2 field="+tc.field, "--check-fixture")
			})
		}
	})
	t.Run("validate before side effects", func(t *testing.T) {
		peer := servicePeer{login: func(int) string { return "28P01" }}
		port := peer.configure(t, "debug", "json", "1h", "1h")
		agent := fmt.Sprintf(`agent: {name: fixture}
postgres: {host: 127.0.0.1, port: %d, user: secret_user, password: secret_password, sslmode: disable}
log: {level: debug, format: json, output: file, dir: logs, include_sql: true}
sql_dir: .
`, port)
		writeFile(t, "config.yaml", agent)
		writeFile(t, "graphs.yaml", "graphs: [{name: secret_graph, metric: active}]")
		run(t, true, "enabled=1 disabled=0 executed=0", "--check-template")
		for _, mode := range []string{"--check-template", "--check-fixture"} {
			run(t, false, "file=graphs", mode, "--graphs", "missing")
			writeFile(t, "bad", "secret_field: secret_value")
			for _, option := range []string{"config", "metrics", "graphs"} {
				run(t, false, "file="+option, mode, "--"+option, "bad")
			}
			writeFile(t, "bad", `metrics:
  - name: active
    type: gauge
    pg_version:
      - {max: 99, query: SELECT secret_sql}
      - {min: 100, query: {file: secret_missing.sql}}
`)
			run(t, false, "query.file", mode, "--metrics", "bad")
			writeFile(t, "bad", "metrics: [{name: active, type: gauge, query: SELECT secret_sql, interval: 1s}]")
			run(t, false, "query_timeout", mode, "--metrics", "bad")
		}
		if peer.logins.Load() != 0 {
			t.Fatal("connected before a valid fixture check")
		}
		run(t, false, "sqlstate=28P01", "--check-fixture")
		if peer.logins.Load() != 1 {
			t.Fatalf("got %d login attempts", peer.logins.Load())
		}
		data, err := os.ReadFile("config.yaml")
		if err != nil || string(data) != agent {
			t.Fatal("agent settings changed")
		}
		if files, err := os.ReadDir("."); err != nil || len(files) != 4 {
			t.Fatalf("unexpected storage or log files: %v %v", files, err)
		}
	})
	for _, tc := range []struct {
		name, metric, want string
		traffic            []string
	}{
		{"selected group", `type: group, role: master, extensions: [secret_ext], pg_version: [{max: 15, query: old}, {min: 16, query: secret_group}], outputs: [{name: count, type: gauge}, {name: label, type: text}]`, "checked=1 skipped=2", []string{"role", "extensions", "secret_group"}},
		{"role exclusion", "type: gauge, role: replica, extensions: [secret_ext], query: excluded", "checked=0 skipped=3", []string{"role"}},
		{"missing extension", "type: gauge, extensions: [secret_ext, secret_missing], query: excluded", "extension missing", []string{"extensions"}},
		{"bad alias", "type: group, query: secret_group, outputs: [{name: bad, type: gauge}, {name: label, type: text}]", `job=3 cause="result alias mismatch"`, []string{"secret_group"}},
		{"bad type", "type: multi, query: secret_text, columns: {count: gauge}", `job=3 cause="invalid result type, shape or value"`, []string{"secret_text"}},
		{"multi alias", "type: multi, query: secret_value, columns: {bad: gauge}", "result alias mismatch", []string{"secret_value"}},
		{"dynamic alias", "type: dynamic, query: secret_group, key_column: bad, value_column: count, value_type: gauge", "result alias mismatch", []string{"secret_group"}},
		{"duplicate aliases", "type: multi, query: secret_duplicate, columns: {count: gauge}", "result alias mismatch", []string{"secret_duplicate"}},
		{"dynamic changes", "type: dynamic, changes_only: true, query: secret_group, key_column: label, value_column: count, value_type: gauge", "checked=1 skipped=2", []string{"secret_group"}},
		{"query denied", "type: gauge, query: secret_update", "sqlstate=25006", []string{"secret_update"}},
		{"late multi error", "type: multi, query: secret_late_duplicate, columns: {count: gauge}", "sqlstate=22012", []string{"secret_late_duplicate"}},
		{"late gauge error", "type: gauge, query: secret_late_text", "sqlstate=22012", []string{"secret_late_text"}},
		{"late text error", "type: text, query: secret_late_number", "sqlstate=22012", []string{"secret_late_number"}},
		{"late dynamic error", "type: dynamic, query: secret_late_group, key_column: bad, value_column: count, value_type: gauge", "sqlstate=22012", []string{"secret_late_group"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			traffic := make(chan string, 20)
			peer := servicePeer{session: func(b *pgproto3.Backend, db string) {
				checkSession(b, db, traffic)
			}}
			port := peer.configure(t, "error", "text", "1h", "1h")
			writeFile(t, "config.yaml", fmt.Sprintf(`postgres: {host: 127.0.0.1, port: %d, user: secret_user, sslmode: disable, database: base, max_db_connections: 1}
log: {output: file, dir: logs, include_sql: true, level: debug}
`, port))
			writeFile(t, "graphs.yaml", "graphs: []")
			writeFile(t, "metrics.yaml", `metrics:
  - {name: disabled, enabled: false, type: gauge, query: disabled}
  - {name: future, type: gauge, pg_version: [{min: 17, query: future}]}
  - {name: secret_job, database: target, `+tc.metric+"}")
			run(t, strings.HasPrefix(tc.want, "checked="), tc.want, "--check-fixture")
			var got []string
			for len(traffic) != 0 {
				got = append(got, <-traffic)
			}
			want := []string{"base", "target", "begin read only"}
			want = append(want, tc.traffic...)
			want = append(want, "rollback")
			if !slices.Equal(got, want) {
				t.Fatalf("traffic %v, want %v", got, want)
			}
		})
	}
}

// Simulate the selected PostgreSQL session, reporting only executed statements.
func checkSession(b *pgproto3.Backend, db string, traffic chan<- string) {
	traffic <- db
	b.Send(&pgproto3.AuthenticationOk{})
	b.Send(&pgproto3.ParameterStatus{Name: "server_version", Value: "16.1"})
	status := byte('I')
	var sql string
	var values [][]byte
	for {
		b.Send(&pgproto3.ReadyForQuery{TxStatus: status})
		if b.Flush() != nil {
			return
		}
	batch:
		for {
			msg, err := b.Receive()
			if err != nil {
				return
			}
			switch m := msg.(type) {
			case *pgproto3.Query:
				if m.String == "" || m.String == "-- ping" {
					b.Send(&pgproto3.EmptyQueryResponse{})
					break batch
				}
				traffic <- m.String
				status = 'T'
				if m.String == "rollback" {
					status = 'I'
				}
				b.Send(&pgproto3.CommandComplete{CommandTag: []byte(m.String)})
				break batch
			case *pgproto3.Parse:
				sql = m.Query
				if strings.Contains(sql, "pg_catalog.pg_extension") {
					sql = "extensions"
				} else if strings.Contains(sql, "pg_is_in_recovery") {
					sql = "role"
				}
				b.Send(&pgproto3.ParseComplete{})
			case *pgproto3.Bind:
				b.Send(&pgproto3.BindComplete{})
			case *pgproto3.Describe:
				if m.ObjectType == 'S' {
					b.Send(&pgproto3.ParameterDescription{})
				}
				var fields []pgproto3.FieldDescription
				values = nil
				add := func(alias string, oid uint32, value string) {
					fields = append(fields, pgproto3.FieldDescription{Name: []byte(alias), DataTypeOID: oid})
					values = append(values, []byte(value))
				}
				switch sql {
				case "role":
					add("role", 16, "f")
				case "extensions":
					add("n", 20, "1")
				case "secret_text", "secret_late_text":
					add("secret_alias", 25, "secret_row")
				default:
					add("count", 23, "\x00\x00\x00\x01")
					if sql == "secret_group" || sql == "secret_late_group" {
						add("label", 25, "secret_row")
					} else if sql == "secret_duplicate" || sql == "secret_late_duplicate" {
						add("count", 23, "\x00\x00\x00\x02")
					}
				}
				b.Send(&pgproto3.RowDescription{Fields: fields})
			case *pgproto3.Execute:
				traffic <- sql
				if sql == "secret_update" {
					status = 'E'
					b.Send(&pgproto3.ErrorResponse{Severity: "ERROR", Code: "25006", Message: "secret driver text"})
					continue
				}
				b.Send(&pgproto3.DataRow{Values: values})
				if strings.HasPrefix(sql, "secret_late_") {
					// Validation can reject metadata or row one before the
					// server reports the failure of a subsequent row.
					status = 'E'
					b.Send(&pgproto3.ErrorResponse{Severity: "ERROR", Code: "22012", Message: "secret terminal error"})
					continue
				}
				b.Send(&pgproto3.CommandComplete{CommandTag: []byte("SELECT 1")})
			case *pgproto3.Sync:
				break batch
			case *pgproto3.Terminate:
				return
			}
		}
	}
}
