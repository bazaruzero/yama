package collect

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/postgres"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/store"
)

var (
	_ dynamicQuerier = (*postgres.Pool)(nil)
	_ snapshotWriter = (*store.ScopedStore)(nil)
)

type collectionDynamicQuery struct {
	*fakeQuerier
	query func(context.Context, string, string, string) ([]dynamic.Observation, error)
}

func (q collectionDynamicQuery) QueryDynamic(ctx context.Context, sql, keyColumn, valueColumn string) ([]dynamic.Observation, error) {
	return q.query(ctx, sql, keyColumn, valueColumn)
}

type snapshotTestStore interface {
	store.Store
	VisitSnapshots(context.Context, string, time.Time, time.Time, func(dynamic.Snapshot) error) error
}
type collectionDynamicStore struct {
	snapshotTestStore
	writeSnapshot func(context.Context, string, dynamic.Snapshot) error
}

func (s collectionDynamicStore) WriteSnapshot(ctx context.Context, family string, snapshot dynamic.Snapshot) error {
	return s.writeSnapshot(ctx, family, snapshot)
}

func newDynamicCollectionStore(t *testing.T) *store.ScopedStore {
	t.Helper()
	db, err := store.OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	desc, err := source.New("db-a", 5432, "postgres")
	if err != nil {
		t.Fatal(err)
	}
	st, err := db.ForSource(desc)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func dynamicCollectionMetric() config.Metric {
	return config.Metric{
		Name: "Wait.Activité", Type: config.MetricTypeDynamic, ValueType: dynamic.Gauge,
		Query: "SELECT category, reading FROM a_metric", KeyColumn: "Category", ValueColumn: "Reading",
	}
}

func collectHistory(t *testing.T, st snapshotTestStore, family string, from, to time.Time) []dynamic.Snapshot {
	t.Helper()
	var snapshots []dynamic.Snapshot
	err := st.VisitSnapshots(context.Background(), family, from, to, func(snapshot dynamic.Snapshot) error {
		snapshots = append(snapshots, snapshot)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return snapshots
}

func TestDynamicCollectionStoresEmptyAndExplicitZero(t *testing.T) {
	st := newDynamicCollectionStore(t)
	calls := 0
	q := collectionDynamicQuery{fakeQuerier: &fakeQuerier{}, query: func(_ context.Context, sql, key, value string) ([]dynamic.Observation, error) {
		if sql != "SELECT category, reading FROM a_metric" || key != "Category" || value != "Reading" {
			return nil, fmt.Errorf("unexpected SQL or aliases: %q %q %q", sql, key, value)
		}
		calls++
		switch calls {
		case 1:
			return []dynamic.Observation{}, nil
		case 2:
			return []dynamic.Observation{{Key: " CPU ", Value: 0}}, nil
		default:
			return nil, errors.New("queried a family more than once per execution")
		}
	}}
	c := NewCollector(q, st, time.Second)
	m := dynamicCollectionMetric()
	ts := time.Date(2026, 12, 7, 15, 0, 0, 123, time.FixedZone("UTC+3", 3*60*60))
	if err := c.CollectOnce(context.Background(), m, ts); err != nil {
		t.Fatal(err)
	}
	m.ValueType = dynamic.Counter
	if err := c.CollectOnce(context.Background(), m, ts.Add(time.Second)); err != nil {
		t.Fatal(err)
	}

	got := collectHistory(t, st, m.Name, ts, ts.Add(time.Second))
	if len(got) != 2 {
		t.Fatalf("snapshots = %v, want an empty snapshot and a snapshot containing a numeric zero", got)
	}
	empty, zero := got[0], got[1]
	if !empty.Timestamp.Equal(ts) || empty.Timestamp.Location() != time.UTC ||
		empty.ValueType != dynamic.Gauge || empty.Observations == nil || len(empty.Observations) != 0 {
		t.Errorf("empty snapshot = %+v, want empty gauge snapshot at %s", empty, ts.UTC())
	}
	if !zero.Timestamp.Equal(ts.Add(time.Second)) || zero.Timestamp.Location() != time.UTC ||
		zero.ValueType != dynamic.Counter || !slices.Equal(zero.Observations, []dynamic.Observation{{Key: " CPU ", Value: 0}}) {
		t.Errorf("zero snapshot = %+v, want counter snapshot recording one exact category", zero)
	}
	points, err := st.Query(m.Name, ts, ts.Add(time.Second))
	if err != nil || len(points) != 0 {
		t.Errorf("ordinary points = %v, error = %v, want only dynamic snapshots", points, err)
	}
}

func TestDynamicCollectionSkipsPublicationOnQueryErrorOrCancellation(t *testing.T) {
	cursorErr := errors.New("cursor failed after returning data")
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"partial result before failure", cursorErr},
		{"canceled after query", context.Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			m := dynamicCollectionMetric()
			q := collectionDynamicQuery{fakeQuerier: &fakeQuerier{}, query: func(context.Context, string, string, string) ([]dynamic.Observation, error) {
				prefix := []dynamic.Observation{{Key: "CPU", Value: 1}}
				if tc.err == context.Canceled {
					cancel()
					return prefix, nil
				}
				return prefix, tc.err
			}}
			st := collectionDynamicStore{snapshotTestStore: newDynamicCollectionStore(t), writeSnapshot: func(context.Context, string, dynamic.Snapshot) error {
				t.Error("attempted snapshot publication after failure")
				return errors.New("unexpected write")
			}}
			ts := time.Now().UTC()
			c := NewCollector(q, st, time.Second)
			err := c.CollectOnce(ctx, m, ts)
			if !errors.Is(err, tc.err) || !strings.Contains(err.Error(), m.Name) {
				t.Errorf("collection error = %v, want %v scoped to %q", err, tc.err, m.Name)
			}
			snapshots := collectHistory(t, st, m.Name, ts, ts)
			points, err := st.Query(m.Name, ts, ts)
			if len(snapshots) != 0 || err != nil || len(points) != 0 {
				t.Errorf("persisted after failure: snapshots=%v points=%v error=%v", snapshots, points, err)
			}
		})
	}
}

