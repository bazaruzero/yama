package store

import (
	"context"
	"math"
	"time"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/source"
)

func osInfoKind(name string) byte {
	if osmetrics.IsText(name) {
		return textKind
	}
	return pointKind
}

func (tx *writeTxn) stageOSInfo(ctx context.Context, b osmetrics.Batch) error {
	if len(b.Info) > len(osmetrics.InfoNames) {
		return errOSRecord
	}
	v := tx.segments.viewLocked(tx.Txn)
	for name, field := range b.Info {
		if osmetrics.Group(name) != "host_info" {
			return errOSRecord
		}
		kind := osInfoKind(name)
		prefix := osPrefix(b.Host.ID, name, kind)
		p := Point{Name: name, Timestamp: b.Timestamp, Type: "gauge", Value: field.Value}
		var data []byte
		if kind == textKind {
			if field.Value != 0 || field.Text == "" || len(field.Text) > dynamic.MaxHistoryBytes || !utf8.ValidString(field.Text) {
				return errOSRecord
			}
			p.Type, p.Text = "text", field.Text
			data = []byte(field.Text)
		} else {
			if field.Text != "" || math.IsNaN(field.Value) || math.IsInf(field.Value, 0) {
				return errOSRecord
			}
			var err error
			data, err = encodePointValue(p)
			if err != nil {
				return err
			}
		}
		last, found, err := v.latest(ctx, name, [][]byte{prefix}, maxPointTime, dynamic.MaxHistoryBytes)
		if err != nil {
			return err
		}
		if found && sameReading(last, p) {
			continue
		}
		if err := tx.put(pointKey(prefix, b.Timestamp, signedTimeMask), data); err != nil {
			return err
		}
	}
	return nil
}

// OSInfo reads all sparse host fields at one inclusive cutoff and from
// one pinned snapshot, including retained state before the raw window.
func (s *Segments) OSInfo(ctx context.Context, id string, to time.Time) (map[string]Point, error) {
	if !source.ValidID(id) {
		return nil, errOSRecord
	}
	prefixes := make([][]byte, len(osmetrics.InfoNames))
	for i, name := range osmetrics.InfoNames {
		prefixes[i] = osPrefix(id, name, osInfoKind(name))
	}
	v, err := s.snapshotFor(ctx, prefixes, minPointTime, to, true)
	if err != nil {
		return nil, err
	}
	defer v.close()
	info := make(map[string]Point)
	remaining := dynamic.MaxHistoryBytes
	for i, name := range osmetrics.InfoNames {
		p, found, err := v.latest(ctx, name, prefixes[i:i+1], to, remaining)
		if err != nil {
			return nil, err
		}
		if found {
			info[name] = p
			remaining -= len(p.Text)
		}
	}
	return info, nil
}

// OSInfoHistory pages through changes using the scalar history boundaries.
func (s *Segments) OSInfoHistory(ctx context.Context, id, name string, from, to time.Time, cursor *HistoryCursor) (HistoryPage, error) {
	if !source.ValidID(id) || osmetrics.Group(name) != "host_info" {
		return HistoryPage{}, errOSRecord
	}
	return s.scalarHistory(ctx, name, [][]byte{osPrefix(id, name, osInfoKind(name))}, from, to, cursor)
}
