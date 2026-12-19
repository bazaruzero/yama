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
	MaxValues    int          `json:"maxValues"`
	StackColumns bool         `json:"stackColumns,omitempty"`
	StackedArea  bool         `json:"stackedArea"`
	Rate         bool         `json:"rate,omitempty"`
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
// successfully for opts. Reusable coverage includes all visible originals
// across the inclusive bounds, within both panel drawing limits.
func ZoomSnapshot(series []Series, opts Options, sourceID string) ([]byte, error) {
	series = Clip(series, opts)
	times, values := 0, 0
	visitNamedFrames(series, func(_ time.Time, readings []plotReading[int]) bool {
		times++
		values += len(readings)
		return times <= maxPlotTimes && values <= maxPlotValues
	})
	if times > maxPlotTimes || values > maxPlotValues {
		return nil, nil
	}
	snapshot := zoomSnapshot{
		Version:      2,
		SourceID:     sourceID,
		Panel:        opts.Panel,
		From:         opts.From.UTC(),
		To:           opts.To.UTC(),
		MaxPoints:    maxPlotTimes,
		MaxValues:    maxPlotValues,
		StackColumns: opts.StackColumns,
		StackedArea:  opts.StackedArea,
		Rate:         opts.Rate,
		Series:       make([]zoomSeries, len(series)),
	}
	for i, s := range series {
		entry := zoomSeries{Index: i, Name: s.Name, Color: s.colorAt(i), Hidden: s.Hidden}
		if !s.Hidden {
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
