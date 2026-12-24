package store

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"

	"github.com/bazaruzero/yama/internal/source"
)

type segmentCatalog struct {
	Version   int
	Identity  string
	Active    uint64
	Closed    []segmentInfo
	Pending   *segmentInfo
	Pressure  *sizePressure `json:",omitempty"`
	Sources   map[string]source.Descriptor
	Databases map[string]map[string]string `json:",omitempty"` // source ID -> published name -> alternate database
	Through   *int64
	State     []savedReading
}

// Only size-triggered removals carry a low-watermark pass across restart.
type sizePressure struct {
	Limit  int64
	Before int64
}

type segmentInfo struct {
	ID       uint64
	Min, Max int64
	Sources  []string
	Series   []uint64
	Totals   map[string]int64
	Files    []string
}

type savedReading struct {
	Prefix              []byte
	Name                string
	At                  int64
	Generation, Version uint64
	Value               []byte
}

var errOwnership = errors.New("invalid segment ownership or catalog")

func (cat *segmentCatalog) valid() bool {
	token, err := hex.DecodeString(cat.Identity)
	if err != nil || len(token) != 16 || !cat.validDatabases() || cat.Active == 0 || cat.Sources == nil {
		return false
	}
	for id, d := range cat.Sources {
		if d.ID != id || d.Validate() != nil {
			return false
		}
	}
	seen := map[uint64]bool{}
	check := func(part segmentInfo) bool {
		if part.ID == 0 || part.ID >= cat.Active || seen[part.ID] || part.Min > part.Max || !slices.IsSorted(part.Series) || !slices.Contains(part.Files, "MANIFEST") {
			return false
		}
		seen[part.ID] = true
		for _, owner := range part.Sources {
			if _, ok := cat.Sources[owner]; !ok {
				return false
			}
		}
		for owner, n := range part.Totals {
			if !validOwner(owner) || n < 0 {
				return false
			}
		}
		return true
	}
	for _, part := range cat.Closed {
		if !check(part) {
			return false
		}
	}
	if p := cat.Pending; p != nil && (!check(*p) || cat.Through == nil || *cat.Through < p.Max) {
		return false
	}
	if p := cat.Pressure; p != nil && (cat.Pending == nil || p.Limit <= 0 || p.Before <= sizeTarget(p.Limit)) {
		return false
	}
	for _, r := range cat.State {
		if cat.Through == nil || r.At > *cat.Through || r.Generation == 0 || r.Generation >= cat.Active || seriesOwner(string(r.Prefix)) == "" {
			return false
		}
	}
	return true
}

func (db *Segments) segmentDir(id uint64) string {
	return filepath.Join(db.dir, "segments", fmt.Sprintf("%020d", id))
}

func (db *Segments) marker(id uint64) string {
	return fmt.Sprintf("yama-segment-v1 %s %d\n", db.identity, id)
}

func regular(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || !singleLink(path, info) {
		return errOwnership
	}
	return nil
}

func directory(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errOwnership
	}
	return nil
}

func writeNew(path string, data []byte) (os.FileInfo, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	// Windows may defer path-based identity checks until after the rename.
	// Get the identity from the handle while the staged file is still open.
	info, statErr := f.Stat()
	if err = errors.Join(err, statErr, f.Close()); err != nil {
		return nil, errors.Join(err, os.Remove(path))
	}
	return info, nil
}

func (db *Segments) stagePath() string {
	return filepath.Join(db.dir, ".catalog-"+db.identity)
}

// A successful rename can still be lost until its parent has synced.
// Never acknowledge a new write or unlink any files in this interval.
// Call under mu, or during the exclusive startup phase.
func (db *Segments) admit() error {
	if db.closed {
		return os.ErrClosed
	}
	if !db.needsSync {
		return nil
	}
	if err := db.verifyRoot(); err != nil {
		return err
	}
	current, err := os.Lstat(filepath.Join(db.dir, "catalog"))
	if err != nil || !os.SameFile(db.catalogFile, current) {
		return errOwnership
	}
	if err := db.syncRoot(db.dir); err != nil {
		return err
	}
	db.needsSync = false
	return nil
}

