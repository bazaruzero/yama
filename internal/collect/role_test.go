package collect

import (
	"bytes"
	"context"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/store"
	"github.com/jackc/pgx/v5/pgconn"
)

type roleSource struct {
	Querier
	check        func(context.Context) (config.MetricRole, error)
	releaseCheck func()
	acquire      func(context.Context) (context.Context, func(), config.MetricRole, error)
	query        func(context.Context, string) error
	mu           sync.Mutex
	sql          []string
	checks       int
}

func (q *roleSource) CheckRole(ctx context.Context) (config.MetricRole, func(), error) {
	q.mu.Lock()
	q.checks++
	q.mu.Unlock()
	role, err := q.check(ctx)
	return role, q.releaseCheck, err
}

func (q *roleSource) AcquireForRole(ctx context.Context) (context.Context, func(), config.MetricRole, error) {
	if q.acquire != nil {
		return q.acquire(ctx)
	}
	return ctx, func() {}, "", nil
}

func (q *roleSource) QueryValue(ctx context.Context, sql string) (float64, error) {
	q.mu.Lock()
	q.sql = append(q.sql, sql)
	q.mu.Unlock()
	if q.query != nil {
		return 42, q.query(ctx, sql)
	}
	return 42, nil
}

type roleHistory struct {
	store.Store
	mu     sync.Mutex
	points []store.Point
}

func (h *roleHistory) Write(p store.Point) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.points = append(h.points, p)
	return nil
}

func (h *roleHistory) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.points)
}

func roleSequence(roles ...config.MetricRole) func(context.Context) (config.MetricRole, error) {
	return func(context.Context) (config.MetricRole, error) {
		role := roles[0]
		if len(roles) > 1 {
			roles = roles[1:]
		}
		return role, nil
	}
}

func roleMetric(name string, role config.MetricRole) config.Metric {
	return config.Metric{Name: name, Query: name, Type: config.MetricTypeGauge, Role: role, QueryTimeout: config.Duration{Duration: time.Second}}
}

// Run in a synctest bubble, quiescing all workers before reading history.
func runRoleScheduler(t *testing.T, q *roleSource, workers int, ms ...config.Metric) (*roleHistory, *Telemetry) {
	h := &roleHistory{}
	s := NewScheduler(NewCollector(q, h, 5*time.Second), ms, time.Second, workers, slog.New(slog.DiscardHandler))
	tel := NewTelemetry(time.Now())
	s.SetTelemetry(tel)
	ctx, stop := context.WithCancel(t.Context())
	t.Cleanup(func() { stop(); synctest.Wait() })
	go s.Run(ctx)
	synctest.Wait()
	return h, tel
}

func TestRoleSelection(t *testing.T) {
	anyJob := roleMetric("all", "")
	master := roleMetric("writer", config.RoleMaster)
	replica := roleMetric("reader", config.RoleReplica)
	for _, tc := range []struct {
		name   string
		ms     []config.Metric
		checks int
		sql    []string
	}{
		{"none", []config.Metric{anyJob}, 0, []string{"all", "all", "all"}},
		{"switch", []config.Metric{replica, master}, 3, []string{"reader", "writer", "reader"}},
		{"all excluded", []config.Metric{master}, 3, []string{"writer"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				q := &roleSource{check: roleSequence(config.RoleReplica, config.RoleMaster, config.RoleReplica)}
				h, _ := runRoleScheduler(t, q, 1, tc.ms...)
				for range 2 {
					time.Sleep(time.Second)
					synctest.Wait()
				}
				if !slices.Equal(q.sql, tc.sql) || q.checks != tc.checks || len(h.points) != len(tc.sql) {
					t.Fatalf("SQL %v, %d checks, %d writes, want %v and %d checks", q.sql, q.checks, len(h.points), tc.sql, tc.checks)
				}
			})
		})
	}
}

