package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
)

const historyTimeout = 30 * time.Second

func (s *Server) handleDynamicHistory(w http.ResponseWriter, r *http.Request) {
	currentID, ok := s.selectSource(w, r)
	if !ok {
		return
	}
	query, err := url.ParseQuery(r.URL.RawQuery)
	families := query["family"]
	if err != nil || len(families) != 1 || families[0] == "" || !utf8.ValidString(families[0]) {
		writeError(w, http.StatusBadRequest, "expected exactly one nonempty UTF-8 family parameter")
		return
	}
	family := families[0]
	now := s.now()
	from, err := parseTimeParam(query, "from", now.Add(-defaultWindow), false)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	to, err := parseTimeParam(query, "to", now, false)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	select {
	case s.historySlots <- struct{}{}:
		defer func() { <-s.historySlots }()
	default:
		writeHistoryError(w, currentID, http.StatusServiceUnavailable, "dynamic_history_busy", "The agent is already serving two dynamic history requests. Try again shortly.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), historyTimeout)
	defer cancel()
	controller := http.NewResponseController(w)
	deadline, _ := ctx.Deadline()
	if err := controller.SetWriteDeadline(deadline); err == nil {
		// Interrupt a blocked write or flush when cancellation precedes the
		// deadline, and finish touching the controller before returning.
		interrupted := make(chan struct{})
		stop := context.AfterFunc(ctx, func() {
			defer close(interrupted)
			_ = controller.SetWriteDeadline(time.Now())
		})
		defer func() {
			if !stop() {
				<-interrupted
			}
		}()
	} else if !errors.Is(err, http.ErrNotSupported) {
		s.log.Error("write_deadline_failed", "cause", "cannot set response write deadline")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	body, err := encodeHistory(ctx, s.store, family, from, to, dynamic.MaxHistoryBytes)
	switch {
	case ctx.Err() != nil:
		writeError(w, http.StatusRequestTimeout, "dynamic history request was canceled or timed out")
	case errors.Is(err, dynamic.ErrRangeLimit):
		writeHistoryError(w, currentID, http.StatusUnprocessableEntity, "dynamic_range_too_large", "Dynamic history exceeds the response limits. Choose a shorter time range.")
	case err != nil:
		s.log.Error("dynamic_history_failed", "cause", "snapshot read failed")
		writeError(w, http.StatusInternalServerError, "internal error")
	default:
		w.Header().Set(source.IDHeader, currentID)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	}
	// Flush the response while the slot and its write deadline are held.
	_ = controller.Flush()
}

func writeHistoryError(w http.ResponseWriter, id string, status int, code, message string) {
	w.Header().Set(source.IDHeader, id)
	writeJSON(w, status, map[string]string{"code": code, "error": message})
}

// encodeHistory retains only the encoded result and a single snapshot at a
// time. Any visit or size error discards the complete response before HTTP 200.
func encodeHistory(ctx context.Context, st metricReader, family string, from, to time.Time, limit int) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(family) > limit {
		return nil, dynamic.ErrRangeLimit
	}
	name, err := json.Marshal(family)
	if err != nil {
		return nil, err
	}
	const suffix = "]}"
	b := historyBuffer{limit: limit - len(suffix)}
	for _, part := range [][]byte{[]byte(`{"family":`), name, []byte(`,"snapshots":[`)} {
		if err := b.append(part); err != nil {
			return nil, err
		}
	}
	first := true
	err = st.VisitSnapshots(ctx, family, from, to, func(snapshot dynamic.Snapshot) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !first {
			if err := b.append([]byte(",")); err != nil {
				return err
			}
		}
		first = false
		if snapshot.Observations == nil {
			snapshot.Observations = []dynamic.Observation{}
		}
		encoded, err := json.Marshal(snapshot)
		if err != nil {
			return err
		}
		return b.append(encoded)
	})
	if err != nil {
		return nil, err
	}
	b.limit = limit
	if err := b.append([]byte(suffix)); err != nil {
		return nil, err
	}
	return b.body, ctx.Err()
}

type historyBuffer struct {
	body  []byte
	limit int
}

func (b *historyBuffer) append(part []byte) error {
	size := len(b.body) + len(part)
	if size > b.limit {
		return dynamic.ErrRangeLimit
	}
	if size > cap(b.body) {
		capacity := min(b.limit, max(size, 2*cap(b.body)))
		grown := make([]byte, len(b.body), capacity)
		copy(grown, b.body)
		b.body = grown
	}
	b.body = append(b.body, part...)
	return nil
}
