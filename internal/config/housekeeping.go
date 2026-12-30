package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/logname"
	"gopkg.in/yaml.v3"
)

// HousekeepingConfig controls age and allocated disk limits for the whole store.
type HousekeepingConfig struct {
	Enabled          bool
	Retention        time.Duration
	RetentionMaxSize int64
	CheckInterval    time.Duration
}

// StorageDir returns the resolved per-agent directory under storage.data_dir.
func (cfg *AgentConfig) StorageDir() string { return cfg.storageDir }

func (h *HousekeepingConfig) load(node *yaml.Node) error {
	*h = HousekeepingConfig{
		Enabled: true, Retention: 30 * 24 * time.Hour,
		RetentionMaxSize: 1_000_000_000, CheckInterval: 5 * time.Minute,
	}
	return logFields{
		"enabled":            logBool(&h.Enabled),
		"retention":          optionalLimit(&h.Retention, logDuration(&h.Retention, true)),
		"retention_max_size": optionalLimit(&h.RetentionMaxSize, SizeField(&h.RetentionMaxSize)),
		"check_interval":     logDuration(&h.CheckInterval, false),
	}.read(node, "housekeeping")
}

// Only an integer zero disables a limit. Keep the log grammar for positive values.
func optionalLimit[T ~int64](dst *T, positive func(*yaml.Node, string) error) func(*yaml.Node, string) error {
	return func(node *yaml.Node, field string) error {
		n := resolveYAMLAlias(node)
		var value int64
		if n.Kind == yaml.ScalarNode && n.ShortTag() == "!!int" && n.Decode(&value) == nil && value == 0 {
			*dst = 0
			return nil
		}
		if err := positive(node, field); err != nil {
			return fmt.Errorf("%w, or integer 0 to disable", err)
		}
		return nil
	}
}

func (cfg *AgentConfig) loadStorage(node *yaml.Node, agentPath string) error {
	cfg.Storage = StorageConfig{DataDir: defaultDataDir, CompressionMethod: DefaultCompressionMethod}
	fields := logFields{
		"data_dir": logString(&cfg.Storage.DataDir),
		"compression_method": func(node *yaml.Node, field string) error {
			choices := []string{"none", "snappy", "zstd-1", "zstd-3", "zstd-6", "zstd-10"}
			method, ok := yamlString(node)
			if !ok || !slices.Contains(choices, method) {
				return fmt.Errorf("%s must be one of %s", field, strings.Join(choices, ", "))
			}
			cfg.Storage.CompressionMethod = method
			return nil
		},
	}
	if err := fields.read(node, "storage"); err != nil {
		return err
	}
	parent := cfg.Storage.DataDir
	if strings.TrimSpace(parent) == "" || strings.ContainsRune(parent, 0) {
		return errors.New("storage.data_dir must be a nonblank string without NUL bytes")
	}
	name := cfg.Agent.Name
	if strings.TrimSpace(name) == "" {
		host, err := os.Hostname()
		if err != nil {
			return fmt.Errorf("agent.name: local hostname: %w", err)
		}
		name = host + "-" + strconv.Itoa(cfg.Postgres.Port)
	}
	if !logname.ValidComponent(name) || len("yama-"+name) > 255 {
		return errors.New("agent.name must be a portable filename of at most 250 bytes using letters, digits, dots, hyphens or underscores")
	}
	dir, err := resolvePath(parent, "", true)
	if err != nil {
		return fmt.Errorf("storage.data_dir: %w", err)
	}
	cfg.storageDir = filepath.Join(dir, "yama-"+name)
	if info, err := os.Lstat(cfg.storageDir); err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("storage.data_dir: %w", err)
		}
	} else if info.Mode()&os.ModeSymlink != 0 {
		return errors.New("storage.data_dir must not select a linked agent directory")
	} else if !info.IsDir() {
		return errors.New("storage.data_dir selects an agent path that is not a directory")
	}
	if cfg.conflictsWithStorage(agentPath) {
		return errors.New("storage.data_dir conflicts with the agent configuration file")
	}
	if cfg.Log.Output != "stderr" {
		logDir, err := resolvePath(cfg.Log.Dir, cfg.storageDir, true)
		// Leave ordinary log destination failures to logging.OpenOutput.
		if errors.Is(err, errStorageConflict) || err == nil && cfg.generatedLogAncestor(logDir) {
			return errors.New("storage.data_dir conflicts with log.dir or generated log files")
		}
	}
	return nil
}

