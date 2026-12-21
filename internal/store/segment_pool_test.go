package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	badger "github.com/dgraph-io/badger/v4"
)

func TestSegmentReaderLimit(t *testing.T) {
	db, err := OpenSegments(t.TempDir(), config.HousekeepingConfig{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	scoped, err := db.ForSource(newTestSource(t, "alpha"))
	mustSegment(t, err)
	for i := 1; i <= 3; i++ {
		if i == 3 {
			mustSegment(t, scoped.Write(Point{Name: "n", Type: "gauge", Timestamp: hkTime(i)}))
		}
		if err := db.WriteSelfSample(time.Unix(int64(i), 0), map[string]float64{"connected": 1}); err != nil {
			t.Fatal(err)
		}
		if err := db.rotate(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	view, err := db.snapshot(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer view.close()
	err = view.withTxn(t.Context(), view.parts[0].ID, func(_ *badger.Txn) error {
		return view.withTxn(t.Context(), view.parts[1].ID, func(_ *badger.Txn) error {
			poll, cancelPoll := context.WithTimeout(t.Context(), 25*time.Millisecond)
			defer cancelPoll()
			group := Group{Points: []GroupPoint{{Point{Name: "n", Type: "gauge", Timestamp: hkTime(4)}, true}}}
			if _, err := scoped.WriteGroupCount(poll, group); !errors.Is(err, context.DeadlineExceeded) {
				return errors.New("blocked change comparison did not honor its deadline")
			}
			request, stop := context.WithTimeout(t.Context(), 25*time.Millisecond)
			defer stop()
			if _, _, err := scoped.LatestContext(request, "n", nil); !errors.Is(err, context.DeadlineExceeded) {
				return errors.New("blocked latest request did not honor its deadline")
			}
			ctx, cancel := context.WithTimeout(t.Context(), 25*time.Millisecond)
			defer cancel()
			return view.withTxn(ctx, view.parts[2].ID, func(_ *badger.Txn) error {
				return errors.New("unexpected third reader")
			})
		})
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("wait for historical handle: %v", err)
	}
	if err := view.withTxn(t.Context(), view.parts[2].ID, func(_ *badger.Txn) error { return nil }); err != nil {
		t.Fatal(err)
	}
}
