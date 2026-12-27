package collect

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/store"
)

type cancelPointWriter struct {
	*store.ScopedStore
	cancel context.CancelFunc
}

func (s cancelPointWriter) WriteGroupCount(ctx context.Context, group store.Group) (int, error) {
	s.cancel()
	return s.ScopedStore.WriteGroupCount(ctx, group)
}

func TestCanceledPointComparison(t *testing.T) {
	for _, typ := range []config.MetricType{config.MetricTypeGauge, config.MetricTypeMulti} {
		t.Run(string(typ), func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			st := cancelPointWriter{newDynamicCollectionStore(t), cancel}
			q := &fakeQuerier{value: 1, rowResult: map[string]float64{"a": 1}}
			m := metric("state", typ)
			m.ChangesOnly = true
			name := m.Name
			if typ == config.MetricTypeMulti {
				m.Columns = map[string]config.MetricType{"a": "gauge"}
				name += ".a"
			}
			result := NewCollector(q, st, time.Second).collect(ctx, m, time.Unix(1, 0))
			_, found, err := st.Latest(name)
			if !errors.Is(result.err, context.Canceled) || result.stored != 0 || err != nil || found {
				t.Errorf("canceled write: result=%+v found=%v err=%v", result, found, err)
			}
		})
	}
}

func TestChangesOnlyScalar(t *testing.T) {
	st := newDynamicCollectionStore(t)
	start := time.Unix(100, 0).UTC()
	end := start.Add(2 * time.Second)
	for _, tc := range []struct {
		name    string
		enabled bool
		count   int
	}{
		{"all", false, 3}, {"changes", true, 2},
	} {
		q := &fakeQuerier{}
		c := NewCollector(q, st, time.Second)
		m := metric(tc.name, config.MetricTypeGauge)
		m.ChangesOnly = tc.enabled
		for i, v := range []float64{1, 1, 2} {
			q.value = v
			if err := c.CollectOnce(t.Context(), m, start.Add(time.Duration(i)*time.Second)); err != nil {
				t.Fatal(err)
			}
		}
		points, err := st.Query(m.Name, start, end)
		if err != nil || q.calls != 3 || len(points) != tc.count ||
			points[0].Timestamp != start || points[tc.count-1].Timestamp != end || points[tc.count-1].Value != 2 {
			t.Errorf("%s: calls=%d points=%v err=%v", m.Name, q.calls, points, err)
		}
	}
}

func TestChangesOnlyMulti(t *testing.T) {
	st := newDynamicCollectionStore(t)
	q := &fakeQuerier{rowResult: map[string]float64{"a": 1, "b": 2, "c": 3}}
	c := NewCollector(q, st, time.Second)
	m := metric("multi", config.MetricTypeMulti)
	m.ChangesOnly = true
	m.Columns = map[string]config.MetricType{"a": "gauge", "b": "counter", "c": "gauge"}
	start := time.Unix(100, 0).UTC()
	end := start.Add(time.Second)
	if err := c.CollectOnce(t.Context(), m, start); err != nil {
		t.Fatal(err)
	}
	q.rowResult["b"] = 4
	if err := c.CollectOnce(t.Context(), m, end); err != nil {
		t.Fatal(err)
	}
	delete(q.rowResult, "c")
	q.rowResult["a"] = 5
	if err := c.CollectOnce(t.Context(), m, end.Add(time.Second)); err == nil || q.rowCalls != 3 {
		t.Fatalf("mismatch: calls=%d err=%v", q.rowCalls, err)
	}
	for child, count := range map[string]int{"a": 1, "b": 2, "c": 1} {
		points, err := st.Query("multi."+child, start, end.Add(time.Second))
		if err != nil || len(points) != count ||
			points[0].Timestamp != start ||
			(count == 2 && (points[1].Timestamp != end || points[1].Value != 4)) {
			t.Errorf("%s: points=%v err=%v", child, points, err)
		}
	}
}