// Publish only after all predecessor files and the successor are durable.
// A rename that succeeds is observable even if the final directory sync
// fails. In that case never resume writes to the old generation.
func (db *Segments) publish(next segmentCatalog) error {
	if err := db.admit(); err != nil {
		return err
	}
	if err := db.verifyRoot(); err != nil {
		return err
	}
	catalog := filepath.Join(db.dir, "catalog")
	current, err := os.Lstat(catalog)
	if db.catalogFile == nil {
		if !os.IsNotExist(err) {
			return errOwnership
		}
	} else if err != nil || !os.SameFile(db.catalogFile, current) || !singleLink(catalog, current) {
		return errOwnership
	}
	data, err := json.Marshal(next)
	if err != nil {
		return err
	}
	stage := db.stagePath()
	info, err := writeNew(stage, sealed([]byte("yama-catalog-v1"), data))
	if err != nil {
		return err
	}
	if err := os.Rename(stage, catalog); err != nil {
		return errors.Join(err, os.Remove(stage))
	}
	db.catalogFile = info
	db.cat = next
	db.needsSync = true
	return db.admit()
}

func (db *Segments) verifyRoot() error {
	if err := directory(db.dir); err != nil {
		return err
	}
	lock, err := db.lock.Stat()
	if err != nil {
		return err
	}
	current, err := os.Lstat(filepath.Join(db.dir, "LOCK"))
	if err != nil || !os.SameFile(lock, current) || !singleLink(filepath.Join(db.dir, "LOCK"), current) {
		return errOwnership
	}
	return directory(filepath.Join(db.dir, "segments"))
}

// Acquire ownership before reading mutable metadata or opening Badger.
// A foreign nonempty directory must remain unchanged, even on failure.
func (db *Segments) acquire() (fresh bool, err error) {
	db.syncRoot = syncDir
	if err := os.MkdirAll(db.dir, 0700); err != nil {
		return false, err
	}
	if err := directory(db.dir); err != nil {
		return false, err
	}
	entries, err := os.ReadDir(db.dir)
	if err != nil {
		return false, err
	}
	fresh = len(entries) == 0
	path := filepath.Join(db.dir, "LOCK")
	flags := os.O_RDWR
	if fresh {
		flags |= os.O_CREATE | os.O_EXCL
	} else if err := regular(path); err != nil {
		return false, errOwnership
	}
	db.lock, err = os.OpenFile(path, flags, 0600)
	if err != nil {
		return false, err
	}
	if err := lockStore(db.lock); err != nil {
		return false, err
	}
	// Keep a one-use initialization receipt in the locked file until
	// generation 1 is durable. Never infer a new root from a missing catalog.
	catalog := filepath.Join(db.dir, "catalog")
	if fresh {
		var token [16]byte
		rand.Read(token[:])
		db.identity = hex.EncodeToString(token[:])
		if _, err := db.lock.Write(sealed([]byte("yama-init-v1"), token[:])); err != nil {
			return false, err
		}
		if err := db.lock.Sync(); err != nil {
			return false, err
		}
		if err := syncDir(db.dir); err != nil {
			return false, err
		}
	} else if _, err := os.Lstat(catalog); os.IsNotExist(err) {
		var data [20]byte
		if _, err := db.lock.ReadAt(data[:], 0); err != nil || !bytes.Equal(data[:], sealed([]byte("yama-init-v1"), data[4:])) {
			return false, errOwnership
		}
		db.identity = hex.EncodeToString(data[4:])
		fresh = true
	}
	if fresh {
		db.cat = segmentCatalog{Version: 1, Identity: db.identity, Sources: make(map[string]source.Descriptor)}
		if err := os.Mkdir(filepath.Join(db.dir, "segments"), 0700); err != nil && !os.IsExist(err) {
			return false, err
		}
	}
	if err := db.verifyRoot(); err != nil {
		return false, err
	}
	if !fresh {
		if err := db.loadCatalog(catalog); err != nil {
			return false, err
		}
	}
	for _, entry := range entries {
		// Validate the reserved paths in ResolvePassword under this lock so
		// unsafe credentials are reported as a configuration failure.
		if credentialFile(entry.Name()) {
			continue
		}
		switch entry.Name() {
		case "LOCK", "catalog", "segments":
		case filepath.Base(db.stagePath()):
			if err := regular(db.stagePath()); err != nil {
				return false, err
			}
		default:
			return false, errOwnership
		}
	}
	if err := db.validateSegments(); err != nil {
		return false, err
	}
	if fresh {
		db.cat.Active = 1
	}
	return fresh, nil
}

