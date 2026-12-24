package collect

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/postgres"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/store"
	"github.com/jackc/pgx/v5/pgconn"
)

func availabilityMetric() config.Metric {
	return config.Metric{Name: "database", Query: "SELECT secret_sql", Type: "group", Outputs: []config.MetricOutput{
		{Name: "commits", Type: "counter"},
		{Name: "sizes", Type: "dynamic", ValueType: "gauge", StatusMetric: "sizes_status"},
		{Name: "sizes_status", Type: "text", ChangesOnly: true},
		{Name: "note", Type: "text"},
	}}
}

func availableRow(state string, values map[string]float64) map[string]postgres.GroupValue {
	return map[string]postgres.GroupValue{
		"commits": {Number: 42}, "sizes": {Values: values}, "sizes_status": {Text: state}, "note": {Text: "secret_text"},
	}
}

func TestAvailabilityPublication(t *testing.T) {
	db, err := store.OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	history := func(host string) *store.ScopedStore {
		desc, err := source.New(host, 5432, "postgres")
		if err != nil {
			t.Fatal(err)
		}
		st, err := db.ForSource(desc)
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	st := history("a")
	var row map[string]postgres.GroupValue
	var failure error
	q := testGroupQuery{&fakeQuerier{}, func(context.Context, string, []config.MetricOutput) (map[string]postgres.GroupValue, error) {
		return row, failure
	}}
	m := availabilityMetric()
	s := NewScheduler(NewCollector(q, st, time.Second), []config.Metric{m}, time.Minute, 1, slog.New(slog.DiscardHandler))
	_, r, finish := s.startReports(t.Context())
	defer finish()
	first := time.Unix(1700000000, 0).UTC()
	zero := map[string]float64{"db": 0}
	for i, tc := range []struct {
		state   string
		values  map[string]float64
		failure error
		changed int
	}{
		{"checksums_disabled", map[string]float64{}, nil, 0},
		{"empty", map[string]float64{}, nil, 1},
		{"ok", zero, nil, 2},
		{"partial_privileges", zero, nil, 3},
		{"insufficient_privileges", nil, &pgconn.PgError{Code: "42501", Message: "secret"}, 4},
		{"poll_failed", nil, errors.New("secret"), 5},
		{"poll_failed", nil, context.DeadlineExceeded, 5},
		{"ok", zero, nil, 7},
	} {
		ts := first.Add(time.Duration(i) * time.Second)
		row, failure = availableRow(tc.state, tc.values), tc.failure
		s.collectAndLog(t.Context(), collectJob{metric: m, ts: ts}, r)
		p, found, err := st.LatestAt("sizes_status", ts)
		if err != nil || !found || p.Type != "text" || p.Text != tc.state || p.Timestamp != first.Add(time.Duration(tc.changed)*time.Second) {
			t.Errorf("cycle %d: status = %+v, found %v, error %v, want %q at cycle %d", i, p, found, err, tc.state, tc.changed)
		}
		snapshots := collectHistory(t, st, "sizes", ts, ts)
		peers, err := st.Query("commits", ts, ts)
		if err != nil {
			t.Fatal(err)
		}
		if failure != nil {
			if len(peers) != 0 || len(snapshots) != 0 {
				t.Errorf("failed poll published peers or snapshots: %v / %v", peers, snapshots)
			}
			continue
		}
		if len(peers) != 1 || peers[0].Value != 42 || len(snapshots) != 1 || len(snapshots[0].Observations) != len(tc.values) {
			t.Fatalf("cycle %d: peers and snapshots = %v / %v", i, peers, snapshots)
		}
		if len(tc.values) != 0 && snapshots[0].Observations[0].Value != 0 {
			t.Error("lost measured zero")
		}
	}
	if _, found, err := history("b").Latest("sizes_status"); found || err != nil {
		t.Fatalf("other source: found %v, error %v", found, err)
	}
	if r.window.success != 5 || r.window.failed != 3 {
		t.Fatalf("outcomes %+v", r.window)
	}
	// Simulate a late storage rejection after staging the status and peer.
	ts := first.Add(8 * time.Second)
	row = availableRow("empty", map[string]float64{})
	row["note"] = postgres.GroupValue{Text: "\xff"}
	s.collectAndLog(t.Context(), collectJob{metric: m, ts: ts}, r)
	p, found, err := st.Latest("sizes_status")
	if err != nil || !found || p.Text != "poll_failed" || p.Timestamp != ts {
		t.Fatalf("rejected group status = %+v, found %v, err %v", p, found, err)
	}
	if points, err := st.Query("commits", ts, ts); err != nil || len(points) != 0 || len(collectHistory(t, st, "sizes", ts, ts)) != 0 {
		t.Fatalf("rejected group published measurements: %v, %v", points, err)
	}
}

type availabilitySource struct {
	versionSource
	query func(context.Context) (map[string]postgres.GroupValue, error)
}

func (q *availabilitySource) QueryGroup(ctx context.Context, _ string, _ []config.MetricOutput) (map[string]postgres.GroupValue, error) {
	return q.query(ctx)
}

func TestAvailabilitySelection(t *testing.T) {
	m := versionMetrics(t)[2]
	m.Outputs = availabilityMetric().Outputs
	m.Role = config.RoleMaster
	synctest.Test(t, func(t *testing.T) {
		q := &availabilitySource{}
		queryCount := 0
		var leased atomic.Bool
		q.query = func(context.Context) (map[string]postgres.GroupValue, error) {
			queryCount++
			if queryCount == 1 {
				return nil, &pgconn.PgError{Code: "42501"}
			}
			return availableRow("ok", map[string]float64{"db": 0}), nil
		}
		next := roleSequence(config.RoleReplica, config.RoleAny, config.RoleMaster)
		q.check = func(ctx context.Context) (config.MetricRole, error) {
			leased.Store(true)
			return next(ctx)
		}
		q.releaseCheck = func() { leased.Store(false) }
		q.acquire = func(ctx context.Context) (context.Context, func(), config.MetricRole, error) {
			leased.Store(true)
			return ctx, func() { leased.Store(false) }, "", nil
		}
		var got []string
		st := testGroupStore{timedStore{}, func(ctx context.Context, group store.Group) error {
			if leased.Load() {
				t.Error("session held during write")
			}
			if _, ok := ctx.Deadline(); !ok {
				t.Error("unbounded write")
			}
			if len(group.Snapshots) == 0 && len(group.Points) != 1 {
				t.Errorf("unrelated points in marker: %+v", group)
			}
			for _, p := range group.Points {
				if p.Point.Name == "sizes_status" {
					if !p.ChangesOnly || p.Point.Type != "text" || !p.Point.Timestamp.Equal(time.Now()) {
						t.Errorf("invalid status: %+v", p)
					}
					got = append(got, p.Point.Text)
				}
			}
			return nil
		}}
		s := NewScheduler(NewCollector(q, st, time.Second), []config.Metric{m}, time.Second, 1, slog.New(slog.DiscardHandler))
		enabled, r, finish := s.startReports(t.Context())
		defer finish()
		for _, major := range []int{16, 0, 25} {
			q.major = major
			period := 500 * time.Millisecond
			if major == 25 {
				period += 3 * time.Second
			}
			ctx, cancel := context.WithTimeout(t.Context(), period)
			s.runPeriod(ctx, enabled, r, nil)
			cancel()
		}
		want := []string{"unsupported_version", "unknown_version", "excluded_role", "unknown_role", "insufficient_privileges", "ok"}
		if !slices.Equal(got, want) || q.checks != 4 || queryCount != 2 || r.window.success != 1 || r.window.failed != 1 {
			t.Fatalf("states %v, want %v, %d checks, %d queries, outcomes %+v", got, want, q.checks, queryCount, r.window)
		}
	})
}

func TestAvailabilityRoleOrdering(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := availabilityMetric()
		m.Role = config.RoleMaster
		m.Interval.Duration = 3 * time.Second
		q := &availabilitySource{}
		q.check = roleSequence(config.RoleMaster, config.RoleReplica, config.RoleMaster)
		var queries int
		q.query = func(context.Context) (map[string]postgres.GroupValue, error) {
			queries++
			if queries == 1 {
				// A check for a faster job observes an exclusion during SQL.
				time.Sleep(1250 * time.Millisecond)
			}
			return availableRow("ok", map[string]float64{"db": 0}), nil
		}
		start := time.Now().UTC()
		var writes []store.Point
		st := testGroupStore{timedStore{}, func(ctx context.Context, group store.Group) error {
			for _, item := range group.Points {
				p := item.Point
				if p.Name != "sizes_status" {
					continue
				}
				if p.Text == "excluded_role" {
					// A recovered poll becomes due while its preceding
					// change-filtered status is still being committed.
					time.Sleep(2 * time.Second)
				}
				writes = append(writes, p)
			}
			return ctx.Err()
		}}
		s := NewScheduler(NewCollector(q, st, 2500*time.Millisecond), []config.Metric{m, roleMetric("fast", config.RoleMaster)}, time.Second, 2, slog.New(slog.DiscardHandler))
		ctx, stop := context.WithTimeout(t.Context(), 3700*time.Millisecond)
		defer stop()
		s.Run(ctx)
		if queries != 2 || q.checks != 4 || len(writes) != 3 || writes[0].Text != "ok" || writes[0].Timestamp != start ||
			writes[1].Text != "excluded_role" || writes[1].Timestamp != start.Add(time.Second) ||
			writes[2].Text != "ok" || writes[2].Timestamp != start.Add(3*time.Second) {
			t.Fatalf("got %d queries, %d checks and writes %+v", queries, q.checks, writes)
		}
	})
}

