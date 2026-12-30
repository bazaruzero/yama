package server

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/agent"
)

// One piece can contain both sides of a ratio and companion histories.
// Bound decoding independently of the size of the attachment.
const maxBlockBytes = 8 * dynamic.MaxHistoryBytes

// Store each metric name once. Separate the time deltas from the readings
// so regular sample intervals and repeated values compress independently.
// Split seconds and fractions to preserve nanoseconds even on long ranges.
type reportSeries struct {
	Seconds []int64
	Nanos   []int32 `json:",omitempty"`
	Values  []float64
}

type reportBlock struct {
	reportEvidence
	Series map[string]reportSeries `json:",omitempty"`
}

func packReportBlock(e reportEvidence) reportBlock {
	b := reportBlock{reportEvidence: e}
	if e.Chart == nil || len(e.Chart.Inputs) == 0 {
		return b
	}
	c := *e.Chart
	c.Inputs = nil
	b.Chart = &c
	b.Series = make(map[string]reportSeries, len(e.Chart.Inputs))
	for key, points := range e.Chart.Inputs {
		var row reportSeries
		var prev int64
		for i, p := range points {
			at := p.Timestamp.Unix()
			row.Seconds = append(row.Seconds, at-prev)
			prev = at
			if ns := p.Timestamp.Nanosecond(); ns != 0 {
				if row.Nanos == nil {
					row.Nanos = make([]int32, len(points))
				}
				row.Nanos[i] = int32(ns)
			}
			row.Values = append(row.Values, p.Value)
		}
		b.Series[key] = row
	}
	return b
}

func (b reportBlock) unpack() (reportEvidence, error) {
	if b.Series != nil {
		if b.Chart == nil || b.Chart.Inputs != nil {
			return reportEvidence{}, errInvalidReport
		}
		b.Chart.Inputs = make(map[string][]agent.Point, len(b.Series))
		for key, row := range b.Series {
			if len(row.Seconds) != len(row.Values) || row.Nanos != nil && len(row.Nanos) != len(row.Values) {
				return reportEvidence{}, errInvalidReport
			}
			var points []agent.Point
			var at int64
			for i, value := range row.Values {
				at += row.Seconds[i]
				var ns int64
				if row.Nanos != nil {
					ns = int64(row.Nanos[i])
				}
				points = append(points, agent.Point{Timestamp: time.Unix(at, ns).UTC(), Value: value})
			}
			b.Chart.Inputs[key] = points
		}
	}
	return b.reportEvidence, nil
}

func encodeReportBlock(e reportEvidence) ([]byte, error) {
	raw, err := json.Marshal(packReportBlock(e))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxBlockBytes {
		return nil, agent.ErrDynamicRange
	}
	return compressReport(raw)
}

