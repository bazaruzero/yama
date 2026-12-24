package collect

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/postgres"
	"github.com/bazaruzero/yama/internal/store"
)

type groupQuerier interface {
	QueryGroup(context.Context, string, []config.MetricOutput) (map[string]postgres.GroupValue, error)
}

type groupWriter interface {
	WriteGroup(context.Context, store.Group) error
}

func (c *Collector) collectGroup(ctx context.Context, m config.Metric, ts time.Time, result *jobResult, release func()) error {
	q, ok := c.q.(groupQuerier)
	if !ok {
		return fmt.Errorf("metric %q: group collection requires a group querier", m.Name)
	}
	writer, ok := c.st.(groupWriter)
	if !ok {
		result.storage = true
		return fmt.Errorf("metric %q: store does not support group writes", m.Name)
	}
	start := time.Now()
	row, err := q.QueryGroup(ctx, m.Query, m.Outputs)
	result.finishQuery(start)
	if err != nil {
		return fmt.Errorf("metric %q: %w", m.Name, err)
	}
	if release != nil {
		release()
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("metric %q: %w", m.Name, err)
	}
	group, err := groupObservation(m.Outputs, row, ts.UTC())
	if err != nil {
		return fmt.Errorf("metric %q: %w", m.Name, err)
	}
	result.values = len(group.Points)
	for _, f := range group.Snapshots {
		result.values += len(f.Snapshot.Observations)
	}
	if st, ok := c.st.(countingWriter); ok {
		result.stored, err = st.WriteGroupCount(ctx, group)
	} else {
		err = writer.WriteGroup(ctx, group)
	}
	if err != nil {
		result.storage = true
		return fmt.Errorf("metric %q: store: %w", m.Name, err)
	}
	return nil
}

// The querier validates the entire row. Use configured names for every series
// and keep each output's change policy when expanding multi children.
func groupObservation(outputs []config.MetricOutput, row map[string]postgres.GroupValue, ts time.Time) (store.Group, error) {
	var group store.Group
	if len(row) != len(outputs) {
		return store.Group{}, columnMismatch("group columns must match declared outputs")
	}
	for _, out := range outputs {
		v, ok := row[out.Name]
		if !ok {
			return store.Group{}, columnMismatch("group columns must match declared outputs")
		}
		switch out.Type {
		case config.MetricTypeDynamic:
			observations := make([]dynamic.Observation, 0, len(v.Values))
			for key, value := range v.Values {
				observations = append(observations, dynamic.Observation{Key: key, Value: value})
			}
			group.Snapshots = append(group.Snapshots, store.GroupSnapshot{
				Family:      out.Name,
				Snapshot:    dynamic.Snapshot{Timestamp: ts, ValueType: out.ValueType, Observations: observations},
				ChangesOnly: out.ChangesOnly,
			})
		case config.MetricTypeMulti:
			for _, col := range slices.Sorted(maps.Keys(out.Columns)) {
				p := store.Point{Name: out.Name + "." + col, Type: string(out.Columns[col]), Value: v.Values[col], Timestamp: ts}
				group.Points = append(group.Points, store.GroupPoint{Point: p, ChangesOnly: out.ChangesOnly})
			}
		default:
			p := store.Point{Name: out.Name, Type: string(out.Type), Value: v.Number, Text: v.Text, Timestamp: ts}
			if out.Type == config.MetricTypeRecords {
				p.Type = string(config.MetricTypeText)
			}
			group.Points = append(group.Points, store.GroupPoint{Point: p, ChangesOnly: out.ChangesOnly})
		}
	}
	return group, nil
}
