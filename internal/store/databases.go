package store

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/config"
)

// ErrDatabaseConflict is safe to report without printing the database or SQL.
var ErrDatabaseConflict = errors.New("database conflicts with stored history, use a new output name or data directory")

// A v1 writer would silently discard bindings when publishing a new catalog.
// Only directories with alternate bindings need the v2 writer guard.
func (cat *segmentCatalog) validDatabases() bool {
	if len(cat.Databases) == 0 {
		return cat.Version == 1
	}
	if cat.Version != 2 {
		return false
	}
	for id, bindings := range cat.Databases {
		src, ok := cat.Sources[id]
		if !ok || len(bindings) == 0 {
			return false
		}
		for name, database := range bindings {
			if name == "" || !utf8.ValidString(name) || !config.ValidDatabaseName(database) || database == src.Database {
				return false
			}
		}
	}
	return true
}

// Groups and multi parents do not produce points of their own.
func publishedNames(m config.Metric) []string {
	var names []string
	add := func(name string, columns map[string]config.MetricType) {
		if len(columns) == 0 {
			names = append(names, name)
		}
		for column := range columns {
			names = append(names, name+"."+column)
		}
	}
	if m.Type == config.MetricTypeGroup {
		for _, out := range m.Outputs {
			add(out.Name, out.Columns)
		}
	} else {
		add(m.Name, m.Columns)
	}
	return names
}

// RegisterDatabases reserves all enabled series for a source together, before
// version and role selection. Existing reservations survive job removal.
func (s *SegmentSource) RegisterDatabases(ctx context.Context, metrics []config.Metric) error {
	db := s.store
	db.mu.Lock()
	defer db.mu.Unlock()
	if err := db.admit(); err != nil {
		return err
	}
	prior := db.cat.Databases[s.source.ID]
	var updated map[string]string
	var history *segmentView
	for i, m := range metrics {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !m.IsEnabled() {
			continue
		}
		alternate := m.Database != "" && m.Database != s.source.Database
		if !alternate && len(prior) == 0 {
			continue
		}
		for _, name := range publishedNames(m) {
			if previous, ok := prior[name]; ok {
				if previous != m.Database {
					return fmt.Errorf("metric #%d: %w", i+1, ErrDatabaseConflict)
				}
				continue
			}
			if !alternate {
				continue
			}
			// An unbound reading belongs to the anchor. Use the same
			// unrestricted view as change filtering so this includes
			// active and sealed data and predecessors kept by retention.
			if history == nil {
				tx := db.active.db.NewTransaction(false)
				defer tx.Discard()
				history = db.viewLocked(tx)
				updated = make(map[string]string, len(prior)+1)
				maps.Copy(updated, prior)
			}
			prefixes := append(s.scalarPrefixes(name), s.prefix(name, dynamicSnapshotKind))
			_, found, err := history.lookup(ctx, name, prefixes, minPointTime, maxPointTime)
			if err != nil {
				return err
			}
			if found {
				return fmt.Errorf("metric #%d: %w", i+1, ErrDatabaseConflict)
			}
			updated[name] = m.Database
		}
	}
	if updated == nil {
		return nil
	}
	next := db.cat
	next.Version = 2
	next.Databases = make(map[string]map[string]string, len(db.cat.Databases)+1)
	maps.Copy(next.Databases, db.cat.Databases)
	next.Databases[s.source.ID] = updated
	if !next.validDatabases() {
		return errOwnership
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return db.publish(next)
}
