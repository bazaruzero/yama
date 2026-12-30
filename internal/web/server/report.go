package server

import (
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

const (
	maxReportRequest = 64 << 10
	reportWriteIdle  = time.Minute
)

type reportRequest struct {
	From, To, Source, Query string
	CompareFrom, CompareTo  string
	HostID                  string
	Open, Legends           []string
}

// Match the editor's exact field types. Decoding straight into the struct
// would silently accept repeated selectors and null values.
func (req *reportRequest) decode(raw []byte) bool {
	if !utf8.Valid(raw) || !json.Valid(raw) {
		return false
	}
	fields := map[string]any{
		"from": &req.From, "to": &req.To, "source": &req.Source, "host_id": &req.HostID,
		"compare_from": &req.CompareFrom, "compare_to": &req.CompareTo,
		"query": &req.Query, "open": &req.Open, "legends": &req.Legends,
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	if token, _ := d.Token(); token != json.Delim('{') {
		return false
	}
	for d.More() {
		key, _ := d.Token()
		name := key.(string)
		token, _ := d.Token()
		switch dst := fields[name].(type) {
		case *string:
			value, ok := token.(string)
			if !ok {
				return false
			}
			*dst = value
		case *[]string:
			if token != json.Delim('[') {
				return false
			}
			for d.More() {
				item, _ := d.Token()
				value, ok := item.(string)
				if !ok {
					return false
				}
				*dst = append(*dst, value)
			}
			_, _ = d.Token() // Closing bracket of the validated array.
		default:
			return false
		}
		delete(fields, name)
	}
	// Even an explicitly empty pair must not fall back to a single period.
	_, noStart := fields["compare_from"]
	_, noEnd := fields["compare_to"]
	return noStart && noEnd || req.CompareFrom != "" && req.CompareTo != ""
}

func (req reportRequest) periods() (timeRange, *timeRange, bool) {
	a, ok := reportRange(req.From, req.To)
	if !ok || req.CompareFrom == "" {
		return a, nil, ok
	}
	b, ok := reportRange(req.CompareFrom, req.CompareTo)
	if !ok {
		return timeRange{}, nil, false
	}
	duration := min(a.to.Sub(a.from), b.to.Sub(b.from))
	a.to, b.to = a.from.Add(duration), b.from.Add(duration)
	return a, &b, true
}

// ReportFilePrefix keeps the browser and direct attachment names in sync.
func (v dashboardView) ReportFilePrefix() string {
	return reportFilePrefix(v.AgentID, false)
}

// ReportComparisonFilePrefix makes room for the second pair of timestamps.
func (v dashboardView) ReportComparisonFilePrefix() string {
	return reportFilePrefix(v.AgentID, true)
}

func reportFilePrefix(id string, compare bool) string {
	// Configured IDs contain only ASCII letters, digits, dots, "_" and "-".
	// Four local stamps with UTC±HHMMSS need up to 92 bytes. With the
	// separators and .html, 128 leaves 18 bytes for a download suffix.
	limit := 180
	if compare {
		limit = 128
	}
	id = cmp.Or(id, "default")
	return "yama-" + id[:min(len(id), limit)] + "-"
}

func reportStamps(window timeRange) string {
	const stamp = "02012006T1504UTC"
	return window.from.Format(stamp) + "-" + window.to.Format(stamp)
}

// A canceled context alone cannot wake a blocked socket. Wait for an
// already-running callback before clearing its deadline or returning the
// response writer to net/http.
func interruptReportIO(ctx context.Context, expire func()) func() {
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(done)
		expire()
	})
	return func() {
		if !stop() {
			<-done
		}
	}
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	controller := http.NewResponseController(w)
	_ = controller.SetWriteDeadline(time.Now().Add(reportWriteIdle))
	// A rejected or incomplete request may still have an unread body.
	// Do not leave net/http waiting for those bytes during shutdown.
	bodyComplete := false
	defer func() {
		if !bodyComplete {
			_ = controller.SetReadDeadline(time.Now())
		}
	}()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if media != "application/json" || r.URL.RawQuery != "" {
		http.Error(w, "Use the dashboard export editor.", http.StatusBadRequest)
		return
	}
	select {
	case s.reportSlots <- struct{}{}:
		defer func() { <-s.reportSlots }()
	default:
		http.Error(w, "Report generation is busy. Try again shortly.", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), s.cfg.Export.EffectiveTimeout())
	defer cancel()
	// Bound an incomplete POST too. The existing dashboard has no global
	// request body deadline and other handlers must retain their behavior.
	deadline, _ := ctx.Deadline()
	if short := time.Now().Add(10 * time.Second); short.Before(deadline) {
		deadline = short
	}
	_ = controller.SetReadDeadline(deadline)
	stopRead := interruptReportIO(ctx, func() { _ = controller.SetReadDeadline(time.Now()) })
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxReportRequest))
	stopRead()
	if err == nil {
		bodyComplete = true
		_ = controller.SetReadDeadline(time.Time{})
	}
	if ctx.Err() != nil {
		reportError(w, ctx.Err())
		return
	}
	if _, large := errors.AsType[*http.MaxBytesError](err); large {
		http.Error(w, "Export settings are too large. Reduce the selected series and try again.", http.StatusRequestEntityTooLarge)
		return
	}
	var req reportRequest
	if err != nil || !req.decode(raw) || !source.ValidID(req.Source) ||
		req.HostID != "" && (!s.hasOS || !source.ValidID(req.HostID)) {
		http.Error(w, "Invalid export settings. Reload the dashboard and try again.", http.StatusBadRequest)
		return
	}
	window, compare, ok := req.periods()
	if !ok {
		http.Error(w, "Choose a valid export period with Start before End.", http.StatusBadRequest)
		return
	}
	// Keep temporary data private and the shared slot occupied through
	// the last write. Only the preparation deadline ends before delivery.
	blocks := &reportBlocks{spool: newReportSpool(s.cfg.Export.EffectiveMaxSize())}
	defer blocks.spool.Close()
	_ = controller.SetWriteDeadline(time.Time{})
	document, err := s.buildReport(ctx, req, window, compare, blocks)
	if ctx.Err() != nil {
		err = ctx.Err()
	} else if errors.Is(err, context.DeadlineExceeded) {
		err = errReportAgentTimeout
	}
	cancel()
	_ = controller.SetWriteDeadline(time.Now().Add(reportWriteIdle))
	if err != nil {
		reportError(w, err)
		return
	}
	filename := reportFilePrefix(s.id, compare != nil) + reportStamps(window)
	if compare != nil {
		filename += "-vs-" + reportStamps(*compare)
	}
	filename += ".html"
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Length", strconv.FormatInt(document.size, 10))
	// A compressing proxy may replace Content-Length with a wire size.
	w.Header().Set("Yama-Report-Bytes", strconv.FormatInt(document.size, 10))
	// Never append an error message to an attachment. A short transfer
	// fails the advertised length check in the dashboard.
	_ = document.send(r.Context(), w)
}

