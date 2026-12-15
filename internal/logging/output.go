package logging

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logname"
)

// Output serializes complete records and retains the first fatal I/O error.
type Output struct {
	mu      sync.Mutex
	cfg     config.LogConfig
	file    *os.File
	guard   *os.File
	stderr  io.Writer
	failed  chan struct{}
	err     error
	closed  bool
	now     func() time.Time
	size    int64
	started time.Time
	key     logname.Key
	inputs  []string
	marker  string
	worker  *maintenance
	closing bool
}

var _ io.WriteCloser = (*Output)(nil)

// OpenOutput opens the configured destinations, rejecting files shared with
// any of the supplied inputs. The caller owns stderr.
func OpenOutput(cfg config.LogConfig, stderr io.Writer, inputs ...string) (*Output, error) {
	return openOutput(cfg, stderr, time.Now, inputs...)
}

func openOutput(cfg config.LogConfig, stderr io.Writer, now func() time.Time, inputs ...string) (*Output, error) {
	o := &Output{cfg: cfg, failed: make(chan struct{}), now: now, inputs: inputs}
	if cfg.Output != "file" {
		o.stderr = stderr
	}
	if cfg.Output != "file" && cfg.Output != "both" {
		return o, nil
	}
	if cfg.FileMask == nil || cfg.FileAgent == "" || strings.ContainsAny(cfg.FileAgent, "/\\") {
		return nil, fmt.Errorf("log.file_mask requires a valid agent.name")
	}
	if err := o.setup(); err != nil {
		o.Close()
		return nil, fmt.Errorf("log.dir %q: %w", cfg.Dir, err)
	}
	return o, nil
}

func (o *Output) setup() error {
	// Resolve before joining. Cleaning symlink/.. first would send the
	// active file and archive worker to the wrong directory.
	if err := o.makeLogDir(o.cfg.Dir); err != nil {
		return err
	}
	dir, err := filepath.EvalSymlinks(o.cfg.Dir)
	if err != nil {
		return err
	}
	o.cfg.Dir = dir
	base := filepath.Join(dir, ".yama-"+o.cfg.FileAgent)
	guard := base + ".yama-lock"
	if err := o.checkInput(guard); err != nil {
		return err
	}
	o.guard, _, err = openLocked(guard, guardFile)
	if err != nil {
		return fmt.Errorf("lock %q: %w", guard, err)
	}
	var markedName string
	if o.cfg.Rotation.Enabled {
		o.marker = base + ".yama-start"
		if err := o.checkInput(o.marker); err != nil {
			return err
		}
		o.started, markedName, err = readStart(o.marker)
		if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("load log age: %w", err)
		}
	}
	key, resume, err := o.discover(o.now())
	if err != nil {
		return err
	}
	f, info, err := o.open(key, resume)
	if err != nil {
		return err
	}
	o.file, o.key, o.size = f, key, info.Size()
	if o.cfg.Rotation.Enabled {
		if err := o.loadStart(info, markedName); err != nil {
			return fmt.Errorf("load log age: %w", err)
		}
	}
	return nil
}

// Check each missing component once its real parent is available. A new
// directory followed by .. can expose an existing directory or symlink.
func (o *Output) makeLogDir(dir string) error {
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		return err
	}
	for len(dir) > 0 && os.IsPathSeparator(dir[len(dir)-1]) {
		dir = dir[:len(dir)-1]
	}
	if parent, _ := filepath.Split(dir); parent != "" && parent != dir {
		if err := o.makeLogDir(parent); err != nil {
			return err
		}
	}
	if err := o.checkInput(dir); err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		// Another agent may have just created the shared directory.
		if info, statErr := os.Stat(dir); statErr != nil || !info.IsDir() {
			return err
		}
	}
	return nil
}

func (o *Output) discover(now time.Time) (logname.Key, bool, error) {
	dir, err := os.Open(o.cfg.Dir)
	if err != nil {
		return logname.Key{}, false, err
	}
	defer dir.Close()
	names, err := dir.Readdirnames(-1)
	if err != nil {
		return logname.Key{}, false, err
	}
	return o.cfg.FileMask.Select(names, now, o.cfg.Rotation.Enabled)
}

