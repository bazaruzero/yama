package agent

import (
	"context"
	"errors"
	"slices"
	"time"
)

// ErrGaugeRange indicates a local limit, not an agent outage.
var ErrGaugeRange = errors.New("gauge history exceeds the chart budget")

// GaugeBudget counts requests across the successive settings on one panel.
type GaugeBudget struct{ pages int }

// Exhausted reports whether the panel can start another history request.
func (b *GaugeBudget) Exhausted() bool { return b.pages >= 64 }

// SourceGaugeHistory returns ascending gauge evidence, clipping the opening
// reading to from. Discard all pages if the result cannot be verified.
func (c *Client) SourceGaugeHistory(ctx context.Context, sourceID, name string, from, to time.Time, budget *GaugeBudget) ([]Point, error) {
	ctx, cancel := c.tableContext(ctx)
	defer cancel()
	var points []Point
	var cursor string
	var first *scalarPage
	seen := make(map[string]bool)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if budget.Exhausted() || len(seen) >= 32 {
			return nil, ErrGaugeRange
		}
		seen[cursor] = true
		budget.pages++
		// A numeric page of 25 readings needs only a fraction of the table's
		// allowance for text. Limit even malformed replies before decoding.
		_, page, err := c.historyPage(ctx, sourceID, name, from, to, cursor, 64<<10)
		if err != nil {
			return nil, err
		}
		if !page.validReadings(func(p *Scalar) bool { return p.Type == "gauge" }) || page.next != "" && seen[page.next] {
			return nil, errTableResponse
		}
		if first == nil {
			first = page
		} else if !sameScalar(first.start, page.start) || !sameScalar(first.end, page.end) ||
			len(page.records) == 0 || !page.records[0].Timestamp.Before(points[len(points)-1].Timestamp) {
			return nil, errTableResponse
		}
		for _, reading := range page.records {
			points = append(points, Point{Timestamp: reading.Timestamp, Value: reading.Value.(float64)})
		}
		if page.next == "" {
			break
		}
		cursor = page.next
	}
	if first.start != nil {
		points = append(points, Point{Timestamp: from, Value: first.start.Value.(float64)})
	}
	slices.Reverse(points)
	return points, nil
}

func sameScalar(a, b *Scalar) bool {
	return a == b || a != nil && b != nil && *a == *b
}
