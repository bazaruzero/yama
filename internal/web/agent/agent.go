// Package agent provides the frontend's HTTP client for a YAMA agent's
// read-only metric API.
package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
)

// Point is one collected metric data point.
type Point struct {
	Timestamp time.Time
	Value     float64
}

// Error reports a failure to obtain metric data from the agent.
type Error struct {
	Metric string
	Err    error
}

func (e *Error) Error() string {
	return fmt.Sprintf("agent request for metric %q failed: %v", e.Metric, e.Err)
}

// Unwrap allows errors.Is/As to inspect the underlying cause.
func (e *Error) Unwrap() error { return e.Err }

// HTTPStatusError exposes the numeric status without the agent's reason phrase.
type HTTPStatusError int

func (e HTTPStatusError) Error() string { return fmt.Sprintf("agent returned status %d", e) }

// SourceConflict reports the verified current ID when it differs from the
// requested source. Use discovery to obtain the descriptor for that ID.
type SourceConflict struct {
	CurrentID string
}

// ErrSourceMismatch marks a response whose claimed source cannot be verified.
var ErrSourceMismatch = errors.New("agent response lacks a matching source ID")

// ErrResponseLimit identifies local byte and count limits, independently
// of HTTP status. Only the report collector maps it to a range refusal.
var ErrResponseLimit = errors.New("agent response exceeds a local limit")

func (e *SourceConflict) Error() string {
	return fmt.Sprintf("agent current source changed to %s", e.CurrentID)
}

// Client talks to a YAMA agent's metric API. It is safe for concurrent use.
type Client struct {
	osSlots chan struct{}
	baseURL string
	hc      *http.Client
}

// FormatEndpoint joins a configured host and port for display or a URL authority.
func FormatEndpoint(host string, port int) string {
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") && strings.Contains(host, ":") {
		host = host[1 : len(host)-1]
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}

