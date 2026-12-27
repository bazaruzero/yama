package logging

import (
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/bazaruzero/yama/internal/logname"
)

type maintenance struct {
	wake   chan struct{}
	done   chan struct{}
	cancel context.CancelFunc
}

// StartMaintenance starts one archive worker after the instance is known.
// Call once after OpenOutput, before logging. Stderr-only and append-only
// outputs need no worker. Close bounds the wait for outstanding maintenance.
func (o *Output) StartMaintenance(instance string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.file == nil || !o.cfg.Rotation.Enabled || o.worker != nil || o.closed {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	w := &maintenance{make(chan struct{}, 1), make(chan struct{}), cancel}
	o.worker = w
	logger, _ := New(o.cfg, instance, maintenanceWriter{o})
	w.signal()
	go func() {
		defer close(w.done)
		for range w.wake {
			if err := o.maintain(ctx); err != nil && ctx.Err() == nil {
				logger.Error("archive_maintenance_failed", "component", "logger", "cause", err.Error())
			}
		}
	}()
}

// Maintenance errors can themselves rotate the active log. They must never
// enqueue another pass or a persistent failure could feed itself forever.
type maintenanceWriter struct{ o *Output }

func (w maintenanceWriter) Write(p []byte) (int, error) { return w.o.write(p, true) }

func (w *maintenance) signal() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *maintenance) wait() {
	// Give compression a chance to finish, reserving the last half second
	// for the canceled worker to remove its own temporary file.
	deadline := time.After(2 * time.Second)
	select {
	case <-w.done:
		w.cancel()
		return
	case <-time.After(1500 * time.Millisecond):
	}
	w.cancel()
	select {
	case <-w.done:
	case <-deadline:
	}
}

type archive struct {
	path string
	key  logname.Key
	info os.FileInfo
}

func (o *Output) openArchive(path string) (*os.File, os.FileInfo, error) {
	if err := o.checkInput(path); err != nil {
		if errors.Is(err, errInput) {
			return nil, nil, nil
		}
		return nil, nil, err
	}
	f, info, err := openLocked(path, closedLog)
	if errors.Is(err, errBusy) || errors.Is(err, errLinked) || errors.Is(err, os.ErrNotExist) {
		return nil, nil, nil
	}
	return f, info, err
}

func (o *Output) maintain(ctx context.Context) error {
	entries, err := os.ReadDir(o.cfg.Dir)
	if err != nil {
		return fmt.Errorf("list archives: %w", err)
	}
	// Take the cutoff after listing. Later rotations always create fresh
	// names, so none of the remaining entries can become active again.
	o.mu.Lock()
	active := filepath.Base(o.file.Name())
	now := o.now()
	o.mu.Unlock()

	r := o.cfg.Rotation
	var first error
	remember := func(err error) {
		if first == nil {
			first = err
		}
	}
	var files []archive
	var total int64
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.Name() == active || !entry.Type().IsRegular() {
			continue
		}
		key, compressed, ok := o.cfg.FileMask.Parse(entry.Name())
		if !ok {
			continue
		}
		path := filepath.Join(o.cfg.Dir, entry.Name())
		f, info, err := o.openArchive(path)
		if f == nil {
			remember(err)
			continue
		}
		if now.Sub(info.ModTime()) >= r.Retention {
			remember(f.Close())
			remember(removeArchive(ctx, path, info))
			continue
		}
		if r.Compress && !compressed && !errors.Is(o.checkInput(path+".gz"), errInput) {
			if err := compressArchive(ctx, f, info); err != nil {
				// Failed originals still count towards the byte limit.
				remember(fmt.Errorf("compress archive: %w", err))
			} else {
				path += ".gz"
				info, err = os.Lstat(path)
				if err != nil {
					remember(err)
					continue
				}
			}
		} else {
			remember(f.Close())
		}
		files = append(files, archive{path, key, info})
		total += info.Size()
	}
	slices.SortStableFunc(files, func(a, b archive) int { return a.key.Compare(b.key) })
	for _, file := range files {
		if total <= r.MaxTotalSize {
			break
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		f, _, err := o.openArchive(file.path)
		if f == nil {
			remember(err)
			continue
		}
		remember(f.Close())
		if err := removeArchive(ctx, file.path, file.info); err != nil {
			remember(err)
			continue
		}
		total -= file.info.Size()
	}
	return first
}

// Windows requires us to drop our own handle before removal. Check that
// the pathname still names the closed file we selected.
func removeArchive(ctx context.Context, path string, info os.FileInfo) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	current, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !os.SameFile(current, info) {
		return fmt.Errorf("archive changed: %q", path)
	}
	return os.Remove(path)
}

type cancelReader struct {
	ctx context.Context
	r   io.Reader
}

func (r cancelReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

func compressArchive(ctx context.Context, src *os.File, info os.FileInfo) error {
	path := src.Name()
	tmp, err := os.CreateTemp(filepath.Dir(path), ".yama-gzip-*")
	if err != nil {
		src.Close()
		return err
	}
	defer os.Remove(tmp.Name())
	gz := gzip.NewWriter(tmp)
	_, err = io.Copy(gz, cancelReader{ctx, src})
	// Windows cannot remove the original while our read handle is open.
	if closeErr := src.Close(); err == nil {
		err = closeErr
	}
	if closeErr := gz.Close(); err == nil {
		err = closeErr
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Chtimes(tmp.Name(), info.ModTime(), info.ModTime()); err != nil {
		return err
	}
	// Publish the complete stream atomically, without replacing an existing name.
	if err := os.Link(tmp.Name(), path+".gz"); err != nil {
		return err
	}
	if err := removeArchive(ctx, path, info); err != nil {
		// A reader can deny deletion on Windows. Leave the intact source
		// for a later pass, undoing only our own publication. If the
		// source changed or disappeared, gzip may be the only copy.
		current, statErr := os.Lstat(path)
		if statErr != nil || !os.SameFile(current, info) ||
			current.Size() != info.Size() || !current.ModTime().Equal(info.ModTime()) {
			return err
		}
		published, cleanupErr := os.Lstat(tmp.Name())
		if cleanupErr == nil {
			cleanupErr = removeArchive(context.WithoutCancel(ctx), path+".gz", published)
		}
		return errors.Join(err, cleanupErr)
	}
	return nil
}
