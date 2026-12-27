package collect

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/store"
)

type timedStore struct {
	store.Store
	err error
}

func (s timedStore) Write(store.Point) error {
	time.Sleep(4 * time.Millisecond)
	return s.err
}

func (s timedStore) WriteSnapshot(context.Context, string, dynamic.Snapshot) error {
	time.Sleep(6 * time.Millisecond)
	return s.err
}

func TestJobTimings(t *testing.T) {
	multi := metric("two", config.MetricTypeMulti)
	multi.Columns = map[string]config.MetricType{"a": config.MetricTypeGauge, "b": config.MetricTypeGauge}
	writeErr := errors.New("failed to write")
	for _, tc := range []struct {
		name  string
		m     config.Metric
		err   error
		total time.Duration
	}{
		{"scalar", metric("one", config.MetricTypeCounter), nil, 7 * time.Millisecond},
		{"two writes", multi, nil, 11 * time.Millisecond},
		{"empty snapshot", dynamicCollectionMetric(), nil, 9 * time.Millisecond},
		{"first write fails", multi, writeErr, 7 * time.Millisecond},
		{"snapshot fails", dynamicCollectionMetric(), writeErr, 9 * time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				q := collectionDynamicQuery{fakeQuerier: &fakeQuerier{sleep: 3 * time.Millisecond, rowResult: map[string]float64{"a": 1, "b": 2}}, query: func(context.Context, string, string, string) ([]dynamic.Observation, error) {
					time.Sleep(3 * time.Millisecond)
					return []dynamic.Observation{}, nil
				}}
				c := NewCollector(q, timedStore{err: tc.err}, time.Second)
				got := c.collect(t.Context(), tc.m, time.Now().Add(-time.Hour))
				if !errors.Is(got.err, tc.err) || got.query != 3*time.Millisecond || got.total != tc.total {
					t.Fatalf("job = %+v, want query 3ms, total %v, error %v", got, tc.total, tc.err)
				}
			})
		})
	}
}
