// Package collect schedules and executes metric queries and stores results.
package collect

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/postgres"
	"github.com/bazaruzero/yama/internal/store"
)

// Querier executes metric queries. QueryValue serves counter/gauge metrics
// (one row, one numeric column); QueryRow serves multi metrics (one row,
// one or more numeric columns keyed by column name).
type Querier interface {
	QueryValue(ctx context.Context, query string) (float64, error)
	QueryRow(ctx context.Context, query string) (map[string]float64, error)
}

type textQuerier interface {
	QueryText(ctx context.Context, query string) (string, error)
}

type extensionQuerier interface {
	AcquireForExtensions(context.Context, []string) (context.Context, func(), error)
}

type changeWriter interface {
	WriteIfChanged(store.Point) error
}

// countingWriter reports committed observations after change filtering.
type countingWriter interface {
	WriteSnapshotCount(context.Context, string, dynamic.Snapshot, bool) (int, error)
	WriteGroupCount(context.Context, store.Group) (int, error)
}

type snapshotChangeWriter interface {
	WriteSnapshotIfChanged(context.Context, string, dynamic.Snapshot) error
}

type dynamicQuerier interface {
	QueryDynamic(ctx context.Context, query, keyColumn, valueColumn string) ([]dynamic.Observation, error)
}

type snapshotWriter interface {
	WriteSnapshot(ctx context.Context, family string, snapshot dynamic.Snapshot) error
}

// Collector executes one metric query per run and persists the result.
// An unchanged result counts as a successful run.
type Collector struct {
	q             Querier
	st            store.Store
	globalTimeout time.Duration
}

// NewCollector creates a Collector with globalTimeout as the fallback query
// timeout for metrics that do not set their own query_timeout.
func NewCollector(q Querier, st store.Store, globalTimeout time.Duration) *Collector {
	return &Collector{q: q, st: st, globalTimeout: globalTimeout}
}

// CollectOnce executes the metric's query once and stamps the result with
// ts, the shared cycle start time. With changes_only enabled, unchanged
// observations are skipped per scalar, per multi column or per complete
// dynamic snapshot.
func (c *Collector) CollectOnce(ctx context.Context, m config.Metric, ts time.Time) error {
	return c.collect(ctx, m, ts).err
}

type jobResult struct {
	values, stored        int
	query, total, timeout time.Duration
	queryEnd              time.Time
	storage               bool
	err                   error
}

func (result *jobResult) finishQuery(start time.Time) {
	result.queryEnd = time.Now()
	result.query = result.queryEnd.Sub(start)
}

func (c *Collector) collect(ctx context.Context, m config.Metric, ts time.Time) jobResult {
	return c.collectWithLease(postgres.WithDatabase(ctx, m.Database), m, ts, nil)
}

func (c *Collector) collectWithLease(ctx context.Context, m config.Metric, ts time.Time, releaseGroup func()) jobResult {
	start := time.Now()
	result := jobResult{timeout: m.EffectiveQueryTimeout(c.globalTimeout)}
	runCtx, cancel := context.WithTimeout(ctx, result.timeout)
	defer cancel()
	var releaseQuery func()
	if m.Type == config.MetricTypeGroup {
		releaseQuery = releaseGroup
	}
	if len(m.Extensions) != 0 {
		q, ok := c.q.(extensionQuerier)
		if !ok {
			result.err = fmt.Errorf("metric %q: extension checks unavailable", m.Name)
			return result
		}
		checked, release, err := q.AcquireForExtensions(runCtx, m.Extensions)
		if release != nil {
			releaseQuery = sync.OnceFunc(release)
			defer releaseQuery()
		}
		if err == nil {
			err = runCtx.Err()
		}
		if err != nil {
			result.finishQuery(start)
			result.err = fmt.Errorf("metric %q: %w", m.Name, err)
			result.total = result.query
			return result
		}
		runCtx = checked
	}
	// Release a checked session before writing. On query failure a role
	// lease must stay with the scheduler until it has handled SQLSTATE.
	finish := func(err error) {
		result.finishQuery(start)
		if err == nil && releaseQuery != nil {
			releaseQuery()
		}
	}
	switch m.Type {
	case config.MetricTypeGroup:
		result.err = c.collectGroup(runCtx, m, ts, &result, finish)
	case config.MetricTypeMulti:
		result.err = c.collectMulti(runCtx, m, ts, &result, finish)
	case config.MetricTypeDynamic:
		result.err = c.collectDynamic(runCtx, m, ts, &result, finish)
	default:
		result.err = c.collectScalar(runCtx, m, ts, &result, finish)
	}
	result.total = time.Since(start)
	return result
}

