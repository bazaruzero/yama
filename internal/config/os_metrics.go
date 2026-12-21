package config

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"gopkg.in/yaml.v3"
)

// OSMetricsConfig selects independent local observations on Linux.
type OSMetricsConfig struct {
	HostInfo, CPU, Memory, Network, IO bool
	Interval                           time.Duration
	NetworkInterfaces, IODevices       []string
}

func (c OSMetricsConfig) Enabled() bool     { return c.HostInfo || c.Performance() }
func (c OSMetricsConfig) Performance() bool { return c.CPU || c.Memory || c.Network || c.IO }

func (c *OSMetricsConfig) load(node *yaml.Node, inherited time.Duration) error {
	fields := logFields{
		"host_info":          logBool(&c.HostInfo),
		"cpu":                logBool(&c.CPU),
		"memory":             logBool(&c.Memory),
		"network":            logBool(&c.Network),
		"io":                 logBool(&c.IO),
		"interval":           logDuration(&c.Interval, false),
		"network_interfaces": deviceList(&c.NetworkInterfaces),
		"io_devices":         deviceList(&c.IODevices),
	}
	if err := fields.read(node, "os_metrics"); err != nil {
		return err
	}
	if c.Interval == 0 {
		if c.Performance() && inherited < time.Second {
			return errors.New("os_metrics.interval must be at least 1s when collector.interval is shorter than 1s")
		}
		c.Interval = inherited
	} else if c.Interval < time.Second {
		return errors.New("os_metrics.interval must be at least 1s")
	}
	return nil
}

func deviceList(target *[]string) func(*yaml.Node, string) error {
	return func(node *yaml.Node, field string) error {
		node = resolveYAMLAlias(node)
		if node.Kind != yaml.SequenceNode || node.ShortTag() != "!!seq" || len(node.Content) == 0 {
			return fmt.Errorf("%s must be a nonempty list of names", field)
		}
		seen := make(map[string]bool, len(node.Content))
		for i, item := range node.Content {
			name, ok := yamlString(item)
			if !ok || name == "" || name != strings.TrimSpace(name) || name == "." || name == ".." || strings.ContainsAny(name, "/\\") || strings.IndexFunc(name, unicode.IsControl) >= 0 {
				return fmt.Errorf("%s[%d] must be a literal device name", field, i)
			}
			if seen[name] {
				return fmt.Errorf("%s[%d] repeats an earlier name", field, i)
			}
			seen[name] = true
			*target = append(*target, name)
		}
		return nil
	}
}