// NewClient returns a client for the agent at host:port with the given
// per-request timeout.
func NewClient(host string, port int, timeout time.Duration) *Client {
	base := url.URL{Scheme: "http", Host: FormatEndpoint(host, port)}
	return &Client{
		osSlots: make(chan struct{}, dynamic.MaxConcurrentHistories),
		baseURL: base.String(),
		hc: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

type rawPoint struct {
	Timestamp string   `json:"timestamp"`
	Value     *float64 `json:"value"`
}

// CurrentSource discovers and validates the agent's configured source.
func (c *Client) CurrentSource(ctx context.Context) (source.Descriptor, error) {
	desc, _, err := c.CheckSource(ctx)
	return desc, err
}

// CheckSource also reports self-monitoring support from the same source response.
func (c *Client) CheckSource(ctx context.Context) (source.Descriptor, string, error) {
	descriptor, header, err := c.discover(ctx)
	if err != nil {
		return source.Descriptor{}, "", err
	}
	state := "unsupported"
	values := header.Values("Yama-Self-Monitoring")
	if len(values) == 1 && (values[0] == "enabled" || values[0] == "disabled") {
		state = values[0]
	}
	return descriptor, state, nil
}

func (c *Client) discover(ctx context.Context) (source.Descriptor, http.Header, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/source", nil)
	if err != nil {
		return source.Descriptor{}, nil, fmt.Errorf("request agent source: %w", err)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return source.Descriptor{}, nil, fmt.Errorf("request agent source: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return source.Descriptor{}, nil, HTTPStatusError(resp.StatusCode)
	}
	var descriptor source.Descriptor
	body := &io.LimitedReader{R: resp.Body, N: dynamic.MaxHistoryBytes + 1}
	if err := decodeResponse(body, &descriptor); err != nil {
		return source.Descriptor{}, nil, fmt.Errorf("decode agent source: %w", err)
	}
	if body.N == 0 {
		return source.Descriptor{}, nil, errors.New("oversized source response")
	}
	if err := descriptor.Validate(); err != nil {
		return source.Descriptor{}, nil, fmt.Errorf("invalid agent source descriptor: %w", err)
	}
	return descriptor, resp.Header, nil
}

// SourcePoints fetches an ascending point array for the inclusive bounds and
// verifies its source ID. An empty array means there are no observations.
func (c *Client) SourcePoints(ctx context.Context, sourceID, name string, from, to time.Time) ([]Point, error) {
	return c.sourcePoints(ctx, sourceID, name, from, to, false)
}

// ReportPoints bounds an original series before retaining it for offline use.
func (c *Client) ReportPoints(ctx context.Context, sourceID, name string, from, to time.Time) ([]Point, error) {
	return c.sourcePoints(ctx, sourceID, name, from, to, true)
}

func (c *Client) sourcePoints(ctx context.Context, sourceID, name string, from, to time.Time, report bool) ([]Point, error) {
	if !source.ValidID(sourceID) {
		return nil, &Error{Metric: name, Err: errors.New("invalid source ID")}
	}
	u := fmt.Sprintf("%s/api/v1/metrics/%s/data", c.baseURL, url.PathEscape(name))
	q := url.Values{}
	q.Set("from", from.Format(time.RFC3339Nano))
	q.Set("to", to.Format(time.RFC3339Nano))
	q.Set("source", sourceID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u+"?"+q.Encode(), nil)
	if err != nil {
		return nil, &Error{Metric: name, Err: err}
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, &Error{Metric: name, Err: err}
	}
	defer resp.Body.Close()
	if err := verifyResponseSource(resp, sourceID); err != nil {
		return nil, &Error{Metric: name, Err: err}
	}
	if report && resp.StatusCode == http.StatusUnprocessableEntity {
		// Only retry a smaller interval on the requested source.
		if err := verifyMatchingSource(resp, sourceID); err != nil {
			return nil, &Error{Metric: name, Err: err}
		}
		return nil, &Error{Metric: name, Err: ErrDynamicRange}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &Error{Metric: name, Err: HTTPStatusError(resp.StatusCode)}
	}
	var body io.Reader = resp.Body
	var limit *io.LimitedReader
	if report {
		if resp.ContentLength > dynamic.MaxHistoryBytes {
			return nil, &Error{Metric: name, Err: ErrDynamicRange}
		}
		limit = &io.LimitedReader{R: body, N: dynamic.MaxHistoryBytes + 1}
		body = limit
	}
	points, err := decodePoints(ctx, body)
	if report {
		if limit.N == 0 || len(points) > dynamic.MaxObservations {
			return nil, &Error{Metric: name, Err: ErrDynamicRange}
		}
		for i, point := range points {
			if point.Timestamp.Before(from) || point.Timestamp.After(to) || i > 0 && point.Timestamp.Before(points[i-1].Timestamp) {
				return nil, &Error{Metric: name, Err: errors.New("invalid report point timestamp")}
			}
		}
	}
	if err != nil {
		return nil, &Error{Metric: name, Err: fmt.Errorf("decode agent response: %w", err)}
	}
	return points, nil
}

func decodePoints(ctx context.Context, body io.Reader) ([]Point, error) {
	decoder := json.NewDecoder(body)
	start, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	if start != json.Delim('[') {
		return nil, errors.New("agent response must contain a point array")
	}
	points := []Point{}
	var p rawPoint
	for decoder.More() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		p = rawPoint{}
		if err := decoder.Decode(&p); err != nil {
			return nil, err
		}
		ts, err := time.Parse(time.RFC3339Nano, p.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("decode point timestamp %q: %w", p.Timestamp, err)
		}
		if p.Value == nil {
			return nil, fmt.Errorf("missing numeric value for point at %q", p.Timestamp)
		}
		points = append(points, Point{Timestamp: ts, Value: *p.Value})
	}
	// More also stops at EOF. Require the matching closing delimiter.
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	if err := requireEndOfResponse(decoder); err != nil {
		return nil, err
	}
	return points, ctx.Err()
}

func verifyResponseSource(resp *http.Response, requestedID string) error {
	switch resp.StatusCode {
	case http.StatusOK:
		return verifyMatchingSource(resp, requestedID)
	case http.StatusConflict:
		ids := resp.Header.Values(source.IDHeader)
		if len(ids) != 1 || !source.ValidID(ids[0]) || ids[0] == requestedID {
			return ErrSourceMismatch
		}
		return &SourceConflict{CurrentID: ids[0]}
	}
	return nil
}

func verifyMatchingSource(resp *http.Response, requestedID string) error {
	ids := resp.Header.Values(source.IDHeader)
	if len(ids) != 1 || ids[0] != requestedID {
		return ErrSourceMismatch
	}
	return nil
}

func decodeResponse(body io.Reader, target any) error {
	decoder := json.NewDecoder(body)
	if err := decoder.Decode(target); err != nil {
		return err
	}
	return requireEndOfResponse(decoder)
}

func requireEndOfResponse(decoder *json.Decoder) error {
	_, err := decoder.Token()
	if err == io.EOF {
		return nil
	}
	if err == nil {
		return errors.New("unexpected content after JSON response")
	}
	return err
}
