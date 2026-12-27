package config

import (
	"fmt"
	"log/slog"
	"path/filepath"
)

// InputError identifies a known field, one-based list entry or YAML line.
// Check commands can report these without formatting the underlying error.
type InputError struct {
	Field string
	Index int
	Line  int
	Err   error
}

func (e *InputError) Error() string { return e.Err.Error() }
func (e *InputError) Unwrap() error { return e.Err }

// Load validates both configurations and resolves enabled SQL file references
// before the agent starts any services.
func Load(agentPath, metricsPath string, log *slog.Logger) (*AgentConfig, *MetricsConfig, error) {
	agent, err := LoadAgent(agentPath)
	if err != nil {
		return nil, nil, err
	}

	metrics, err := LoadMetrics(metricsPath)
	if err != nil {
		return agent, nil, err
	}
	if err := agent.ResolveMetrics(agentPath, metricsPath, metrics, log); err != nil {
		return agent, nil, err
	}
	return agent, metrics, nil
}

// ResolveMetrics validates the result of LoadMetrics against agent settings
// and fills in the enabled file queries before any service starts.
func (agent *AgentConfig) ResolveMetrics(agentPath, metricsPath string, metrics *MetricsConfig, log *slog.Logger) error {
	if err := agent.ValidateStorageInputs(metricsPath, metrics); err != nil {
		return err
	}
	var err error
	var dir *sqlDirectory
	if agent.SQLDir != "" {
		dir, err = openSQLDir(agent.SQLDir)
		if err != nil {
			return &InputError{Field: "sql_dir", Err: fmt.Errorf("agent config %q: sql_dir %q: %w", agentPath, agent.SQLDir, err)}
		}
		defer dir.Close()
	}

	if err := ValidateQueryTimeouts(agent, metrics); err != nil {
		return fmt.Errorf("validate %q: %w", metricsPath, err)
	}

	cache := make(map[string]loadedQuery)
	fileMetrics := 0
	for i := range metrics.Metrics {
		metric := &metrics.Metrics[i]
		hasFile := false
		for file, sql := range metric.EnabledQueries() {
			if file == "" {
				continue
			}
			if dir == nil {
				return &InputError{Field: "query.file", Index: i + 1, Err: fmt.Errorf(
					"metrics config %q: metric %q: query.file %q requires sql_dir in %q", metricsPath, metric.Name, file, agentPath)}
			}
			query, ok := cache[file]
			if !ok {
				query, err = dir.read(file)
				if err != nil {
					return &InputError{Field: "query.file", Index: i + 1, Err: fmt.Errorf(
						"metrics config %q: metric %q: query.file %q: %w", metricsPath, metric.Name, filepath.Join(dir.path, file), err)}
				}
				cache[file] = query
			}
			*sql = query.text
			hasFile = true
		}
		if hasFile {
			fileMetrics++
		}
	}

	if log == nil {
		log = slog.Default()
	}
	if dir != nil {
		log.Info("sql_files_loaded", "sql_dir", dir.path, "files", len(cache), "metrics", fileMetrics)
	}
	for _, metric := range metrics.Metrics {
		for file, sql := range metric.EnabledQueries() {
			if file != "" {
				log.Debug("sql_file_loaded", "metric", metric.Name, "file", file, "size_bytes", cache[file].size)
			} else if agent.Log.IncludeSQL {
				log.Debug("inline_sql", "metric", metric.Name, "sql", *sql)
			}
		}
	}
	return nil
}
