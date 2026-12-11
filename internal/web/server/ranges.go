package server

import (
	"net/url"
	"slices"
	"time"
)

const defaultRangePreset = "15m"

var presets = []string{"1m", "5m", "15m", "30m", "1h", "3h", "6h", "12h", "24h"}

type timeRange struct {
	preset   string
	from, to time.Time
}

// readRange validates one complete scope. A malformed override inherits
// the dashboard selection, including when its timestamp pair is incomplete.
func readRange(q url.Values, prefix string) (timeRange, bool) {
	r, f, t := q[prefix+"range"], q[prefix+"from"], q[prefix+"to"]
	if len(r) == 1 && len(f) == 0 && len(t) == 0 && slices.Contains(presets, r[0]) {
		return timeRange{preset: r[0]}, true
	}
	if len(r) != 0 || len(f) != 1 || len(t) != 1 {
		return timeRange{}, false
	}
	from, e1 := time.Parse(time.RFC3339Nano, f[0])
	to, e2 := time.Parse(time.RFC3339Nano, t[0])
	if e1 != nil || e2 != nil || !from.Before(to) || !from.Add(to.Sub(from)).Equal(to) {
		return timeRange{}, false
	}
	return timeRange{from: from.UTC(), to: to.UTC()}, true
}

func dashboardRange(q url.Values) timeRange {
	if r, ok := readRange(q, ""); ok {
		return r
	}
	return timeRange{preset: defaultRangePreset}
}

func (r timeRange) value() string {
	if r.preset == "" {
		return "fixed"
	}
	return r.preset
}

func (r timeRange) bounds(now time.Time) (time.Time, time.Time) {
	if r.preset == "" {
		return r.from, r.to
	}
	duration, _ := time.ParseDuration(r.preset)
	return now.Add(-duration), now
}

func (r timeRange) label() string {
	switch r.preset {
	case "":
		return "the selected period"
	case "1h":
		return "the last hour"
	default:
		return "the last " + r.preset
	}
}

func (r timeRange) panelURL(name, sourceID, filter string) string {
	path := "/panels/" + url.PathEscape(name)
	q := url.Values{}
	switch r.preset {
	case defaultRangePreset:
		// The default range needs no query fields.
	case "":
		q.Set("from", r.from.Format(time.RFC3339Nano))
		q.Set("to", r.to.Format(time.RFC3339Nano))
	default:
		q.Set("range", r.preset)
	}
	if sourceID != "" {
		q.Set("source", sourceID)
	}
	if filter != "" {
		q.Set(dynamicFilterKey(name), filter)
	}
	if len(q) == 0 {
		return path
	}
	return path + "?" + q.Encode()
}
