package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/dgraph-io/badger/v4/options"
)

func TestSegmentCompression(t *testing.T) {
	for _, tc := range []struct {
		method string
		codec  options.CompressionType
		level  int
	}{
		{"none", options.None, 0}, {"snappy", options.Snappy, 0},
		{"zstd-1", options.ZSTD, 1}, {"zstd-3", options.ZSTD, 3},
		{"zstd-6", options.ZSTD, 6}, {"zstd-10", options.ZSTD, 10},
	} {
		t.Run(tc.method, func(t *testing.T) {
			db, err := OpenSegmentsWithCompression(t.TempDir(), config.HousekeepingConfig{}, tc.method)
			mustSegment(t, err)
			defer func() { mustSegment(t, db.Close()) }()
			opts := db.active.db.Opts()
			if opts.Compression != tc.codec || tc.codec == options.ZSTD && opts.ZSTDCompressionLevel != tc.level ||
				opts.ValueThreshold != 32<<10 || opts.BlockCacheSize != 4<<20 {
				t.Fatalf("codec=%v level=%d threshold=%d cache=%d", opts.Compression, opts.ZSTDCompressionLevel, opts.ValueThreshold, opts.BlockCacheSize)
			}
		})
	}
}

func TestUnsupportedCompression(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "agent")
	if db, err := OpenSegmentsWithCompression(dir, config.HousekeepingConfig{}, "invalid"); err == nil {
		db.Close()
		t.Fatal("opened with unsupported compression")
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("storage created before validation: %v", err)
	}
}

func TestMixedCompressionHistory(t *testing.T) {
	dir := t.TempDir()
	desc := newTestSource(t, "compression")
	var want []Point
	for _, tc := range []struct {
		method string
		codec  options.CompressionType
	}{
		{"snappy", options.Snappy}, {"zstd-3", options.ZSTD}, {"none", options.None}, {"", options.Snappy},
	} {
		method := tc.method
		var db *Segments
		var err error
		if method == "" {
			db = openTemporary(t, dir)
		} else {
			db, err = OpenSegmentsWithCompression(dir, config.HousekeepingConfig{}, method)
			mustSegment(t, err)
			t.Cleanup(func() { mustSegment(t, db.Close()) })
		}
		src, err := db.ForSource(desc)
		mustSegment(t, err)
		// Write into the reopened active segment, then into its successor.
		for j := range 2 {
			if db.active.db.Opts().Compression != tc.codec {
				t.Fatalf("method %q phase %d: writer codec %v", method, j, db.active.db.Opts().Compression)
			}
			at := time.Unix(int64(len(want)+1), 0).UTC()
			if len(want) > 0 {
				duplicate := want[len(want)-1]
				duplicate.Timestamp = at
				n, err := src.WritePointCount(duplicate, true)
				if err != nil || n != 0 {
					t.Fatalf("unchanged value stored: count=%d err=%v", n, err)
				}
			}
			p := Point{Name: "message", Type: "text", Timestamp: at, Text: at.String()}
			if j == 0 {
				p.Text += strings.Repeat("x", 33<<10)
			}
			mustSegment(t, src.Write(p))
			want = append(want, p)
			if j == 0 {
				mustSegment(t, db.rotate(t.Context()))
			}
		}
		var count int
		err = src.VisitText(t.Context(), "message", want[0].Timestamp, want[len(want)-1].Timestamp, func(p Point) error {
			if count >= len(want) || p != want[count] {
				t.Fatalf("method %q: incorrect point %d at %v", method, count, p.Timestamp)
			}
			count++
			return nil
		})
		mustSegment(t, err)
		if count != len(want) {
			t.Fatalf("method %q: read %d points, want %d", method, count, len(want))
		}
		mustSegment(t, db.Close())
	}
}
