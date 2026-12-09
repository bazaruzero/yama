package chart

import (
	"encoding/json"
	"time"
)

type zoomSnapshot struct {
	Version      int          `json:"version"`
	SourceID     string       `json:"sourceId"`
	Panel        string       `json:"panel"`
	From         time.Time    `json:"from"`
	To           time.Time    `json:"to"`
	MaxPoints    int          `json:"maxPoints"`
	StackColumns bool         `json:"stackColumns,omitempty"`
	Series       []zoomSeries `json:"series"`
}

type zoomSeries struct {
	Index    int         `json:"index"`
	Name     string      `json:"name"`
	Color    string      `json:"color"`
	Hidden   bool        `json:"hidden"`
	Complete bool        `json:"complete"`
	Points   []zoomPoint `json:"points,omitzero"`
}

type zoomPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
}

// ZoomSnapshot encodes panel coverage after all visible series have fetched
// successfully for opts. A series is complete across the inclusive request
// bounds when every original in-window point fits the plotting budget.
func ZoomSnapshot(series []Series, opts Options, sourceID string) ([]byte, error) {
	snapshot := zoomSnapshot{
		Version:      2,
		SourceID:     sourceID,
		Panel:        opts.Panel,
		From:         opts.From.UTC(),
		To:           opts.To.UTC(),
		MaxPoints:    maxPlottedPoints,
		StackColumns: opts.StackColumns,
		Series:       make([]zoomSeries, len(series)),
	}
	for i, s := range Clip(series, opts) {
		entry := zoomSeries{Index: i, Name: s.Name, Color: s.colorAt(i), Hidden: s.Hidden}
		if !s.Hidden && len(s.Points) <= maxPlottedPoints {
			points := make([]zoomPoint, len(s.Points))
			for j, p := range s.Points {
				points[j] = zoomPoint{Timestamp: p.Timestamp.UTC(), Value: p.Value}
			}
			entry.Complete = true
			entry.Points = points
		}
		snapshot.Series[i] = entry
	}
	return json.Marshal(snapshot)
}
