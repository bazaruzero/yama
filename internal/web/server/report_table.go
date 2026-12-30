package server

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/bazaruzero/yama/internal/records"
	"github.com/bazaruzero/yama/internal/web/agent"
)

var errReportHistory = errors.New("invalid table history")

// Keep each metric in the agent's newest-write-first order, followed by
// the opening state when present. It can predate From by any amount.
type reportTable struct {
	From, To time.Time
	Metrics  map[string]reportReadings
	Disabled bool `json:",omitempty"`
}

type reportReadings []reportReading

// Match the drawer's JSON names while retaining the verified scalar types.
type reportReading struct {
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	Value     any       `json:"value"`
}

type reportHistoryPage struct {
	Start   *reportReading `json:"at_start"`
	End     *reportReading `json:"at_end"`
	Records reportReadings `json:"records"`
	Next    string         `json:"next"`
}

func (w *reportWalk) walkTable(ctx context.Context) error {
	for _, name := range w.graph.Metric {
		if err := w.tableWindows(ctx, name, w.window); err != nil {
			return err
		}
		if w.meta.Disabled {
			break
		}
	}
	return ctx.Err()
}

// Walk the later half first, like the agent cursor. Its opening must be
// exactly the closing value of the earlier half. A tied pair stays in that
// earlier half and only the original opening is emitted separately.
func (w *reportWalk) tableWindows(ctx context.Context, name string, bounds timeRange) error {
	if err := w.admit(ctx); err != nil {
		return err
	}
	history, err := w.pages(ctx, name, bounds, false)
	w.release()
	if errors.Is(err, errSmallerPiece) {
		mid := bounds.from.Add(bounds.to.Sub(bounds.from) / 2)
		if err := w.tableWindows(ctx, name, timeRange{from: mid, to: bounds.to}); err != nil {
			return err
		}
		return w.tableWindows(ctx, name, timeRange{from: bounds.from, to: mid})
	}
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	data := &reportTable{From: w.window.from, To: w.window.to, Disabled: w.meta.Disabled}
	if !data.Disabled {
		history.read.previous = history.Start
		history.read.accepted = true
		if bounds.from.Equal(w.window.from) {
			history.read.previous = nil // No older piece for this metric.
			if history.Start != nil {
				history.Records = append(history.Records, *history.Start)
			}
		} else {
			bounds.from = bounds.from.Add(time.Nanosecond)
		}
		data.Metrics = map[string]reportReadings{name: history.Records}
	}
	return w.emit(bounds, reportEvidence{Table: data})
}

// Keep attempts small enough to abandon on any late refusal. A single
// valid page of large records may exceed the normal target on its own.
const (
	reportPiecePages     = 32
	reportPiecePageBytes = 1 << 20
)

type reportPages struct {
	reportHistoryPage
	read *reportRead
	kind string
}

func (w *reportWalk) pages(ctx context.Context, name string, bounds timeRange, optional bool) (*reportPages, error) {
	g := w.graph
	op := "history"
	if g.OS {
		op = "os_info_history"
	}
	r := w.input(ctx, reportInput{operation: op, name: name, optional: optional})
	batch := &reportPages{read: r, kind: r.kind}
	if r.absent {
		return batch, nil
	}
	batch.Records = reportReadings{}
	seen := make(map[string]bool)
	total := 0
	for cursor := ""; ; {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		from, to := bounds.from, bounds.to
		call, cancel := context.WithTimeout(ctx, w.server.cfg.Agent.EffectiveTimeout())
		var raw json.RawMessage
		var err error
		switch {
		case g.OS:
			raw, err = w.server.client.OSInfoHistory(call, w.source, w.host, name, from, to, cursor)
			if !w.osRead && errors.Is(err, agent.HTTPStatusError(http.StatusNotFound)) {
				w.meta.Disabled = true
				r.failure = err
				cancel()
				return batch, nil
			}
			w.osRead = true
		case g.Records:
			raw, err = w.server.client.SourceRecordsHistory(call, w.source, name, from, to, cursor)
		case g.Table:
			raw, err = w.server.client.SourceHistory(call, w.source, name, from, to, cursor)
		default:
			raw, err = w.server.client.ReportChartPage(call, w.source, name, from, to, cursor, optional && name == g.OmittedMetric)
		}
		cancel()
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if reportRefusal(err) {
			return nil, r.sizeError(to.Sub(from) > time.Nanosecond)
		}
		if errors.Is(err, agent.ErrResponseLimit) {
			return nil, r.fail(agent.ErrDynamicRange)
		}
		if err != nil {
			return nil, r.fail(err)
		}

		// The client has already verified source, host, range, scalar
		// types and per-page order, including any records envelopes.
		var p reportHistoryPage
		if json.Unmarshal(raw, &p) != nil || seen[p.Next] {
			return nil, r.fail(errReportHistory)
		}
		if cursor == "" {
			batch.Start, batch.End = p.Start, p.End
			boundary := p.Start
			if g.Table {
				boundary = p.End
			}
			if r.accepted && !sameReading(r.previous, boundary) {
				return nil, r.fail(errReportHistory)
			}
			if optional && to.Equal(w.window.from) {
				// A singleton first piece has to query (Start-1ns,Start].
				// Only its closing state is effective at the original Start.
				p.Start, batch.Start, p.Records = p.End, p.End, nil
			}
		} else if !sameReading(batch.Start, p.Start) || !sameReading(batch.End, p.End) || !batch.Records.continuesWith(p.Records) {
			return nil, r.fail(errReportHistory)
		}
		if !g.Table && !batch.validTypes(w, name, &p, optional) {
			return nil, r.fail(agent.ErrNumericType)
		}
		batch.Records = append(batch.Records, p.Records...)
		if p.Next == "" {
			return batch, nil
		}
		seen[p.Next] = true
		total += len(raw)
		if len(seen) >= reportPiecePages || total >= reportPiecePageBytes {
			return nil, r.sizeError(to.Sub(from) > time.Nanosecond)
		}
		cursor = p.Next
	}
}