func TestAvailabilityCoalescesRoleChanges(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now().UTC()
		m := availabilityMetric()
		m.Role = config.RoleMaster
		m.Interval.Duration = time.Minute
		m.QueryTimeout.Duration = 30 * time.Second
		q := &availabilitySource{}
		q.check = func(context.Context) (config.MetricRole, error) {
			at := time.Since(start) / time.Second
			if at >= 60 {
				return config.RoleMaster, nil
			}
			if at%2 == 0 {
				return config.RoleReplica, nil
			}
			return "", errors.New("unknown role")
		}
		q.query = func(context.Context) (map[string]postgres.GroupValue, error) {
			return availableRow("ok", map[string]float64{"db": 0}), nil
		}
		var writes []store.Point
		st := testGroupStore{timedStore{}, func(ctx context.Context, group store.Group) error {
			if len(group.Snapshots) == 0 {
				select {
				case <-time.After(5050 * time.Millisecond):
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			for _, item := range group.Points {
				if item.Point.Name == "sizes_status" {
					writes = append(writes, item.Point)
				}
			}
			return nil
		}}
		ms := []config.Metric{m, roleMetric("peer", config.RoleMaster), roleMetric("always", config.RoleAny)}
		s := NewScheduler(NewCollector(q, st, time.Second), ms, time.Second, 1, slog.New(slog.DiscardHandler))
		ctx, stop := context.WithTimeout(t.Context(), 70*time.Second+500*time.Millisecond)
		defer stop()
		s.Run(ctx)
		var peer, always int
		for _, sql := range q.sql {
			switch sql {
			case "always":
				always++
			case "peer":
				peer++
			}
		}
		if peer != 11 || always != 71 || q.checks != 71 {
			t.Errorf("one worker should keep both peers on schedule: peer=%d always=%d checks=%d", peer, always, q.checks)
		}
		// The active write and at most one pending decision must drain in
		// time for the minute poll, even after sixty role changes.
		n := len(writes)
		if n < 3 || n > 14 || writes[0].Text != "excluded_role" || writes[n-2].Text != "unknown_role" || writes[n-2].Timestamp != start.Add(59*time.Second) ||
			writes[n-1].Text != "ok" || writes[n-1].Timestamp != start.Add(time.Minute) {
			t.Fatalf("unexpected publication order: %v", writes)
		}
	})
}