func (c *Collector) collectScalar(ctx context.Context, m config.Metric, ts time.Time, result *jobResult, finish func(error)) error {
	p := store.Point{Name: m.Name, Type: string(m.Type), Timestamp: ts.UTC()}
	var err error
	if m.Type == config.MetricTypeText {
		q, ok := c.q.(textQuerier)
		if !ok {
			return fmt.Errorf("metric %q: text collection requires a text querier", m.Name)
		}
		p.Text, err = q.QueryText(ctx, m.Query)
	} else {
		p.Value, err = c.q.QueryValue(ctx, m.Query)
	}
	finish(err)
	if err != nil {
		return fmt.Errorf("metric %q: %w", m.Name, err)
	}
	result.values = 1
	return c.writePoint(ctx, m, p, result)
}

func (c *Collector) writePoint(ctx context.Context, m config.Metric, p store.Point, result *jobResult) error {
	if st, ok := c.st.(countingWriter); ok {
		point := store.GroupPoint{Point: p, ChangesOnly: m.ChangesOnly}
		n, err := st.WriteGroupCount(ctx, store.Group{Points: []store.GroupPoint{point}})
		if err != nil {
			result.storage = true
			return fmt.Errorf("metric %q: store: %w", m.Name, err)
		}
		result.stored += n
		return nil
	}
	write := c.st.Write
	if m.ChangesOnly {
		writer, ok := c.st.(changeWriter)
		if !ok {
			result.storage = true
			return fmt.Errorf("metric %q: store does not support changes_only", m.Name)
		}
		write = writer.WriteIfChanged
	}
	if err := write(p); err != nil {
		result.storage = true
		return fmt.Errorf("metric %q: store: %w", m.Name, err)
	}
	if !m.ChangesOnly {
		result.stored++
	}
	return nil
}

func (c *Collector) collectDynamic(ctx context.Context, m config.Metric, ts time.Time, result *jobResult, finish func(error)) error {
	querier, canQuery := c.q.(dynamicQuerier)
	writer, canWrite := c.st.(snapshotWriter)
	if !canQuery || !canWrite {
		return fmt.Errorf("metric %q: dynamic collection requires a dynamic querier and a snapshot writer", m.Name)
	}
	observations, err := querier.QueryDynamic(ctx, m.Query, m.KeyColumn, m.ValueColumn)
	finish(err)
	if err != nil {
		return fmt.Errorf("metric %q: %w", m.Name, err)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("metric %q: %w", m.Name, err)
	}
	snapshot := dynamic.Snapshot{Timestamp: ts.UTC(), ValueType: m.ValueType, Observations: observations}
	result.values = len(observations)
	if st, ok := c.st.(countingWriter); ok {
		result.stored, err = st.WriteSnapshotCount(ctx, m.Name, snapshot, m.ChangesOnly)
		if err != nil {
			result.storage = true
			return fmt.Errorf("metric %q: store: %w", m.Name, err)
		}
		return nil
	}
	write := writer.WriteSnapshot
	if m.ChangesOnly {
		changes, ok := c.st.(snapshotChangeWriter)
		if !ok {
			result.storage = true
			return fmt.Errorf("metric %q: store does not support changes_only", m.Name)
		}
		write = changes.WriteSnapshotIfChanged
	}
	if err := write(ctx, m.Name, snapshot); err != nil {
		result.storage = true
		return fmt.Errorf("metric %q: store: %w", m.Name, err)
	}
	return nil
}

// collectMulti executes a multi metric's query and stores one point per
// declared column, sharing ts across all of them. The returned column set
// must exactly match the declared one; any mismatch fails the run without
// writing any points.
func (c *Collector) collectMulti(ctx context.Context, m config.Metric, ts time.Time, result *jobResult, finish func(error)) error {
	row, err := c.q.QueryRow(ctx, m.Query)
	finish(err)
	if err != nil {
		return fmt.Errorf("metric %q: %w", m.Name, err)
	}
	if err := matchColumns(m.Columns, row); err != nil {
		return fmt.Errorf("metric %q: %w", m.Name, err)
	}
	result.values = len(row)
	// Sorted order keeps writes deterministic.
	for _, col := range slices.Sorted(maps.Keys(m.Columns)) {
		p := store.Point{
			Name:      m.Name + "." + col,
			Type:      string(m.Columns[col]),
			Value:     row[col],
			Timestamp: ts.UTC(),
		}
		if err := c.writePoint(ctx, m, p, result); err != nil {
			return err
		}
	}
	return nil
}

type columnMismatch string

func (e columnMismatch) Error() string { return string(e) }
func (e columnMismatch) Unwrap() error { return postgres.AliasMismatch(e) }

// matchColumns verifies the query's returned column set exactly matches the
// declared columns, in both directions, naming both sorted sets on mismatch.
func matchColumns(declared map[string]config.MetricType, returned map[string]float64) error {
	if len(declared) == len(returned) {
		matched := true
		for col := range declared {
			if _, ok := returned[col]; !ok {
				matched = false
				break
			}
		}
		if matched {
			return nil
		}
	}
	return columnMismatch(fmt.Sprintf("column mismatch: declared %v, returned %v", slices.Sorted(maps.Keys(declared)), slices.Sorted(maps.Keys(returned))))
}
