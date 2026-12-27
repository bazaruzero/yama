package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
)

var (
	// ErrDynamicRange means the agent verified the source and rejected the history size.
	ErrDynamicRange = errors.New("dynamic history range too large")
	// ErrDynamicBusy means the agent verified the source and has no free history slots.
	ErrDynamicBusy = errors.New("dynamic history is busy")
	// ErrDynamicUnsupported means the agent does not serve the dynamic history route.
	ErrDynamicUnsupported = errors.New("dynamic history route is unavailable")
)

// DynamicHistory obtains complete, source-verified family snapshots for the
// inclusive time bounds. An empty slice means there are no snapshots.
func (c *Client) DynamicHistory(ctx context.Context, sourceID, family string, from, to time.Time) ([]dynamic.Snapshot, error) {
	fail := func(err error) ([]dynamic.Snapshot, error) {
		return nil, &Error{Metric: family, Err: err}
	}
	if !source.ValidID(sourceID) {
		return fail(errors.New("invalid source ID"))
	}
	if family == "" || !utf8.ValidString(family) {
		return fail(errors.New("expected a nonempty UTF-8 family name"))
	}
	// The same agent timeout applies to the request, body reads and validation.
	if c.hc.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.hc.Timeout)
		defer cancel()
	}
	query := url.Values{
		"source": {sourceID},
		"family": {family},
		"from":   {from.Format(time.RFC3339Nano)},
		"to":     {to.Format(time.RFC3339Nano)},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/dynamic/snapshots?"+query.Encode(), nil)
	if err != nil {
		return fail(err)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return fail(err)
	}
	defer resp.Body.Close()
	if err := ctx.Err(); err != nil {
		return fail(err)
	}
	if err := verifyResponseSource(resp, sourceID); err != nil {
		return fail(err)
	}
	switch resp.StatusCode {
	case http.StatusNotFound:
		if len(resp.Header.Values(source.IDHeader)) != 0 {
			if err := verifyMatchingSource(resp, sourceID); err != nil {
				return fail(err)
			}
		}
		return fail(ErrDynamicUnsupported)
	case http.StatusUnprocessableEntity, http.StatusServiceUnavailable:
		if err := verifyMatchingSource(resp, sourceID); err != nil {
			return fail(fmt.Errorf("%w: %w", HTTPStatusError(resp.StatusCode), err))
		}
		err := decodeHistoryError(resp)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return fail(ctxErr)
		}
		return fail(fmt.Errorf("%w: %w", HTTPStatusError(resp.StatusCode), err))
	case http.StatusOK:
		snapshots, err := decodeHistory(ctx, resp.Body, family, from, to)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return fail(ctxErr)
		}
		if err != nil {
			return fail(fmt.Errorf("decode dynamic history: %w", err))
		}
		return snapshots, nil
	default:
		return fail(HTTPStatusError(resp.StatusCode))
	}
}

func decodeHistoryError(resp *http.Response) error {
	body := &io.LimitedReader{R: resp.Body, N: dynamic.MaxHistoryBytes + 1}
	d := json.NewDecoder(body)
	var fields [2]string
	err := decodeHistoryObject(d, []string{"code", "error"}, func(i int) error {
		return decodeHistoryString(d, &fields[i])
	})
	if err == nil {
		err = finishHistory(d, body)
	}
	if err != nil {
		return fmt.Errorf("decode agent history error: %w", err)
	}
	if strings.TrimSpace(fields[1]) != "" {
		switch {
		case resp.StatusCode == http.StatusUnprocessableEntity && fields[0] == "dynamic_range_too_large":
			return fmt.Errorf("%w: %s", ErrDynamicRange, fields[1])
		case resp.StatusCode == http.StatusServiceUnavailable && fields[0] == "dynamic_history_busy":
			return fmt.Errorf("%w: %s", ErrDynamicBusy, fields[1])
		}
	}
	return fmt.Errorf("invalid agent history error for status %s", resp.Status)
}

func decodeHistory(ctx context.Context, r io.Reader, family string, from, to time.Time) ([]dynamic.Snapshot, error) {
	body := &io.LimitedReader{R: r, N: dynamic.MaxHistoryBytes + 1}
	d := json.NewDecoder(body)
	var snapshots []dynamic.Snapshot
	err := decodeHistoryObject(d, []string{"family", "snapshots"}, func(i int) (err error) {
		if i == 1 {
			snapshots, err = decodeHistorySnapshots(ctx, d, from, to)
			return err
		}
		var name string
		if err := decodeHistoryString(d, &name); err != nil {
			return err
		}
		if name != family {
			return errors.New("agent response is for a different family")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := finishHistory(d, body); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return snapshots, nil
}

func decodeHistorySnapshots(ctx context.Context, d *json.Decoder, from, to time.Time) ([]dynamic.Snapshot, error) {
	if err := readHistoryDelimiter(d, '['); err != nil {
		return nil, err
	}
	snapshots := []dynamic.Snapshot{}
	categories := make(map[string]struct{})
	observations := 0
	for d.More() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(snapshots) == dynamic.MaxSnapshots {
			return nil, errors.New("agent history contains too many snapshots")
		}
		snapshot, err := decodeHistorySnapshot(d, categories)
		if err != nil {
			return nil, err
		}
		observations += len(snapshot.Observations)
		if observations > dynamic.MaxObservations {
			return nil, errors.New("agent history contains too many observations")
		}
		if snapshot.Timestamp.Before(from) || snapshot.Timestamp.After(to) ||
			(len(snapshots) != 0 && !snapshot.Timestamp.After(snapshots[len(snapshots)-1].Timestamp)) {
			return nil, errors.New("agent history has unordered or out-of-range timestamps")
		}
		snapshots = append(snapshots, snapshot)
	}
	return snapshots, readHistoryDelimiter(d, ']')
}

var historyTimestamp = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,9})?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

