package server

import (
	"context"
	"encoding/base64"
	"errors"
	"html/template"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
)

const maxDynamicFilterBytes = 8 << 10

type dynamicFilter struct {
	value   string
	exclude bool
	keys    map[string]struct{}
}

func dynamicFilterKey(panel string) string {
	return "p." + panel + ".dynamic_series"
}

func (f dynamicFilter) visible(key string) bool {
	_, selected := f.keys[key]
	return f.value == "" || selected != f.exclude
}

func readDynamicFilter(q url.Values, rawQuery, panel, family string) dynamicFilter {
	field := dynamicFilterKey(panel)
	values := q[field]
	if len(values) != 1 || len(values[0]) > maxDynamicFilterBytes {
		return dynamicFilter{}
	}
	// url.Values discards malformed pairs. Count even the ones with
	// unparseable values so a duplicate cannot be treated as a selection.
	fields := 0
	for pair := range strings.SplitSeq(rawQuery, "&") {
		key, _, _ := strings.Cut(pair, "=")
		if key, err := url.QueryUnescape(key); err == nil && key == field {
			fields++
		}
	}
	if fields != 1 {
		return dynamicFilter{}
	}

	value := values[0]
	parts := strings.SplitN(value, ".", 3)
	if len(parts) != 3 || (parts[0] != "include" && parts[0] != "exclude") {
		return dynamicFilter{}
	}
	if decoded, ok := decodeDynamicToken(parts[1]); !ok || decoded != family {
		return dynamicFilter{}
	}
	keys := make(map[string]struct{})
	for token := range strings.SplitSeq(parts[2], ",") {
		key, ok := decodeDynamicToken(token)
		if !ok || dynamic.ValidateKey(key) != nil {
			return dynamicFilter{}
		}
		if _, duplicate := keys[key]; duplicate {
			return dynamicFilter{}
		}
		keys[key] = struct{}{}
	}
	return dynamicFilter{value: value, exclude: parts[0] == "exclude", keys: keys}
}

func decodeDynamicToken(token string) (string, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	return string(raw), err == nil && token != "" && utf8.Valid(raw) && base64.RawURLEncoding.EncodeToString(raw) == token
}

// DynamicFamilyAttribute uses the same exact identity as the stacked SVG.
func (p panelView) DynamicFamilyAttribute() template.HTMLAttr {
	return template.HTMLAttr(chart.FamilyDataAttributes(p.Graph.Family))
}

func (s *Server) fetchDynamicPanel(ctx context.Context, cancelSource context.CancelCauseFunc, view panelView, filter dynamicFilter, window chart.Options, sourceID string) panelView {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.Agent.EffectiveTimeout())
	defer cancel()
	view.State = stateDynamicUnavailable
	view.DynamicMessage = "Dynamic history is busy. Try again shortly."
	select {
	case s.dynamicSlots <- struct{}{}:
		// Keep the admission through rendering and coverage encoding.
		defer func() { <-s.dynamicSlots }()
	case <-ctx.Done():
		return view
	}
	if ctx.Err() != nil {
		return view
	}

	family := view.Graph.Family
	snapshots, err := s.client.DynamicHistory(ctx, sourceID, family, window.From, window.To)
	if err != nil {
		var conflict *agent.SourceConflict
		switch {
		case errors.As(err, &conflict):
			cancelSource(conflict)
			view.DynamicMessage = "Data unavailable"
		case errors.Is(err, agent.ErrDynamicRange):
			view.State = stateDynamicNotice
			view.DynamicMessage = "Dynamic history exceeds the range limit. Select a shorter range."
		case errors.Is(err, agent.ErrDynamicBusy):
			view.State = stateDynamicNotice
		case errors.Is(err, agent.ErrDynamicUnsupported):
			view.DynamicMessage = "Dynamic history is unavailable on this agent"
		default:
			view.DynamicMessage = "Data unavailable"
		}
		s.log.Debug("dynamic panel fetch failed", "graph", view.Graph.Name, "family", family, "error", err)
		return view
	}

	view.UpdatedAt = s.now().UTC().Format(time.RFC3339Nano)
	rendered := chart.RenderStacked(family, snapshots, filter.visible, window)
	view.State = stateNoData
	view.DynamicMessage = rendered.Message
	view.Legend = template.HTML(rendered.Legend)
	if rendered.Chart != "" {
		view.State = stateChart
		view.Chart = template.HTML(rendered.Chart)
	} else if filter.value != "" {
		view.ShowAllDynamicSeries = !anySelectedObservation(snapshots, filter)
	}
	if snapshot, err := chart.StackedZoomSnapshot(family, snapshots, window, sourceID); err != nil {
		s.log.Warn("dynamic panel zoom snapshot encoding failed", "graph", view.Graph.Name, "from", window.From, "to", window.To, "error", err)
	} else {
		// StackedZoomSnapshot escapes markup-sensitive bytes during JSON encoding.
		view.DynamicZoomData = template.JS(snapshot)
	}
	return view
}

func anySelectedObservation(snapshots []dynamic.Snapshot, filter dynamicFilter) bool {
	for _, snapshot := range snapshots {
		for _, observation := range snapshot.Observations {
			if filter.visible(observation.Key) {
				return true
			}
		}
	}
	return false
}
