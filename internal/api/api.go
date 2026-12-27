// Package api exposes collected metric data over HTTP.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/store"
)

// defaultWindow is applied to the time range start when the from parameter
// is omitted: the last 3 hours up to now.
const defaultWindow = 3 * time.Hour

type metricReader interface {
	LatestContext(ctx context.Context, name string, cutoff *time.Time) (store.Point, bool, error)
	ScalarHistory(ctx context.Context, name string, from, to time.Time, cursor *store.HistoryCursor) (store.HistoryPage, error)
	VisitPoints(ctx context.Context, name string, from, to time.Time, visit func(store.Point) error) error
	VisitText(ctx context.Context, name string, from, to time.Time, visit func(store.Point) error) error
	Source() source.Descriptor
	VisitSnapshots(ctx context.Context, family string, from, to time.Time, visit func(dynamic.Snapshot) error) error
}

// Server serves the metric data REST API.
type Server struct {
	os           *osService
	self         selfReader
	selfSlots    chan struct{}
	selfCtx      context.Context
	selfCancel   context.CancelFunc
	selfReads    sync.RWMutex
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
	mux.HandleFunc("/api/v1/os/history", s.handleOS)
	mux.HandleFunc("/api/v1/os/info", s.handleOS)
	mux.HandleFunc("/api/v1/os/info/{name}/history", s.handleOS)
	mux.HandleFunc("GET /api/v1/self-monitoring", s.handleSelf)
	mux.HandleFunc("GET /api/v1/self-monitoring/history", s.handleSelfHistory)
	mux.HandleFunc("GET /api/v1/metrics/{name}/data", s.handleMetricData)
	mux.HandleFunc("GET /api/v1/metrics/{name}/latest", s.handleMetricLatest)
	mux.HandleFunc("GET /api/v1/metrics/{name}/history", s.handleMetricHistory)
	mux.HandleFunc("GET /api/v1/dynamic/snapshots", s.handleDynamicHistory)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

func (s *Server) handleSource(w http.ResponseWriter, _ *http.Request) {
	state := "disabled"
	if s.self != nil {
		state = "enabled"
	}
	w.Header().Set("Yama-Self-Monitoring", state)
	s.osHeaders(w)
	writeJSON(w, http.StatusOK, s.store.Source())
}

func (s *Server) handleMetricData(w http.ResponseWriter, r *http.Request) {
	currentID, ok := s.selectSource(w, r)
	if !ok {
		return
	}

	kind, ok := optionalParam(r, "type")
	if !ok || (kind != "" && kind != "text") {
		writeError(w, http.StatusBadRequest, "expected one type=text parameter or no type")
		return
	}
	name := r.PathValue("name")
	now := s.now()
	// Keep the original numeric route's URL.Query behavior for malformed fields.
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil && kind == "text" {
		writeError(w, http.StatusBadRequest, "invalid from or to parameter encoding")
		return
	}

	from, err := parseTimeParam(query, "from", now.Add(-defaultWindow), kind == "text")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	to, err := parseTimeParam(query, "to", now, kind == "text")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if kind == "text" {
		s.handleTextHistory(w, r, currentID, name, from, to)
		return
	}
	// Keep the entire response private until the last segment succeeds.
	var body bytes.Buffer
	body.WriteByte('[')
	err = s.store.VisitPoints(r.Context(), name, from, to, func(p store.Point) error {
		if math.IsNaN(p.Value) || math.IsInf(p.Value, 0) {
			return errNonFinite
		}
		if body.Len() > 1 {
			body.WriteByte(',')
		}
		body.Grow(96) // One object, including a nanosecond timestamp and a float64.
		buf := append(body.AvailableBuffer(), `{"timestamp":"`...)
		buf = p.Timestamp.AppendFormat(buf, time.RFC3339Nano)
		buf = append(buf, `","value":`...)
		buf = appendJSONFloat(buf, p.Value)
		body.Write(append(buf, '}'))
		return nil
	})
	switch {
	case r.Context().Err() != nil:
		writeError(w, http.StatusRequestTimeout, "metric request was canceled or timed out")
	case errors.Is(err, errNonFinite):
		s.metricReadFailed(w, "non-finite numeric value")
	case err != nil:
		s.metricReadFailed(w, "storage query failed")
	default:
		body.WriteString("]\n")
		w.Header().Set(source.IDHeader, currentID)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body.Bytes())
	}
}

