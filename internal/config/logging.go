package config

import (
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/logname"
	"gopkg.in/yaml.v3"
)

// AgentIdentity is the agent's operator-facing log identity.
type AgentIdentity struct {
	Name string
}

// InstanceName returns the configured identity or the local hostname and PostgreSQL port.
func (cfg *AgentConfig) InstanceName() string {
	if strings.TrimSpace(cfg.Agent.Name) != "" {
		return cfg.Agent.Name
	}
	host, _ := os.Hostname()
	return net.JoinHostPort(host, strconv.Itoa(cfg.Postgres.Port))
}

// LogConfig holds resolved output settings and any collector-specific diagnostics.
type LogConfig struct {
	Level                 string
	Output                string
	Dir                   string
	FileAgent             string
	FileMask              *logname.Pattern
	Format                string
	IncludeSQL            bool
	SlowQueryThresholdPct int
	Stats                 LogStatsConfig
	Rotation              LogRotationConfig
}

// LogStatsConfig controls periodic and final collection statistics.
type LogStatsConfig struct {
	Enabled        bool
	ReportInterval time.Duration
}

// LogRotationConfig controls active file rotation and archive cleanup.
type LogRotationConfig struct {
	Enabled      bool
	Interval     time.Duration
	MaxSize      int64
	Retention    time.Duration
	MaxTotalSize int64
	Compress     bool
}

func (cfg *AgentConfig) loadLogging(agentNode, logNode *yaml.Node, levelOverride string) error {
	identity := logFields{"name": logString(&cfg.Agent.Name)}
	if err := identity.read(agentNode, "agent"); err != nil {
		return err
	}
	return cfg.Log.load(logNode, logSource{
		name: cfg.Agent.Name, port: strconv.Itoa(cfg.Postgres.Port), levelOverride: levelOverride,
	})
}

// DashboardLogging reads only the output settings supported by yama-web.
func DashboardLogging(node *yaml.Node, name, port string) (LogConfig, error) {
	var log LogConfig
	err := log.load(node, logSource{
		dashboard: true, name: name, port: port, levelOverride: os.Getenv("YAMA_WEB_LOG_LEVEL"),
	})
	return log, err
}

type logSource struct {
	dashboard     bool
	name, port    string
	levelOverride string
}

func (log *LogConfig) load(logNode *yaml.Node, source logSource) error {
	*log = LogConfig{
		Level:  "info",
		Output: "stderr",
		Format: "text",
		Rotation: LogRotationConfig{
			Enabled:      true,
			Interval:     24 * time.Hour,
			MaxSize:      100_000_000,
			Retention:    7 * 24 * time.Hour,
			MaxTotalSize: 1_000_000_000,
			Compress:     true,
		},
	}
	mask := logname.DefaultMask
	var maskSet bool
	fields := logFields{
		"level":  logString(&log.Level),
		"output": logString(&log.Output),
		"dir":    logString(&log.Dir),
		"file_mask": func(node *yaml.Node, field string) error {
			maskSet = true
			return logString(&mask)(node, field)
		},
		"format": logString(&log.Format),
		"rotation": logFields{
			"enabled":        logBool(&log.Rotation.Enabled),
			"interval":       logDuration(&log.Rotation.Interval, false),
			"max_size":       SizeField(&log.Rotation.MaxSize),
			"retention":      logDuration(&log.Rotation.Retention, true),
			"max_total_size": SizeField(&log.Rotation.MaxTotalSize),
			"compress":       logBool(&log.Rotation.Compress),
		}.read,
	}
	nameField, levelEnv := "agent.name", "YAMA_LOG_LEVEL"
	compile := logname.Compile
	if source.dashboard {
		nameField, levelEnv = "ui.name", "YAMA_WEB_LOG_LEVEL"
		mask, compile = logname.DashboardMask, logname.CompileDashboard
	} else {
		log.SlowQueryThresholdPct = 80
		log.Stats = LogStatsConfig{Enabled: true, ReportInterval: time.Minute}
		fields["include_sql"] = logBool(&log.IncludeSQL)
		fields["slow_query_threshold_pct"] = logPercentage(&log.SlowQueryThresholdPct)
		fields["stats"] = logFields{
			"enabled":         logBool(&log.Stats.Enabled),
			"report_interval": logDuration(&log.Stats.ReportInterval, false),
		}.read
	}
	if err := fields.read(logNode, "log"); err != nil {
		return err
	}
	levels := []string{"error", "info", "debug"}
	if !slices.Contains(levels, log.Level) {
		return errors.New("log.level must be error, info or debug")
	}
	if !slices.Contains([]string{"stderr", "file", "both"}, log.Output) {
		return errors.New("log.output must be stderr, file or both")
	}
	if !slices.Contains([]string{"text", "json"}, log.Format) {
		return errors.New("log.format must be text or json")
	}
	if strings.ContainsRune(log.Dir, 0) || log.Output != "stderr" && strings.TrimSpace(log.Dir) == "" {
		return errors.New("log.dir must be a nonblank directory without NUL bytes for file or both output")
	}
	if log.Output != "stderr" || maskSet {
		name := source.name
		if strings.TrimSpace(name) == "" {
			host, err := os.Hostname()
			if err != nil {
				return fmt.Errorf("%s: local hostname: %w", nameField, err)
			}
			name = host + "-" + source.port
		}
		pattern, err := compile(mask, name)
		if err != nil {
			return err
		}
		log.FileMask = pattern
		log.FileAgent = name
		if source.dashboard {
			log.FileAgent = "web-" + name
		}
	}
	if source.levelOverride != "" {
		if !slices.Contains(levels, source.levelOverride) {
			return fmt.Errorf("%s must be error, info or debug", levelEnv)
		}
		log.Level = source.levelOverride
	}
	return nil
}

