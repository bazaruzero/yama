package chart

import (
	"encoding/json"
	"time"
)

// UnitScale identifies the unit of cached points and the available scales
// for a narrower window. Base is the default for zero-only selections.
type UnitScale struct {
	Units []string `json:"units"`
	Step  int      `json:"step"`
	Base  int      `json:"base"`
	Index int      `json:"index"`
}

type zoomSnapshot struct {
	UnitScale     *UnitScale   `json:"unitScale,omitempty"`
	ThreeDecimals bool         `json:"threeDecimals,omitempty"`
	Version       int          `json:"version"`
	SourceID      string       `json:"sourceId"`
	Panel         string       `json:"panel"`
	From          time.Time    `json:"from"`
	To            time.Time    `json:"to"`
	MaxPoints     int          `json:"maxPoints"`
	MaxValues     int          `json:"maxValues"`
	StackColumns  bool         `json:"stackColumns,omitempty"`
	StackedArea   bool         `json:"stackedArea"`
	Rate          bool         `json:"rate,omitempty"`
	Delta         bool         `json:"delta,omitempty"`
	Series        []zoomSeries `json:"series"`
}

type zoomSeries struct {
	Index    int         `json:"index"`
	Name     string      `json:"name"`
	Color    string      `json:"color"`
	Dashed   bool        `json:"dashed,omitempty"`
	Hidden   bool        `json:"hidden"`
	Complete bool        `json:"complete"`
	Points   []zoomPoint `json:"points,omitzero"`
}

type zoomPoint struct {
	BreakBefore bool      `json:"breakBefore,omitempty"`
	MissingAt   time.Time `json:"missingAt,omitzero"`
	Timestamp   time.Time `json:"timestamp"`
	Value       float64   `json:"value"`
}

// ZoomSnapshot encodes panel coverage after all visible series have fetched
// successfully for opts. Reusable coverage includes all visible originals
// across the inclusive bounds, within both panel drawing limits.
func ZoomSnapshot(series []Series, opts Options, sourceID string) ([]byte, error) {
	if opts.GaugeHistory != nil || opts.Derived != nil {
		// The sample cache cannot prove settings or typed inputs for a new window.
		return nil, nil
	}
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
		Delta:        opts.Delta,
		Series:       make([]zoomSeries, len(series)),
	}
	for i, s := range series {
		snapshot.ThreeDecimals = s.ThreeDecimals
		snapshot.UnitScale = s.UnitScale
		entry := zoomSeries{Index: i, Name: s.Name, Color: s.colorAt(i), Hidden: s.Hidden, Dashed: s.Dashed}
		if !s.Hidden {
			points := make([]zoomPoint, len(s.Points))
			gap := 0
			for j, p := range s.Points {
				points[j] = zoomPoint{Timestamp: p.Timestamp.UTC(), Value: p.Value}
				if opts.Sparse {
					// A zoom may end inside the gap, before the next point.
					for gap < len(s.Breaks) && !s.Breaks[gap].After(p.Timestamp) {
						gap++
					}
					if gap < len(s.Breaks) && (j+1 == len(s.Points) || s.Breaks[gap].Before(s.Points[j+1].Timestamp)) {
						points[j].MissingAt = s.Breaks[gap].UTC()
					}
				}
				if j > 0 && len(s.Breaks) > 0 {
					points[j].BreakBefore = s.rateBreakBetween(plottedPoint{Point: s.Points[j-1]}, plottedPoint{Point: p})
				}
			}
			entry.Complete = true
			entry.Points = points
		}
		snapshot.Series[i] = entry
	}
	return json.Marshal(snapshot)
}
