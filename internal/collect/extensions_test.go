package collect

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/postgres"
	"github.com/bazaruzero/yama/internal/store"
	"github.com/jackc/pgx/v5/pgconn"
)

type extensionSource struct {
	availabilitySource
	guard func(context.Context, []string) (context.Context, func(), error)
}

func TestExtensionIncidentAndRecovery(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		for _, level := range []string{"error", "info", "debug"} {
			t.Run(format+"/"+level, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					m := availabilityMetric()
					m.Extensions = []string{"secret_extension"}
					q := &extensionSource{}
					guardErr := postgres.ErrMissingExtension
					q.guard = func(ctx context.Context, _ []string) (context.Context, func(), error) {
						return ctx, nil, guardErr
					}
					var queries int
					q.query = func(context.Context) (map[string]postgres.GroupValue, error) {
						queries++
						if queries == 1 {
							return nil, &pgconn.PgError{Code: "42P01", Message: "secret query error"}
						}
						return availableRow("ok", map[string]float64{"secret_key": 0}), nil
					}
					var states []string
					st := testGroupStore{timedStore{}, func(_ context.Context, group store.Group) error {
						if len(group.Snapshots) == 0 && len(group.Points) != 1 {
							t.Error("failed poll wrote measurements")
						}
						for _, p := range group.Points {
							if p.Point.Name == "sizes_status" {
								if !p.ChangesOnly || p.Point.Timestamp != time.Now().UTC() {
									t.Errorf("wrong marker policy or timestamp: %+v", p)
								}
								states = append(states, p.Point.Text)
							}
						}
						return nil
					}}
					var buf bytes.Buffer
					cfg := config.LogConfig{Format: format, Level: level, IncludeSQL: true}
					log, stats := logging.New(cfg, "test", &buf)
					r := newReporter(cfg, log, stats, 1)
					defer r.alarm.Stop()
					s := NewScheduler(NewCollector(q, st, time.Second), []config.Metric{m}, time.Second, 1, log)
					poll := func() { s.collectAndLog(t.Context(), collectJob{metric: m, ts: time.Now()}, r) }
					poll()
					poll()
					time.Sleep(time.Minute)
					guardErr = &pgconn.PgError{Code: "42501", Message: "secret catalog error"}
					poll()
					guardErr = nil
					poll()
					if strings.Contains(buf.String(), "collection_recovered") {
						t.Error("guard success recovered a failed query")
					}
					poll()
					if !slices.Equal(states, []string{"missing_extension", "missing_extension", "insufficient_privileges", "poll_failed", "ok"}) ||
						r.window.failed != 4 || r.window.success != 1 || queries != 2 {
						t.Errorf("states %q outcomes %+v queries %d", states, r.window, queries)
					}
					logs := buf.String()
					for _, unsafe := range []string{"secret", "connection_lost", "sizes_status", "missing_extension"} {
						if strings.Contains(logs, unsafe) {
							t.Fatalf("unexpected log: %s", logs)
						}
					}
					for _, want := range []string{"collector", "database", "required PostgreSQL extension missing", "42501", "42P01"} {
						if !strings.Contains(logs, want) {
							t.Errorf("missing %q in %s", want, logs)
						}
					}
					failed := 3
					if level == "debug" {
						failed = 4
					}
					if strings.Count(logs, "collection_failed") != failed ||
						strings.Contains(logs, "collection_failure_repeated") != (level != "debug") ||
						strings.Contains(logs, "collection_recovered") != (level != "error") {
						t.Errorf("incorrect incident lifecycle: %s", logs)
					}
				})
			})
		}
	}
}

func (q *extensionSource) AcquireForExtensions(ctx context.Context, names []string) (context.Context, func(), error) {
	return q.guard(ctx, names)
}