// ValidateStorageInputs protects the metrics and enabled SQL inputs before
// opening file logs. A failed metrics load still supplies a path to check.
func (cfg *AgentConfig) ValidateStorageInputs(metricsPath string, metrics *MetricsConfig) error {
	if cfg.conflictsWithStorage(metricsPath) {
		return fmt.Errorf("agent config %q: storage.data_dir conflicts with metrics config %q", cfg.Postgres.ConfigFile, metricsPath)
	}
	if cfg.SQLDir != "" && metrics != nil {
		for _, metric := range metrics.Metrics {
			for file := range metric.EnabledQueries() {
				if file != "" && cfg.conflictsWithStorage(cfg.SQLDir+string(os.PathSeparator)+file) {
					return fmt.Errorf("agent config %q: storage.data_dir conflicts with query.file in metrics config %q", cfg.Postgres.ConfigFile, metricsPath)
				}
			}
		}
	}
	return nil
}

func (cfg *AgentConfig) conflictsWithStorage(path string) bool {
	resolved, err := resolvePath(path, cfg.storageDir, false)
	return errors.Is(err, errStorageConflict) || err == nil && belowPath(resolved, cfg.storageDir)
}

func foldedDir(path string) string {
	return strings.TrimSuffix(strings.ToLower(filepath.ToSlash(path)), "/") + "/"
}

func belowPath(parent, child string) bool {
	return strings.HasPrefix(foldedDir(child), foldedDir(parent))
}

func (cfg *AgentConfig) generatedLogAncestor(dir string) bool {
	for path := cfg.storageDir; ; path = filepath.Dir(path) {
		if strings.EqualFold(path, dir) {
			return true
		}
		parent := filepath.Dir(path)
		if parent == path {
			return false
		}
		if strings.EqualFold(parent, dir) {
			name := filepath.Base(path)
			base := ".yama-" + cfg.Log.FileAgent
			_, _, match := cfg.Log.FileMask.Parse(name)
			return match || strings.EqualFold(name, base+".yama-lock") || cfg.Log.Rotation.Enabled && strings.EqualFold(name, base+".yama-start")
		}
	}
}

var errStorageConflict = errors.New("path enters managed storage")

// Follow existing links before handling "..". Validate every component because
// log setup creates missing directories even if a later ".." leaves them.
func resolvePath(path, excluded string, directory bool) (string, error) {
	dir := filepath.VolumeName(path) + string(filepath.Separator)
	if !filepath.IsAbs(path) {
		var err error
		dir, err = os.Getwd()
		if err != nil {
			return "", err
		}
		dir, err = filepath.EvalSymlinks(dir)
		if err != nil {
			return "", err
		}
	}
	parts := strings.Split(filepath.ToSlash(path[len(filepath.VolumeName(path)):]), "/")
	links := 0
	for len(parts) > 0 {
		part := parts[0]
		parts = parts[1:]
		if part == "" || part == "." {
			continue
		}
		next := filepath.Join(dir, part)
		if excluded != "" && belowPath(excluded, next) {
			return "", errStorageConflict
		}
		info, err := os.Lstat(next)
		if err != nil {
			if !os.IsNotExist(err) {
				return "", err
			}
			dir = next
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(next)
			if err != nil {
				return "", err
			}
			links++
			if links > 40 {
				return "", errors.New("too many symbolic links")
			}
			volume := filepath.VolumeName(target)
			if filepath.IsAbs(target) {
				dir = volume + string(filepath.Separator)
			}
			parts = append(strings.Split(filepath.ToSlash(target[len(volume):]), "/"), parts...)
			continue
		}
		if !info.IsDir() && (directory || len(parts) > 0) {
			return "", errors.New("path component is not a directory")
		}
		dir = next
	}
	if excluded != "" && belowPath(excluded, dir) {
		return "", errStorageConflict
	}
	return dir, nil
}