func TestRoleCheckSessionHandoff(t *testing.T) {
	for _, tc := range []struct {
		name string
		role config.MetricRole
		err  error
	}{
		{"promotion", config.RoleMaster, nil},
		{"failed check", "", &pgconn.PgError{Code: "42501"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				available := make(chan struct{})
				var events bytes.Buffer
				q := &roleSource{
					check: func(context.Context) (config.MetricRole, error) { return tc.role, tc.err },
					releaseCheck: func() {
						if events.Len() != 0 {
							t.Error("session held during role event output")
						}
						close(available)
						// Let the waiting worker run as soon as the session is reusable.
						synctest.Wait()
					},
					acquire: func(ctx context.Context) (context.Context, func(), config.MetricRole, error) {
						<-available
						return ctx, func() {}, "", nil
					},
				}
				m := roleMetric("reader", config.RoleReplica)
				log := slog.New(slog.NewTextHandler(&events, nil))
				s := NewScheduler(NewCollector(q, &roleHistory{}, time.Second), []config.Metric{m}, time.Hour, 1, log)
				enabled, r, finish := s.startReports(t.Context())
				defer finish()
				d := &dispatch{pending: map[string]bool{m.Name: true}, stopped: func() bool { return false }}
				d.roles = roleSelection{pool: q, role: config.RoleReplica, reporter: r, enabled: enabled}
				go s.runRestricted(t.Context(), d, collectJob{metric: m}, r)
				synctest.Wait()
				d.check(t.Context(), 2)
				synctest.Wait()
				if events.Len() == 0 {
					t.Error("missing role event after handoff")
				}
				if len(q.sql) != 0 || len(d.pending) != 0 {
					t.Fatalf("session handoff sent SQL %v or left pending jobs %v", q.sql, d.pending)
				}
			})
		})
	}
}

func TestRoleWaitingAcrossWakes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		start := time.Now().UTC()
		q := &roleSource{check: func(ctx context.Context) (config.MetricRole, error) {
			select {
			case <-release:
				return config.RoleMaster, nil
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}}
		h, tel := runRoleScheduler(t, q, 2, roleMetric("first", config.RoleMaster), roleMetric("second", config.RoleMaster), roleMetric("all", ""))
		time.Sleep(2500 * time.Millisecond)
		synctest.Wait()
		if q.checks != 1 || !slices.Equal(q.sql, []string{"all", "all", "all"}) {
			t.Fatalf("while waiting: %v, checks %d", q.sql, q.checks)
		}
		close(release)
		synctest.Wait()
		if len(h.points) != 5 || h.points[3].Timestamp != start || h.points[4].Timestamp != start {
			t.Fatalf("pending work duplicated or retimed: %+v", h.points)
		}
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"jobs": 2, "skipped": 0})
	})
}

func TestRoleTimeoutAndCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := &roleSource{check: func(ctx context.Context) (config.MetricRole, error) {
			<-ctx.Done()
			return "", ctx.Err()
		}}
		var releases atomic.Int32
		q.releaseCheck = func() { releases.Add(1) }
		t.Cleanup(func() {
			if n := releases.Load(); n != 2 {
				t.Errorf("got %d releases, want one after timeout and one on shutdown", n)
			}
		})
		// Keep the next due instant away from the check deadline.
		m := roleMetric("master", config.RoleMaster)
		m.Interval.Duration = 6 * time.Second
		h, _ := runRoleScheduler(t, q, 1, m)
		time.Sleep(6500 * time.Millisecond)
		synctest.Wait()
		if q.checks != 2 || len(h.points) != 0 {
			t.Fatalf("checks %d, SQL %v", q.checks, q.sql)
		}
	})
}

func TestRoleRecheck(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		role       config.MetricRole
		wantChecks int
		wantSQL    []string
	}{
		{"ordinary", "42501", config.RoleReplica, 1, []string{"fail", "after"}},
		{"unchanged", "55000", config.RoleMaster, 2, []string{"fail", "after"}},
		{"promotion race", "55000", config.RoleReplica, 2, []string{"fail"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				role := config.RoleMaster
				q := &roleSource{
					check: func(context.Context) (config.MetricRole, error) { return role, nil },
					query: func(ctx context.Context, sql string) error {
						if sql == "fail" {
							role = tc.role
							return &pgconn.PgError{Code: tc.code}
						}
						return nil
					},
				}
				_, tel := runRoleScheduler(t, q, 1, roleMetric("fail", config.RoleMaster), roleMetric("after", config.RoleMaster))
				if q.checks != tc.wantChecks || !slices.Equal(q.sql, tc.wantSQL) || len(tel.Status().Failures) != 1 {
					t.Fatalf("checks %d SQL %v failures %v", q.checks, q.sql, tel.Status().Failures)
				}
			})
		})
	}
}

