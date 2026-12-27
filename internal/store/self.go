package store

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	badger "github.com/dgraph-io/badger/v4"
)

// Each distinct final byte precedes a signed timestamp. Legacy points use a NUL separator.
const (
	samplePrefix = "\x00yama-self-v1\x01"
	launchPrefix = "\x00yama-self-v1\x02"
	usagePrefix  = "\x00yama-self-v1\x03"
	maxSelfRows  = 100000
)

func (s *BadgerStore) writeSelf(prefix string, at time.Time, data []byte) error {
	key := pointKey([]byte(prefix), at, signedTimeMask)
	return s.update(selfmon.SelfStorage, func(tx *writeTxn) error { return tx.put(key, data) })
}

// WriteSelfLaunch keeps the run marker separate from the first valid rate.
func (s *BadgerStore) WriteSelfLaunch(l selfmon.Launch) error {
	data, err := json.Marshal(l)
	if err != nil {
		return err
	}
	return s.writeSelf(launchPrefix, l.Started, data)
}

// WriteSelfSample encodes all gauges in a single value. Fixed slots allow range
// readers to decode just the requested columns. NaN represents a missing slot.
func (s *BadgerStore) WriteSelfSample(at time.Time, values map[string]float64) error {
	size := 0
	for name, v := range values {
		id := selfmon.SeriesID(name)
		if id == 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return errors.New("invalid self-monitoring reading")
		}
		size = max(size, int(id)*8)
	}
	// Early snapshots ended at growth and used logical file lengths. Include
	// the new slots even in a partial disk sample to distinguish allocated data.
	if size >= int(selfmon.SeriesID("lsm"))*8 {
		size = max(size, int(selfmon.SeriesID("badger_other"))*8)
	}
	data := make([]byte, size)
	for i := 0; i < size; i += 8 {
		binary.LittleEndian.PutUint64(data[i:], math.Float64bits(math.NaN()))
	}
	for name, v := range values {
		binary.LittleEndian.PutUint64(data[(int(selfmon.SeriesID(name))-1)*8:], math.Float64bits(v))
	}
	return s.writeSelf(samplePrefix, at, data)
}

func selfValue(data []byte, id byte) *float64 {
	pos := (int(id) - 1) * 8
	if pos < 0 || pos+8 > len(data) {
		return nil
	}
	v := math.Float64frombits(binary.LittleEndian.Uint64(data[pos:]))
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return nil
	}
	return &v
}

// SelfHistory reads ordered records from one database snapshot, independent of source registration.
func (s *BadgerStore) SelfHistory(ctx context.Context, from, to, retainedFrom time.Time, names []string) (selfmon.History, error) {

	var h selfmon.History
	err := s.db.View(func(tx *badger.Txn) error {
		v := segmentView{txn: tx, parts: []segmentInfo{{Min: math.MinInt64, Max: math.MaxInt64}}}
		var err error
		h, err = v.selfHistory(ctx, from, to, retainedFrom, names)
		return err
	})
	return h, err
}

// SelfHistory uses one retention boundary for launches, outages and sizes.
func (s *Segments) SelfHistory(ctx context.Context, from, to, retainedFrom time.Time, names []string) (selfmon.History, error) {
	// Outage boundaries need the preceding sample and the first event
	// beyond the requested interval.
	prefixes := [][]byte{[]byte(samplePrefix), []byte(launchPrefix)}
	if len(names) == 1 && names[0] == selfmon.StorageBySource {
		prefixes = append(prefixes, []byte(usagePrefix))
	}
	v, err := s.snapshotFor(ctx, prefixes, retainedFrom, maxPointTime, false)
	if err != nil {
		return selfmon.History{}, err
	}
	defer v.close()
	retainedFrom = v.visibleFrom(retainedFrom)
	return v.selfHistory(ctx, from, to, retainedFrom, names)
}