func TestAvailabilityIndependentRoleWriters(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		slow, fast := availabilityMetric(), availabilityMetric()
		slow.Name, slow.Role, fast.Role = "slow", config.RoleMaster, config.RoleMaster
		slow.Outputs[1].StatusMetric, slow.Outputs[2].Name = "slow_status", "slow_status"
		slow.Interval.Duration, slow.QueryTimeout.Duration = time.Minute, 30*time.Second
		fast.QueryTimeout.Duration = 300 * time.Millisecond
		q := &availabilitySource{}
		q.check = roleSequence(config.RoleReplica, config.RoleMaster)
		var queries int
		q.query = func(context.Context) (map[string]postgres.GroupValue, error) {
			queries++
			return availableRow("ok", map[string]float64{"db": 0}), nil
		}
		var fastMarkers, slowMarkers int
		st := testGroupStore{timedStore{}, func(ctx context.Context, group store.Group) error {
			if len(group.Snapshots) != 0 {
				return nil
			}
			if group.Points[0].Point.Name == "slow_status" {
				slowMarkers++
				select {
				case <-time.After(10 * time.Second):
				case <-ctx.Done():
					return ctx.Err()
				}
			} else {
				fastMarkers++
			}
			return nil
		}}
		ms := []config.Metric{slow, fast, roleMetric("always", config.RoleAny)}
		s := NewScheduler(NewCollector(q, st, time.Second), ms, time.Second, 1, slog.New(slog.DiscardHandler))
		ctx, stop := context.WithTimeout(t.Context(), 4500*time.Millisecond)
		defer stop()
		s.Run(ctx)
		if queries != 4 || len(q.sql) != 5 || q.checks != 5 || fastMarkers != 1 || slowMarkers != 1 {
			t.Fatalf("fast queries=%d unrestricted=%d checks=%d marker writes fast=%d slow=%d", queries, len(q.sql), q.checks, fastMarkers, slowMarkers)
		}
	})
}