func TestRoleConcurrentRecheck(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stale, fail, fresh := make(chan struct{}), make(chan struct{}), make(chan struct{})
		var releases atomic.Int32
		q := &roleSource{releaseCheck: func() { releases.Add(1) }}
		q.check = func(ctx context.Context) (config.MetricRole, error) {
			switch q.checks {
			case 1:
				return config.RoleReplica, nil
			case 2:
				<-stale
				return config.RoleReplica, nil
			default:
				<-fresh
				return config.RoleMaster, nil
			}
		}
		q.query = func(ctx context.Context, sql string) error {
			if sql == "a" || sql == "b" {
				<-fail
				return &pgconn.PgError{Code: "55000"}
			}
			return nil
		}
		long := func(name string) config.Metric {
			m := roleMetric(name, config.RoleReplica)
			m.Interval.Duration = 10 * time.Second
			m.QueryTimeout.Duration = 8 * time.Second
			return m
		}
		h, tel := runRoleScheduler(t, q, 2, long("a"), long("b"), long("stale"), roleMetric("new", config.RoleMaster))
		time.Sleep(1100 * time.Millisecond)
		synctest.Wait()
		close(fail)
		synctest.Wait()
		close(stale)
		synctest.Wait()
		if n := releases.Load(); n != 2 {
			t.Errorf("got %d releases, want both initial and stale sessions returned", n)
		}
		if len(q.sql) != 2 || len(h.points) > 0 {
			t.Errorf("SQL released before recheck: %v", q.sql)
		}
		close(fresh)
		synctest.Wait()
		if q.checks != 3 || len(q.sql) != 3 || q.sql[2] != "new" || len(tel.Status().Failures) != 2 {
			t.Fatalf("checks %d SQL %v failures %v", q.checks, q.sql, tel.Status().Failures)
		}
	})
}

func TestRoleReplacement(t *testing.T) {
	for _, tc := range []struct {
		name string
		role config.MetricRole
		err  error
	}{
		{"changed", config.RoleReplica, nil},
		{"failed", "", &pgconn.PgError{Code: "42501"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				q := &roleSource{check: func(context.Context) (config.MetricRole, error) { return config.RoleMaster, nil }}
				calls := 0
				q.acquire = func(ctx context.Context) (context.Context, func(), config.MetricRole, error) {
					calls++
					if calls == 1 {
						if tc.err != nil {
							return nil, nil, "", tc.err
						}
						return ctx, func() {}, tc.role, nil
					}
					return ctx, func() {}, "", nil
				}
				h, tel := runRoleScheduler(t, q, 1, roleMetric("first", config.RoleMaster), roleMetric("queued", config.RoleMaster), roleMetric("all", ""))
				if !slices.Equal(q.sql, []string{"all"}) || len(h.points) != 1 || len(tel.Status().Failures) != 0 {
					t.Errorf("after replacement: %v", q.sql)
				}
				time.Sleep(time.Second)
				synctest.Wait()
				if !slices.Equal(q.sql, []string{"all", "all", "first", "queued"}) {
					t.Fatalf("after recovery: %v", q.sql)
				}
			})
		})
	}
}

func TestRoleStaleLease(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		q := &roleSource{
			check: roleSequence(config.RoleMaster, config.RoleReplica),
			acquire: func(ctx context.Context) (context.Context, func(), config.MetricRole, error) {
				select {
				case <-release:
					return ctx, func() {}, "", nil
				default:
				}
				<-release
				return ctx, func() {}, config.RoleMaster, nil
			},
		}
		m := roleMetric("obsolete", config.RoleMaster)
		m.Interval.Duration = 10 * time.Second
		m.QueryTimeout.Duration = 8 * time.Second
		h, _ := runRoleScheduler(t, q, 1, m, roleMetric("new", config.RoleReplica))
		time.Sleep(time.Second)
		synctest.Wait()
		close(release)
		synctest.Wait()
		if len(h.points) != 1 || !slices.Equal(q.sql, []string{"new"}) {
			t.Fatalf("stale jobs: %v", q.sql)
		}
	})
}

