package server

import (
	"encoding/json"
	"math"
	"strconv"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

// Verify complete coverage without expanding any chart or history pages.
func (e reportEvidence) validIndex(g config.Graph, from, to time.Time, count int, seen map[int]string) bool {
	index := e.Index
	if e.OSState != "" || index.OSState != "" || (e.Table != nil) != g.Table || (e.Chart != nil) == g.Table {
		return false
	}
	if e.Table != nil && (!from.Equal(e.Table.From) || !to.Equal(e.Table.To) || e.Table.Disabled != index.Disabled || len(e.Table.Metrics) != 0) {
		return false
	}
	if index.Disabled {
		return g.OS && len(index.Tables) == 0 && len(index.Charts) == 0
	}
	known := func(ref reportRef, metric string) bool {
		if ref.ID < 0 || ref.ID >= count || ref.Checksum == "" || ref.To.Before(ref.From) {
			return false
		}
		if check, err := ref.metadataChecksum(metric); err != nil || check != ref.Metadata {
			return false
		}
		if hash, ok := seen[ref.ID]; ok && hash != ref.Checksum {
			return false
		}
		seen[ref.ID] = ref.Checksum
		return true
	}
	if !g.Table {
		if len(index.Tables) > 0 || len(index.Charts) == 0 {
			return false
		}
		next := from
		for _, ref := range index.Charts {
			if !known(ref, "") || ref.Bounds != nil || ref.Count != 0 || !ref.From.Equal(next) {
				return false
			}
			next = ref.To.Add(time.Nanosecond)
		}
		return next.Equal(to.Add(time.Nanosecond))
	}
	if len(index.Charts) > 0 || len(index.Tables) != len(g.Metric) {
		return false
	}
	for _, name := range g.Metric {
		next := to
		total := 0
		for _, ref := range index.Tables[name] {
			p := ref.Bounds
			if !known(ref, name) || p == nil || p.To.Before(p.From) || !p.To.Equal(next) ||
				ref.Count == 0 && (!ref.From.Equal(p.From) || !ref.To.Equal(p.To)) ||
				ref.Count < 0 || ref.Count > math.MaxInt-total || ref.To.After(p.To) || ref.From.Before(p.From) && !p.From.Equal(from) {
				return false
			}
			total += ref.Count
			next = p.From.Add(-time.Nanosecond)
		}
		if !next.Equal(from.Add(-time.Nanosecond)) {
			return false
		}
	}
	return true
}

func (r *ReportReader) visitCharts(g config.Graph, refs []reportRef, window timeRange, emit func(*reportChart) error) error {
	first := true
	for _, ref := range refs {
		if ref.To.Before(window.from) {
			continue
		}
		if ref.From.After(window.to) {
			break
		}
		e, err := ref.load(r.read)
		if err != nil || e.Index != nil || !e.valid(g, ref.From, ref.To) || e.Chart == nil || e.Chart.Disabled {
			return errInvalidReport
		}
		if !first {
			// Each block can initialize a narrow zoom independently. During
			// a wider traversal the preceding block already supplied its state.
			e.Chart.dropOpening(ref.From)
		}
		first = false
		if err := emit(e.Chart); err != nil {
			return err
		}
	}
	if first {
		return errInvalidReport
	}
	return nil
}

func (c *reportChart) dropOpening(from time.Time) {
	trim := func(points []agent.Point) []agent.Point {
		for len(points) > 0 && points[0].Timestamp.Before(from) {
			points = points[1:]
		}
		return points
	}
	for name, points := range c.Gauges {
		c.Gauges[name] = trim(points)
	}
	c.Omissions = trim(c.Omissions)
	for len(c.Status) > 0 && c.Status[0].At.Before(from) {
		c.Status = c.Status[1:]
	}
}

func (r *ReportReader) tableRows(ref reportRef, name string) (reportReadings, error) {
	e, err := ref.load(r.read)
	if err != nil || e.Table == nil || e.Table.Disabled || len(e.Table.Metrics) != 1 {
		return nil, errInvalidReport
	}
	rows, ok := e.Table.Metrics[name]
	if !ok || len(rows) != ref.Count || len(rows) > 0 && (!rows[0].Timestamp.Equal(ref.To) || !rows[len(rows)-1].Timestamp.Equal(ref.From)) {
		return nil, errInvalidReport
	}
	return rows, nil
}

// Return the logical offset in newest-write-first order. A tie at the
// cutoff selects the newest write. Empty pieces do not advance the offset.
func (r *ReportReader) cutoff(refs []reportRef, name string, at time.Time) (int, *reportReading, error) {
	offset := 0
	for _, ref := range refs {
		if ref.Count != 0 && !ref.From.After(at) {
			rows, err := r.tableRows(ref, name)
			if err != nil {
				return 0, nil, err
			}
			i, p := rows.cutoff(at)
			if p == nil {
				return 0, nil, errInvalidReport
			}
			value := *p
			return offset + i, &value, nil
		}
		offset += ref.Count
	}
	return offset, nil, nil
}

func (r *ReportReader) selectedTable(e reportEvidence, at time.Time) (*reportTable, error) {
	table := *e.Table
	table.Metrics = make(map[string]reportReadings, len(e.Index.Tables))
	for name, refs := range e.Index.Tables {
		_, row, err := r.cutoff(refs, name, at)
		if err != nil {
			return nil, err
		}
		if row != nil {
			table.Metrics[name] = reportReadings{*row}
		}
	}
	return &table, nil
}

func (r *ReportReader) indexedHistory(e reportEvidence, name string, window timeRange, page int) ([]byte, error) {
	const size = 25
	refs, ok := e.Index.Tables[name]
	if !ok || page < 0 || !e.Table.contains(window.from, window.to) {
		return nil, errReportHistory
	}
	first, end, err := r.cutoff(refs, name, window.to)
	if err != nil {
		return nil, err
	}
	stop, start, err := r.cutoff(refs, name, window.from)
	if err != nil {
		return nil, err
	}
	if stop < first || page > 0 && (stop == first || page > (stop-first-1)/size) {
		return nil, errReportHistory
	}
	first += page * size
	limit := first + min(size, stop-first)
	result := reportHistoryPage{Start: start, End: end, Records: reportReadings{}}
	offset := 0
	for _, ref := range refs {
		if offset >= limit {
			break
		}
		if offset+ref.Count > first && ref.Count > 0 {
			rows, err := r.tableRows(ref, name)
			if err != nil {
				return nil, err
			}
			result.Records = append(result.Records, rows[max(first-offset, 0):min(limit-offset, ref.Count)]...)
		}
		offset += ref.Count
	}
	if limit < stop {
		result.Next = strconv.Itoa(page + 1)
	}
	return json.Marshal(result)
}
