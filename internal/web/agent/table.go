package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
)

// Scalar is a verified reading. Value is a string for text and a float64
// for counters and gauges, including empty strings and zero.
type Scalar struct {
	Timestamp time.Time
	Type      string
	Value     any
}

var errTableResponse = errors.New("invalid agent scalar response")

// SourceLatest returns nil without error only for source-confirmed absence.
func (c *Client) SourceLatest(ctx context.Context, sourceID, name string, to time.Time) (*Scalar, error) {
	ctx, cancel := c.tableContext(ctx)
	defer cancel()
	q := url.Values{"to": {to.UTC().Format(time.RFC3339Nano)}}
	body, err := c.readTable(ctx, sourceID, name, "latest", q)
	if err != nil {
		return nil, err
	}
	if body == nil {
		return nil, ctx.Err()
	}
	p, err := decodeScalar(body)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil || p.Timestamp.After(to) {
		return nil, errTableResponse
	}
	return p, nil
}

// SourceHistory verifies a single page before returning its original JSON.
func (c *Client) SourceHistory(ctx context.Context, sourceID, name string, from, to time.Time, cursor string) (json.RawMessage, error) {
	if !from.Before(to) {
		return nil, errors.New("invalid history window")
	}
	ctx, cancel := c.tableContext(ctx)
	defer cancel()
	q := url.Values{"from": {from.UTC().Format(time.RFC3339Nano)}, "to": {to.UTC().Format(time.RFC3339Nano)}}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	body, err := c.readTable(ctx, sourceID, name, "history", q)
	if err != nil {
		return nil, err
	}
	valid := validScalarPage(ctx, body, from, to, cursor, nil)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if !valid {
		return nil, errTableResponse
	}
	return body, nil
}

// Include validation in the configured request timeout.
func (c *Client) tableContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if c.hc.Timeout > 0 {
		return context.WithTimeout(ctx, c.hc.Timeout)
	}
	return context.WithCancel(ctx)
}

// Preserve transport error types for incident classification without exposing
// the URL, selectors or underlying message to callers printing the error.
type tableTransportError struct{ err error }

func (e tableTransportError) Error() string { return "agent scalar request failed" }
func (e tableTransportError) Unwrap() error { return e.err }

func (c *Client) readTable(ctx context.Context, sourceID, name, operation string, q url.Values) ([]byte, error) {
	if !source.ValidID(sourceID) || name == "" || !utf8.ValidString(name) {
		return nil, errors.New("invalid scalar request")
	}
	segment := url.PathEscape(name)
	if name == "." || name == ".." {
		segment = strings.ReplaceAll(name, ".", "%2E")
	}
	q.Set("source", sourceID)
	path := c.baseURL + "/api/v1/metrics/" + segment + "/" + operation + "?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, tableTransportError{err}
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, tableTransportError{err}
	}
	defer resp.Body.Close()
	if err := verifyResponseSource(resp, sourceID); err != nil {
		return nil, err
	}
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		// Older agents may return an unbound 404 for an unknown route.
		if operation != "latest" && len(resp.Header.Values(source.IDHeader)) == 0 {
			return nil, HTTPStatusError(resp.StatusCode)
		}
		if err := verifyMatchingSource(resp, sourceID); err != nil {
			return nil, err
		}
		if operation != "latest" {
			return nil, HTTPStatusError(resp.StatusCode)
		}
	case http.StatusUnprocessableEntity:
		if err := verifyMatchingSource(resp, sourceID); err != nil {
			return nil, err
		}
		return nil, HTTPStatusError(resp.StatusCode)
	default:
		return nil, HTTPStatusError(resp.StatusCode)
	}
	if resp.ContentLength > dynamic.MaxHistoryBytes {
		return nil, errTableResponse
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, dynamic.MaxHistoryBytes+1))
	if err != nil {
		return nil, tableTransportError{err}
	}
	if len(body) > dynamic.MaxHistoryBytes {
		return nil, errTableResponse
	}
	if resp.StatusCode == http.StatusNotFound {
		d := json.NewDecoder(bytes.NewReader(body))
		var message string
		err := decodeHistoryObject(d, []string{"error"}, func(int) error { return decodeHistoryString(d, &message) })
		if err != nil || message != "no stored value" || !endOfJSON(d) {
			return nil, errTableResponse
		}
		return nil, nil
	}
	return body, nil
}

