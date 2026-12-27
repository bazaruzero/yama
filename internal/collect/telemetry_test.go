package collect

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/postgres"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/store"
)

func checkTelemetry(t *testing.T, got, want map[string]float64) {
	t.Helper()
	for k, v := range want {
		if x, ok := got[k]; !ok || x != v {
			t.Errorf("%s want %v, got %v", k, v, got)
		}
	}
}

func TestJobTelemetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithCancel(t.Context())
		ms := []config.Metric{}
		for _, name := range []string{"a", "b", "c", "d"} {
			ms = append(ms, metric(name, "gauge"))
		}
		s := NewScheduler(NewCollector(&fakeQuerier{sleep: 246 * time.Millisecond}, timedStore{}, time.Second), ms, time.Minute, 4, nil)
		tel := NewTelemetry(time.Now())
		s.SetTelemetry(tel)
		go s.Run(ctx)
		time.Sleep(5 * time.Second)
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"running_avg": .2, "running_max": 4, "workers": 4, "jobs": .8, "values": .8, "stored": .8, "healthy": 4, "query_avg": 246, "collection_max": 250, "wait_max": 0})
		stop()
		synctest.Wait()
	})

	synctest.Test(t, func(t *testing.T) {
		q := &fakeQuerier{sleep: time.Second}
		ms := []config.Metric{metric("a", "gauge"), metric("b", "gauge")}
		s := NewScheduler(NewCollector(q, timedStore{}, 3*time.Second), ms, time.Minute, 1, nil)
		tel := NewTelemetry(time.Now())
		s.SetTelemetry(tel)
		ctx, stop := context.WithCancel(t.Context())
		go s.Run(ctx)
		time.Sleep(500 * time.Millisecond)
		stop()
		synctest.Wait()
		time.Sleep(500 * time.Millisecond)
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"jobs": 0, "failed": 0, "pending_avg": .5, "running_avg": .5, "untested": 2})
		time.Sleep(time.Second)
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"pending_max": 0, "running_max": 0})
	})

	synctest.Test(t, func(t *testing.T) {
		tel := NewTelemetry(time.Now())
		m := groupMetric()
		s := NewScheduler(nil, []config.Metric{m}, time.Second, 3, nil)
		s.SetTelemetry(tel)
		s.logCfg.Stats.Enabled = true
		s.logCfg.Stats.ReportInterval = time.Minute
		_, r, finish := s.startReports(t.Context())
		defer finish()
		tel.connected(nil)
		success := time.Now().UTC()
		r.observe(m, jobResult{})
		time.Sleep(time.Second)
		first := time.Now().UTC()
		r.observe(m, jobResult{err: errors.New("secret")})
		time.Sleep(time.Second)
		r.observe(m, jobResult{err: context.DeadlineExceeded})
		r.skip(m)
		r.report(false)
		x := tel.Status()
		if len(x.Failures) != 1 || x.Failures[0].LastSuccess != success || x.Failures[0].FirstFailure != first || x.Failures[0].Consecutive != 2 || x.Failures[0].Cause != "query timeout" {
			t.Fatalf("%+v", x)
		}
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"failed": 1, "timeouts": .5, "jobs": .5, "skipped": .5, "failing": 1})
		retry := r.connectionLost(context.DeadlineExceeded, time.Second, time.Second)
		if x := tel.Status(); x.Connection != "Disconnected" || !x.NextRetry.Equal(retry.at) || x.DownSince.IsZero() {
			t.Fatalf("%+v", x)
		}
		time.Sleep(time.Second)
		tel.retry()
		if x := tel.Status(); x.Connection != "Reconnecting" || x.Attempts != 1 {
			t.Fatalf("%+v", x)
		}
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"suspended": 1, "failing": 0, "failed": 0, "retries": 1, "connected": 0})
		tel.connected(nil)
		r.observe(m, jobResult{})
		if x := tel.Status(); len(x.Failures) != 0 || x.Connection != "Connected" || !x.DownSince.IsZero() {
			t.Fatalf("%+v", x)
		}
	})
}

