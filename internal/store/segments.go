package store

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/source"
	badger "github.com/dgraph-io/badger/v4"
	"github.com/dgraph-io/badger/v4/options"
)

var errSegmentPinned = errors.New("segment in use")

// ErrUsageSave identifies a final checkpoint failure among close errors.
var ErrUsageSave = errors.New("final storage checkpoint failed")

// Segments serializes commits, checkpoints and writer handoff. Readers
// release mu immediately after taking a snapshot and pinning its files.
type Segments struct {
	mu             sync.Mutex
	dir, identity  string
	lock           *os.File
	catalogFile    os.FileInfo
	syncRoot       func(string) error
	needsSync      bool
	policy         config.HousekeepingConfig
	compression    tableCompression
	observations   *housekeepingMonitor
	now            func() time.Time
	cat            segmentCatalog
	active         *BadgerStore
	activeInfo     segmentInfo
	series         map[string]bool
	growth         int64
	started        time.Time
	pool           readerPool
	pins           map[uint64]int
	released, wake chan struct{}
	rotationDone   chan struct{}
	restoreErr     error
	closed         bool
}

// OpenSegments owns one isolated agent directory until Close.
func OpenSegments(dir string, policy config.HousekeepingConfig) (*Segments, error) {
	return OpenSegmentsWithCompression(dir, policy, config.DefaultCompressionMethod)
}

type tableCompression struct {
	codec options.CompressionType
	level int
}

var tableMethods = map[string]tableCompression{
	"none":    {codec: options.None},
	"snappy":  {codec: options.Snappy},
	"zstd-1":  {options.ZSTD, 1},
	"zstd-3":  {options.ZSTD, 3},
	"zstd-6":  {options.ZSTD, 6},
	"zstd-10": {options.ZSTD, 10},
}

// OpenSegmentsWithCompression selects the codec for newly built tables.
// The pinned Badger version initializes one Zstd encoder on first use, so
// changing the Zstd level requires a fresh process.
func OpenSegmentsWithCompression(dir string, policy config.HousekeepingConfig, method string) (*Segments, error) {
	compression, ok := tableMethods[method]
	if !ok {
		return nil, errors.New("unsupported storage compression method")
	}
	db := &Segments{dir: dir, policy: policy, compression: compression, now: time.Now, pins: make(map[uint64]int), released: make(chan struct{}), wake: make(chan struct{}, 1)}
	fresh, err := db.acquire()
	if err == nil {
		if fresh {
			db.active, err = db.prepare(1)
			if err == nil {
				err = db.publish(db.cat)
			}
		} else {
			db.active, err = db.openActive()
		}
	}
	if err == nil {
		err = db.finishInitialization()
	}
	if err == nil {
		err = db.loadActive()
	}
	if err != nil {
		if db.active != nil {
			err = errors.Join(err, db.active.Close())
		}
		if db.lock != nil {
			err = errors.Join(err, db.lock.Close())
		}
		return nil, fmt.Errorf("open segmented storage at %q: %w", dir, err)
	}
	return db, nil
}

func (db *Segments) segmentOptions(dir string) badger.Options {
	// Preserve Badger's transaction size limit for large groups.
	// Move large text and snapshot payloads to the value log. A seal then
	// flushes just their small index entries instead of rewriting full values.
	return badger.DefaultOptions(dir).WithLogger(nil).WithMetricsEnabled(false).
		WithCompression(db.compression.codec).WithZSTDCompressionLevel(db.compression.level).
		WithBlockCacheSize(4 << 20).WithNumMemtables(2).WithNumCompactors(2).
		WithValueThreshold(32 << 10)
}

func (db *Segments) openActive() (*BadgerStore, error) {
	if _, err := db.files(db.cat.Active, false); err != nil {
		return nil, err
	}
	store, err := badger.Open(db.segmentOptions(db.segmentDir(db.cat.Active)))
	if err != nil {
		return nil, err
	}
	s := &BadgerStore{db: store}
	db.restoreErr = s.RestoreLogicalUsage()
	return s, nil
}

func (db *Segments) openHistorical(id uint64) (*badger.DB, error) {
	if _, err := db.files(id, false); err != nil {
		return nil, err
	}
	// Badger's Windows directory guard cannot acquire a shared lock.
	// The agent still holds its exclusive root lock for the entire life
	// of every sealed, read-only handle. Writable stores keep both locks.
	opts := db.segmentOptions(db.segmentDir(id)).WithBlockCacheSize(1 << 20).WithReadOnly(true)
	return badger.Open(opts.WithBypassLockGuard(runtime.GOOS == "windows"))
}

