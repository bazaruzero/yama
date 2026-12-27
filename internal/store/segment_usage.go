package store

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"os"
	"slices"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/source"
	badger "github.com/dgraph-io/badger/v4"
)

// Independent of the accounting checkpoint, so missing usage metadata
// cannot hide observations. A series gets one entry, with its first wall
// time, atomically with its first observation in this generation.
const seriesPrefix = usageMetadata + "\x04"

// A collision only adds a seek. Badger still checks the complete prefix
// and the registered name. An absent index requires an exhaustive lookup.
func seriesFingerprint(prefix []byte) uint64 {
	digest := sha256.Sum256(prefix)
	return binary.BigEndian.Uint64(digest[:])
}

func (part *segmentInfo) mayContain(fingerprint uint64) bool {
	if len(part.Series) == 0 {
		return true
	}
	_, found := slices.BinarySearch(part.Series, fingerprint)
	return found
}

func (tx *writeTxn) setReading(key, value []byte) error {
	if db := tx.segments; db != nil {
		prefix := key[:len(key)-8]
		stamp := binary.BigEndian.Uint64(key[len(prefix):])
		tx.observed = append(tx.observed, usagePoint{prefix: prefix, stamp: stamp, size: int64(len(key) + len(value))})
		if !db.series[string(prefix)] {
			k := append([]byte(seriesPrefix), prefix...)
			data := binary.BigEndian.AppendUint64(nil, uint64(db.now().UnixNano()))
			if err := tx.Set(k, sealed(k, data)); err != nil {
				return err
			}
		}
	}
	return tx.Set(key, value)
}

func visitSeries(tx *badger.Txn, visit func([]byte, time.Time) error) error {
	opts := badger.DefaultIteratorOptions
	opts.Prefix = []byte(seriesPrefix)
	opts.PrefetchValues = false
	it := tx.NewIterator(opts)
	defer it.Close()
	for it.Seek(opts.Prefix); it.ValidForPrefix(opts.Prefix); it.Next() {
		item := it.Item()
		p := item.KeyCopy(nil)[len(seriesPrefix):]
		owner := seriesOwner(string(p))
		if owner != selfmon.SelfStorage && owner != selfmon.OSStorage && !source.ValidID(owner) {
			return errOwnership
		}
		var started time.Time
		err := readSealed(item, func(data []byte) error {
			if len(data) != 8 {
				return errOwnership
			}
			started = time.Unix(0, int64(binary.BigEndian.Uint64(data)))
			return nil
		})
		if err != nil {
			return err
		}
		if err := visit(p, started); err != nil {
			return err
		}
	}
	return nil
}

func (db *Segments) include(prefix []byte, low, high int64) {
	if db.growth == 0 || db.activeInfo.Min > low {
		db.activeInfo.Min = low
	}
	if db.growth == 0 || db.activeInfo.Max < high {
		db.activeInfo.Max = high
	}
	if db.series[string(prefix)] {
		return
	}
	db.series[string(prefix)] = true
	owner := seriesOwner(string(prefix))
	if source.ValidID(owner) && !slices.Contains(db.activeInfo.Sources, owner) {
		db.activeInfo.Sources = append(db.activeInfo.Sources, owner)
	}
}

func (db *Segments) committed(points []usagePoint) {
	before := db.growth
	for _, p := range points {
		if db.growth == 0 {
			db.started = db.now()
		}
		at := int64(p.stamp ^ signedTimeMask)
		if m := db.observations; m != nil && m.window.contains(at) {
			// A late write can precede the next cached reading.
			m.window = historyWindow{}
		}
		db.include(p.prefix, at, at)
		db.growth += p.size
	}
	target, _ := db.rotationTargets()
	if before == 0 && db.growth > 0 || before < target && db.growth >= target {
		db.signal()
	}
}