func TestJobTelemetryWrites(t *testing.T) {
	t.Run("single", func(t *testing.T) { checkJobWrites(t, newDynamicCollectionStore(t)) })
	t.Run("segmented", func(t *testing.T) {
		db, err := store.OpenSegments(t.TempDir(), config.HousekeepingConfig{})
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		d, err := source.New("db-a", 5432, "postgres")
		if err != nil {
			t.Fatal(err)
		}
		st, err := db.ForSource(d)
		if err != nil {
			t.Fatal(err)
		}
		checkJobWrites(t, st)
	})
}

func checkJobWrites(t *testing.T, st store.Store) {
	ts := time.Unix(100, 0)
	check := func(q Querier, m config.Metric, values, repeat int) {
		t.Helper()
		c := NewCollector(q, st, time.Second)
		for i, want := range []int{values, repeat} {
			got := c.collect(t.Context(), m, ts.Add(time.Duration(i)*time.Second))
			if got.err != nil || got.values != values || got.stored != want {
				t.Fatalf("%s run %d: %+v", m.Name, i, got)
			}
		}
	}
	check(testGroupQuery{&fakeQuerier{}, func(context.Context, string, []config.MetricOutput) (map[string]postgres.GroupValue, error) {
		return groupRow(), nil
	}}, groupMetric(), 7, 1) // The two-row records snapshot contributes one filtered point.
	m := dynamicCollectionMetric()
	m.ChangesOnly = true
	rows := []dynamic.Observation{{Key: "x"}, {Key: "y"}}
	q := collectionDynamicQuery{&fakeQuerier{}, func(context.Context, string, string, string) ([]dynamic.Observation, error) { return rows, nil }}
	check(q, m, 2, 0)
	rows = nil
	m.Name = "empty"
	check(q, m, 0, 0)
	text := metric("text", "text")
	text.Query = "SELECT secret"
	text.ChangesOnly = true
	check(&textQuery{&fakeQuerier{}, "value"}, text, 1, 0)
	multi := metric("multi", "multi")
	multi.Columns = map[string]config.MetricType{"a": "counter", "b": "gauge"}
	multi.ChangesOnly = true
	row := &fakeQuerier{rowResult: map[string]float64{"a": 1, "b": 2}}
	check(row, multi, 2, 0)
	multi.Name = "partial"
	multi.Columns["b"] = "invalid"
	result := NewCollector(row, st, time.Second).collect(t.Context(), multi, ts)
	if result.err == nil || result.stored != 1 || result.values != 2 {
		t.Fatalf("partial %+v", result)
	}
}

func TestJobTelemetryDiscardBeforeDrain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// timedStore holds the only worker inside a write for four milliseconds.
		q := &fakeQuerier{}
		ms := []config.Metric{metric("running", "gauge"), metric("queued", "gauge")}
		s := NewScheduler(NewCollector(q, timedStore{}, time.Second), ms, time.Minute, 1, nil)
		tel := NewTelemetry(time.Now())
		s.SetTelemetry(tel)
		enabled, r, finish := s.startReports(t.Context())
		defer finish()
		failed := make(chan struct{})
		tel.connected(nil)
		go s.runPeriod(t.Context(), enabled, r, failed)
		time.Sleep(time.Millisecond)
		close(failed)
		time.Sleep(time.Millisecond)
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"pending_avg": .5, "running_avg": 1, "suspended": 2})
		time.Sleep(time.Millisecond)
		checkTelemetry(t, tel.Sample(time.Now()), map[string]float64{"pending_avg": 0, "pending_max": 0, "running_avg": 1})
		time.Sleep(2 * time.Millisecond)
		synctest.Wait()
		if q.calls != 1 {
			t.Fatalf("started %d jobs, want one", q.calls)
		}
	})
}