func endOfJSON(d *json.Decoder) bool {
	_, err := d.Token()
	return err == io.EOF
}

func decodeScalar(body []byte) (*Scalar, error) {
	d := json.NewDecoder(bytes.NewReader(body))
	var p Scalar
	var timestamp string
	var value json.RawMessage
	err := decodeHistoryObject(d, []string{"timestamp", "type", "value"}, func(i int) error {
		switch i {
		case 0:
			return decodeHistoryString(d, &timestamp)
		case 1:
			return decodeHistoryString(d, &p.Type)
		default:
			return d.Decode(&value)
		}
	})
	if err != nil || !endOfJSON(d) || !historyTimestamp.MatchString(timestamp) || !strings.HasSuffix(timestamp, "Z") {
		return nil, errTableResponse
	}
	p.Timestamp, err = time.Parse(time.RFC3339Nano, timestamp)
	if err != nil {
		return nil, errTableResponse
	}
	switch p.Type {
	case "text":
		var text string
		if err := decodeHistoryString(json.NewDecoder(bytes.NewReader(value)), &text); err != nil {
			return nil, errTableResponse
		}
		p.Value = text
	case "gauge", "counter":
		var number *float64
		if err := json.Unmarshal(value, &number); err != nil || number == nil {
			return nil, errTableResponse
		}
		p.Value = *number
	default:
		return nil, errTableResponse
	}
	return &p, nil
}

const scalarPageSize = 25

func validScalarPage(ctx context.Context, body []byte, from, to time.Time, cursor string, valid func(*Scalar) bool) bool {
	d := json.NewDecoder(bytes.NewReader(body))
	var start, end *Scalar
	var records []Scalar
	var next string
	err := decodeHistoryObject(d, []string{"at_start", "at_end", "records", "next"}, func(i int) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		switch i {
		case 0, 1:
			var raw json.RawMessage
			if err := d.Decode(&raw); err != nil || string(raw) == "null" {
				return err
			}
			p, err := decodeScalar(raw)
			if i == 0 {
				start = p
			} else {
				end = p
			}
			return err
		case 2:
			var err error
			records, err = decodeScalarRecords(ctx, d, from, to)
			return err
		default:
			return decodeHistoryString(d, &next)
		}
	})
	if err != nil || !endOfJSON(d) || (start != nil && start.Timestamp.After(from)) || (end != nil && end.Timestamp.After(to)) {
		return false
	}
	if next != "" && (len(records) != scalarPageSize || next == cursor) {
		return false
	}
	if valid != nil {
		if start != nil && !valid(start) || end != nil && !valid(end) {
			return false
		}
		for i := range records {
			if !valid(&records[i]) {
				return false
			}
		}
	}
	if len(records) == 0 {
		return (start == nil && end == nil) || (start != nil && end != nil && *start == *end)
	}
	// On the first page the latest write is also the closing state.
	return end != nil && !records[0].Timestamp.After(end.Timestamp) && (cursor != "" || records[0] == *end)
}

func decodeScalarRecords(ctx context.Context, d *json.Decoder, from, to time.Time) ([]Scalar, error) {
	if err := readHistoryDelimiter(d, '['); err != nil {
		return nil, err
	}
	var records []Scalar
	for d.More() {
		n := len(records)
		if ctx.Err() != nil || n == scalarPageSize {
			return nil, errTableResponse
		}
		var raw json.RawMessage
		if err := d.Decode(&raw); err != nil {
			return nil, err
		}
		p, err := decodeScalar(raw)
		if err != nil || !p.Timestamp.After(from) || p.Timestamp.After(to) {
			return nil, errTableResponse
		}
		// A text and a numeric write can coexist at one timestamp. There
		// are no other legal ties, including a gauge/counter combination.
		if n > 0 && p.Timestamp.Equal(to) {
			if (records[n-1].Type == "text") == (p.Type == "text") || (n > 1 && records[n-2].Timestamp.Equal(to)) {
				return nil, errTableResponse
			}
		}
		records = append(records, *p)
		to = p.Timestamp
	}
	return records, readHistoryDelimiter(d, ']')
}
