package server

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

// One logical read spans the retries and all accepted pieces of one input.
// A failed peer or a local staging error cannot confirm an agent recovery.
type reportRead struct {
	finish   func(error)
	failure  error
	absent   bool
	accepted bool
	previous *reportReading
	kind     string
}

// A sampled gauge can also be a plotted input. Its opening and type
// requirements are independent of the measured series, even on one route.
type reportInput struct {
	operation, name string
	optional        bool
}

type reportWalk struct {
	server       *Server
	graph        config.Graph
	source, host string
	window       timeRange
	emit         func(timeRange, reportEvidence) error

	reads   map[reportInput]*reportRead
	order   []*reportRead
	options chart.Options
	family  *chart.FamilyCapture
	changes map[string]*chart.GaugeChangeCapture
	meta    reportChart
	osRead  bool
}

func (s *Server) walkReport(ctx context.Context, g config.Graph, window timeRange, sourceID string, os agent.OSState, emit func(timeRange, reportEvidence) error) (meta *reportChart, err error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if g.OS && os.State != "enabled" {
		if os.State != "disabled" && os.State != "unsupported" {
			return nil, errInvalidReport
		}
		return nil, emit(window, reportEvidence{OSState: os.State})
	}
	w := &reportWalk{server: s, graph: g, source: sourceID, host: os.HostID, window: window, emit: emit, reads: make(map[reportInput]*reportRead)}
	defer func() {
		for _, read := range w.order {
			result := read.failure
			if result == nil && err != nil {
				result = context.Canceled
			}
			read.finish(result)
		}
	}()
	if g.Table {
		return nil, w.walkTable(ctx)
	}
	w.options = panelView{Graph: g, from: window.from, to: window.to}.chartOptions()
	if g.Family != "" {
		if g.OS {
			w.meta.keys = make(map[string]bool)
		} else {
			w.family = chart.NewFamilyCapture(g.Family, w.options)
		}
	} else if g.Derived != nil && g.Derived.Lookback > 0 {
		w.changes = make(map[string]*chart.GaugeChangeCapture)
	}
	if err := w.walkChart(ctx); err != nil {
		return nil, err
	}
	if g.Family != "" {
		key := sourceID
		if g.OS {
			key += os.HostID
		} else {
			w.meta.keys = w.family.Keys()
		}
		w.meta.Colors = s.palettes[g.Name].ReportColors(key, w.meta.keys)
	}
	return &w.meta, ctx.Err()
}

func (w *reportWalk) input(ctx context.Context, key reportInput) *reportRead {
	if r := w.reads[key]; r != nil {
		return r
	}
	r := &reportRead{finish: w.server.observe(ctx, key.operation, w.graph.Name, key.name)}
	w.reads[key] = r
	w.order = append(w.order, r)
	return r
}

func (r *reportRead) fail(err error) error {
	r.failure = err
	return err
}

// OS calls have their own admission queue. Release SQL history slots at
// every window, before compression, retries or calls to the writer.
func (w *reportWalk) needsSlot() bool {
	g := w.graph
	return !g.OS && (g.Table || g.Family != "" || g.Derived != nil || g.HasSampledThresholds())
}

func (w *reportWalk) admit(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !w.needsSlot() {
		return nil
	}
	wait, cancel := context.WithTimeout(ctx, w.server.cfg.Agent.EffectiveTimeout())
	defer cancel()
	select {
	case w.server.dynamicSlots <- struct{}{}:
		return nil
	case <-wait.Done():
		return wait.Err()
	}
}

func (w *reportWalk) release() {
	if w.needsSlot() {
		<-w.server.dynamicSlots
	}
}

// This internal signal only comes from an input read. Errors returned by
// the writer, including its own size limit, must never cause a retry.
var errSmallerPiece = errors.New("retry smaller report interval")