func (db *Segments) loadCatalog(path string) error {
	if err := regular(path); err != nil {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	db.catalogFile, err = f.Stat()
	if err != nil {
		return err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	if len(data) < 4 || !bytes.Equal(data, sealed([]byte("yama-catalog-v1"), data[4:])) ||
		json.Unmarshal(data[4:], &db.cat) != nil || !db.cat.valid() {
		return errOwnership
	}
	db.identity = db.cat.Identity
	db.needsSync = true
	return db.admit()
}

func (db *Segments) finishInitialization() error {
	info, err := db.lock.Stat()
	if err != nil || info.Size() == 0 {
		return err
	}
	var data [20]byte
	if _, err := db.lock.ReadAt(data[:], 0); err != nil || info.Size() != 20 || !bytes.Equal(data[:], sealed([]byte("yama-init-v1"), data[4:])) || db.identity != hex.EncodeToString(data[4:]) {
		return errOwnership
	}
	if err := db.lock.Truncate(0); err != nil {
		return err
	}
	return db.lock.Sync()
}

func (db *Segments) preparation() string {
	return filepath.Join(db.dir, "segments", ".prepare-"+db.identity)
}

// Keep interrupted marker writes out of the numeric generation namespace.
// Only an empty staging directory or a prefix of our expected marker is
// recoverable. Any other content must survive untouched.
func (db *Segments) clearPreparation(id uint64) error {
	path := db.preparation()
	if err := directory(path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	list, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	if len(list) > 0 {
		if len(list) != 1 || list[0].Name() != "OWNER" {
			return errOwnership
		}
		marker := filepath.Join(path, "OWNER")
		if err := regular(marker); err != nil {
			return err
		}
		data, err := os.ReadFile(marker)
		if err != nil || !bytes.HasPrefix([]byte(db.marker(id)), data) {
			return errOwnership
		}
		if err := os.Remove(marker); err != nil {
			return err
		}
	}
	return os.Remove(path)
}

func (db *Segments) stageDirectory(id uint64) error {
	if err := db.clearPreparation(id); err != nil {
		return err
	}
	path := db.preparation()
	if err := os.Mkdir(path, 0700); err != nil {
		return err
	}
	if _, err := writeNew(filepath.Join(path, "OWNER"), []byte(db.marker(id))); err != nil {
		return err
	}
	if err := syncDir(path); err != nil {
		return err
	}
	dst := db.segmentDir(id)
	if _, err := os.Lstat(dst); !os.IsNotExist(err) {
		return errOwnership
	}
	if err := os.Rename(path, dst); err != nil {
		return err
	}
	return syncDir(filepath.Dir(path))
}

var badgerFile = regexp.MustCompile("^(MANIFEST|MANIFEST-REWRITE|LOCK|KEYREGISTRY|REWRITE-KEYREGISTRY|DISCARD|[0-9]{5,}([.]mem|[.]sst|[.]vlog))$")

// An owned directory contains only direct, single-link regular files.
// Check the identity marker before opening or removing any Badger files.
func (db *Segments) files(id uint64, partial bool) ([]string, error) {
	if err := db.verifyRoot(); err != nil {
		return nil, err
	}
	dir := db.segmentDir(id)
	if err := directory(dir); err != nil {
		if partial && os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	if partial && len(entries) == 0 && db.cat.Pending != nil && db.cat.Pending.ID == id {
		return nil, nil
	}
	var files []string
	found := false
	for _, entry := range entries {
		name := entry.Name()
		path := filepath.Join(dir, name)
		if err := regular(path); err != nil {
			return nil, err
		}
		if name == "OWNER" {
			data, err := os.ReadFile(path)
			if err != nil || string(data) != db.marker(id) {
				return nil, errOwnership
			}
			found = true
		} else if badgerFile.MatchString(name) {
			files = append(files, name)
		} else {
			return nil, errOwnership
		}
	}
	if !found || !partial && !slices.Contains(files, "MANIFEST") {
		return nil, errOwnership
	}
	return files, nil
}

func (db *Segments) validateSegments() error {
	entries, err := os.ReadDir(filepath.Join(db.dir, "segments"))
	if err != nil {
		return err
	}
	closed := make(map[uint64]segmentInfo)
	for _, p := range db.cat.Closed {
		closed[p.ID] = p
	}
	active, prepared := db.cat.Active == 0, false
	for _, entry := range entries {
		if entry.Name() == filepath.Base(db.preparation()) {
			continue
		}
		id, err := strconv.ParseUint(entry.Name(), 10, 64)
		if err != nil || id == 0 || entry.Name() != fmt.Sprintf("%020d", id) {
			return errOwnership
		}
		switch {
		case id == db.cat.Active:
			active = true
			if _, err := db.files(id, false); err != nil {
				return err
			}
		case db.cat.Pending != nil && id == db.cat.Pending.ID:
			if _, err := db.pendingFiles(id); err != nil {
				return err
			}
		case id == db.cat.Active+1:
			if _, err := db.files(id, true); err != nil {
				return err
			}
			prepared = true
		default:
			p, ok := closed[id]
			files, err := db.files(id, false)
			if !ok || err != nil || !slices.Equal(files, p.Files) {
				return errOwnership
			}
			delete(closed, id)
		}
	}
	if !active || len(closed) > 0 {
		return errOwnership
	}
	if err := db.clearPreparation(db.cat.Active + 1); err != nil {
		return err
	}
	if prepared {
		if err := db.removeSegment(db.cat.Active + 1); err != nil {
			return err
		}
	}
	if err := os.Remove(db.stagePath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (db *Segments) pendingFiles(id uint64) ([]string, error) {
	files, err := db.files(id, true)
	if err != nil {
		return nil, err
	}
	if p := db.cat.Pending; p != nil && id == p.ID {
		for _, name := range files {
			if !slices.Contains(p.Files, name) {
				return nil, errOwnership
			}
		}
	} else if id != db.cat.Active+1 {
		return nil, errOwnership
	}
	return files, nil
}

// Never recurse. Remove OWNER last so an interrupted removal remains
// verifiable. A missing or empty pending directory needs no further proof.
func (db *Segments) removeSegment(id uint64) error {
	if err := db.admit(); err != nil {
		return err
	}
	if db.pins[id] != 0 {
		return errSegmentPinned
	}
	files, err := db.pendingFiles(id)
	if err != nil {
		return err
	}
	dir := db.segmentDir(id)
	if _, err := os.Lstat(dir); os.IsNotExist(err) {
		return nil
	}
	for _, name := range files {
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if err := syncDir(dir); err != nil {
		return err
	}
	if id == db.cat.Active+1 {
		// Also keep an interrupted rollback from leaving an unmarked
		// numeric directory without a committed pending-removal record.
		if err := db.clearPreparation(id); err != nil {
			return err
		}
		if err := os.Rename(dir, db.preparation()); err != nil {
			return err
		}
		if err := syncDir(filepath.Dir(dir)); err != nil {
			return err
		}
		if err := db.clearPreparation(id); err != nil {
			return err
		}
	} else {
		if err := os.Remove(filepath.Join(dir, "OWNER")); err != nil && !os.IsNotExist(err) {
			return err
		}
		if err := os.Remove(dir); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return syncDir(filepath.Dir(dir))
}