func TestRoleFailedCheckInvalidatesConcurrentLease(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first, second := make(chan struct{}), make(chan struct{})
		var calls atomic.Int32
		q := &roleSource{
			check: roleSequence(config.RoleMaster),
			acquire: func(ctx context.Context) (context.Context, func(), config.MetricRole, error) {
				if calls.Add(1) == 1 {
					<-first
					return nil, nil, "", &pgconn.PgError{Code: "42501"}
				}
				<-second
				return ctx, func() {}, config.RoleMaster, nil
			},
		}
		_, tel := runRoleScheduler(t, q, 2, roleMetric("a", config.RoleMaster), roleMetric("b", config.RoleMaster))
		close(first)
		synctest.Wait()
		close(second)
		synctest.Wait()
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"suspended": 2})
		if len(q.sql) > 0 {
			t.Fatalf("stale SQL: %v", q.sql)
		}
	})
}

func TestRoleAcquisitionBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := &roleSource{
			check: roleSequence(config.RoleMaster),
			acquire: func(ctx context.Context) (context.Context, func(), config.MetricRole, error) {
				<-ctx.Done()
				return nil, nil, "", ctx.Err()
			},
		}
		m := roleMetric("restricted", config.RoleMaster)
		m.Interval.Duration = time.Minute
		_, tel := runRoleScheduler(t, q, 1, m)
		time.Sleep(1500 * time.Millisecond)
		synctest.Wait()
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"suspended": 1, "failed": 0, "timeouts": 0, "jobs": 0})
		if len(q.sql) > 0 {
			t.Fatalf("SQL after lease timeout: %v", q.sql)
		}
	})
}

func TestRoleRecheckCancelsObsoleteProbe(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fail := make(chan struct{})
		q := &roleSource{}
		q.check = func(ctx context.Context) (config.MetricRole, error) {
			switch q.checks {
			case 1:
				return config.RoleMaster, nil
			case 2:
				<-ctx.Done()
				return "", ctx.Err()
			default:
				return config.RoleReplica, nil
			}
		}
		q.query = func(ctx context.Context, sql string) error {
			if sql == "slow" {
				<-fail
				return &pgconn.PgError{Code: "55000"}
			}
			return nil
		}
		slow := roleMetric("slow", config.RoleMaster)
		slow.Interval.Duration = 10 * time.Second
		slow.QueryTimeout.Duration = 8 * time.Second
		runRoleScheduler(t, q, 2, slow, roleMetric("new", config.RoleReplica))
		time.Sleep(1100 * time.Millisecond)
		synctest.Wait()
		close(fail)
		synctest.Wait()
		if !slices.Equal(q.sql, []string{"slow", "new"}) || q.checks != 3 {
			t.Fatalf("recheck delayed behind obsolete probe: SQL %v, checks %d", q.sql, q.checks)
		}
	})
}

func TestRoleReconnectResetsSelection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := &roleSource{check: roleSequence(config.RoleMaster, config.RoleReplica)}
		h := &roleHistory{}
		ms := []config.Metric{roleMetric("before", config.RoleMaster), roleMetric("after", config.RoleReplica)}
		s := NewScheduler(NewCollector(q, h, time.Second), ms, time.Hour, 1, slog.New(slog.DiscardHandler))
		enabled, r, finish := s.startReports(t.Context())
		defer finish()
		start := time.Now().UTC()
		for range 2 {
			failed := make(chan struct{})
			time.AfterFunc(time.Second, func() { close(failed) })
			s.runPeriod(t.Context(), enabled, r, failed)
		}
		if !slices.Equal(q.sql, []string{"before", "after"}) || q.checks != 2 || len(h.points) != 2 || h.points[1].Timestamp != start.Add(time.Second) {
			t.Fatalf("SQL %v, checks %d, points %v", q.sql, q.checks, h.points)
		}
	})
}

