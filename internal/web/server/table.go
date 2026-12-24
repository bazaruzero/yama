package server

import (
	"cmp"
	"context"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/records"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
)

type tableWindow struct {
	From, To string
	Rows     []tableRow
}

type tableRow struct {
	Name, Label, Timestamp string
	Reading                *agent.Scalar
	Records                *records.Snapshot
	Unavailable            bool
}

// CellHTML escapes the entire value as cell text before inserting the
// fixed character reference. HTML parsers normalize raw CR and CRLF to LF.
func (r tableRow) CellHTML(value any) template.HTML {
	escaped := template.HTMLEscaper(value)
	return template.HTML(strings.ReplaceAll(escaped, "\r", "&#13;"))
}

// Each row keeps its configured position and shares the panel cutoff. Only
// a verified conflict invalidates successful reads from other rows.
func (s *Server) fetchTable(ctx context.Context, cancel context.CancelCauseFunc, view panelView, sourceID string) panelView {
	g := view.Graph
	rows := make([]tableRow, len(g.Metric))
	var wg sync.WaitGroup
	for i, name := range g.Metric {
		wg.Go(func() {
			row := &rows[i]
			row.Name, row.Label = name, cmp.Or(g.MetricLabels[name], name)
			finish := s.observe(ctx, "latest", g.Name, name)
			var err error
			var at time.Time
			if g.Records {
				row.Records, at, err = s.client.SourceRecordsLatest(ctx, sourceID, name, view.to)
			} else {
				row.Reading, err = s.client.SourceLatest(ctx, sourceID, name, view.to)
				if row.Reading != nil {
					at = row.Reading.Timestamp
				}
			}
			finish(err)
			if conflict, ok := errors.AsType[*agent.SourceConflict](err); ok {
				cancel(conflict)
			}
			row.Unavailable = err != nil
			if row.Reading != nil || row.Records != nil {
				row.Timestamp = at.UTC().Format(time.RFC3339Nano)
			}
		})
	}
	wg.Wait()
	if ctx.Err() != nil {
		return view
	}
	return s.renderTable(view, rows)
}

func (s *Server) renderTable(view panelView, rows []tableRow) panelView {
	view.Table = &tableWindow{
		From: view.from.UTC().Format(time.RFC3339Nano),
		To:   view.to.UTC().Format(time.RFC3339Nano),
		Rows: rows,
	}
	for _, row := range rows {
		if row.Unavailable {
			return view
		}
	}
	view.State = stateTable
	view.UpdatedAt = s.now().UTC().Format(time.RFC3339Nano)
	return view
}

// The drawer sends the exact UTC bounds emitted in its table fragment.
// Reject duplicate, extra and malformed selectors before any agent call.
func tableQuery(q url.Values) (timeRange, bool) {
	for field, values := range q {
		if len(values) != 1 || values[0] == "" || !utf8.ValidString(values[0]) {
			return timeRange{}, false
		}
		switch field {
		case "panel", "metric", "source", "host_id", "from", "to", "cursor":
		default:
			return timeRange{}, false
		}
	}
	window, ok := readRange(q, "")
	return window, ok && q.Has("panel") && q.Has("metric") && source.ValidID(q.Get("source")) &&
		window.from.Format(time.RFC3339Nano) == q.Get("from") && window.to.Format(time.RFC3339Nano) == q.Get("to")
}

func (s *Server) handleTableHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	q, err := url.ParseQuery(r.URL.RawQuery)
	window, valid := tableQuery(q)
	if err != nil || !valid {
		http.Error(w, "invalid history request", http.StatusBadRequest)
		return
	}
	g, ok := s.findGraph(q.Get("panel"))
	name, id := q.Get("metric"), q.Get("source")
	if !ok || !g.Table || !slices.Contains(g.Metric, name) {
		http.Error(w, "unknown table or metric", http.StatusNotFound)
		return
	}
	hostID := q.Get("host_id")
	if g.OS != q.Has("host_id") || g.OS && !source.ValidID(hostID) {
		http.Error(w, "invalid host selection", http.StatusBadRequest)
		return
	}
	operation := "history"
	if g.OS {
		operation = "os_info_history"
	}
	finish := s.observe(r.Context(), operation, g.Name, name)
	var page []byte
	if g.OS {
		page, err = s.client.OSInfoHistory(r.Context(), id, hostID, name, window.from, window.to, q.Get("cursor"))
	} else if g.Records {
		page, err = s.client.SourceRecordsHistory(r.Context(), id, name, window.from, window.to, q.Get("cursor"))
	} else {
		page, err = s.client.SourceHistory(r.Context(), id, name, window.from, window.to, q.Get("cursor"))
	}
	finish(err)
	if conflict, ok := errors.AsType[*agent.SourceConflict](err); ok {
		writeSourceConflict(w, conflict.CurrentID)
		return
	}
	if conflict, ok := errors.AsType[*agent.HostConflict](err); ok {
		writeHostConflict(w, id, conflict)
		return
	}
	if g.OS {
		setHostHeaders(w, agent.OSState{State: "enabled", HostID: hostID})
		if errors.Is(err, agent.HTTPStatusError(http.StatusNotFound)) {
			w.Header().Set(source.IDHeader, id)
			http.Error(w, "OS host information disabled", http.StatusNotFound)
			return
		}
	}
	if err != nil {
		switch {
		case errors.Is(err, agent.HTTPStatusError(http.StatusNotFound)):
			http.Error(w, "metric history is not supported by this agent", http.StatusNotImplemented)
		case errors.Is(err, agent.HTTPStatusError(http.StatusUnprocessableEntity)):
			w.Header().Set(source.IDHeader, id)
			http.Error(w, "metric history exceeds the response limit", http.StatusUnprocessableEntity)
		default:
			http.Error(w, "metric history unavailable", http.StatusBadGateway)
		}
		return
	}
	w.Header().Set(source.IDHeader, id)
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(page); err != nil && r.Context().Err() == nil {
		s.log.Error("response_failed", "component", "http", "operation", "history")
	}
}