var errReportAgentTimeout = errors.New("agent request timed out during export")

func reportError(w http.ResponseWriter, err error) {
	_, sourceChanged := errors.AsType[*agent.SourceConflict](err)
	_, hostChanged := errors.AsType[*agent.HostConflict](err)
	switch {
	case sourceChanged || hostChanged || errors.Is(err, agent.ErrSourceMismatch):
		http.Error(w, "The metrics source or OS host changed. Reload the dashboard before exporting.", http.StatusConflict)
	case errors.Is(err, errReportSize):
		http.Error(w, "The HTML file exceeds export.max_size. Increase the limit or select a shorter period.", http.StatusRequestEntityTooLarge)
	case errors.Is(err, errReportScratch):
		http.Error(w, "Temporary chart data exceeds export.max_size. Increase the limit or select a shorter period.", http.StatusRequestEntityTooLarge)
	case errors.Is(err, errReportStorage):
		http.Error(w, "Could not prepare the report in temporary storage. Check free space and permissions on the dashboard server.", http.StatusInsufficientStorage)
	case errors.Is(err, agent.ErrDynamicRange):
		http.Error(w, "A single history input is too large to split. Check the source readings or select a shorter period.", http.StatusRequestEntityTooLarge)
	case errors.Is(err, context.Canceled):
		http.Error(w, "Export canceled.", http.StatusRequestTimeout)
	case errors.Is(err, context.DeadlineExceeded):
		http.Error(w, "Report preparation exceeded export.timeout. Increase the timeout or select a shorter period.", http.StatusGatewayTimeout)
	case errors.Is(err, errReportAgentTimeout):
		http.Error(w, "An agent request timed out. Check the agent and its configured timeout.", http.StatusGatewayTimeout)
	case errors.Is(err, agent.ErrDynamicBusy) || errors.Is(err, agent.ErrOSQueue):
		http.Error(w, "History is busy. Try again shortly.", http.StatusServiceUnavailable)
	case errors.Is(err, errReportAssets):
		http.Error(w, "The offline reader is unavailable. Rebuild the dashboard with make build.", http.StatusServiceUnavailable)
	default:
		http.Error(w, "Could not collect a complete report. Check agent availability and history support.", http.StatusBadGateway)
	}
}