func TestChangesOnlyDynamic(t *testing.T) {
	st := newDynamicCollectionStore(t)
	m := dynamicCollectionMetric()
	m.ChangesOnly = true
	var rows []dynamic.Observation
	calls := 0
	q := collectionDynamicQuery{&fakeQuerier{}, func(context.Context, string, string, string) ([]dynamic.Observation, error) {
		calls++
		return rows, nil
	}}
	c := NewCollector(q, st, time.Second)
	start := time.Unix(100, 0).UTC()
	for i, observations := range [][]dynamic.Observation{
		{{Key: "a"}, {Key: "b", Value: 2}}, {{Key: "b", Value: 2}, {Key: "a"}}, {}, {},
	} {
		rows = observations
		if err := c.CollectOnce(t.Context(), m, start.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	history := collectHistory(t, st, m.Name, start, start.Add(3*time.Second))
	if calls != 4 || len(history) != 2 || len(history[0].Observations) != 2 ||
		len(history[1].Observations) != 0 || history[1].Timestamp != start.Add(2*time.Second) {
		t.Fatalf("calls=%d history=%v", calls, history)
	}
}

type textQuery struct {
	*fakeQuerier
	text string
}

func (q *textQuery) QueryText(ctx context.Context, sql string) (string, error) {
	if _, ok := ctx.Deadline(); !ok || sql != "SELECT secret" {
		return "", errors.New("unexpected query or missing deadline")
	}
	q.calls++
	return q.text, q.err
}

type changeTestWriter interface {
	store.Store
	changeWriter
	Latest(string) (store.Point, bool, error)
}

type failingChangeStore struct {
	changeTestWriter
	err error
}

func (st *failingChangeStore) WriteIfChanged(p store.Point) error {
	if st.err != nil {
		return st.err
	}
	return st.changeTestWriter.WriteIfChanged(p)
}

func TestTextChangesOnlyRecoveryAndRetry(t *testing.T) {
	st := &failingChangeStore{changeTestWriter: newDynamicCollectionStore(t)}
	q := &textQuery{fakeQuerier: &fakeQuerier{}}
	c := NewCollector(q, st, time.Second)
	m := metric("state", config.MetricTypeText)
	m.Query = "SELECT secret"
	m.ChangesOnly = true
	cfg := config.LogConfig{Level: "info", Format: "json", Stats: config.LogStatsConfig{Enabled: true}}
	var out bytes.Buffer
	events, stats := logging.New(cfg, "test", &out)
	r := newReporter(cfg, events, stats, 1)
	failure := errors.New("secret error")
	for i, tc := range []struct {
		text               string
		queryErr, storeErr error
		saved              int64
		want               string
	}{
		{"", nil, nil, 1, ""},
		{"secret row", failure, nil, 1, ""},
		{"", nil, nil, 1, ""},
		{" secret ", nil, failure, 1, ""},
		{" secret ", nil, nil, 5, " secret "},
	} {
		q.text, q.err, st.err = tc.text, tc.queryErr, tc.storeErr
		result := c.collect(t.Context(), m, time.Unix(int64(i+1), 0))
		r.observe(m, result)
		p, found, err := st.Latest(m.Name)
		if (result.err != nil) != (tc.queryErr != nil || tc.storeErr != nil) || result.storage != (tc.storeErr != nil) ||
			err != nil || !found || p.Type != "text" || p.Text != tc.want || p.Timestamp != time.Unix(tc.saved, 0).UTC() {
			t.Errorf("run %d result=%+v latest=%+v found=%v err=%v", i, result, p, found, err)
		}
	}
	r.report(true)
	if q.calls != 5 || strings.Contains(out.String(), "secret") {
		t.Fatalf("calls=%d logs=%s", q.calls, &out)
	}
	checkRecords(t, records(t, &out),
		record{"event": "collection_failed"},
		record{"event": "collection_recovered"},
		record{"event": "collection_failed", "cause": "storage write failed"},
		record{"event": "collection_recovered"},
		record{"event": "stats", "success": 3.0, "failed": 2.0})
}