func (v *segmentView) selfHistory(ctx context.Context, from, to, retainedFrom time.Time, names []string) (selfmon.History, error) {
	if from.Before(retainedFrom) {
		from = retainedFrom
	}
	h := selfmon.History{Series: make(map[string][]*float64), Times: []time.Time{}}
	usage := len(names) == 1 && names[0] == selfmon.StorageBySource
	if usage {
		// Use the regular timeline for outage boundaries only. The logical
		// size columns have their own one-minute timestamps.
		names = nil
	}
	for _, name := range names {
		h.Series[name] = []*float64{}
	}
	var down time.Time
	closeOutage := func(at time.Time) {
		if !down.IsZero() && down.Before(at) {
			h.Outages = append(h.Outages, selfmon.Outage{From: down, To: at})
		}
		down = time.Time{}
	}
	err := func() error {
		if from.After(retainedFrom) && !from.After(to) {
			active, err := v.outageAt(ctx, from, retainedFrom)
			if err != nil {
				return err
			}
			if active {
				down = from
			}
		}
		futureLaunch, err := v.visitSelf(ctx, launchPrefix, from, to, func(_ time.Time, data []byte) error {
			var l selfmon.Launch
			if err := json.Unmarshal(data, &l); err != nil {
				return err
			}
			h.Launches = append(h.Launches, l)
			return nil
		})
		if err != nil {
			return err
		}
		nextLaunch := 0
		var previous time.Time
		futureSample, err := v.visitSelf(ctx, samplePrefix, from, to, func(at time.Time, data []byte) error {
			if len(data)%8 != 0 {
				return errors.New("invalid self-monitoring record")
			}
			// Retain the non-disk columns of pre-allocation snapshots.
			if len(data) <= int(selfmon.SeriesID("growth"))*8 {
				data = data[:min(len(data), (int(selfmon.SeriesID("lsm"))-1)*8)]
			}
			for nextLaunch < len(h.Launches) && !h.Launches[nextLaunch].Started.After(at) {
				closeOutage(previous)
				nextLaunch++
			}
			previous = at
			if !usage {
				h.Times = append(h.Times, at)
			}
			for name, column := range h.Series {
				h.Series[name] = append(column, selfValue(data, selfmon.SeriesID(name)))
			}
			if v := selfValue(data, selfmon.SeriesID("connected")); v != nil && *v == 0 {
				if down.IsZero() {
					down = at
				}
			} else {
				closeOutage(at)
			}
			return nil
		})
		// A sample coinciding with a launch belongs to the new run. Never
		// extend an outage into a shutdown, even if the launch is offscreen.
		restartFirst := !futureLaunch.IsZero() && (futureSample.IsZero() || !futureSample.Before(futureLaunch))
		if nextLaunch < len(h.Launches) || restartFirst {
			closeOutage(previous)
		}
		if err == nil && usage {
			return v.readUsageHistory(ctx, from, to, &h)
		}
		return err
	}()
	if err != nil {
		return selfmon.History{}, err
	}
	closeOutage(to)
	return h, nil
}

// Two reverse seeks recover the state at the left edge. An older run
// or an expired reading cannot extend an outage into this window.
func (v *segmentView) outageAt(ctx context.Context, at, cutoff time.Time) (bool, error) {
	var sample time.Time
	err := v.walk(ctx, "", [][]byte{[]byte(samplePrefix)}, cutoff, at, true, 1, func(r rangeRow) error {
		if down := selfValue(r.data, selfmon.SeriesID("connected")); down != nil && *down == 0 && r.at.Before(at) {
			sample = r.at
		}
		return errEndRange
	})
	if err != nil || sample.IsZero() {
		return false, err
	}
	active := true
	err = v.walk(ctx, "", [][]byte{[]byte(launchPrefix)}, sample.Add(1), at, true, 1, func(rangeRow) error {
		active = false
		return errEndRange
	})
	return active, err
}

// The first future event tells the outage logic whether a restart preceded
// the next sample, even if it is in a different segment.
func (v *segmentView) visitSelf(ctx context.Context, prefix string, from, to time.Time, visit func(time.Time, []byte) error) (time.Time, error) {
	if from.After(to) {
		return time.Time{}, ctx.Err()
	}
	var future time.Time
	count := 0
	err := v.walk(ctx, "", [][]byte{[]byte(prefix)}, from, maxPointTime, false, 128, func(r rangeRow) error {
		if r.at.After(to) {
			future = r.at
			return errEndRange
		}
		count++
		if count > maxSelfRows {
			return selfmon.ErrRangeLimit
		}
		return visit(r.at, r.data)
	})
	return future, err
}
