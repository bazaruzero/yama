package osmetrics

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net/netip"
	"os"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/config"
)

type Sampler struct {
	cfg                 config.OSMetricsConfig
	fs                  fs.FS
	addresses           func(context.Context) ([]netip.Addr, error)
	kernelName          string
	host                Identity
	retryInfo           bool
	pageSize            int
	previous            baselines
	interfaces, devices map[string]bool
}

func Supported() bool { return true }

func NewSampler(cfg config.OSMetricsConfig) *Sampler {
	return &Sampler{
		cfg: cfg, fs: os.DirFS("/"), addresses: localAddresses, pageSize: os.Getpagesize(),
		interfaces: selection(cfg.NetworkInterfaces), devices: selection(cfg.IODevices),
	}
}

// Sample is called by one worker. now keeps its monotonic component for rates.
func (s *Sampler) Sample(ctx context.Context, now time.Time, performance, refresh bool) Batch {
	if !s.cfg.Enabled() || ctx.Err() != nil {
		return Batch{}
	}
	c := cycle{
		ctx: ctx, now: now, Sampler: s, performance: performance,
		Batch: Batch{Timestamp: now.UTC(), Failed: make(map[string]string)},
	}
	c.Host = c.identify(refresh)
	if ctx.Err() != nil {
		return c.interrupted("identity")
	}
	changed := s.host.ID != c.Host.ID
	if changed {
		s.previous = baselines{}
	}
	s.host = c.Host
	if c.Host.ID != "" {
		info := s.cfg.HostInfo && (refresh || changed || s.retryInfo)
		if info {
			c.Info = map[string]Field{"host.fqdn": {Text: c.Host.Name}}
			c.hostInfo()
			if ctx.Err() != nil {
				return c.interrupted("host_info")
			}
		}
		if cpu := performance && s.cfg.CPU; info || cpu {
			c.cpu(cpu)
			if ctx.Err() != nil {
				return c.interrupted("cpu")
			}
		}
		if memory := performance && s.cfg.Memory; info || memory {
			c.memory(memory)
			if ctx.Err() != nil {
				return c.interrupted("memory")
			}
		}
		if performance && s.cfg.Network {
			c.network()
			if ctx.Err() != nil {
				return c.interrupted("network")
			}
		}
		if s.cfg.IO && (performance || refresh) {
			c.disks(performance, refresh)
			if ctx.Err() != nil {
				return c.interrupted("io")
			}
		}
		s.retryInfo = false
	}
	return c.Batch
}

// Discard interrupted observations. A performance tick breaks the baselines
// of missed groups. A refresh only invalidates the check it interrupted.
func (c *cycle) interrupted(op string) Batch {
	if c.ctx.Err() != context.DeadlineExceeded {
		c.previous = baselines{}
		c.host = Identity{}
		return Batch{}
	}
	c.retryInfo = c.Info != nil
	switch {
	case op == "identity":
		c.host = Identity{}
		c.previous = baselines{}
	case op == "io":
		c.previous = baselines{cpu: c.previous.cpu, swap: c.previous.swap, links: c.previous.links}
	case !c.performance:
		if op == "cpu" {
			c.previous.cpu = counters{}
		}
	case op == "host_info" || op == "cpu":
		c.previous = baselines{}
	case op == "memory":
		c.previous = baselines{cpu: c.previous.cpu}
	case op == "network":
		c.previous = baselines{cpu: c.previous.cpu, swap: c.previous.swap}
	}
	if op == "cpu" && (!c.performance || !c.cfg.CPU) || op == "memory" && (!c.performance || !c.cfg.Memory) {
		op = "host_info"
	}
	c.Failed[op] = "timeout"
	return Batch{Host: c.host, Timestamp: c.Timestamp, Failed: c.Failed}
}

type cycle struct {
	*Sampler
	Batch
	ctx         context.Context
	now         time.Time
	performance bool
}

const (
	maxFile  = 4 << 20
	maxRows  = 65536
	maxLabel = 255
	maxLine  = 64 << 10
)

var errLimit = errors.New("limit")

// Bound allocation even for proc files whose reported size is zero.
func (c *cycle) read(path string, limit int) (string, error) {
	if err := c.ctx.Err(); err != nil {
		return "", err
	}
	f, err := c.fs.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil {
		return "", err
	}
	if len(data) > limit {
		return "", errLimit
	}
	text := string(data)
	// Individual parsers bound tokenization after skipping irrelevant records.
	rows := 0
	for range strings.Lines(text) {
		rows++
		if rows > maxRows {
			return "", errLimit
		}
		if err := c.ctx.Err(); err != nil {
			return "", err
		}
	}
	return text, c.ctx.Err()
}

func (c *cycle) fail(group string, err error) {
	if c.Failed[group] != "" {
		return
	}
	switch {
	case err == errLimit:
		c.Failed[group] = "limit"
	case err != nil:
		c.Failed[group] = "unavailable"
	default:
		c.Failed[group] = "invalid_data"
	}
}