// A replacement can finish opening only after a later cycle has already
// used an existing session. The next job can borrow the replacement.
func TestRoleDelayedReplacement(t *testing.T) {
	for _, failure := range []bool{false, true} {
		name := "promotion"
		if failure {
			name = "check failure"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				release := make(chan struct{})
				calls := 0
				q := &roleSource{
					check: roleSequence(config.RoleReplica, config.RoleReplica, config.RoleMaster),
					acquire: func(ctx context.Context) (context.Context, func(), config.MetricRole, error) {
						calls++
						if calls == 1 {
							<-release
							if failure {
								return nil, nil, "", &pgconn.PgError{Code: "42501"}
							}
							return ctx, func() {}, config.RoleMaster, nil
						}
						return ctx, func() {}, "", nil
					},
				}
				a := roleMetric("replacement", config.RoleReplica)
				a.Interval.Duration = 10 * time.Second
				a.QueryTimeout.Duration = 8 * time.Second
				h, tel := runRoleScheduler(t, q, 1, a, roleMetric("queued", config.RoleReplica))
				time.Sleep(time.Second)
				synctest.Wait()
				close(release)
				synctest.Wait()
				if len(q.sql) != 0 || h.count() != 0 {
					t.Errorf("unsafe SQL after delayed lease: %v", q.sql)
				}
				checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"suspended": 2})
				if failure && q.checks != 2 || !failure && q.checks != 3 {
					t.Errorf("checks %d", q.checks)
				}
			})
		})
	}
}

func TestRoleOlderLeaseCannotReleaseNewCycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lease, probe := make(chan struct{}), make(chan struct{})
		q := &roleSource{}
		q.check = func(ctx context.Context) (config.MetricRole, error) {
			if q.checks == 1 {
				return config.RoleReplica, nil
			}
			<-probe
			return config.RoleMaster, nil
		}
		calls := 0
		q.acquire = func(ctx context.Context) (context.Context, func(), config.MetricRole, error) {
			calls++
			if calls == 2 {
				<-lease
				return ctx, func() {}, config.RoleReplica, nil
			}
			return ctx, func() {}, "", nil
		}
		a := roleMetric("delayed", config.RoleReplica)
		a.QueryTimeout.Duration = 8 * time.Second
		_, tel := runRoleScheduler(t, q, 1, roleMetric("fast", config.RoleReplica), a)
		time.Sleep(time.Second)
		synctest.Wait()
		close(lease)
		synctest.Wait()
		if len(q.sql) > 2 {
			t.Errorf("later wake released by earlier lease: %v", q.sql)
		}
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"skipped": 0})
		close(probe)
		synctest.Wait()
		if !slices.Equal(q.sql, []string{"fast", "delayed"}) {
			t.Fatalf("sent obsolete SQL: %v", q.sql)
		}
	})
}

func TestRoleDelayedRoutineConflict(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first, second, probe := make(chan struct{}), make(chan struct{}), make(chan struct{})
		q := &roleSource{}
		q.check = func(ctx context.Context) (config.MetricRole, error) {
			switch q.checks {
			case 1:
				return config.RoleReplica, nil
			case 2:
				<-probe
				return config.RoleMaster, nil
			default:
				return config.RoleMaster, nil
			}
		}
		calls := 0
		q.acquire = func(ctx context.Context) (context.Context, func(), config.MetricRole, error) {
			calls++
			if calls == 2 {
				return ctx, func() {}, config.RoleReplica, nil
			}
			return ctx, func() {}, "", nil
		}
		q.query = func(ctx context.Context, sql string) error {
			switch sql {
			case "first":
				<-first
			case "second":
				<-second
			}
			return nil
		}
		long := func(name string) config.Metric {
			m := roleMetric(name, config.RoleReplica)
			m.Interval.Duration = 10 * time.Second
			m.QueryTimeout.Duration = 8 * time.Second
			return m
		}
		runRoleScheduler(t, q, 1, long("first"), long("second"), roleMetric("queued", config.RoleReplica))
		time.Sleep(time.Second)
		synctest.Wait()
		close(first)
		synctest.Wait()
		close(probe)
		synctest.Wait()
		close(second)
		synctest.Wait()
		if !slices.Equal(q.sql, []string{"first", "second"}) || q.checks != 3 {
			t.Fatalf("stale routine result left unsafe selection: SQL %v, checks %d", q.sql, q.checks)
		}
	})
}