// Reopen with two bounded seeks per registered series. No observation
// values are fetched, including when logical recovery is unavailable.
func (db *Segments) loadActive() error {
	db.active.segments = db
	db.series = make(map[string]bool)
	db.activeInfo = segmentInfo{ID: db.cat.Active}
	err := db.active.db.View(func(tx *badger.Txn) error {
		return visitSeries(tx, func(p []byte, started time.Time) error {
			opts := badger.DefaultIteratorOptions
			opts.Prefix = p
			opts.PrefetchValues = false
			it := tx.NewIterator(opts)
			it.Seek(p)
			if !it.ValidForPrefix(p) {
				it.Close()
				return errOwnership
			}
			low, err := scalarTime(it.Item().Key(), len(p))
			it.Close()
			if err != nil {
				return err
			}
			key, high, _, err := latestKey(tx, p, maxPointTime)
			if err != nil {
				return err
			}
			if key == nil {
				return errOwnership
			}
			if db.growth == 0 || started.Before(db.started) {
				db.started = started
			}
			db.include(p, low.UnixNano(), high.UnixNano())
			db.growth++
			return nil
		})
	})
	db.refreshGrowth()
	return err
}

func (db *Segments) refreshGrowth() {
	if db.growth == 0 {
		return
	}
	var total int64
	for _, n := range db.active.LogicalUsage() {
		total += n
	}
	db.growth = max(db.growth, total)
}

func (db *Segments) RestoreLogicalUsage() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.restoreErr != nil {
		return db.restoreErr
	}
	for _, part := range db.cat.Closed {
		if part.Totals == nil {
			return errUsageMetadata
		}
	}
	return nil
}

func (db *Segments) TrackingLogicalUsage() bool {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.active.TrackingLogicalUsage()
}

func (db *Segments) replayPending() bool {
	u := &db.active.logical
	u.gate.RLock()
	defer u.gate.RUnlock()
	return u.totals != nil && !u.ready
}

// Keep recovery off the writer path. Pin the active generation until
// the frozen startup transaction has been discarded.
func (db *Segments) StartLogicalUsage(ctx context.Context) error {
	db.mu.Lock()
	if db.closed {
		db.mu.Unlock()
		return os.ErrClosed
	}
	active, id := db.active, db.cat.Active
	db.pins[id]++
	db.mu.Unlock()
	err := active.StartLogicalUsage(ctx)
	db.mu.Lock()
	defer db.mu.Unlock()
	if err != nil && ctx.Err() == nil {
		// Keep collection and rotation available. The next generation
		// starts fresh while the untrusted contribution remains unknown.
		active.logical.gate.Lock()
		active.logical.totals = nil
		active.logical.ready = false
		active.logical.gate.Unlock()
		db.restoreErr = err
	}
	db.pins[id]--
	if db.pins[id] == 0 {
		delete(db.pins, id)
	}
	close(db.released)
	db.released = make(chan struct{})
	db.refreshGrowth()
	db.signal()
	return err
}

func (db *Segments) LogicalUsage() map[string]int64 {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.totals()
}

func (db *Segments) totals() map[string]int64 {
	totals := db.active.LogicalUsage()
	if totals == nil {
		return nil
	}
	for _, part := range db.cat.Closed {
		if part.Totals == nil {
			return nil
		}
		for id, n := range part.Totals {
			totals[id] += n
		}
	}
	for _, r := range db.cat.State {
		totals[seriesOwner(string(r.Prefix))] += int64(len(r.Prefix) + 8 + len(r.Value))
	}
	return totals
}

func (db *Segments) SaveLogicalUsage() error { return db.CheckpointUsage(db.now(), false) }

func (db *Segments) CheckpointUsage(at time.Time, sample bool) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if err := db.admit(); err != nil {
		return err
	}
	if !sample {
		return db.active.CheckpointUsage(at, false)
	}
	totals := db.totals()
	if totals == nil {
		return errors.Join(errUsageMetadata, db.active.CheckpointUsage(at, false))
	}
	db.active.logical.gate.Lock()
	defer db.active.logical.gate.Unlock()
	return db.active.checkpointSample(at, true, totals)
}

func (db *Segments) WriteSelfLaunch(l selfmon.Launch) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if err := db.admit(); err != nil {
		return err
	}
	return db.active.WriteSelfLaunch(l)
}

func (db *Segments) WriteSelfSample(at time.Time, values map[string]float64) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if err := db.admit(); err != nil {
		return err
	}
	return db.active.WriteSelfSample(at, values)
}

func (db *Segments) WriteUsageSample(at time.Time, sizes map[string]int64) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if err := db.admit(); err != nil {
		return err
	}
	return db.active.WriteUsageSample(at, sizes)
}