func TestAvailabilityWithdrawsQueuedRecoveryOnRecheck(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now().UTC()
		m := availabilityMetric()
		m.Role = config.RoleMaster
		m.Interval.Duration = 2 * time.Second
		m.QueryTimeout.Duration = 1900 * time.Millisecond
		q := &availabilitySource{}
		q.check = roleSequence(config.RoleMaster, config.RoleReplica, config.RoleMaster, config.RoleReplica, config.RoleMaster)
		q.roleSource.query = func(context.Context, string) error {
			if time.Since(start) == 2*time.Second {
				// A peer's SQL fails while the recovering group is queued.
				// The recheck excludes that group again.
				return &pgconn.PgError{Code: "55000"}
			}
			return nil
		}
		q.query = func(context.Context) (map[string]postgres.GroupValue, error) {
			return availableRow("ok", map[string]float64{"db": 0}), nil
		}
		var polls []time.Duration
		st := testGroupStore{timedStore{}, func(ctx context.Context, group store.Group) error {
			if len(group.Snapshots) != 0 {
				polls = append(polls, group.Snapshots[0].Snapshot.Timestamp.Sub(start))
			} else if group.Points[0].Point.Timestamp == start.Add(time.Second) {
				time.Sleep(1500 * time.Millisecond)
			}
			return ctx.Err()
		}}
		ms := []config.Metric{m, roleMetric("peer", config.RoleMaster)}
		s := NewScheduler(NewCollector(q, st, time.Second), ms, time.Second, 1, slog.New(slog.DiscardHandler))
		ctx, stop := context.WithTimeout(t.Context(), 4500*time.Millisecond)
		defer stop()
		s.Run(ctx)
		if q.checks != 6 || len(q.sql) != 4 || !slices.Equal(polls, []time.Duration{0, 4 * time.Second}) {
			t.Fatalf("group polls=%v peer polls=%v checks=%d", polls, q.sql, q.checks)
		}
	})
}

