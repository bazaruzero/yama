package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/store"
)

func (s *Server) handleTextHistory(w http.ResponseWriter, r *http.Request, id, name string, from, to time.Time) {
	ctx, cancel := context.WithTimeout(r.Context(), historyTimeout)
	defer cancel()
	body, err := encodeTextHistory(ctx, s.store, name, from, to, dynamic.MaxHistoryBytes)
	switch {
	case ctx.Err() != nil:
		writeError(w, http.StatusRequestTimeout, "text history request was canceled or timed out")
	case errors.Is(err, dynamic.ErrRangeLimit):
		w.Header().Set(source.IDHeader, id)
		writeError(w, http.StatusUnprocessableEntity, "text history exceeds the response limit. Try a shorter range. A single oversized sample cannot be split. Use /latest?to=<sample-time> for the last write at that instant.")
	case err != nil:
		s.metricReadFailed(w, "storage query failed")
	default:
		w.Header().Set(source.IDHeader, id)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	}
}

func encodeTextHistory(ctx context.Context, st metricReader, name string, from, to time.Time, limit int) ([]byte, error) {
	b := historyBuffer{limit: limit}
	if err := b.append([]byte("[")); err != nil {
		return nil, err
	}
	err := st.VisitText(ctx, name, from, to, func(p store.Point) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if len(b.body) > 1 {
			if err := b.append([]byte(",")); err != nil {
				return err
			}
		}
		if len(p.Text) > b.limit-len(b.body) {
			return dynamic.ErrRangeLimit
		}
		prefix := `{"timestamp":"` + p.Timestamp.UTC().Format(time.RFC3339Nano) + `","value":"`
		if err := b.append([]byte(prefix)); err != nil {
			return err
		}
		if err := appendTextValue(ctx, &b, p.Text); err != nil {
			return err
		}
		return b.append([]byte(`"}`))
	})
	if err != nil {
		return nil, err
	}
	if err := b.append([]byte("]")); err != nil {
		return nil, err
	}
	return b.body, ctx.Err()
}

// Bound temporary JSON expansion even when one stored string exceeds the
// response limit after escaping. VisitText supplies valid UTF-8.
func appendTextValue(ctx context.Context, b *historyBuffer, value string) error {
	const chunkSize = 64 << 10
	for len(value) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		n := min(len(value), chunkSize)
		for n < len(value) && !utf8.RuneStart(value[n]) {
			n--
		}
		encoded, err := json.Marshal(value[:n])
		if err != nil {
			return err
		}
		// The enclosing object already supplies the quotes.
		if err := b.append(encoded[1 : len(encoded)-1]); err != nil {
			return err
		}
		value = value[n:]
	}
	return nil
}
