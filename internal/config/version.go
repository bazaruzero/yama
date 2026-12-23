package config

import (
	"fmt"
	"iter"

	"gopkg.in/yaml.v3"
)

// A zero bound means the corresponding end of the range is open.
type versionQuery struct {
	min, max  int
	sql, file string
}

// HasVariants reports whether this job requires a PostgreSQL major version.
func (m Metric) HasVariants() bool { return len(m.variants) != 0 }

// ForVersion selects the execution copy for a connected period. An unknown
// major (zero) permits only jobs with a version-independent query.
func (m Metric) ForVersion(major int) (Metric, bool) {
	if !m.HasVariants() {
		return m, true
	}
	for _, q := range m.variants {
		if major > 0 && major >= q.min && (q.max == 0 || major <= q.max) {
			m.Query, m.queryFile = q.sql, q.file
			return m, true
		}
	}
	return Metric{}, false
}

// EnabledQueries yields each file name (empty for inline SQL) and destination
// for its text. Startup must account for every variant before connecting.
func (m *Metric) EnabledQueries() iter.Seq2[string, *string] {
	return func(yield func(string, *string) bool) {
		if !m.IsEnabled() {
			return
		}
		if !m.HasVariants() {
			yield(m.queryFile, &m.Query)
			return
		}
		for i := range m.variants {
			q := &m.variants[i]
			if !yield(q.file, &q.sql) {
				return
			}
		}
	}
}

func (raw *metricDefinition) applyQuerySource(m *Metric) error {
	if raw.PGVersion.IsZero() {
		return readQuery(&raw.Query, &m.Query, &m.queryFile)
	}
	if !raw.Query.IsZero() {
		return fmt.Errorf("query and pg_version cannot be combined")
	}
	node := resolveYAMLAlias(&raw.PGVersion)
	if node.Kind != yaml.SequenceNode || node.ShortTag() != "!!seq" || len(node.Content) == 0 {
		return fmt.Errorf("pg_version must be a non-empty sequence")
	}
	for i, entry := range node.Content {
		var q versionQuery
		fields := logFields{
			"min": versionBound(&q.min),
			"max": versionBound(&q.max),
			"query": func(node *yaml.Node, field string) error {
				if err := readQuery(node, &q.sql, &q.file); err != nil {
					return fmt.Errorf("%s: %w", field, err)
				}
				return nil
			},
		}
		if err := fields.read(entry, fmt.Sprintf("pg_version[%d]", i)); err != nil {
			return err
		}
		if q.sql == "" && q.file == "" {
			return fmt.Errorf("pg_version[%d] requires a query", i)
		}
		if q.max != 0 && q.min > q.max {
			return fmt.Errorf("pg_version[%d].min exceeds max", i)
		}
		for j, prev := range m.variants {
			if (prev.max == 0 || q.min <= prev.max) && (q.max == 0 || prev.min <= q.max) {
				return fmt.Errorf("pg_version[%d] overlaps pg_version[%d]", i, j)
			}
		}
		m.variants = append(m.variants, q)
	}
	return nil
}

func versionBound(dest *int) func(*yaml.Node, string) error {
	return func(node *yaml.Node, field string) error {
		node = resolveYAMLAlias(node)
		if node.Kind != yaml.ScalarNode || node.ShortTag() != "!!int" || node.Decode(dest) != nil || *dest <= 0 {
			return fmt.Errorf("%s must be a positive integer", field)
		}
		return nil
	}
}
