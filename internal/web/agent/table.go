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
	"github.com/bazaruzero/yama/internal/records"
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
	return c.sourceLatest(ctx, sourceID, name, to)
}

func (c *Client) sourceLatest(ctx context.Context, sourceID, name string, to time.Time) (*Scalar, error) {
	q := url.Values{"to": {to.UTC().Format(time.RFC3339Nano)}}
	body, err := c.readTable(ctx, sourceID, name, "latest", q, dynamic.MaxHistoryBytes)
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

// SourceRecordsLatest checks the text envelope within the same request budget
// as the scalar read. A nil snapshot without an error is a verified absence.
func (c *Client) SourceRecordsLatest(ctx context.Context, sourceID, name string, to time.Time) (*records.Snapshot, time.Time, error) {
	ctx, cancel := c.tableContext(ctx)
	defer cancel()
	p, err := c.sourceLatest(ctx, sourceID, name, to)
	if err != nil || p == nil {
		return nil, time.Time{}, err
	}
	snapshot, err := records.Decode(p.textValue())
	if ctx.Err() != nil {
		return nil, time.Time{}, ctx.Err()
	}
	if err != nil {
		return nil, time.Time{}, errTableResponse
	}
	return snapshot, p.Timestamp, nil
}

// A non-text scalar has no envelope. An empty string is also invalid.
func (p *Scalar) textValue() string {
	text, _ := p.Value.(string)
	return text
}

// SourceRecordsHistory validates both endpoints and every observation before
// releasing the page, including when a cursor skips the closing observation.
func (c *Client) SourceRecordsHistory(ctx context.Context, sourceID, name string, from, to time.Time, cursor string) (json.RawMessage, error) {
	ctx, cancel := c.tableContext(ctx)
	defer cancel()
	body, page, err := c.historyPage(ctx, sourceID, name, from, to, cursor, dynamic.MaxHistoryBytes, nil)
	if err != nil {
		return nil, err
	}
	// Scalar pages can split a numeric/text pair at one timestamp. Records
	// use only text, so no continuation can repeat the closing instant.
	if cursor != "" && len(page.records) > 0 && !page.records[0].Timestamp.Before(page.end.Timestamp) {
		return nil, errTableResponse
	}
	valid := page.validReadings(func(p *Scalar) bool {
		if ctx.Err() != nil {
			return false
		}
		_, err := records.Decode(p.textValue())
		return err == nil
	})
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if !valid {
		return nil, errTableResponse
	}
	return body, nil
}

// SourceHistory verifies a single page before returning its original JSON.
func (c *Client) SourceHistory(ctx context.Context, sourceID, name string, from, to time.Time, cursor string) (json.RawMessage, error) {
	ctx, cancel := c.tableContext(ctx)
	defer cancel()
	body, _, err := c.historyPage(ctx, sourceID, name, from, to, cursor, dynamic.MaxHistoryBytes, nil)
	return body, err
}

func (c *Client) historyPage(ctx context.Context, sourceID, name string, from, to time.Time, cursor string, limit int64, check numberCheck) ([]byte, *scalarPage, error) {
	if !from.Before(to) {
		return nil, nil, errors.New("invalid history window")
	}
	q := url.Values{"from": {from.UTC().Format(time.RFC3339Nano)}, "to": {to.UTC().Format(time.RFC3339Nano)}}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	body, err := c.readTable(ctx, sourceID, name, "history", q, limit)
	if err != nil {
		return nil, nil, err
	}
	page := decodeCheckedPage(ctx, body, from, to, cursor, check)
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	if page == nil {
		return nil, nil, errTableResponse
	}
	return body, page, nil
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

func (c *Client) readTable(ctx context.Context, sourceID, name, operation string, q url.Values, limit int64) ([]byte, error) {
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
	if resp.ContentLength > limit {
		return nil, ErrResponseLimit
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, tableTransportError{err}
	}
	if int64(len(body)) > limit {
		return nil, ErrResponseLimit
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

type numberCheck func(raw []byte, value float64) bool

func decodeScalar(body []byte) (*Scalar, error) {
	return decodeCheckedScalar(body, nil)
}

func decodeCheckedScalar(body []byte, check numberCheck) (*Scalar, error) {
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
		if err := json.Unmarshal(value, &number); err != nil || number == nil || check != nil && !check(value, *number) {
			return nil, errTableResponse
		}
		p.Value = *number
	default:
		return nil, errTableResponse
	}
	return &p, nil
}

const scalarPageSize = 25

type scalarPage struct {
	start, end *Scalar
	records    []Scalar
	next       string
}

func (p *scalarPage) validReadings(valid func(*Scalar) bool) bool {
	if p == nil || p.start != nil && !valid(p.start) || p.end != nil && !valid(p.end) {
		return false
	}
	for i := range p.records {
		if !valid(&p.records[i]) {
			return false
		}
	}
	return true
}

func decodeScalarPage(ctx context.Context, body []byte, from, to time.Time, cursor string) *scalarPage {
	return decodeCheckedPage(ctx, body, from, to, cursor, nil)
}

func decodeCheckedPage(ctx context.Context, body []byte, from, to time.Time, cursor string, check numberCheck) *scalarPage {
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
			p, err := decodeCheckedScalar(raw, check)
			if i == 0 {
				start = p
			} else {
				end = p
			}
			return err
		case 2:
			var err error
			records, err = decodeScalarRecords(ctx, d, from, to, check)
			return err
		default:
			return decodeHistoryString(d, &next)
		}
	})
	if err != nil || !endOfJSON(d) || (start != nil && start.Timestamp.After(from)) || (end != nil && end.Timestamp.After(to)) {
		return nil
	}
	if next != "" && (len(records) != scalarPageSize || next == cursor) {
		return nil
	}
	if len(records) == 0 {
		if (start == nil) != (end == nil) || start != nil && *start != *end {
			return nil
		}
	} else if end == nil || records[0].Timestamp.After(end.Timestamp) || cursor == "" && records[0] != *end {
		// On the first page the latest write is also the closing state.
		return nil
	}
	return &scalarPage{start: start, end: end, records: records, next: next}
}

func decodeScalarRecords(ctx context.Context, d *json.Decoder, from, to time.Time, check numberCheck) ([]Scalar, error) {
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
		p, err := decodeCheckedScalar(raw, check)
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