func (db *Segments) prepare(id uint64) (*BadgerStore, error) {
	if err := db.verifyRoot(); err != nil {
		return nil, err
	}
	dir := db.segmentDir(id)
	if err := db.stageDirectory(id); err != nil {
		return nil, err
	}
	handle, err := badger.Open(db.segmentOptions(dir))
	if err != nil {
		return nil, err
	}
	s := &BadgerStore{db: handle}
	err = s.RestoreLogicalUsage()
	if err == nil {
		for _, d := range db.cat.Sources {
			if _, err = s.ForSource(d); err != nil {
				break
			}
		}
	}
	if err == nil {
		err = handle.Sync()
	}
	if err == nil {
		err = syncDir(dir)
	}
	if err == nil {
		err = syncDir(filepath.Dir(dir))
	}
	if err != nil {
		return nil, errors.Join(err, s.Close())
	}
	return s, nil
}

// SegmentSource stays bound to the source across writer changes.
type SegmentSource struct {
	store  *Segments
	source source.Descriptor
}

func (s *SegmentSource) Source() source.Descriptor { return s.source }
func (s *SegmentSource) Close() error              { return nil }

func (db *Segments) ForSource(d source.Descriptor) (*SegmentSource, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	if err := db.admit(); err != nil {
		return nil, err
	}
	known, ok := db.cat.Sources[d.ID]
	if ok && known != d {
		return nil, errors.New("source registration conflicts with catalog")
	}
	if _, err := db.active.ForSource(d); err != nil {
		return nil, err
	}
	if !ok {
		next := db.cat
		next.Sources = maps.Clone(next.Sources)
		next.Sources[d.ID] = d
		if err := db.publish(next); err != nil {
			return nil, fmt.Errorf("source registration: %w", err)
		}
	}
	return &SegmentSource{db, d}, nil
}

// Close the predecessor before publishing, so even an immediate restart
// can open it read-only without replaying a writable Badger WAL.
func (db *Segments) rotate(ctx context.Context) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if err := db.admit(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if db.growth == 0 {
		return nil
	}
	if db.pins[db.cat.Active] != 0 || db.replayPending() {
		return errSegmentPinned
	}
	if _, err := db.files(db.cat.Active, false); err != nil {
		return err
	}
	part := db.activeInfo
	part.Series = make([]uint64, 0, len(db.series))
	for prefix := range db.series {
		part.Series = append(part.Series, seriesFingerprint([]byte(prefix)))
	}
	slices.Sort(part.Series)
	if db.active.TrackingLogicalUsage() {
		if err := db.active.SaveLogicalUsage(); err != nil {
			return err
		}
		part.Totals = db.active.LogicalUsage()
	}
	if err := db.active.db.Sync(); err != nil {
		return err
	}
	next := db.cat
	next.Active++
	if next.Active == 0 {
		return errOwnership
	}
	if err := db.removeSegment(next.Active); err != nil {
		return err
	}
	successor, err := db.prepare(next.Active)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return errors.Join(err, successor.Close())
	}
	err = db.active.Close()
	if err == nil {
		part.Files, err = db.files(part.ID, false)
	}
	if err == nil {
		next.Closed = append(slices.Clone(next.Closed), part)
		err = db.publish(next)
	}
	if db.cat.Active == part.ID {
		// A failed switch leaves the old catalog authoritative.
		err = errors.Join(err, successor.Close())
		old, reopenErr := db.openActive()
		if reopenErr != nil {
			db.drainReadersLocked()
			return errors.Join(err, reopenErr, db.pool.evict(0), db.lock.Close())
		}
		db.active = old
		old.segments = db
		if old.TrackingLogicalUsage() {
			err = errors.Join(err, old.StartLogicalUsage(context.Background()))
		}
		return err
	}
	db.active = successor
	db.active.segments = db
	db.restoreErr = nil
	db.activeInfo = segmentInfo{ID: next.Active}
	db.series = make(map[string]bool)
	db.growth = 0
	db.started = time.Time{}
	db.signal()
	return err
}

// Once a rotation waits on active readers, let those snapshots drain
// without admitting another active reader ahead of the handoff.
func (db *Segments) waitForReaders(wait bool) {
	db.mu.Lock()
	defer db.mu.Unlock()
	if wait && db.rotationDone == nil {
		db.rotationDone = make(chan struct{})
	} else if !wait && db.rotationDone != nil {
		close(db.rotationDone)
		db.rotationDone = nil
	}
}

func (db *Segments) signal() {
	select {
	case db.wake <- struct{}{}:
	default:
	}
}

// Historical snapshots can outlive the active writer. Stop admission
// and drain them before closing the pool or releasing the root lock.
func (db *Segments) drainReadersLocked() {
	db.closed = true
	for len(db.pins) > 0 {
		ready := db.released
		db.mu.Unlock()
		<-ready
		db.mu.Lock()
	}
}

func (db *Segments) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return nil
	}
	err := db.admit()
	db.drainReadersLocked()
	if err == nil && db.active.LogicalUsage() != nil {
		if saveErr := db.active.SaveLogicalUsage(); saveErr != nil {
			err = errors.Join(ErrUsageSave, saveErr)
		}
	}
	return errors.Join(err, db.pool.evict(0), db.active.Close(), db.lock.Close())
}
