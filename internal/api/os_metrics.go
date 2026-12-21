package api

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/store"
)

type osMonitor interface {
	State() (string, string, uint64)
	GroupEnabled(string) bool
	HistoryResult(time.Time, error)
}

type osReader interface {
	VisitOS(context.Context, string, string, time.Time, time.Time, func(osmetrics.Frame) error) error
	OSInfo(context.Context, string, time.Time) (map[string]store.Point, error)
	OSInfoHistory(context.Context, string, string, time.Time, time.Time, *store.HistoryCursor) (store.HistoryPage, error)
}

type osService struct {
	monitor osMonitor
	db      osReader
	slots   chan struct{}
	ctx     context.Context
	cancel  context.CancelFunc
	reads   sync.RWMutex
}

// SetOSMetrics installs the independent OS reader before serving requests.
func (s *Server) SetOSMetrics(m osMonitor, db osReader) {
	ctx, cancel := context.WithCancel(context.Background())
	s.os = &osService{monitor: m, db: db, slots: make(chan struct{}, dynamic.MaxConcurrentHistories), ctx: ctx, cancel: cancel}
}

// StopOSMetrics cancels active reads and waits for storage and response work.
func (s *Server) StopOSMetrics() {
	if s.os != nil {
		s.os.cancel()
		s.os.reads.Lock()
		s.os.reads.Unlock()
	}
}

func (s *Server) osHeaders(w http.ResponseWriter) (string, string, uint64) {
	state, host := "disabled", ""
	var generation uint64
	if s.os != nil && s.os.monitor != nil {
		state, host, generation = s.os.monitor.State()
	}
	w.Header().Set("Yama-OS-Metrics", state)
	w.Header().Del("Yama-OS-Host-ID")
	if host != "" {
		w.Header().Set("Yama-OS-Host-ID", host)
	}
	return state, host, generation
}

type osQuery struct {
	sourceID, hostID     string
	generation           uint64
	from, to             time.Time
	group, field, family string
	series               []string
	cursor               *store.HistoryCursor
}

func parseOS(r *http.Request) (osQuery, bool) {
	params, err := url.ParseQuery(r.URL.RawQuery)
	q := osQuery{sourceID: params.Get("source"), hostID: params.Get("host_id"), field: r.PathValue("name")}
	if err != nil || !source.ValidID(q.sourceID) || !source.ValidID(q.hostID) || !params.Has("to") {
		return q, false
	}
	for key, v := range params {
		if v[0] == "" || key != "series" && len(v) != 1 {
			return q, false
		}
	}
	q.to, err = parseTimeParam(params, "to", time.Time{}, true)
	if err != nil {
		return q, false
	}
	q.to = q.to.UTC()
	if r.Pattern == "/api/v1/os/info" {
		q.group = "host_info"
		return q, len(params) == 3
	}
	q.from, err = parseTimeParam(params, "from", time.Time{}, true)
	if err != nil || !params.Has("from") || q.from.After(q.to) {
		return q, false
	}
	q.from = q.from.UTC()
	if q.field != "" {
		q.group = "host_info"
		if osmetrics.Group(q.field) != q.group || !q.from.Before(q.to) {
			return q, false
		}
		if !params.Has("cursor") {
			return q, len(params) == 4
		}
		raw := params.Get("cursor")
		point, _, ok := strings.Cut(raw, ".")
		q.cursor, err = decodeHistoryCursor(point)
		return q, len(params) == 5 && ok && err == nil && q.cursor != nil && q.cursor.Text == osmetrics.IsText(q.field) &&
			q.cursor.Timestamp.After(q.from) && !q.cursor.Timestamp.After(q.to) && q.encodeCursor(q.cursor) == raw
	}
	if len(params) != 5 {
		return q, false
	}
	if q.family = params.Get("family"); q.family != "" {
		q.group = osmetrics.Group(q.family)
		return q, osmetrics.IsFamily(q.family)
	}
	q.series = params["series"]
	seen := map[string]bool{}
	for _, name := range q.series {
		group := osmetrics.Group(name)
		if group == "" || group == "host_info" || osmetrics.IsFamily(name) || seen[name] || q.group != "" && group != q.group {
			return q, false
		}
		seen[name] = true
		q.group = group
	}
	return q, q.group != ""
}