type logFields map[string]func(*yaml.Node, string) error

// Parsing nodes keeps null distinguishable from omission and prevents YAML coercion.
func (fields logFields) read(node *yaml.Node, path string) error {
	if node == nil || node.IsZero() {
		return nil
	}
	node = resolveYAMLAlias(node)
	if node.Kind != yaml.MappingNode || node.ShortTag() != "!!map" {
		return fmt.Errorf("%s must be a mapping", path)
	}
	seen := make(map[string]bool, len(fields))
	for i := 0; i < len(node.Content); i += 2 {
		key, ok := yamlString(node.Content[i])
		if !ok {
			return fmt.Errorf("%s keys must be strings", path)
		}
		readValue, known := fields[key]
		if !known {
			return fmt.Errorf("%s.%s is unknown", path, safeFieldName(node.Content[i]))
		}
		field := path + "." + key
		if seen[key] {
			return fmt.Errorf("%s is specified more than once", field)
		}
		seen[key] = true
		if err := readValue(node.Content[i+1], field); err != nil {
			return err
		}
	}
	return nil
}

func logString(target *string) func(*yaml.Node, string) error {
	return func(node *yaml.Node, field string) error {
		value, ok := yamlString(node)
		if !ok {
			return fmt.Errorf("%s must be a string", field)
		}
		*target = value
		return nil
	}
}

func logBool(target *bool) func(*yaml.Node, string) error {
	return func(node *yaml.Node, field string) error {
		node = resolveYAMLAlias(node)
		if node.Kind != yaml.ScalarNode || node.ShortTag() != "!!bool" || node.Decode(target) != nil {
			return fmt.Errorf("%s must be a boolean", field)
		}
		return nil
	}
}

func logPercentage(target *int) func(*yaml.Node, string) error {
	return func(node *yaml.Node, field string) error {
		node = resolveYAMLAlias(node)
		if node.Kind != yaml.ScalarNode || node.ShortTag() != "!!int" || node.Decode(target) != nil || *target < 0 || *target > 100 {
			return fmt.Errorf("%s must be an integer from 0 to 100", field)
		}
		return nil
	}
}

func logDuration(target *time.Duration, days bool) func(*yaml.Node, string) error {
	return func(node *yaml.Node, field string) error {
		value := resolveYAMLAlias(node)
		if value.Kind == yaml.ScalarNode {
			switch value.ShortTag() {
			case "!!int":
				var seconds int64
				if value.Decode(&seconds) == nil && seconds > 0 && seconds <= math.MaxInt64/int64(time.Second) {
					*target = time.Duration(seconds) * time.Second
					return nil
				}
			case "!!str":
				if duration, err := time.ParseDuration(value.Value); err == nil && duration > 0 {
					*target = duration
					return nil
				}
				if whole, ok := strings.CutSuffix(value.Value, "d"); days && ok {
					if duration, ok := positiveDecimalUnits(whole, int64(24*time.Hour)); ok {
						*target = time.Duration(duration)
						return nil
					}
				}
			}
		}
		if days {
			return fmt.Errorf("%s must be a positive duration, integer seconds or whole days within range", field)
		}
		return fmt.Errorf("%s must be a positive duration or integer seconds within range", field)
	}
}

// SizeField decodes a positive whole decimal byte size for a YAML setting.
func SizeField(target *int64) func(*yaml.Node, string) error {
	return func(node *yaml.Node, field string) error {
		if value, ok := yamlString(node); ok {
			for _, unit := range []struct {
				suffix string
				bytes  int64
			}{{"GB", 1_000_000_000}, {"MB", 1_000_000}, {"KB", 1_000}, {"B", 1}} {
				if whole, ok := strings.CutSuffix(value, unit.suffix); ok {
					if size, ok := positiveDecimalUnits(whole, unit.bytes); ok {
						*target = size
						return nil
					}
					break
				}
			}
		}
		return fmt.Errorf("%s must be a positive whole size with B, KB, MB or GB within range", field)
	}
}

func positiveDecimalUnits(value string, multiplier int64) (int64, bool) {
	amount, err := strconv.ParseUint(value, 10, 63)
	if err != nil || amount == 0 || amount > uint64(math.MaxInt64/multiplier) {
		return 0, false
	}
	return int64(amount) * multiplier, true
}