// An already running replacement can finish its first role check during
// the fresh check triggered by a different statement's 55000.
func TestRolePausedReplacement(t *testing.T) {
	for _, observed := range []config.MetricRole{config.RoleMaster, config.RoleReplica} {
		t.Run(string(observed), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				fail, lease, probe := make(chan struct{}), make(chan struct{}), make(chan struct{})
				var calls atomic.Int32
				q := &roleSource{}
				q.check = func(context.Context) (config.MetricRole, error) {
					switch q.checks {
					case 1:
						return config.RoleReplica, nil
					case 2:
						<-probe
						return config.RoleReplica, nil
					default:
						return config.RoleMaster, nil
					}
				}
				q.acquire = func(ctx context.Context) (context.Context, func(), config.MetricRole, error) {
					if calls.Add(1) == 2 {
						<-lease
						return ctx, func() {}, observed, nil
					}
					return ctx, func() {}, "", nil
				}
				var sent atomic.Int32
				q.query = func(context.Context, string) error {
					if sent.Add(1) == 1 {
						<-fail
						return &pgconn.PgError{Code: "55000"}
					}
					return nil
				}
				h, tel := runRoleScheduler(t, q, 2, roleMetric("a", config.RoleReplica), roleMetric("b", config.RoleReplica), roleMetric("queued", config.RoleReplica))
				close(fail)
				synctest.Wait()
				close(lease)
				synctest.Wait()
				close(probe)
				synctest.Wait()
				if observed == config.RoleMaster {
					if q.checks != 3 || len(q.sql) != 1 || h.count() != 0 {
						t.Fatalf("stale paused selection: SQL %v, checks %d", q.sql, q.checks)
					}
					checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"suspended": 3})
				} else if q.checks != 2 || len(q.sql) != 3 {
					t.Fatalf("matching observation caused extra probe: SQL %v, checks %d", q.sql, q.checks)
				}
			})
		})
	}
}

func TestRoleOldLeaseAfterFailure(t *testing.T) {
	for _, lateError := range []bool{true, false} {
		name := "conflict"
		if lateError {
			name = "obsolete timeout"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				lease, probe := make(chan struct{}), make(chan struct{})
				q := &roleSource{}
				q.check = func(context.Context) (config.MetricRole, error) {
					switch q.checks {
					case 1:
						return config.RoleReplica, nil
					case 2:
						return "", &pgconn.PgError{Code: "42501"}
					case 3:
						<-probe
						return config.RoleReplica, nil
					default:
						return config.RoleMaster, nil
					}
				}
				calls := 0
				q.acquire = func(ctx context.Context) (context.Context, func(), config.MetricRole, error) {
					calls++
					if calls == 1 {
						<-lease
						if lateError {
							return nil, nil, "", context.DeadlineExceeded
						}
						return ctx, func() {}, config.RoleMaster, nil
					}
					return ctx, func() {}, "", nil
				}
				m := roleMetric("delayed", config.RoleReplica)
				m.Interval.Duration = 10 * time.Second
				m.QueryTimeout.Duration = 8 * time.Second
				h, tel := runRoleScheduler(t, q, 1, m, roleMetric("queued", config.RoleReplica))
				time.Sleep(2100 * time.Millisecond)
				synctest.Wait()
				if lateError {
					close(probe)
					synctest.Wait()
					close(lease)
					synctest.Wait()
					if !slices.Equal(q.sql, []string{"queued"}) || h.count() != 1 {
						t.Fatalf("recovered work lost: %v", q.sql)
					}
					checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"suspended": 0, "healthy": 1})
				} else {
					close(lease)
					synctest.Wait()
					close(probe)
					synctest.Wait()
					if len(q.sql) > 0 || q.checks != 4 {
						t.Fatalf("obsolete recovery probe released SQL %v, checks %d", q.sql, q.checks)
					}
				}
			})
		})
	}
}
