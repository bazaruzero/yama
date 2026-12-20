package store

import (
	"bytes"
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
	err := s.db.View(func(tx *badger.Txn) error {
		if from.After(retainedFrom) && !from.After(to) {
			active, err := outageAt(tx, from, retainedFrom)
			if err != nil {
				return err
			}
			if active {
				down = from
			}
		}
		futureLaunch, err := visitSelf(ctx, tx, launchPrefix, from, to, func(_ time.Time, data []byte) error {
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
		futureSample, err := visitSelf(ctx, tx, samplePrefix, from, to, func(at time.Time, data []byte) error {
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
			return readUsageHistory(ctx, tx, from, to, &h)
		}
		return err
	})
	if err != nil {
		return selfmon.History{}, err
	}
	closeOutage(to)
	return h, nil
}

// Two reverse seeks recover the state at the left edge without replaying
// earlier history. Neither expired measurements nor previous runs qualify.
func outageAt(tx *badger.Txn, at, cutoff time.Time) (bool, error) {
	seek := func(prefix string) *badger.Iterator {
		opts := badger.DefaultIteratorOptions
		opts.Prefix = []byte(prefix)
		opts.Reverse = true
		opts.PrefetchValues = false
		it := tx.NewIterator(opts)
		it.Seek(pointKey(opts.Prefix, at, signedTimeMask))
		return it
	}
	samples := seek(samplePrefix)
	defer samples.Close()
	if !samples.ValidForPrefix([]byte(samplePrefix)) {
		return false, nil
	}
	key := samples.Item().Key()
	if len(key) != len(samplePrefix)+8 {
		return false, errors.New("invalid self-monitoring key")
	}
	stamp := time.Unix(0, int64(binary.BigEndian.Uint64(key[len(samplePrefix):])^signedTimeMask))
	if stamp.Before(cutoff) || stamp.Equal(at) {
		return false, nil
	}
	var down bool
	if err := samples.Item().Value(func(data []byte) error {
		v := selfValue(data, selfmon.SeriesID("connected"))
		down = v != nil && *v == 0
		return nil
	}); err != nil || !down {
		return false, err
	}
	launches := seek(launchPrefix)
	defer launches.Close()
	return !launches.ValidForPrefix([]byte(launchPrefix)) || bytes.Compare(launches.Item().Key(), pointKey([]byte(launchPrefix), stamp, signedTimeMask)) <= 0, nil
}

// visitSelf returns the timestamp of the first key past to, or zero if absent.
func visitSelf(ctx context.Context, tx *badger.Txn, prefix string, from, to time.Time, visit func(time.Time, []byte) error) (time.Time, error) {
	if err := ctx.Err(); err != nil {
		return time.Time{}, err
	}
	if from.After(to) {
		return time.Time{}, nil
	}
	opts := badger.DefaultIteratorOptions
	opts.Prefix = []byte(prefix)
	it := tx.NewIterator(opts)
	defer it.Close()
	end := pointKey(opts.Prefix, to, signedTimeMask)
	count := 0
	for it.Seek(pointKey(opts.Prefix, from, signedTimeMask)); it.ValidForPrefix(opts.Prefix); it.Next() {
		if err := ctx.Err(); err != nil {
			return time.Time{}, err
		}
		item := it.Item()
		k := item.Key()
		if len(k) != len(end) {
			return time.Time{}, errors.New("invalid self-monitoring key")
		}
		at := time.Unix(0, int64(binary.BigEndian.Uint64(k[len(prefix):])^signedTimeMask)).UTC()
		if bytes.Compare(k, end) > 0 {
			return at, nil
		}
		count++
		if count > maxSelfRows {
			return time.Time{}, selfmon.ErrRangeLimit
		}
		if err := item.Value(func(data []byte) error { return visit(at, data) }); err != nil {
			return time.Time{}, err
		}
	}
	return time.Time{}, nil
}

// CleanSelf deletes only expired self records. Never scan regular history or
// hold a transaction across batches. Pause between full batches to yield to SQL writes.
func (s *BadgerStore) CleanSelf(ctx context.Context, before time.Time) error {
	const batch = 256
	for _, prefix := range []string{samplePrefix, launchPrefix, usagePrefix} {
		stop := pointKey([]byte(prefix), before, signedTimeMask)
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			count := 0
			err := s.update(selfmon.SelfStorage, func(tx *writeTxn) error {
				opts := badger.DefaultIteratorOptions
				opts.Prefix = []byte(prefix)
				opts.PrefetchValues = false
				it := tx.NewIterator(opts)
				defer it.Close()
				for it.Seek(opts.Prefix); it.ValidForPrefix(opts.Prefix) && count < batch; it.Next() {
					key := it.Item().Key()
					if bytes.Compare(key, stop) >= 0 {
						break
					}
					if err := tx.remove(it.Item()); err != nil {
						return err
					}
					count++
				}
				return ctx.Err()
			})
			if err != nil {
				return err
			}
			if count < batch {
				break
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(10 * time.Millisecond):
			}
		}
	}
	return nil
}
