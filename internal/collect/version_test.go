package collect

import (
	"bytes"
	"context"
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
)

type versionSource struct {
	roleSource
	major int
	ping  func(context.Context)
}

func (q *versionSource) MajorVersion() int                   { return q.major }
func (q *versionSource) CheckConnection(ctx context.Context) { q.ping(ctx) }

func versionMetrics(t *testing.T) []config.Metric {
	t.Helper()
	path := filepath.Join(t.TempDir(), "metrics.yaml")
	if err := os.WriteFile(path, []byte(`metrics:
  - name: job
    type: counter
    role: master
    pg_version:
      - {min: 12, max: 16, query: SELECT secret_old}
      - {min: 17, query: SELECT secret_new}
  - {name: independent, type: gauge, query: SELECT secret_always}
  - {name: future, type: group, pg_version: [{min: 25, query: SELECT secret_future}], outputs: [{name: a, type: gauge}, {name: b, type: gauge}]}
  - {name: disabled, enabled: false, type: gauge, pg_version: [{query: SELECT secret_disabled}]}
`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadMetrics(path)
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Metrics
}

func TestVersionBeforeRoleAndFreshSelection(t *testing.T) {
	ms := versionMetrics(t)
	synctest.Test(t, func(t *testing.T) {
		q := &versionSource{}
		q.check = roleSequence(config.RoleMaster, config.RoleReplica, config.RoleMaster)
		h := &roleHistory{}
		s := NewScheduler(NewCollector(q, h, time.Second), ms, time.Hour, 1, slog.New(slog.DiscardHandler))
		tel := NewTelemetry(time.Now())
		s.SetTelemetry(tel)
		start := time.Now().UTC()
		for _, tc := range []struct{ major, checks, healthy int }{
			{16, 1, 2}, {11, 1, 1}, {0, 1, 1}, {17, 2, 1}, {17, 3, 2},
		} {
			q.major = tc.major
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			s.Run(ctx)
			cancel()
			if q.checks != tc.checks {
				t.Errorf("major %d: %d checks, want %d", tc.major, q.checks, tc.checks)
			}
			checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{
				"suspended": float64(3 - tc.healthy), "healthy": float64(tc.healthy), "jobs": float64(tc.healthy),
				"untested": 0, "failing": 0, "skipped": 0, "failed": 0,
			})
		}
		const all = "SELECT secret_always"
		if !slices.Equal(q.sql, []string{all, "SELECT secret_old", all, all, all, all, "SELECT secret_new"}) {
			t.Fatalf("SQL %v", q.sql)
		}
		if len(h.points) != 7 || h.points[1].Name != "job" || h.points[6].Name != "job" || h.points[1].Timestamp != start || h.points[6].Timestamp != start.Add(4*time.Second) {
			t.Fatalf("unexpected history: %+v", h.points)
		}
	})
}

func TestVersionAllExcludedDetectsRestart(t *testing.T) {
	ms := versionMetrics(t)[:1]
	synctest.Test(t, func(t *testing.T) {
		q := &versionSource{major: 11}
		q.check = roleSequence(config.RoleMaster)
		failed := make(chan struct{})
		checks := 0
		q.ping = func(ctx context.Context) {
			checks++
			deadline, ok := ctx.Deadline()
			if !ok || time.Until(deadline) != time.Second {
				t.Errorf("missing check deadline: %v", deadline)
			}
			if checks == 2 {
				close(failed)
			}
		}
		h := &roleHistory{}
		s := NewScheduler(NewCollector(q, h, time.Second), ms, 5*time.Second, 1, slog.New(slog.DiscardHandler))
		tel := NewTelemetry(time.Now())
		s.SetTelemetry(tel)
		enabled, r, finish := s.startReports(t.Context())
		defer finish()
		start := time.Now()
		// Stop after the restart at 10s and before the next ordinary poll at 15s.
		ctx, cancel := context.WithTimeout(t.Context(), 14*time.Second)
		defer cancel()
		s.runPeriod(ctx, enabled, r, failed)
		if time.Since(start) != 10*time.Second || q.checks != 0 || len(q.sql) > 0 || len(h.points) > 0 {
			t.Fatalf("elapsed %s, checks %d, SQL %v, history %v", time.Since(start), checks, q.sql, h.points)
		}
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"workers": 0, "suspended": 1, "jobs": 0, "skipped": 0, "failed": 0})
		q.major = 17
		s.runPeriod(ctx, enabled, r, nil)
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"workers": 1})
		if !slices.Equal(q.sql, []string{"SELECT secret_new"}) || len(h.points) != 1 || h.points[0].Timestamp != start.Add(10*time.Second).UTC() {
			t.Fatalf("SQL %v, history %v", q.sql, h.points)
		}
	})
}

func TestVersionWorkerLimitAcrossUpgrades(t *testing.T) {
	ms := versionMetrics(t)
	q := &versionSource{}
	s := NewScheduler(NewCollector(q, &roleHistory{}, time.Second), ms, time.Hour, 2, slog.New(slog.DiscardHandler))
	tel := NewTelemetry(time.Now())
	s.SetTelemetry(tel)
	enabled, r, finish := s.startReports(t.Context())
	defer finish()
	for _, tc := range []struct{ major, workers int }{{11, 1}, {17, 2}, {25, 2}} {
		q.major = tc.major
		s.selectVersion(t.Context(), enabled, r)
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"workers": float64(tc.workers), "max_connections": 2})
	}
}

func TestVersionDiagnostics(t *testing.T) {
	ms := versionMetrics(t)
	for _, format := range []string{"text", "json"} {
		for _, level := range []string{"error", "info", "debug"} {
			t.Run(format+"/"+level, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					var buf bytes.Buffer
					cfg := config.LogConfig{Format: format, Level: level, IncludeSQL: true}
					events, _ := logging.New(cfg, "test", &buf)
					q := &versionSource{}
					q.check = roleSequence(config.RoleMaster)
					for _, major := range []int{16, 0, 17} {
						q.major = major
						s := NewScheduler(NewCollector(q, &roleHistory{}, time.Second), ms, time.Second, 1, events)
						ctx, cancel := context.WithTimeout(t.Context(), 2500*time.Millisecond)
						s.Run(ctx)
						cancel()
					}
					log := buf.String()
					want := 3
					if level == "error" {
						want = 0
					}
					if strings.Count(log, "version_selected") != want || strings.Count(log, "version_unavailable") != 1 || strings.Contains(log, "secret") {
						t.Fatal(log)
					}
					if format == "text" {
						if !strings.Contains(log, "component=postgres") || !strings.Contains(log, "level=ERROR") || want > 0 && !strings.Contains(log, "major=16 eligible=2 excluded=1") {
							t.Fatal(log)
						}
						return
					}
					var selected, unavailable, roles []record
					for _, rec := range records(t, &buf) {
						switch rec["event"] {
						case "version_selected":
							selected = append(selected, rec)
						case "version_unavailable":
							unavailable = append(unavailable, rec)
						case "role_selected":
							roles = append(roles, rec)
						}
					}
					checkRecords(t, unavailable, record{"component": "postgres", "level": "ERROR"})
					if want > 0 {
						checkRecords(t, selected,
							record{"component": "postgres", "level": "INFO", "major": 16.0, "eligible": 2.0, "excluded": 1.0},
							record{"major": 0.0, "eligible": 1.0, "excluded": 2.0},
							record{"major": 17.0, "eligible": 2.0, "excluded": 1.0})
						checkRecords(t, roles, record{"eligible": 2.0, "excluded": 0.0}, record{"eligible": 2.0, "excluded": 0.0})
					}
				})
			})
		}
	}
}