func TestAvailabilityCancellation(t *testing.T) {
	for _, stage := range []string{"query", "role", "marker"} {
		t.Run(stage, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				m := availabilityMetric()
				q := &availabilitySource{}
				q.query = func(ctx context.Context) (map[string]postgres.GroupValue, error) {
					<-ctx.Done()
					return nil, ctx.Err()
				}
				if stage != "query" {
					m.Role = config.RoleMaster
				}
				q.check = func(ctx context.Context) (config.MetricRole, error) {
					if stage == "marker" {
						return config.RoleReplica, nil
					}
					<-ctx.Done()
					return "", ctx.Err()
				}
				var writes int
				st := testGroupStore{timedStore{}, func(ctx context.Context, group store.Group) error {
					writes++
					<-ctx.Done()
					return ctx.Err()
				}}
				var logs bytes.Buffer
				log := slog.New(slog.NewTextHandler(&logs, nil))
				s := NewScheduler(NewCollector(q, st, time.Minute), []config.Metric{m}, time.Minute, 1, log)
				ctx, stop := context.WithCancel(t.Context())
				go s.Run(ctx)
				synctest.Wait()
				stop()
				synctest.Wait()
				if (writes == 1) != (stage == "marker") || writes > 1 || strings.Contains(logs.String(), "ERROR") {
					t.Fatalf("%d writes during %s, logs %s", writes, stage, logs.String())
				}
			})
		})
	}
}

func TestAvailabilityWriteDiagnostics(t *testing.T) {
	for _, format := range []string{"json", "text"} {
		for _, level := range []string{"error", "info", "debug"} {
			t.Run(format+"/"+level, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					var buf bytes.Buffer
					cfg := config.LogConfig{Format: format, Level: level}
					log, stats := logging.New(cfg, "test", &buf)
					r := newReporter(cfg, log, stats, 1)
					defer r.alarm.Stop()
					var queryErr error = &pgconn.PgError{Code: "42501", Message: "secret_driver"}
					var storageErr error = errors.New("secret_store")
					q := testGroupQuery{&fakeQuerier{}, func(context.Context, string, []config.MetricOutput) (map[string]postgres.GroupValue, error) {
						return availableRow("empty", map[string]float64{}), queryErr
					}}
					st := testGroupStore{timedStore{}, func(context.Context, store.Group) error { return storageErr }}
					m := availabilityMetric()
					s := NewScheduler(NewCollector(q, st, time.Second), []config.Metric{m}, time.Second, 1, log)
					poll := func() { s.collectAndLog(t.Context(), collectJob{metric: m, ts: time.Now()}, r) }
					poll()
					poll()
					time.Sleep(time.Minute)
					poll()
					storageErr = nil
					poll()
					if strings.Contains(buf.String(), "collection_recovered") {
						t.Error("marker success recovered poll")
					}
					queryErr = nil
					poll()
					logs := buf.String()
					if r.window.success != 1 || r.window.failed != 4 || strings.Contains(logs, "secret") || strings.Contains(logs, "sizes_status") || strings.Contains(logs, "insufficient_privileges") {
						t.Errorf("accounting or redaction: %+v / %s", r.window, logs)
					}
					if strings.Count(logs, "availability_write_failed") != 2 || strings.Contains(logs, "availability_write_recovered") != (level != "error") || strings.Contains(logs, "collection_recovered") != (level != "error") {
						t.Errorf("missing failure, reminder or recovery: %s", logs)
					}
					if format == "json" {
						var got []record
						for _, rec := range records(t, &buf) {
							if strings.HasPrefix(rec["event"].(string), "availability_") {
								got = append(got, rec)
							}
						}
						want := []record{
							{"event": "availability_write_failed", "level": "ERROR", "component": "collector", "metric": "database"},
							{"event": "availability_write_failed", "repeats": 2.0, "metric": "database"},
						}
						if level != "error" {
							want = append(want, record{"event": "availability_write_recovered", "level": "INFO", "metric": "database", "failed_attempts": 3.0})
						}
						checkRecords(t, got, want...)
					}
				})
			})
		}
	}
}
