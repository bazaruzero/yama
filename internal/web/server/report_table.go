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
	"github.com/bazaruzero/yama/internal/web/config"
)

const maxReportBytes = 64 << 20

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

func (s *Server) captureTable(ctx context.Context, g config.Graph, from, to time.Time, sourceID, hostID string) (*reportTable, error) {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.Agent.EffectiveTimeout())
	defer cancel()
	operation := "history"
	if g.OS {
		// OSInfoHistory already shares admission with other OS histories.
		operation = "os_info_history"
	} else {
		select {
		case s.dynamicSlots <- struct{}{}:
			defer func() { <-s.dynamicSlots }()
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	data := &reportTable{From: from, To: to, Metrics: make(map[string]reportReadings)}
	remaining := maxReportBytes
	for _, name := range g.Metric {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		finish := s.observe(ctx, operation, g.Name, name)
		err := s.captureTableMetric(ctx, data, g, name, sourceID, hostID, &remaining)
		finish(err)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if data.Disabled {
			return data, nil
		}
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}

func (s *Server) captureTableMetric(ctx context.Context, data *reportTable, g config.Graph, name, sourceID, hostID string, remaining *int) error {
	var start, end *reportReading
	rows := reportReadings{}
	seen := make(map[string]bool)
	for cursor := ""; ; {
		if err := ctx.Err(); err != nil {
			return err
		}
		var raw json.RawMessage
		var err error
		switch {
		case g.OS:
			raw, err = s.client.OSInfoHistory(ctx, sourceID, hostID, name, data.From, data.To, cursor)
			// A disabled host_info group must be consistent for the entire
			// table. A later 404 invalidates an earlier successful read.
			if cursor == "" && len(data.Metrics) == 0 && errors.Is(err, agent.HTTPStatusError(http.StatusNotFound)) {
				data.Disabled = true
			}
		case g.Records:
			raw, err = s.client.SourceRecordsHistory(ctx, sourceID, name, data.From, data.To, cursor)
		default:
			raw, err = s.client.SourceHistory(ctx, sourceID, name, data.From, data.To, cursor)
		}
		if err != nil {
			return chartReadError(err)
		}
		*remaining -= len(raw)
		if *remaining < 0 {
			return agent.ErrDynamicRange
		}
		// The client verifies pins, bounds, types, record envelopes and
		// ordering within each page. Verify continuity between pages here.
		var p reportHistoryPage
		if json.Unmarshal(raw, &p) != nil || seen[p.Next] {
			return errReportHistory
		}
		if cursor == "" {
			start, end = p.Start, p.End
		} else if !sameReading(start, p.Start) || !sameReading(end, p.End) || !rows.continuesWith(p.Records) {
			return errReportHistory
		}
		rows = append(rows, p.Records...)
		if p.Next == "" {
			break
		}
		cursor = p.Next
		seen[cursor] = true
	}
	if start != nil {
		rows = append(rows, *start)
	}
	data.Metrics[name] = rows
	return ctx.Err()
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
