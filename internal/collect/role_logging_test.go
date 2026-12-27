package collect

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestRoleLogging(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		for _, level := range []string{"error", "info", "debug"} {
			t.Run(format+"/"+level, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					var buf bytes.Buffer
					cfg := config.LogConfig{Format: format, Level: level, IncludeSQL: true, Stats: config.LogStatsConfig{Enabled: true, ReportInterval: time.Hour}}
					events, stats := logging.New(cfg, "test", &buf)
					group := groupMetric()
					group.Role = config.RoleMaster
					group.Interval.Duration = time.Hour
					q := &roleSource{}
					q.check = func(ctx context.Context) (config.MetricRole, error) {
						switch q.checks {
						case 1, 2:
							return config.RoleReplica, nil
						case 3, 4, 5, 6:
							return "", &pgconn.PgError{Code: "42501", Message: "secret password", Detail: "SELECT secret"}
						default:
							return config.RoleMaster, nil
						}
					}
					ms := []config.Metric{group, roleMetric("master", config.RoleMaster), roleMetric("all", ""), roleMetric("replica", config.RoleReplica)}
					s := NewScheduler(NewCollector(q, &roleHistory{}, time.Second), ms, 25*time.Second, 1, events)
					s.ConfigureLogging(cfg, stats)
					ctx, cancel := context.WithTimeout(t.Context(), 151*time.Second)
					defer cancel()
					s.Run(ctx)
					log := buf.String()
					if strings.Contains(log, "secret") || strings.Contains(log, "SELECT") || strings.Contains(log, "collection_failed") || strings.Contains(log, "skipped_in_flight=1") {
						t.Fatalf("unsafe output or check recorded as a job: %s", log)
					}
					if strings.Count(log, "role_check_failed") != 2 || strings.Count(log, "42501") != 2 {
						t.Fatalf("expected one check incident and one reminder: %s", log)
					}
					if level == "error" {
						if strings.Contains(log, "role_selected") || strings.Contains(log, "role_check_recovered") {
							t.Fatal(log)
						}
					} else if strings.Count(log, "role_selected") != 2 || strings.Count(log, "role_check_recovered") != 1 {
						t.Fatal(log)
					}
					if format == "text" {
						for _, field := range []string{"component=postgres", "level=ERROR", "sqlstate=42501", "insufficient privilege", "repeats=2", "success=10", "failed=0", "skipped=0"} {
							if !strings.Contains(log, field) {
								t.Errorf("missing %s: %s", field, log)
							}
						}
						return
					}
					var selected, failures, recoveries, windows []record
					for _, rec := range records(t, &buf) {
						switch rec["event"] {
						case "role_selected":
							selected = append(selected, rec)
						case "role_check_failed":
							failures = append(failures, rec)
						case "role_check_recovered":
							recoveries = append(recoveries, rec)
						case "stats":
							windows = append(windows, rec)
						}
					}
					checkRecords(t, failures, record{"component": "postgres", "level": "ERROR", "metric": nil, "sqlstate": "42501", "cause": "insufficient privilege"}, record{"component": "postgres", "level": "ERROR", "metric": nil, "repeats": 2.0})
					checkRecords(t, windows, record{"success": 10.0, "failed": 0.0, "skipped": 0.0, "timeouts": 0.0})
					if level != "error" {
						checkRecords(t, selected, record{"component": "postgres", "level": "INFO", "role": "replica", "eligible": 2.0, "excluded": 2.0}, record{"component": "postgres", "level": "INFO", "role": "master", "eligible": 3.0, "excluded": 1.0})
						checkRecords(t, recoveries, record{"component": "postgres", "level": "INFO", "failed_attempts": 4.0, "metric": nil})
					}
				})
			})
		}
	}
}

func TestRoleHealthAndIncidents(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := &roleSource{}
		q.check = func(ctx context.Context) (config.MetricRole, error) {
			switch q.checks {
			case 1, 3:
				return "", context.DeadlineExceeded
			case 4:
				return config.RoleReplica, nil
			default:
				return config.RoleMaster, nil
			}
		}
		q.query = func(ctx context.Context, sql string) error {
			if q.checks == 2 {
				return &pgconn.PgError{Code: "42501"}
			}
			return nil
		}
		group := groupMetric()
		group.Role = config.RoleReplica
		group.Interval.Duration = time.Hour
		h, tel := runRoleScheduler(t, q, 1, roleMetric("master", config.RoleMaster), group)
		for i, want := range []map[string]float64{
			{"suspended": 2, "failing": 0, "untested": 0},
			{"suspended": 1, "failing": 1},
			{"suspended": 2, "failing": 0},
			{"suspended": 1, "failing": 0, "untested": 1},
			{"suspended": 1, "healthy": 1},
		} {
			if i > 0 {
				time.Sleep(time.Second)
				synctest.Wait()
			}
			checkTelemetry(t, tel.Sample(time.Now()), want)
			if i > 0 && i < 4 && (len(tel.Status().Failures) != 1 || h.count() > 0) {
				t.Errorf("step %d: %+v, history %v", i, tel.Status(), h.points)
			}
		}
		if len(tel.Status().Failures) != 0 || h.count() != 1 {
			t.Fatalf("no recovery on successful SQL: %v", tel.Status())
		}
		tel.lost("loss", retryPlan{failedAt: time.Now()})
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"suspended": 2})
		tel.connected(nil)
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"suspended": 2})
	})
}

func TestRoleSkipsOnlyEligibleInFlight(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hold := make(chan struct{})
		q := &roleSource{
			check: roleSequence(config.RoleMaster, config.RoleMaster, config.RoleReplica),
			query: func(context.Context, string) error { <-hold; return nil },
		}
		_, tel := runRoleScheduler(t, q, 1, roleMetric("running", config.RoleMaster), roleMetric("queued", config.RoleMaster))
		time.Sleep(time.Second)
		synctest.Wait()
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"skipped": 2})
		time.Sleep(time.Second)
		synctest.Wait()
		close(hold)
		synctest.Wait()
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"skipped": 0, "suspended": 2})
		if len(q.sql) != 1 {
			t.Fatalf("excluded queued job ran: %v", q.sql)
		}
	})
}