// Bind the scalar continuation to the exact view, including both UTC
// boundaries. A cursor is a consistency check, never authority to read a host.
func (q osQuery) encodeCursor(c *store.HistoryCursor) string {
	if c == nil {
		return ""
	}
	point := encodeHistoryCursor(c)
	scope := strings.Join([]string{"os-v1", q.sourceID, q.hostID, q.field, q.from.Format(time.RFC3339Nano), q.to.Format(time.RFC3339Nano), point}, "\x00")
	sum := sha256.Sum256([]byte(scope))
	return point + "." + base64.RawURLEncoding.EncodeToString(sum[:])
}

func (s *Server) checkOS(w http.ResponseWriter, q *osQuery, initial bool) bool {
	id := s.store.Source().ID
	w.Header().Set(source.IDHeader, id)
	state, host, generation := s.osHeaders(w)
	if initial {
		q.generation = generation
	}
	switch {
	case id != q.sourceID:
		writeError(w, 409, "OS host or source changed")
	case initial && (state == "disabled" || state == "unsupported"):
		writeError(w, 404, "OS metrics disabled or unsupported")
	case initial && state == "unavailable":
		writeError(w, 503, "OS identity unavailable")
	case host != q.hostID || generation != q.generation:
		writeError(w, 409, "OS host or source changed")
	case !s.os.monitor.GroupEnabled(q.group):
		writeError(w, 404, "OS metric group disabled")
	default:
		return true
	}
	return false
}

func (s *Server) handleOS(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	// HTTP/1 can otherwise block response writes while draining a body.
	// Reject before admission and prevent reuse of this connection.
	hasBody := r.ContentLength != 0 || len(r.TransferEncoding) != 0
	if hasBody && r.ProtoMajor == 1 {
		w.Header().Set("Connection", "close")
		_ = http.NewResponseController(w).SetReadDeadline(start)
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set(source.IDHeader, s.store.Source().ID)
		s.osHeaders(w)
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, 405, "read-only OS metrics")
		return
	}
	q, ok := parseOS(r)
	if !ok || hasBody {
		w.Header().Set(source.IDHeader, s.store.Source().ID)
		s.osHeaders(w)
		writeError(w, 400, "invalid OS metrics parameters")
		return
	}
	if !s.checkOS(w, &q, true) {
		return
	}
	service := s.os
	service.reads.RLock()
	defer service.reads.RUnlock()
	ctx, cancel := context.WithDeadline(r.Context(), start.Add(historyTimeout))
	defer cancel()
	defer context.AfterFunc(service.ctx, cancel)()
	if ctx.Err() != nil || service.ctx.Err() != nil {
		writeError(w, 408, "OS request canceled")
		return
	}
	if q.group != "host_info" || q.field != "" {
		select {
		case service.slots <- struct{}{}:
			defer func() { <-service.slots }()
		default:
			writeError(w, 503, "OS history busy")
			return
		}
	}
	body, err := q.read(ctx, service.db)
	if !s.checkOS(w, &q, false) {
		return
	}
	controller := http.NewResponseController(w)
	switch {
	case ctx.Err() != nil || service.ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled):
		writeError(w, 408, "OS request canceled or timed out")
	case errors.Is(err, store.ErrHistoryCursor):
		writeError(w, 400, "invalid OS history cursor")
	case errors.Is(err, dynamic.ErrRangeLimit):
		writeError(w, 422, "OS history exceeds the response limits")
	case err != nil:
		service.monitor.HistoryResult(start, err)
		writeError(w, 500, "internal error")
	default:
		deadline, _ := ctx.Deadline()
		if err := controller.SetWriteDeadline(deadline); err == nil {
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
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		// Keep the slot and cancellation handler until buffered bytes leave HTTP.
		if _, err := w.Write(body); err == nil && controller.Flush() == nil && ctx.Err() == nil {
			service.monitor.HistoryResult(start, nil)
		}
	}
}

