// Package api exposes collected metric data over HTTP.
package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/store"
)

// defaultWindow is applied to the time range start when the from parameter
// is omitted: the last 3 hours up to now.
const defaultWindow = 3 * time.Hour

type metricReader interface {
	Query(name string, from, to time.Time) ([]store.Point, error)
	Source() source.Descriptor
	VisitSnapshots(ctx context.Context, family string, from, to time.Time, visit func(dynamic.Snapshot) error) error
}

// Server serves the metric data REST API.
type Server struct {
	store        metricReader
	log          *slog.Logger
	historySlots chan struct{}
	// now supplies the current time; injectable for tests.
	now func() time.Time
}

// NewServer creates the API server.
func NewServer(st metricReader, log *slog.Logger) *Server {
	if log == nil {
		log = slog.Default()
	}
	return &Server{
		store:        st,
		log:          log,
		historySlots: make(chan struct{}, dynamic.MaxConcurrentHistories),
		now:          func() time.Time { return time.Now().UTC() },
	}
}

// Handler returns the routed HTTP handler for the read-only API.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/source", s.handleSource)
	mux.HandleFunc("GET /api/v1/metrics/{name}/data", s.handleMetricData)
	mux.HandleFunc("GET /api/v1/dynamic/snapshots", s.handleDynamicHistory)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

func (s *Server) handleSource(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Source())
}

type dataPoint struct {
	Timestamp string  `json:"timestamp"`
	Value     float64 `json:"value"`
}

func (s *Server) handleMetricData(w http.ResponseWriter, r *http.Request) {
	currentID, ok := s.selectSource(w, r)
	if !ok {
		return
	}

	name := r.PathValue("name")
	now := s.now()

	from, err := parseTimeParam(r, "from", now.Add(-defaultWindow))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	to, err := parseTimeParam(r, "to", now)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	points, err := s.store.Query(name, from, to)
	if err != nil {
		s.log.Error("metric_read_failed", "cause", "storage query failed")
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	resp := make([]dataPoint, 0, len(points))
	for _, p := range points {
		resp = append(resp, dataPoint{
			Timestamp: p.Timestamp.Format(time.RFC3339Nano),
			Value:     p.Value,
		})
	}
	w.Header().Set(source.IDHeader, currentID)
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) selectSource(w http.ResponseWriter, r *http.Request) (string, bool) {
	selectedID, present, err := source.ParseSelector(r.URL.RawQuery)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return "", false
	}
	currentID := s.store.Source().ID
	if present && selectedID != currentID {
		w.Header().Set(source.IDHeader, currentID)
		writeError(w, http.StatusConflict, "requested source differs from the current source")
		return "", false
	}
	return currentID, true
}

// parseTimeParam parses an RFC3339 query parameter, returning def when the
// parameter is absent.
func parseTimeParam(r *http.Request, param string, def time.Time) (time.Time, error) {
	raw := r.URL.Query().Get(param)
	if raw == "" {
		return def, nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, &paramError{param: param, value: raw}
	}
	return t, nil
}

type paramError struct {
	param string
	value string
}

func (e *paramError) Error() string {
	return "invalid " + e.param + " parameter " + strconv.Quote(e.value) + ": expected RFC3339 timestamp"
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