func (o *Output) open(key logname.Key, resume bool) (*os.File, os.FileInfo, error) {
	path := filepath.Join(o.cfg.Dir, o.cfg.FileMask.Render(key))
	if err := o.checkInput(path); err != nil {
		return nil, nil, err
	}
	if _, err := os.Lstat(path + ".gz"); err == nil {
		return nil, nil, fmt.Errorf("occupied archive %q", path+".gz")
	} else if !os.IsNotExist(err) {
		return nil, nil, err
	}
	mode := newLog
	if resume {
		mode = resumeLog
	}
	f, info, err := openLocked(path, mode)
	if err != nil {
		return nil, nil, fmt.Errorf("open %q: %w", path, err)
	}
	return f, info, nil
}

var errInput = errors.New("conflicts with input")

func (o *Output) checkInput(path string) error {
	if len(o.inputs) == 0 {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, input := range o.inputs {
		if info == nil {
			if !sameMissingFile(path, input) {
				continue
			}
		} else if source, err := os.Stat(input); err != nil || !os.SameFile(info, source) {
			continue
		}
		return fmt.Errorf("log path %q %w %q", path, errInput, input)
	}
	return nil
}

// A missing input has no identity to compare with the append handle yet.
// Follow dangling links and compare the actual parent directories, keeping
// any symlink/.. steps intact. Normal SQL validation diagnoses broken paths.
func sameMissingFile(path, input string) bool {
	if _, err := os.Stat(input); !os.IsNotExist(err) {
		return false
	}
	a, left := missingPath(path)
	b, right := missingPath(input)
	// A case-insensitive filesystem can be mounted on any OS.
	return a != nil && b != nil && os.SameFile(a, b) && strings.EqualFold(left, right)
}

// Compare absent components relative to the nearest existing directory.
// Only the missing suffix can be cleaned without changing symlink semantics.
func missingPath(path string) (os.FileInfo, string) {
	var suffix string
	for links := 0; links <= 40; {
		dir, name := filepath.Split(path)
		// An intermediate directory can itself be a dangling symlink.
		// Resolve it before adding this component to the missing suffix.
		if target, err := os.Readlink(path); err == nil {
			links++
			path = target
			if !filepath.IsAbs(target) {
				path = dir + target
			}
			continue
		}
		suffix = filepath.Join(name, suffix)
		if dir == "" {
			dir = "."
		}
		info, err := os.Stat(dir)
		if !os.IsNotExist(err) {
			return info, suffix
		}
		if !os.IsPathSeparator(dir[len(dir)-1]) {
			return nil, ""
		}
		path = dir[:len(dir)-1]
	}
	return nil, ""
}

// Failed closes when a write or close fails, even if slog ignores the error.
func (o *Output) Failed() <-chan struct{} { return o.failed }

// Err returns the first fatal error.
func (o *Output) Err() error { o.mu.Lock(); defer o.mu.Unlock(); return o.err }

func (o *Output) fail(err error) error {
	if o.err == nil {
		o.err = err
		close(o.failed)
	}
	return o.err
}

// Write sends the same record to every configured destination.
func (o *Output) Write(p []byte) (int, error) {
	return o.write(p, false)
}

func (o *Output) write(p []byte, maintenanceRecord bool) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.err != nil {
		return 0, o.err
	}
	if o.closed || (o.closing && !maintenanceRecord) {
		return 0, os.ErrClosed
	}
	if o.file != nil {
		if o.cfg.Rotation.Enabled && len(p) > 0 {
			if err := o.prepare(int64(len(p)), maintenanceRecord); err != nil {
				return 0, o.fail(fmt.Errorf("rotate log in log.dir %q: %w", o.cfg.Dir, err))
			}
		}
		n, err := o.file.Write(p)
		o.size += int64(n)
		if err != nil {
			return n, o.fail(fmt.Errorf("write log %q: %w", o.file.Name(), err))
		}
	}
	if o.stderr != nil {
		n, err := o.stderr.Write(p)
		if n != len(p) && err == nil {
			err = io.ErrShortWrite
		}
		if err != nil {
			return n, o.fail(fmt.Errorf("write stderr: %w", err))
		}
	}
	return len(p), nil
}

// Close releases the active file and returns the first fatal error.
func (o *Output) Close() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.worker != nil {
		if !o.closing {
			o.closing = true
			close(o.worker.wake)
		}
		o.mu.Unlock()
		o.worker.wait()
		o.mu.Lock()
	}
	if !o.closed && o.file != nil {
		if err := o.file.Close(); err != nil {
			o.fail(fmt.Errorf("close log %q: %w", o.file.Name(), err))
		}
	}
	if !o.closed && o.guard != nil {
		if err := o.guard.Close(); err != nil {
			o.fail(fmt.Errorf("close log lock %q: %w", o.guard.Name(), err))
		}
	}
	o.closed = true
	return o.err
}