func (h *reportPages) validTypes(w *reportWalk, name string, p *reportHistoryPage, optional bool) bool {
	if optional {
		h.kind = "gauge"
		if name == w.graph.StatusMetric {
			h.kind = "text"
		}
	} else if h.kind == "" {
		h.kind = w.graph.InputType()
	}
	accept := func(point *reportReading) bool {
		if point == nil || !optional && point.Timestamp.Before(w.options.InputFrom()) {
			return true
		}
		if h.kind == "" && point.Type != "text" {
			h.kind = point.Type
		}
		return point.Type == h.kind
	}
	if !accept(p.Start) || !accept(p.End) {
		return false
	}
	for i := range p.Records {
		if !accept(&p.Records[i]) {
			return false
		}
	}
	return true
}

func sameReading(a, b *reportReading) bool {
	return a == b || a != nil && b != nil && *a == *b
}

func (rows reportReadings) continuesWith(next reportReadings) bool {
	n := len(rows)
	if n == 0 || len(next) == 0 {
		return false
	}
	last, first := rows[n-1], next[0]
	if !first.Timestamp.Equal(last.Timestamp) {
		return first.Timestamp.Before(last.Timestamp)
	}
	// The one legal split tie is a numeric/text pair. Neither page
	// may contain another write at that same instant.
	return (last.Type == "text") != (first.Type == "text") &&
		(n == 1 || !rows[n-2].Timestamp.Equal(last.Timestamp)) &&
		(len(next) == 1 || !next[1].Timestamp.Equal(last.Timestamp))
}

func (rows reportReadings) cutoff(at time.Time) (int, *reportReading) {
	i := sort.Search(len(rows), func(i int) bool { return !rows[i].Timestamp.After(at) })
	if i == len(rows) {
		return i, nil
	}
	return i, &rows[i]
}

func (data *reportTable) contains(from, to time.Time) bool {
	return from.Before(to) && !from.Before(data.From) && !to.After(data.To)
}

func (s *Server) replayTable(data *reportTable, view panelView) panelView {
	if data.Disabled {
		view.State, view.Message = stateDynamicUnavailable, "OS metric group disabled."
		return view
	}
	if !data.contains(view.from, view.to) {
		view.State = stateError
		return view
	}
	g := view.Graph
	if g.OS {
		info := make(map[string]*agent.Scalar, len(g.Metric))
		for _, name := range g.Metric {
			_, point := data.Metrics[name].cutoff(view.to)
			info[name] = (*agent.Scalar)(point)
		}
		return s.renderOSInfo(view, info)
	}
	rows := make([]tableRow, len(g.Metric))
	for i, name := range g.Metric {
		row := &rows[i]
		row.Name, row.Label = name, cmp.Or(g.MetricLabels[name], name)
		_, point := data.Metrics[name].cutoff(view.to)
		if point == nil {
			continue
		}
		row.Timestamp = point.Timestamp.UTC().Format(time.RFC3339Nano)
		if g.Records {
			text, _ := point.Value.(string)
			snapshot, err := records.Decode(text)
			if err != nil {
				view.State = stateError
				return view
			}
			row.Records = snapshot
		} else {
			row.Reading = (*agent.Scalar)(point)
		}
	}
	return s.renderTable(view, rows)
}

func (data *reportTable) history(metric string, from, to time.Time, page int) ([]byte, error) {
	const size = 25
	rows, ok := data.Metrics[metric]
	if !ok || !data.contains(from, to) || page < 0 {
		return nil, errReportHistory
	}
	first, end := rows.cutoff(to)
	stop, start := rows.cutoff(from)
	// [first, stop) includes all writes at to and none at from. Check
	// the requested page before multiplication to avoid integer overflow.
	if page > 0 && page >= (stop-first+size-1)/size {
		return nil, errReportHistory
	}
	first += page * size
	limit := min(first+size, stop)
	p := reportHistoryPage{Start: start, End: end, Records: rows[first:limit]}
	if limit < stop {
		p.Next = strconv.Itoa(page + 1)
	}
	return json.Marshal(p)
}
