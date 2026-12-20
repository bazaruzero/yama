package config

import (
	"errors"
	"time"

	"gopkg.in/yaml.v3"
)

// SelfMonitoringConfig controls local sampling and history, independently of SQL and logs.
type SelfMonitoringConfig struct {
	Enabled                bool
	Interval               time.Duration
	Retention              time.Duration
	RetentionCheckInterval time.Duration
	CgroupIO               string
	StorageBySource        bool
	CheckpointInterval     time.Duration
}

func (s *SelfMonitoringConfig) load(node *yaml.Node) error {
	*s = SelfMonitoringConfig{
		Enabled: true, Interval: 5 * time.Second, Retention: 7 * 24 * time.Hour,
		RetentionCheckInterval: time.Hour, CgroupIO: "auto", StorageBySource: true,
		CheckpointInterval: time.Minute,
	}
	fields := logFields{
		"enabled":                  logBool(&s.Enabled),
		"interval":                 logDuration(&s.Interval, false),
		"retention":                logDuration(&s.Retention, true),
		"retention_check_interval": logDuration(&s.RetentionCheckInterval, false),
		"cgroup_io":                logString(&s.CgroupIO),
		"storage_by_source": logFields{
			"enabled":             logBool(&s.StorageBySource),
			"checkpoint_interval": logDuration(&s.CheckpointInterval, false),
		}.read,
	}
	if err := fields.read(node, "self_monitoring"); err != nil {
		return err
	}
	if s.Interval < time.Second {
		return errors.New("self_monitoring.interval must be at least 1s")
	}
	if s.CheckpointInterval < 10*time.Second {
		return errors.New("self_monitoring.storage_by_source.checkpoint_interval must be at least 10s")
	}
	switch s.CgroupIO {
	case "auto", "enabled", "disabled":
		return nil
	default:
		return errors.New("self_monitoring.cgroup_io must be auto, enabled or disabled")
	}
}