// Bound the HTML shell during template execution.
type reportWriter struct {
	ctx       context.Context
	dst       io.Writer
	remaining int64
}

func (b *reportWriter) Write(p []byte) (int, error) {
	if err := b.ctx.Err(); err != nil {
		return 0, err
	}
	if int64(len(p)) > b.remaining {
		return 0, errReportSize
	}
	b.remaining -= int64(len(p))
	return b.dst.Write(p)
}

func (s *Server) indexPanel(ctx context.Context, blocks *reportBlocks, g config.Graph, window timeRange, sourceID string, os agent.OSState) (reportEvidence, error) {
	index := &reportIndex{}
	metadata, err := s.walkReport(ctx, g, window, sourceID, os, func(piece timeRange, e reportEvidence) error {
		return blocks.stage(index, piece, e)
	})
	if err != nil {
		return reportEvidence{}, err
	}
	if index.OSState != "" {
		return reportEvidence{OSState: index.OSState}, nil
	}
	data := reportEvidence{Chart: metadata, Index: index}
	if g.Table {
		data.Table = &reportTable{From: window.from, To: window.to, Disabled: index.Disabled}
	}
	return data, nil
}

// The offline palette is seeded once, when A is drawn. Save one snapshot
// covering eligible keys in either history, including keys unique to B.
func (s *Server) pairPreferences(g config.Graph, a, b *reportChart, sourceID, hostID string) {
	if g.Family == "" || a == nil || b == nil {
		return
	}
	if a.keys == nil {
		a.keys = make(map[string]bool)
	}
	for key, eligible := range b.keys {
		if eligible {
			a.keys[key] = true
		}
	}
	if g.OS {
		sourceID += hostID
	}
	a.Colors = s.palettes[g.Name].ReportColors(sourceID, a.keys)
	b.Colors = nil
}

