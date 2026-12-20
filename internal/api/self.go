package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
)

type selfReader interface {
	Status() selfmon.Status
	History(context.Context, time.Time, time.Time, []string) (selfmon.History, error)
}

// SetSelfMonitoring enables agent-local status and history before serving requests.
func (s *Server) SetSelfMonitoring(reader selfReader) {
	s.self = reader
	s.selfSlots = make(chan struct{}, 2)
	s.selfCtx, s.selfCancel = context.WithCancel(context.Background())
}

// StopSelfMonitoring cancels outstanding storage reads and joins them even
// when HTTP shutdown had to close active connections forcibly.
func (s *Server) StopSelfMonitoring() {
	s.selfCancel()
	s.selfReads.Lock()
	s.selfReads.Unlock()
}

func (s *Server) readSelfHistory(ctx context.Context, from, to time.Time, keys []string) (selfmon.History, error) {
	s.selfReads.RLock()
	defer s.selfReads.RUnlock()
	if err := s.selfCtx.Err(); err != nil {
		return selfmon.History{}, err
	}
	return s.self.History(ctx, from, to, keys)
}

func (s *Server) handleSelf(w http.ResponseWriter, _ *http.Request) {
	if s.self == nil {
		writeError(w, 404, "self-monitoring disabled")
		return
	}
	writeJSON(w, 200, s.self.Status())
}

func (s *Server) handleSelfHistory(w http.ResponseWriter, r *http.Request) {
	if s.self == nil {
		writeError(w, 404, "self-monitoring disabled")
		return
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	keys := q["series"]
	if err != nil || len(q["from"]) != 1 || len(q["to"]) != 1 || len(keys) < 1 || len(keys) > 8 || len(q) != 3 {
		writeError(w, 400, "expected from, to and one to eight series")
		return
	}
	seen := make(map[string]bool, len(keys))
	for _, key := range keys {
		if key == selfmon.StorageBySource && len(keys) == 1 {
			continue
		}
		if selfmon.SeriesID(key) == 0 || seen[key] {
			writeError(w, 400, "unknown or duplicate self-monitoring series")
			return
		}
		seen[key] = true
	}
	from, e1 := parseTimeParam(q, "from", time.Time{}, true)
	to, e2 := parseTimeParam(q, "to", time.Time{}, true)
	if e1 != nil || e2 != nil || from.IsZero() || to.IsZero() || from.After(to) || !time.Unix(0, from.UnixNano()).Equal(from) || !time.Unix(0, to.UnixNano()).Equal(to) {
		writeError(w, 400, "expected ordered RFC3339 bounds")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), historyTimeout)
	defer cancel()
	defer context.AfterFunc(s.selfCtx, cancel)()
	controller := http.NewResponseController(w)
	writeTimeout := func() {
		// The read deadline may have passed. Allow only the error response extra time.
		_ = controller.SetWriteDeadline(time.Now().Add(time.Second))
		writeError(w, 408, "self-monitoring history timed out")
	}
	// Queue behind the two local readers. Opening a category can request several panels at once.
	select {
	case s.selfSlots <- struct{}{}:
		defer func() { <-s.selfSlots }()
	case <-ctx.Done():
		writeTimeout()
		return
	}
	h, err := s.readSelfHistory(ctx, from.UTC(), to.UTC(), keys)
	if ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		writeTimeout()
		return
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = controller.SetWriteDeadline(deadline)
	}
	switch {
	case errors.Is(err, selfmon.ErrRangeLimit):
		writeError(w, 422, "choose a shorter self-monitoring period")
	case err != nil:
		writeError(w, 500, "failed to read self-monitoring history")
	default:
		body, err := json.Marshal(h)
		if err != nil {
			writeError(w, 500, "invalid self-monitoring history")
			return
		}
		if len(body) > 32<<20 {
			writeError(w, 422, "choose a shorter self-monitoring period")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}
}