// Remember the basename and first write separately. mtime is only a
// fallback when adopting an existing log without a matching marker.
const startLayout = "YAMA log start: " + time.RFC3339Nano

func (o *Output) loadStart(active os.FileInfo, markedName string) error {
	if markedName != "" {
		if active.Size() != 0 && markedName == active.Name() {
			return nil
		}
		// Empty replacement, changed date or mask, or a crash between files.
		if err := os.Remove(o.marker); err != nil {
			return err
		}
	}
	if active.Size() == 0 {
		o.started = time.Time{}
		return nil
	}
	return o.writeStart(active.ModTime())
}

func readStart(marker string) (time.Time, string, error) {
	info, err := os.Lstat(marker)
	if err != nil {
		return time.Time{}, "", err
	}
	invalid := fmt.Errorf("invalid log age marker %q", marker)
	if !info.Mode().IsRegular() || info.Size() > 350 {
		return time.Time{}, "", invalid
	}
	f, err := os.Open(marker)
	if err != nil {
		return time.Time{}, "", err
	}
	defer f.Close()
	// A completed marker may still have its temporary hard link if the
	// process died just after publication. We only read and unlink it.
	opened, err := f.Stat()
	if err != nil {
		return time.Time{}, "", err
	}
	if !os.SameFile(opened, info) {
		return time.Time{}, "", invalid
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return time.Time{}, "", err
	}
	stamp, name, ok := strings.Cut(string(data), "\n")
	started, err := time.Parse(startLayout, stamp)
	if err != nil || !ok || !logname.ValidBasename(name) {
		return time.Time{}, "", invalid
	}
	return started, name, nil
}

func (o *Output) writeStart(now time.Time) error {
	// Only a complete, closed marker may become visible to the next writer.
	f, err := os.CreateTemp(o.cfg.Dir, ".yama-start-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(now.UTC().Format(startLayout) + "\n" + filepath.Base(o.file.Name()))
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := publishMarker(f.Name(), o.marker); err != nil {
		return err
	}
	o.started = now
	return nil
}

func (o *Output) prepare(next int64, maintenanceRecord bool) error {
	now := o.now()
	r := o.cfg.Rotation
	newDay := now.UTC().Format(time.DateOnly) != o.key.Date
	if newDay || o.size > 0 && (next > r.MaxSize-o.size || now.Sub(o.started) >= r.Interval) {
		if err := o.rotate(now, newDay); err != nil {
			return err
		}
		if o.worker != nil && !maintenanceRecord {
			o.worker.signal()
		}
	}
	if o.size == 0 {
		return o.writeStart(now)
	}
	return nil
}

// Ordinary same-day rotations need no directory scan. Recheck the high
// sequence on date changes and unexpected collisions. Never resume a file
// that may already have been selected by the archive worker.
func (o *Output) nextKey(now time.Time, newDay bool) (logname.Key, error) {
	if !newDay {
		next, err := o.key.Next()
		if err != nil {
			return logname.Key{}, err
		}
		path := filepath.Join(o.cfg.Dir, o.cfg.FileMask.Render(next))
		_, plainErr := os.Lstat(path)
		_, gzErr := os.Lstat(path + ".gz")
		if os.IsNotExist(plainErr) && os.IsNotExist(gzErr) {
			return next, nil
		}
	}
	key, resume, err := o.discover(now)
	if err == nil && resume {
		return key.Next()
	}
	return key, err
}

func (o *Output) rotate(now time.Time, newDay bool) error {
	if _, err := checkIdentity(o.file); err != nil {
		return err
	}
	if o.size > 0 {
		started, name, err := readStart(o.marker)
		if err != nil {
			return err
		}
		if name != filepath.Base(o.file.Name()) || !started.Equal(o.started) {
			return fmt.Errorf("log age marker changed for %q", o.file.Name())
		}
	}
	key, err := o.nextKey(now, newDay)
	if err != nil {
		return err
	}
	f, _, err := o.open(key, false)
	if err != nil {
		return err
	}
	// Hold both identities until the replacement has been claimed.
	if o.size > 0 {
		if err := os.Remove(o.marker); err != nil {
			f.Close()
			return err
		}
	}
	old := o.file
	o.file, o.key, o.size = f, key, 0
	return old.Close()
}