func TestExtensionDeadlineAndRelease(t *testing.T) {
	for _, stage := range []string{"success", "cancel", "check", "query", "timeout"} {
		t.Run(stage, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				m := availabilityMetric()
				m.Extensions = []string{"one", "two"}
				m.QueryTimeout.Duration = 10 * time.Millisecond
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				q := &extensionSource{}
				var bound context.Context
				var checks, queries, releases, writes int
				start := time.Now()
				q.guard = func(ctx context.Context, names []string) (context.Context, func(), error) {
					checks++
					deadline, ok := ctx.Deadline()
					if !ok || deadline != start.Add(10*time.Millisecond) || !slices.Equal(names, []string{"one", "two"}) {
						t.Errorf("guard deadline %v or names %q", deadline, names)
					}
					time.Sleep(6 * time.Millisecond)
					if stage == "check" {
						return nil, nil, &pgconn.PgError{Code: "42501"}
					}
					if stage == "cancel" {
						cancel()
					}
					type key struct{}
					bound = context.WithValue(ctx, key{}, true)
					return bound, func() { releases++ }, nil
				}
				q.query = func(ctx context.Context) (map[string]postgres.GroupValue, error) {
					queries++
					if ctx != bound || releases != 0 {
						t.Error("query outside checked session")
					}
					if stage == "timeout" {
						<-ctx.Done()
						return nil, ctx.Err()
					}
					if stage == "query" {
						return nil, &pgconn.PgError{Code: "42P01"}
					}
					return availableRow("empty", map[string]float64{}), nil
				}
				st := testGroupStore{timedStore{}, func(_ context.Context, group store.Group) error {
					writes++
					if releases != 1 || len(group.Points) != 3 || len(group.Snapshots) != 1 {
						t.Error("session held during write or incomplete group")
					}
					return nil
				}}
				res := NewCollector(q, st, time.Second).collect(ctx, m, start)
				if checks != 1 || (queries == 1) != (stage != "cancel" && stage != "check") || queries > 1 ||
					(releases == 1) != (stage != "check") || releases > 1 || (writes == 1) != (stage == "success") || writes > 1 {
					t.Errorf("checks=%d queries=%d releases=%d writes=%d", checks, queries, releases, writes)
				}
				if (res.err == nil) != (stage == "success") || res.query != time.Since(start) ||
					(stage == "timeout" && (!errors.Is(res.err, context.DeadlineExceeded) || res.query != 10*time.Millisecond)) ||
					(stage == "cancel" && !errors.Is(res.err, context.Canceled)) {
					t.Errorf("unexpected result: %+v", res)
				}
			})
		})
	}
}

func TestExtensionFileCadence(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("shared.sql", "SELECT 42")
	agent := write("agent.yaml", "postgres: {host: test, user: monitor}\ncollector: {query_timeout: 1s}\nsql_dir: "+dir+"\n")
	defs := write("metrics.yaml", `metrics:
  - {name: fast, database: a, interval: 1s, type: gauge, extensions: [one], query: {file: shared.sql}}
  - {name: slow, database: b, interval: 2s, type: gauge, extensions: [two], query: {file: shared.sql}}
  - {name: plain, interval: 4s, type: gauge, query: {file: shared.sql}}
`)
	_, metrics, err := config.Load(agent, defs, nil)
	if err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		checks := map[string]int{}
		q := &extensionSource{}
		q.guard = func(ctx context.Context, names []string) (context.Context, func(), error) {
			checks[names[0]]++
			if names[0] == "two" && checks["two"] == 1 {
				return nil, nil, postgres.ErrMissingExtension
			}
			return ctx, func() {}, nil
		}
		st := &roleHistory{}
		start := time.Now().UTC()
		s := NewScheduler(NewCollector(q, st, time.Second), metrics.Metrics, time.Minute, 1, slog.New(slog.DiscardHandler))
		ctx, stop := context.WithTimeout(t.Context(), 2500*time.Millisecond)
		defer stop()
		s.Run(ctx)
		if checks["one"] != 3 || checks["two"] != 2 || len(q.sql) != 5 || len(st.points) != 5 {
			t.Fatalf("checks %v SQL %q history %+v", checks, q.sql, st.points)
		}
		for i, name := range []string{"fast", "plain", "fast", "fast", "slow"} {
			if q.sql[i] != "SELECT 42" || st.points[i].Name != name || st.points[i].Timestamp != start.Add([]time.Duration{0, 0, time.Second, 2 * time.Second, 2 * time.Second}[i]) {
				t.Errorf("unexpected query %q or point %+v", q.sql[i], st.points[i])
			}
		}
	})
}