func (s *Server) buildReport(ctx context.Context, req reportRequest, window timeRange, compare *timeRange, blocks *reportBlocks) (*preparedReport, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	finish := s.observe(ctx, "source", "", "")
	desc, os, err := s.fetchSource(ctx)
	// The preparation deadline cancels discovery locally. Only the
	// agent's own timeout should open a source incident.
	if ctx.Err() != nil {
		finish(context.Canceled)
		return nil, ctx.Err()
	}
	finish(err)
	if err != nil {
		return nil, err
	}
	if desc.ID != req.Source {
		return nil, &agent.SourceConflict{CurrentID: desc.ID}
	}
	if s.hasOS {
		if os.HostID != req.HostID {
			return nil, &agent.HostConflict{Current: os}
		}
		if os.State == "unavailable" {
			return nil, errInvalidReport
		}
	}

	panels := make([]reportPanel, len(s.graphs))
	q, _ := url.ParseQuery(strings.TrimPrefix(req.Query, "?"))
	selected := url.Values{}
	views := make([]panelView, len(s.graphs))
	state := reportState{From: window.from, To: window.to, Open: []string{}, Legends: []string{}}
	if compare != nil {
		state.Compare = &reportPeriod{From: compare.from, To: compare.to}
	}
	for i, g := range s.graphs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		a, err := s.indexPanel(ctx, blocks, g, window, desc.ID, os)
		if err != nil {
			return nil, err
		}
		p := reportPanel{Graph: g, reportEvidence: a}
		if compare != nil {
			b, err := s.indexPanel(ctx, blocks, g, *compare, desc.ID, os)
			if err != nil {
				return nil, err
			}
			s.pairPreferences(g, a.Chart, b.Chart, desc.ID, os.HostID)
			p.Compare = &b
		}
		reportPreferences(selected, q, req.Query, g, p.Chart)
		if !g.Table && slices.Contains(req.Legends, g.Name) {
			state.Legends = append(state.Legends, g.Name)
		}
		view := panelMetadata(g, selected, selected.Encode(), window, nil)
		view.Offline, view.Index = true, i
		views[i] = view
		if p.Chart != nil {
			p.Chart.keys = nil
		}
		if p.Compare != nil && p.Compare.Chart != nil {
			p.Compare.Chart.keys = nil
		}
		panels[i] = p
	}
	ungrouped, groups := groupPanels(views, s.categories)
	for _, group := range groups {
		if slices.Contains(req.Open, group.Name) {
			state.Open = append(state.Open, group.Name)
		}
	}
	state.Query, state.GeneratedAt = selected.Encode(), s.now().UTC()
	manifest := reportManifest{Version: reportVersion, State: state, Panels: panels, Count: len(blocks.parts)}
	raw, err := json.Marshal(manifest)
	if err != nil {
		return nil, err
	}
	compressed, err := compressReport(raw)
	if err != nil {
		return nil, err
	}
	return s.reportHTML(ctx, metricsEndpoint(desc), ungrouped, groups, state, compressed, blocks)
}

// Rebuild preferences from configured graph names and verified identities.
// Never save a URL, a source selector, a range override or a stale key.
func reportPreferences(out, q url.Values, raw string, g config.Graph, data *reportChart) {
	if g.Table {
		return
	}
	prefix := "p." + g.Name + "."
	if compactMode(q, g.Name) {
		out.Set(prefix+"compact", "1")
	}
	if g.Family == "" {
		field := prefix + "series"
		if q.Has(field) && len(g.Metric) > 1 {
			for i, visible := range visibleSeries(q, g.Name, g.Metric) {
				if visible {
					out.Add(field, g.Metric[i])
				}
			}
		}
		return
	}
	filter := readDynamicFilter(q, strings.TrimPrefix(raw, "?"), g.Name, g.Family)
	if filter.value == "" || data == nil || len(data.keys) == 0 {
		return
	}
	parts := strings.SplitN(filter.value, ".", 3)
	var tokens []string
	for token := range strings.SplitSeq(parts[2], ",") {
		if key, _ := decodeDynamicToken(token); data.keys[key] {
			tokens = append(tokens, token)
		}
	}
	if len(tokens) == 0 {
		if filter.exclude {
			return
		}
		// An include filter with no remaining match still hides all series.
		// Substitute a local absent key so the original name stays private.
		for i := 0; ; i++ {
			key := strconv.Itoa(i)
			if !data.keys[key] {
				tokens = []string{base64.RawURLEncoding.EncodeToString([]byte(key))}
				break
			}
		}
	}
	out.Set(dynamicFilterKey(g.Name), parts[0]+"."+parts[1]+"."+strings.Join(tokens, ","))
}
