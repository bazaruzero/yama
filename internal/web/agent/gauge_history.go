package agent

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
)

// ErrGaugeRange indicates a local limit, not an agent outage.
var ErrGaugeRange = errors.New("gauge history exceeds the chart budget")

// ErrNumericRange means a derived input exceeded the local page limit.
var ErrNumericRange = errors.New("numeric history exceeds the chart budget")

// ErrNumericType indicates incompatible stored types for a derived chart.
var ErrNumericType = errors.New("incompatible numeric history")

// GaugeBudget counts requests across the successive settings on one panel.
type GaugeBudget struct{ pages int }

// Exhausted reports whether the panel can start another history request.
func (b *GaugeBudget) Exhausted() bool { return b.pages >= 64 }

// SourceGaugeHistory returns ascending gauge evidence, clipping the opening
// reading to from. Discard all pages if the result cannot be verified.
func (c *Client) SourceGaugeHistory(ctx context.Context, sourceID, name string, from, to time.Time, budget *GaugeBudget) ([]Point, error) {
	return c.numericHistory(ctx, sourceID, name, from, to, "gauge", budget, nil)
}

// SourceOmissionHistory verifies exact counts on every gauge page, including
// both boundary readings and all records, before accepting the history.
func (c *Client) SourceOmissionHistory(ctx context.Context, sourceID, name string, from, to time.Time, budget *GaugeBudget) ([]Point, error) {
	return c.numericHistory(ctx, sourceID, name, from, to, "gauge", budget, exactOmission)
}

// ReportChartPage verifies one bounded history response. The export walker
// checks types, cursor progress and continuity across pages and intervals.
func (c *Client) ReportChartPage(ctx context.Context, sourceID, name string, from, to time.Time, cursor string, omissions bool) (json.RawMessage, error) {
	ctx, cancel := c.tableContext(ctx)
	defer cancel()
	var check numberCheck
	if omissions {
		check = exactOmission
	}
	body, _, err := c.historyPage(ctx, sourceID, name, from, to, cursor, 64<<10, check)
	return body, err
}

// A JSON fraction can round to an integer or underflow to zero. Compare the
// significant digits and decimal position without expanding the exponent.
func exactOmission(raw []byte, value float64) bool {
	if !dynamic.ValidOmissionCount(value) {
		return false
	}
	mantissa, exponent, _ := strings.Cut(strings.ToLower(string(raw)), "e")
	whole, fraction, _ := strings.Cut(mantissa, ".")
	digits := strings.TrimLeft(whole+fraction, "-0")
	if digits == "" {
		return value == 0
	}
	var shift int64
	if exponent != "" {
		var err error
		shift, err = strconv.ParseInt(exponent, 10, 32)
		if err != nil {
			return false
		}
	}
	count := strconv.FormatInt(int64(value), 10)
	return int64(len(digits)-len(fraction))+shift == int64(len(count)) &&
		strings.TrimRight(digits, "0") == strings.TrimRight(count, "0")
}

// SourceNumericHistory reads actual samples in [from, to]. An empty kind
// accepts one consistent numeric type. A page failure discards the input.
func (c *Client) SourceNumericHistory(ctx context.Context, sourceID, name string, from, to time.Time, kind string) ([]Point, error) {
	if kind != "" && kind != "counter" && kind != "gauge" {
		return nil, ErrNumericType
	}
	return c.numericHistory(ctx, sourceID, name, from, to, kind, nil, nil)
}

func (c *Client) numericHistory(ctx context.Context, sourceID, name string, from, to time.Time, kind string, settings *GaugeBudget, check numberCheck) ([]Point, error) {
	readings, err := c.chartHistory(ctx, sourceID, name, from, to, kind, settings, check)
	if err != nil {
		return nil, err
	}
	var points []Point
	for _, r := range readings {
		at := r.Timestamp
		if at.Before(from) {
			at = from
		}
		points = append(points, Point{Timestamp: at, Value: r.Value.(float64)})
	}
	return points, nil
}

// SourceStatusHistory keeps the actual timestamp of the opening text, so a
// report can date the last known status at any subsequent cutoff.
func (c *Client) SourceStatusHistory(ctx context.Context, sourceID, name string, from, to time.Time) ([]Scalar, error) {
	return c.chartHistory(ctx, sourceID, name, from, to, "text", nil, nil)
}

func (c *Client) chartHistory(ctx context.Context, sourceID, name string, from, to time.Time, kind string, settings *GaugeBudget, check numberCheck) ([]Scalar, error) {
	ctx, cancel := c.tableContext(ctx)
	defer cancel()
	var points []Scalar
	status := kind == "text"
	var cursor string
	var first *scalarPage
	seen := make(map[string]bool)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if settings != nil {
			if settings.Exhausted() || len(seen) >= 32 {
				return nil, ErrGaugeRange
			}
			settings.pages++
		} else if len(seen) >= 128 {
			return nil, ErrNumericRange
		}
		seen[cursor] = true
		// A numeric page of 25 readings needs only a fraction of the table's
		// allowance for text. Limit even malformed replies before decoding.
		_, page, err := c.historyPage(ctx, sourceID, name, from, to, cursor, 64<<10, check)
		if err != nil {
			return nil, err
		}
		if page.next != "" && seen[page.next] {
			return nil, errTableResponse
		}
		if !page.validReadings(func(p *Scalar) bool {
			// An as-of state before the range is evidence for a setting only.
			if !status && settings == nil && p.Timestamp.Before(from) {
				return true
			}
			if kind == "" {
				kind = p.Type
			}
			return p.Type == kind && (status || kind == "counter" || kind == "gauge")
		}) {
			return nil, ErrNumericType
		}
		if first == nil {
			first = page
		} else if !sameScalar(first.start, page.start) || !sameScalar(first.end, page.end) ||
			len(page.records) == 0 || !page.records[0].Timestamp.Before(points[len(points)-1].Timestamp) {
			return nil, errTableResponse
		}
		points = append(points, page.records...)
		if page.next == "" {
			break
		}
		cursor = page.next
	}
	if first.start != nil && (status || settings != nil || first.start.Timestamp.Equal(from)) {
		points = append(points, *first.start)
	}
	slices.Reverse(points)
	return points, nil
}

func sameScalar(a, b *Scalar) bool {
	return a == b || a != nil && b != nil && *a == *b
}