func TestDynamicCollectionUsesEffectiveDeadline(t *testing.T) {
	for _, override := range []bool{false, true} {
		t.Run(fmt.Sprintf("override=%t", override), func(t *testing.T) {
			global := 40 * time.Millisecond
			wantTimeout := global
			m := dynamicCollectionMetric()
			if override {
				global = 2 * time.Second
				wantTimeout = 20 * time.Millisecond
				m.QueryTimeout = config.Duration{Duration: wantTimeout}
			}
			start := time.Now()
			q := collectionDynamicQuery{fakeQuerier: &fakeQuerier{}, query: func(ctx context.Context, _, _, _ string) ([]dynamic.Observation, error) {
				deadline, ok := ctx.Deadline()
				if !ok || deadline.Before(start.Add(wantTimeout)) || deadline.After(time.Now().Add(wantTimeout)) {
					t.Errorf("query deadline = %s (present = %t), want an effective timeout of %s", deadline, ok, wantTimeout)
					return nil, errors.New("wrong query deadline")
				}
				<-ctx.Done()
				return nil, ctx.Err()
			}}
			st := newDynamicCollectionStore(t)
			c := NewCollector(q, st, global)
			ts := time.Now().UTC()
			if err := c.CollectOnce(context.Background(), m, ts); !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("collection error = %v, want deadline exceeded", err)
			}
			if snapshots := collectHistory(t, st, m.Name, ts, ts); len(snapshots) != 0 {
				t.Errorf("published after the deadline: %v", snapshots)
			}
		})
	}
}

func TestDynamicCollectionSchedulerContinuesAfterStorageFailure(t *testing.T) {
	st := newDynamicCollectionStore(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	failedWrite := errors.New("failed snapshot transaction")
	attempts := 0
	q := collectionDynamicQuery{fakeQuerier: &fakeQuerier{value: 11}, query: func(context.Context, string, string, string) ([]dynamic.Observation, error) {
		return []dynamic.Observation{{Key: "CPU", Value: 3}}, nil
	}}
	writer := collectionDynamicStore{snapshotTestStore: st, writeSnapshot: func(ctx context.Context, family string, s dynamic.Snapshot) error {
		attempts++
		if attempts == 2 {
			return failedWrite
		}
		err := st.WriteSnapshot(ctx, family, s)
		if attempts == 3 {
			cancel()
		}
		return err
	}}
	dyn := dynamicCollectionMetric()
	dyn.Interval = config.Duration{Duration: 20 * time.Millisecond}
	dyn.QueryTimeout = config.Duration{Duration: 15 * time.Millisecond}
	scalar := metric("scalar", config.MetricTypeGauge)
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, nil))
	s := NewScheduler(NewCollector(q, writer, time.Second), []config.Metric{dyn, scalar}, time.Minute, 1, log)
	from := time.Now()
	s.Run(ctx)
	to := time.Now()

	snapshots := collectHistory(t, st, dyn.Name, from, to)
	if len(snapshots) != 2 {
		t.Fatalf("snapshots = %v, want two successful publications around one failed run", snapshots)
	}
	if got := snapshots[1].Timestamp.Sub(snapshots[0].Timestamp); got < 40*time.Millisecond {
		t.Errorf("successful runs separated by %s, want two full 20ms intervals", got)
	}
	points, err := st.Query(scalar.Name, from, to)
	if err != nil || len(points) != 1 || points[0].Value != 11 || points[0].Timestamp != snapshots[0].Timestamp ||
		points[0].Timestamp.Location() != time.UTC {
		t.Errorf("scalar points = %v, error = %v, want a scalar point sharing the first dynamic UTC timestamp %v", points, err, snapshots[0].Timestamp)
	}
	if !strings.Contains(logs.String(), "collection_failed") || !strings.Contains(logs.String(), dyn.Name) ||
		!strings.Contains(logs.String(), "storage write failed") || strings.Contains(logs.String(), failedWrite.Error()) {
		t.Errorf("missing family and reason in collection failure: %s", logs.String())
	}
}