var errOSScalar = errors.New("invalid OS field type")

func validOSScalar(name string, p *store.Point) bool {
	if p == nil {
		return true
	}
	if osmetrics.IsText(name) {
		return p.Type == "text"
	}
	return p.Type == "gauge"
}

func (q osQuery) read(ctx context.Context, db osReader) ([]byte, error) {
	if q.group != "host_info" {
		return q.history(ctx, db)
	}
	if q.field != "" {
		page, err := db.OSInfoHistory(ctx, q.hostID, q.field, q.from, q.to, q.cursor)
		if err != nil {
			return nil, err
		}
		if !validOSScalar(q.field, page.AtStart) || !validOSScalar(q.field, page.AtEnd) {
			return nil, errOSScalar
		}
		for i := range page.Records {
			if !validOSScalar(q.field, &page.Records[i]) {
				return nil, errOSScalar
			}
		}
		return encodeScalarPage(ctx, page, q.encodeCursor(page.Next))
	}
	info, err := db.OSInfo(ctx, q.hostID, q.to)
	if err != nil {
		return nil, err
	}
	b := historyBuffer{body: []byte("{"), limit: dynamic.MaxHistoryBytes}
	separator := ""
	for _, name := range osmetrics.InfoNames {
		if p, ok := info[name]; ok {
			if !validOSScalar(name, &p) {
				return nil, errOSScalar
			}
			if err := b.appendScalar(ctx, separator+strconv.Quote(name)+":", &p); err != nil {
				return nil, err
			}
			separator = ","
		}
	}
	if err := b.append([]byte("}")); err != nil {
		return nil, err
	}
	return b.body, ctx.Err()
}

// Derive Total from the stored shares so older frames need no migration.
// A missing mode is a gap, even when the other six are zero.
func osSeriesValue(frame osmetrics.Frame, name string) (float64, bool) {
	if name != "cpu.total" {
		value, ok := frame.Values[name]
		return value, ok
	}
	var total float64
	for _, mode := range [...]string{"cpu.user", "cpu.nice", "cpu.system", "cpu.iowait", "cpu.irq", "cpu.softirq", "cpu.steal"} {
		value, ok := frame.Values[mode]
		if !ok {
			return 0, false
		}
		total += value
	}
	return total, true
}

func (q osQuery) history(ctx context.Context, db osReader) ([]byte, error) {
	b := historyBuffer{body: []byte("["), limit: dynamic.MaxHistoryBytes}
	samples, values := 0, 0
	keys := make(map[string]bool)
	err := db.VisitOS(ctx, q.hostID, q.group, q.from, q.to, func(frame osmetrics.Frame) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		samples++
		if samples > dynamic.MaxSnapshots {
			return dynamic.ErrRangeLimit
		}
		sample := osmetrics.Sample{Timestamp: frame.Timestamp.UTC(), Values: make(map[string]float64)}
		if q.family != "" {
			for name, value := range frame.Families[q.family] {
				keys[name] = true
				if len(keys) > dynamic.MaxCategories {
					return dynamic.ErrRangeLimit
				}
				if value < 0 {
					return errors.New("invalid OS family value")
				}
				sample.Values[name] = value
			}
		} else {
			for _, name := range q.series {
				if value, ok := osSeriesValue(frame, name); ok {
					sample.Values[name] = value
				}
			}
		}
		values += len(sample.Values)
		if values > dynamic.MaxObservations {
			return dynamic.ErrRangeLimit
		}
		data, err := json.Marshal(sample)
		if err != nil {
			return err
		}
		if samples > 1 {
			if err := b.append([]byte(",")); err != nil {
				return err
			}
		}
		return b.append(data)
	})
	if err != nil {
		return nil, err
	}
	if err := b.append([]byte("]")); err != nil {
		return nil, err
	}
	return b.body, ctx.Err()
}
