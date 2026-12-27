package store

import (
	"context"
	"encoding/binary"
	"errors"
	"maps"
	"math"
	"slices"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/source"
)

const (
	osNamespace = "\x00yama-os-v1\x00"
	osFrameKind = 1
)

var errOSRecord = errors.New("invalid OS metrics record")

// Slot positions are part of the v1 disk format. Scalar slots carry a
// float64 (NaN for absent). Each family carries a sorted list of members.
var osSlots = map[string][]string{
	"cpu": {
		"cpu.user", "cpu.nice", "cpu.system", "cpu.iowait", "cpu.irq", "cpu.softirq", "cpu.steal",
		"load.avg1", "load.avg5", "load.avg15", "load.cpu_count",
	},
	"memory": {
		"memory.utilization", "memory.total", "memory.used", "memory.available", "memory.free",
		"memory.cached", "memory.buffers", "memory.dirty", "memory.writeback",
		"swap.total", "swap.used", "swap.free", "swap.in", "swap.out",
	},
	"network": {"network.traffic", "network.packets", "network.errors_drops"},
	"io":      {"io.latency", "io.iops", "io.traffic", "io.utilization"},
}

func osPrefix(id, name string, kind byte) []byte {
	return append([]byte(osNamespace+id+name), kind)
}

// The caller has matched the namespace. Check the complete host digest,
// series name and final type tag before accepting a registered prefix.
func osSeriesName(prefix string) string {
	const end = len(osNamespace) + 64
	if len(prefix) <= end+1 || !source.ValidID(prefix[len(osNamespace):end]) {
		return ""
	}
	name, kind := prefix[end:len(prefix)-1], prefix[len(prefix)-1]
	if (kind == osFrameKind && osSlots[name] != nil) || (osmetrics.Group(name) == "host_info" && kind == osInfoKind(name)) {
		return name
	}
	return ""
}

func encodeOSFrame(f osmetrics.Frame) ([]byte, error) {
	data := make([]byte, 0, 8*len(osSlots[f.Group]))
	fields := 0
	for _, name := range osSlots[f.Group] {
		if !osmetrics.IsFamily(name) {
			v, ok := f.Values[name]
			if !ok {
				v = math.NaN()
			} else {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					return nil, errOSRecord
				}
				fields++
			}
			data = binary.LittleEndian.AppendUint64(data, math.Float64bits(v))
			continue
		}
		values, ok := f.Families[name]
		if ok {
			fields++
		}
		if len(values) > dynamic.MaxCategories {
			return nil, errOSRecord
		}
		data = binary.LittleEndian.AppendUint16(data, uint16(len(values)))
		for _, label := range slices.Sorted(maps.Keys(values)) {
			v := values[label]
			if dynamic.ValidateKey(label) != nil || math.IsNaN(v) || math.IsInf(v, 0) {
				return nil, errOSRecord
			}
			data = binary.LittleEndian.AppendUint16(data, uint16(len(label)))
			data = append(data, label...)
			data = binary.LittleEndian.AppendUint64(data, math.Float64bits(v))
		}
	}
	if fields != len(f.Values)+len(f.Families) {
		return nil, errOSRecord
	}
	return data, nil
}

func decodeOSFrame(data []byte, f *osmetrics.Frame) error {
	for _, name := range osSlots[f.Group] {
		if !osmetrics.IsFamily(name) {
			if len(data) < 8 {
				return errOSRecord
			}
			v := math.Float64frombits(binary.LittleEndian.Uint64(data))
			data = data[8:]
			if math.IsInf(v, 0) {
				return errOSRecord
			}
			if !math.IsNaN(v) {
				if f.Values == nil {
					f.Values = make(map[string]float64)
				}
				f.Values[name] = v
			}
			continue
		}
		if len(data) < 2 {
			return errOSRecord
		}
		count := int(binary.LittleEndian.Uint16(data))
		data = data[2:]
		if count > dynamic.MaxCategories {
			return errOSRecord
		}
		if count == 0 {
			continue
		}
		if f.Families == nil {
			f.Families = make(map[string]map[string]float64)
		}
		values := make(map[string]float64, count)
		var previous string
		for range count {
			if len(data) < 2 {
				return errOSRecord
			}
			n := int(binary.LittleEndian.Uint16(data))
			data = data[2:]
			if n > dynamic.MaxCategoryBytes || len(data) < n+8 {
				return errOSRecord
			}
			label := string(data[:n])
			v := math.Float64frombits(binary.LittleEndian.Uint64(data[n:]))
			if label <= previous || dynamic.ValidateKey(label) != nil || math.IsNaN(v) || math.IsInf(v, 0) {
				return errOSRecord
			}
			previous = label
			values[label] = v
			data = data[n+8:]
		}
		f.Families[name] = values
	}
	if len(data) != 0 {
		return errOSRecord
	}
	return nil
}

// WriteOS publishes all due groups in one active-generation transaction.
func (s *Segments) WriteOS(ctx context.Context, b osmetrics.Batch) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !source.ValidID(b.Host.ID) || b.Timestamp.Before(minPointTime) || b.Timestamp.After(maxPointTime) || len(b.Frames) > len(osSlots) {
		return errOSRecord
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.admit(); err != nil {
		return err
	}
	return s.active.update(selfmon.OSStorage, func(tx *writeTxn) error {
		if len(b.Info) > 0 {
			if err := tx.stageOSInfo(ctx, b); err != nil {
				return err
			}
		}
		seen := make(map[string]bool)
		for _, f := range b.Frames {
			if err := ctx.Err(); err != nil {
				return err
			}
			if osSlots[f.Group] == nil || seen[f.Group] || !f.Timestamp.Equal(b.Timestamp) {
				return errOSRecord
			}
			seen[f.Group] = true
			data, err := encodeOSFrame(f)
			if err != nil {
				return err
			}
			key := pointKey(osPrefix(b.Host.ID, f.Group, osFrameKind), b.Timestamp, signedTimeMask)
			if err := tx.put(key, data); err != nil {
				return err
			}
		}
		return ctx.Err()
	})
}

// VisitOS streams complete frames for one host and group. The caller
// applies value and category budgets to the requested columns.
func (s *Segments) VisitOS(ctx context.Context, id, group string, from, to time.Time, visit func(osmetrics.Frame) error) error {
	if !source.ValidID(id) || osSlots[group] == nil {
		return errOSRecord
	}
	prefixes := [][]byte{osPrefix(id, group, osFrameKind)}
	v, err := s.snapshotFor(ctx, prefixes, from, to, false)
	if err != nil {
		return err
	}
	defer v.close()
	count := 0
	return v.walk(ctx, group, prefixes, v.visibleFrom(from), to, false, 256, func(r rangeRow) error {
		count++
		if count > dynamic.MaxSnapshots {
			return dynamic.ErrRangeLimit
		}
		f := osmetrics.Frame{Group: group, Timestamp: r.at}
		if err := decodeOSFrame(r.data, &f); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		return visit(f)
	})
}