func decodeHistorySnapshot(d *json.Decoder, categories map[string]struct{}) (dynamic.Snapshot, error) {
	var snapshot dynamic.Snapshot
	err := decodeHistoryObject(d, []string{"timestamp", "value_type", "observations"}, func(i int) (err error) {
		switch i {
		case 0:
			var timestamp string
			if err := decodeHistoryString(d, &timestamp); err != nil {
				return err
			}
			if !historyTimestamp.MatchString(timestamp) {
				return errors.New("invalid dynamic history timestamp")
			}
			snapshot.Timestamp, err = time.Parse(time.RFC3339Nano, timestamp)
			return err
		case 1:
			var valueType string
			if err := decodeHistoryString(d, &valueType); err != nil {
				return err
			}
			snapshot.ValueType = dynamic.ValueType(valueType)
			if snapshot.ValueType != dynamic.Gauge && snapshot.ValueType != dynamic.Counter {
				return errors.New("invalid dynamic history value type")
			}
			return nil
		default:
			snapshot.Observations, err = decodeHistoryObservations(d, categories)
			return err
		}
	})
	return snapshot, err
}

func decodeHistoryObservations(d *json.Decoder, categories map[string]struct{}) ([]dynamic.Observation, error) {
	if err := readHistoryDelimiter(d, '['); err != nil {
		return nil, err
	}
	observations := []dynamic.Observation{}
	for d.More() {
		if len(observations) == dynamic.MaxRows {
			return nil, errors.New("agent snapshot contains too many observations")
		}
		var key string
		var value *float64
		err := decodeHistoryObject(d, []string{"key", "value"}, func(i int) error {
			if i == 0 {
				return decodeHistoryString(d, &key)
			}
			return d.Decode(&value)
		})
		if err != nil {
			return nil, err
		}
		if err := dynamic.ValidateKey(key); err != nil {
			return nil, err
		}
		if value == nil {
			return nil, errors.New("missing numeric value in dynamic history")
		}
		if len(observations) != 0 && observations[len(observations)-1].Key >= key {
			return nil, errors.New("agent observations are not strictly sorted by category key")
		}
		categories[key] = struct{}{}
		if len(categories) > dynamic.MaxCategories {
			return nil, errors.New("agent history contains too many categories")
		}
		observations = append(observations, dynamic.Observation{Key: key, Value: *value})
	}
	return observations, readHistoryDelimiter(d, ']')
}

func decodeHistoryObject(d *json.Decoder, fields []string, readField func(int) error) error {
	if err := readHistoryDelimiter(d, '{'); err != nil {
		return err
	}
	var seen uint
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return err
		}
		name, ok := key.(string)
		if !ok {
			return errors.New("invalid agent history field")
		}
		i := slices.Index(fields, name)
		if i < 0 || seen&(1<<i) != 0 {
			return fmt.Errorf("invalid or duplicate agent history field %q", name)
		}
		seen |= 1 << i
		if err := readField(i); err != nil {
			return err
		}
	}
	if seen != (1<<len(fields))-1 {
		return errors.New("agent history object is incomplete")
	}
	return readHistoryDelimiter(d, '}')
}

func decodeHistoryString(d *json.Decoder, value *string) error {
	var raw json.RawMessage
	if err := d.Decode(&raw); err != nil {
		return err
	}
	if raw[0] != '"' || !utf8.Valid(raw) {
		return errors.New("expected a UTF-8 string in agent history")
	}
	if err := json.Unmarshal(raw, value); err != nil {
		return err
	}
	if strings.ContainsRune(*value, utf8.RuneError) && !validHistorySurrogates(raw) {
		return errors.New("invalid Unicode escape in agent history")
	}
	return nil
}

// encoding/json substitutes U+FFFD for unpaired surrogates. Exact names and
// keys require rejecting those escapes while preserving real U+FFFD.
func validHistorySurrogates(raw []byte) bool {
	for i := 1; i < len(raw)-1; i++ {
		if raw[i] != '\\' {
			continue
		}
		i++
		if raw[i] != 'u' {
			continue
		}
		code, _ := strconv.ParseUint(string(raw[i+1:i+5]), 16, 16)
		i += 4
		switch {
		case code >= 0xdc00 && code <= 0xdfff:
			return false
		case code >= 0xd800 && code <= 0xdbff:
			if i+6 >= len(raw) || raw[i+1] != '\\' || raw[i+2] != 'u' {
				return false
			}
			low, _ := strconv.ParseUint(string(raw[i+3:i+7]), 16, 16)
			if low < 0xdc00 || low > 0xdfff {
				return false
			}
			i += 6
		}
	}
	return true
}

func readHistoryDelimiter(d *json.Decoder, delim json.Delim) error {
	token, err := d.Token()
	if err != nil {
		return err
	}
	if token != delim {
		return fmt.Errorf("expected %q in agent history", delim)
	}
	return nil
}

func finishHistory(d *json.Decoder, body *io.LimitedReader) error {
	_, err := d.Token()
	switch {
	case body.N <= 0:
		return errors.New("agent history exceeds its response byte limit")
	case err == io.EOF:
		return nil
	case err == nil:
		return errors.New("unexpected content after agent history response")
	default:
		return err
	}
}