func compressReport(raw []byte) ([]byte, error) {
	var buf bytes.Buffer
	z, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if _, err := z.Write(raw); err != nil {
		return nil, err
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func decodeReportBlock(compressed []byte) (reportEvidence, error) {
	z, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return reportEvidence{}, errInvalidReport
	}
	defer z.Close()
	raw, err := io.ReadAll(io.LimitReader(z, maxBlockBytes+1))
	var b reportBlock
	if err != nil || len(raw) > maxBlockBytes || json.Unmarshal(raw, &b) != nil {
		return reportEvidence{}, errInvalidReport
	}
	return b.unpack()
}

// Deduplicate identical compressed bytes across panels and periods. The
// references share immutable evidence only, never calculation state.
type reportBlocks struct {
	spool *reportSpool
	ids   map[[sha256.Size]byte]int
	parts []reportPart
}

type reportPart struct {
	offset, length int64
	checksum       string
}

func (b *reportBlocks) add(e reportEvidence) (int, error) {
	data, err := encodeReportBlock(e)
	if err != nil {
		return 0, err
	}
	key := sha256.Sum256(data)
	if id, found := b.ids[key]; found {
		return id, nil
	}
	part := reportPart{b.spool.Size(), int64(len(data)), base64.RawStdEncoding.EncodeToString(key[:])}
	if _, err := b.spool.Write(data); err != nil {
		return 0, err
	}
	id := len(b.parts)
	if b.ids == nil {
		b.ids = make(map[[sha256.Size]byte]int)
	}
	b.ids[key] = id
	b.parts = append(b.parts, part)
	return id, nil
}

func (b *reportBlocks) section(id int) *io.SectionReader {
	p := b.parts[id]
	return io.NewSectionReader(b.spool, p.offset, p.length)
}

// Check deferred filesystem errors and verify spilled bytes before sending
// attachment headers. A failed read after that point aborts the transfer.
func (b *reportBlocks) verify(ctx context.Context) error {
	if b.spool.file == nil || ctx.Err() != nil {
		return ctx.Err()
	}
	if err := b.spool.file.Sync(); err != nil {
		return errReportStorage
	}
	buf := make([]byte, 64<<10)
	h := sha256.New()
	for id, p := range b.parts {
		if err := ctx.Err(); err != nil {
			return err
		}
		h.Reset()
		n, err := io.CopyBuffer(h, b.section(id), buf)
		if err != nil || n != p.length || base64.RawStdEncoding.EncodeToString(h.Sum(nil)) != p.checksum {
			return errReportStorage
		}
	}
	return ctx.Err()
}

// Chart pieces cover consecutive closed intervals. Table pages instead
// describe the oldest and newest actual write, including a possible opening
// before the saved interval. Adjacent pages may share a timestamp.
type reportIndex struct {
	Charts   []reportRef            `json:",omitempty"`
	Tables   map[string][]reportRef `json:",omitempty"`
	OSState  string                 `json:",omitempty"` // Whole host is disabled or unsupported.
	Disabled bool                   `json:",omitempty"` // Only this OS group is disabled.
}

type reportRef struct {
	ID       int
	Checksum string
	Metadata string
	From, To time.Time
	Count    int           `json:",omitempty"`
	Bounds   *reportPeriod `json:",omitempty"` // Table coverage, even for an empty page.
}

// A table cutoff may skip a page without loading its bytes. Bind the
// searchable fields and metric to the payload digest at staging time so
// damaged metadata cannot silently turn a populated page into an empty one.
func (ref reportRef) metadataChecksum(metric string) (string, error) {
	ref.Metadata = ""
	raw, err := json.Marshal(struct {
		Metric string
		Ref    reportRef
	}{metric, ref})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return base64.RawStdEncoding.EncodeToString(sum[:]), nil
}

func (b *reportBlocks) stage(index *reportIndex, window timeRange, e reportEvidence) error {
	// Availability is complete evidence on its own. Reject a mixture
	// before writing any bytes or changing the index.
	if index.OSState != "" || index.Disabled {
		return errInvalidReport
	}
	if e.OSState != "" {
		if (e.OSState != "disabled" && e.OSState != "unsupported") || e.Chart != nil || e.Table != nil || len(index.Charts)+len(index.Tables) > 0 {
			return errInvalidReport
		}
		index.OSState = e.OSState
		return nil
	}
	if (e.Chart == nil) == (e.Table == nil) || e.Chart != nil && len(index.Tables) > 0 || e.Table != nil && len(index.Charts) > 0 {
		return errInvalidReport
	}
	if e.Chart != nil && e.Chart.Disabled || e.Table != nil && e.Table.Disabled {
		if len(index.Charts)+len(index.Tables) > 0 {
			return errInvalidReport
		}
		index.Disabled = true
		return nil
	}
	if e.Table != nil && len(e.Table.Metrics) != 1 {
		return errInvalidReport
	}
	id, err := b.add(e)
	if err != nil {
		return err
	}
	ref := reportRef{ID: id, Checksum: b.parts[id].checksum, From: window.from, To: window.to}
	if e.Chart != nil {
		if ref.Metadata, err = ref.metadataChecksum(""); err != nil {
			return err
		}
		index.Charts = append(index.Charts, ref)
		return nil
	}
	if index.Tables == nil {
		index.Tables = make(map[string][]reportRef)
	}
	for key, rows := range e.Table.Metrics {
		ref.Bounds = &reportPeriod{From: window.from, To: window.to}
		ref.Count = len(rows)
		if len(rows) > 0 {
			ref.From, ref.To = rows[len(rows)-1].Timestamp, rows[0].Timestamp
		}
		if ref.Metadata, err = ref.metadataChecksum(key); err != nil {
			return err
		}
		index.Tables[key] = append(index.Tables[key], ref)
	}
	return nil
}

func (ref reportRef) load(read func(int) ([]byte, error)) (reportEvidence, error) {
	data, err := read(ref.ID)
	if err != nil {
		return reportEvidence{}, errInvalidReport
	}
	key := sha256.Sum256(data)
	if base64.RawStdEncoding.EncodeToString(key[:]) != ref.Checksum {
		return reportEvidence{}, errInvalidReport
	}
	return decodeReportBlock(data)
}
