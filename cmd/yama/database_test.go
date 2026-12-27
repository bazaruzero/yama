package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

// The first run stops at login. All enabled outputs must already be
// registered, even those whose version or role rules might exclude them.
func TestDatabaseAssignmentOnStartup(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		for _, level := range []string{"error", "info", "debug"} {
			t.Run(format+"/"+level, func(t *testing.T) {
				peer := servicePeer{login: func(int) string { return "28P01" }}
				peer.configure(t, level, format, "1h", "1h")
				writeFile(t, "metrics.yaml", `metrics:
  - name: parent
    database: secret_target
    type: group
    role: replica
    pg_version: [{min: 99, query: SELECT secret_sql}]
    outputs:
      - {name: family, type: dynamic, value_type: gauge, status_metric: health}
      - {name: health, type: text}
      - {name: counts, type: multi, columns: {used: gauge}}
      - {name: operations, type: records, fields: {id: text}, record_key: id}
  - {name: scalar, database: secret_target, type: gauge, query: SELECT 1}
  - {name: pair, database: secret_target, type: multi, columns: {left: gauge}, query: SELECT 1}
  - {name: disabled, enabled: false, database: secret_target, type: text, query: SELECT 1}
`)
				var buf bytes.Buffer
				if status := runAgent(t.Context(), &buf); status != 77 || peer.logins.Load() != 1 || strings.Contains(buf.String(), "secret") {
					t.Fatalf("initial login, status %d: %s", status, &buf)
				}
				names := []string{"health"}
				if level == "debug" && format == "text" {
					names = []string{"family", "health", "counts.used", "operations", "scalar", "pair.left"}
				}
				for _, name := range names {
					writeFile(t, "metrics.yaml", "metrics: [{name: "+name+", type: gauge, query: SELECT secret_sql}]")
					buf.Reset()
					status := runAgent(t.Context(), &buf)
					log := buf.String()
					if status != 78 || peer.logins.Load() != 1 || !strings.Contains(log, "startup_failed") || !strings.Contains(log, "metrics.yaml") || !strings.Contains(log, "database") || strings.Contains(log, "secret") || strings.Contains(log, "listening") {
						t.Fatalf("retargeted %q, status %d, logins %d: %s", name, status, peer.logins.Load(), log)
					}
				}
				writeFile(t, "metrics.yaml", "metrics: [{name: disabled, type: gauge, query: SELECT 1}, {name: parent, type: gauge, query: SELECT 1}, {name: counts, type: gauge, query: SELECT 1}]")
				buf.Reset()
				if status := runAgent(t.Context(), &buf); status != 77 || peer.logins.Load() != 2 {
					t.Fatalf("reserved unpublished names, status %d: %s", status, &buf)
				}
			})
		}
	}
}

func TestDatabaseJobRetriesAfterConnectDenied(t *testing.T) {
	peer := servicePeer{login: func(n int) string {
		if n == 2 || n == 3 {
			return "42501"
		}
		return ""
	}}
	peer.configure(t, "info", "text", "1h", "160ms")
	writeFile(t, "metrics.yaml", "metrics: [{name: sales, database: secret_target, type: gauge, query: SELECT secret_sql}]")
	timeout, stop := context.WithTimeout(t.Context(), 3*time.Second)
	defer stop()
	ctx, cancel := context.WithCancel(timeout)
	defer cancel()
	sink := &eventSink{trigger: "collection_recovered", onEvent: cancel}
	status := runAgent(ctx, sink)
	log := sink.String()
	if status != 0 || timeout.Err() != nil || peer.logins.Load() != 4 || peer.queries.Load() != 1 || strings.Count(log, "event=collection_failed ") != 1 || strings.Count(log, "event=collection_recovered ") != 1 || !strings.Contains(log, "metric=sales") || !strings.Contains(log, "sqlstate=42501") || !strings.Contains(log, "failed_attempts=2") || strings.Contains(log, "secret") || strings.Contains(log, "event=connection_") {
		t.Fatalf("status %d, logins %d, queries %d: %s", status, peer.logins.Load(), peer.queries.Load(), log)
	}
}
