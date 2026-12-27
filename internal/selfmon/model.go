// Package selfmon defines the agent's local measurements and their read-only API.
package selfmon

import (
	"errors"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/source"
)

// StorageBySource selects a separate, variable-width minute history.
// Its columns are SelfStorage, optional OSStorage and UnassignedStorage, and registered source IDs.
const (
	StorageBySource   = "storage_by_source"
	SelfStorage       = "self_monitoring"
	OSStorage         = "os_metrics"
	UnassignedStorage = "unassigned"

	// StorageState is omitted once the first complete estimate is available.
	StorageInitializing = "initializing"
	StorageDisabled     = "disabled"
	StorageUnavailable  = "unavailable"
)

// Series names are stable on disk. Append only. A missing sample is distinct from zero.
var series = strings.Fields(`cpu_user cpu_system cpu_total host_user host_system host_total
 rss anon file shared swap heap_alloc heap_live heap_goal heap_released alloc_rate
 disk_read disk_write disk_cancel logical_read logical_write sys_read sys_write iops_read iops_write
 fs_total fs_used fs_available fs_percent goroutines threads gc_auto gc_forced gc_pause
 voluntary involuntary minor_faults major_faults fd_open fd_limit
 jobs values stored failed timeouts skipped healthy failing untested suspended
 query_avg query_max collection_avg collection_max wait_avg wait_max
 running_avg running_max pending_avg pending_max workers acquired idle connections max_connections connected retries
 lsm vlog size growth memtable_wal badger_other
 hk_check_ms hk_rotation_ms hk_freed_age hk_freed_size hk_freed_both
 hk_active hk_closed hk_pending hk_retention_days hk_history_days hk_limit hk_target`)

var ids = func() map[string]byte {
	m := make(map[string]byte, len(series))
	for i, name := range series {
		m[name] = byte(i + 1)
	}
	return m
}()

// SeriesID returns the stable one-based storage identifier, or zero for unknown names.
func SeriesID(name string) byte { return ids[name] }

// ErrRangeLimit signals that a smaller history window is necessary.
var ErrRangeLimit = errors.New("self-monitoring history too large")

// Launch identifies a run in the same data directory.
type Launch struct {
	Started time.Time `json:"started"`
	Version string    `json:"version"`
	Commit  string    `json:"commit"`
}

// Failure describes a current collection incident, without raw database errors.
type Failure struct {
	Metric       string    `json:"metric"`
	LastSuccess  time.Time `json:"last_success,omitzero"`
	FirstFailure time.Time `json:"first_failure"`
	Consecutive  int64     `json:"consecutive"`
	Cause        string    `json:"cause"`
}

// Collection describes current PostgreSQL health. Times are UTC.
type Collection struct {
	Enabled       int       `json:"enabled_metrics"`
	LastSuccess   time.Time `json:"last_success,omitzero"`
	Failures      []Failure `json:"failures"`
	Connection    string    `json:"connection"`
	LastConnected time.Time `json:"last_connected,omitzero"`
	DownSince     time.Time `json:"down_since,omitzero"`
	Attempts      int64     `json:"attempts"`
	Cause         string    `json:"cause,omitempty"`
	NextRetry     time.Time `json:"next_retry,omitzero"`
}

// HousekeepingStatus describes this launch. A nil FreedBytes means the
// reduction could not be measured, while a measured zero is meaningful.
type HousekeepingStatus struct {
	Enabled         bool      `json:"enabled"`
	LastCheck       time.Time `json:"last_check,omitzero"`
	LastCleanup     time.Time `json:"last_cleanup,omitzero"`
	Reason          string    `json:"reason,omitempty"`
	FreedBytes      *int64    `json:"freed_bytes,omitempty"`
	RemovedSegments int       `json:"removed_segments,omitempty"`
	DurationMS      float64   `json:"duration_ms,omitempty"`
	LastError       string    `json:"last_error,omitempty"`
	LastErrorAt     time.Time `json:"last_error_at,omitzero"`
}

// Status is an instantaneous view independent of the selected history period.
type Status struct {
	Launch
	Collection
	Agent        string              `json:"agent"`
	PID          int                 `json:"pid"`
	Uptime       float64             `json:"uptime_seconds"`
	Interval     float64             `json:"interval_seconds"`
	Unavailable  map[string]string   `json:"unavailable,omitempty"`
	Housekeeping *HousekeepingStatus `json:"housekeeping,omitempty"`
}

// Outage is a period with no verified PostgreSQL connection.
type Outage struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

// History aligns every requested column with Times. Null cells indicate missing data.
type History struct {
	StorageState string                `json:"storage_state,omitempty"`
	Sources      []source.Descriptor   `json:"sources,omitempty"`
	Times        []time.Time           `json:"times"`
	Series       map[string][]*float64 `json:"series"`
	Launches     []Launch              `json:"launches,omitempty"`
	Outages      []Outage              `json:"outages,omitempty"`
	Unavailable  map[string]string     `json:"unavailable,omitempty"`
}