// Match encoding/json's decimal cutoffs and unpadded exponents.
func appendJSONFloat(buf []byte, v float64) []byte {
	if a := math.Abs(v); a == 0 || (a >= 1e-6 && a < 1e21) {
		return strconv.AppendFloat(buf, v, 'f', -1, 64)
	}
	buf = strconv.AppendFloat(buf, v, 'e', -1, 64)
	if n := len(buf); buf[n-4] == 'e' && buf[n-2] == '0' {
		buf[n-2] = buf[n-1]
		buf = buf[:n-1]
	}
	return buf
}

// time.Parse also accepts single-digit hours, decimal commas and overflowing zone offsets.
var rfc3339Clock = regexp.MustCompile(`T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]+)?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

func (s *Server) handleMetricLatest(w http.ResponseWriter, r *http.Request) {
	currentID, ok := s.selectSource(w, r)
	if !ok {
		return
	}
	raw, ok := optionalParam(r, "to")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid or repeated to parameter")
		return
	}
	name := r.PathValue("name")
	var cutoff *time.Time
	if raw != "" {
		to, parseErr := time.Parse(time.RFC3339, raw)
		if parseErr != nil || !rfc3339Clock.MatchString(raw) {
			writeError(w, http.StatusBadRequest, "invalid to parameter: expected RFC3339 timestamp")
			return
		}
		cutoff = &to
	}
	p, found, err := s.store.LatestContext(r.Context(), name, cutoff)
	if r.Context().Err() != nil {
		writeError(w, http.StatusRequestTimeout, "metric request was canceled or timed out")
		return
	}
	if err != nil {
		s.metricReadFailed(w, "storage query failed")
		return
	}
	w.Header().Set(source.IDHeader, currentID)
	if !found {
		writeError(w, http.StatusNotFound, "no stored value")
		return
	}
	var value any = p.Value
	if p.Type == "text" {
		value = p.Text
	} else if math.IsNaN(p.Value) || math.IsInf(p.Value, 0) {
		s.metricReadFailed(w, "non-finite numeric value")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"timestamp": p.Timestamp.UTC().Format(time.RFC3339Nano),
		"type":      p.Type,
		"value":     value,
	})
}

// optionalParam accepts omission or one nonempty value. URL.Query silently
// drops malformed escapes, and unrelated parameters such as from may be ignored.
func optionalParam(r *http.Request, name string) (string, bool) {
	var value string
	for field := range strings.SplitSeq(r.URL.RawQuery, "&") {
		key, raw, _ := strings.Cut(field, "=")
		key, err := url.QueryUnescape(key)
		if err != nil || key != name {
			continue
		}
		if value != "" || raw == "" {
			return "", false
		}
		value, err = url.QueryUnescape(raw)
		if err != nil {
			return "", false
		}
	}
	return value, true
}

func (s *Server) metricReadFailed(w http.ResponseWriter, cause string) {
	s.log.Error("metric_read_failed", "cause", cause)
	writeError(w, http.StatusInternalServerError, "internal error")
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
func parseTimeParam(query url.Values, param string, def time.Time, strict bool) (time.Time, error) {
	raw := query.Get(param)
	if raw == "" {
		return def, nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if strict && (err != nil || !rfc3339Clock.MatchString(raw)) {
		return time.Time{}, errors.New("invalid " + param + " parameter: expected RFC3339 timestamp")
	}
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