// A chart's private, unfiltered evidence has its own allowance. It is
// released before the next chart and never charged to the final HTML.
var errReportScratch = errors.New("temporary chart evidence exceeds the scratch limit")

func (r *reportRead) sizeError(canSplit bool) error {
	if canSplit {
		return errSmallerPiece
	}
	return r.fail(agent.ErrDynamicRange)
}

// A range response from the dynamic API requires its verified error code.
// Other endpoints validate the source and host before returning HTTP 422.
func reportRefusal(err error) bool {
	return errors.Is(err, agent.ErrDynamicRange) || errors.Is(err, agent.HTTPStatusError(http.StatusUnprocessableEntity))
}

func (w *reportWalk) walkChart(ctx context.Context) (err error) {
	g := w.graph
	// An eligibility decision can depend on a later label. Likewise a
	// failed optional history discards that whole input, even its early
	// pages. Keep such pieces private until the last read has succeeded.
	deferred := g.HasSampledThresholds() || g.StatusMetric != "" || g.OmittedMetric != "" ||
		w.family != nil && !g.SumMembers && (g.Rank != nil && g.Rank.Contains != "" || g.ResetFamily != "" || g.Derived != nil && g.Derived.Denominator != "")
	type stagedChart struct {
		window timeRange
		id     int
	}
	var staged []stagedChart
	scratch := reportBlocks{spool: newReportSpool(w.server.cfg.Export.EffectiveMaxSize())}
	defer func() {
		if closeErr := scratch.spool.Close(); err == nil {
			err = closeErr
		}
	}()
	store := func(piece timeRange, d *reportChart) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !deferred || piece == w.window {
			return w.publishChart(ctx, piece, d)
		}
		id, err := scratch.add(reportEvidence{Chart: d})
		if errors.Is(err, errReportSize) {
			return errReportScratch
		}
		if err != nil {
			return err
		}
		staged = append(staged, stagedChart{piece, id})
		return nil
	}
	input := timeRange{from: w.options.InputFrom(), to: w.window.to}
	if err := w.chartWindows(ctx, input, store); err != nil {
		return err
	}
	for _, block := range staged {
		if err := ctx.Err(); err != nil {
			return err
		}
		compressed, err := io.ReadAll(scratch.section(block.id))
		if err != nil {
			return errReportStorage
		}
		e, err := decodeReportBlock(compressed)
		if err != nil || e.Chart == nil {
			return errReportStorage
		}
		if err := w.publishChart(ctx, block.window, e.Chart); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func (w *reportWalk) chartWindows(ctx context.Context, piece timeRange, store func(timeRange, *reportChart) error) error {
	d, err := w.readChart(ctx, piece)
	if errors.Is(err, errSmallerPiece) {
		mid := piece.from.Add(piece.to.Sub(piece.from) / 2)
		if err := w.chartWindows(ctx, timeRange{from: piece.from, to: mid}, store); err != nil {
			return err
		}
		return w.chartWindows(ctx, timeRange{from: mid.Add(time.Nanosecond), to: piece.to}, store)
	}
	if err != nil {
		return err
	}
	if piece.to.Before(w.window.from) {
		// Feed the lead-in to the lookback queues, never to the file.
		if w.family != nil {
			return w.family.Prepare(ctx, d.Family)
		}
		return ctx.Err()
	}
	if piece.from.Before(w.window.from) {
		piece.from = w.window.from
	}
	return store(piece, d)
}

func (w *reportWalk) publishChart(ctx context.Context, piece timeRange, d *reportChart) error {
	if w.family != nil {
		if err := w.family.Prepare(ctx, d.Family); err != nil {
			return err
		}
	}
	for key, read := range w.reads {
		if !read.absent {
			continue
		}
		switch key.name {
		case w.graph.OmittedMetric:
			d.Omissions = nil
		case w.graph.StatusMetric:
			d.Status = nil
		default:
			d.Gauges[key.name] = nil
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return w.emit(piece, reportEvidence{Chart: d})
}
