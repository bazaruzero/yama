package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/source"
)

// OSState comes from the same response as the PostgreSQL source descriptor.
type OSState struct{ State, HostID string }

// HostConflict invalidates OS data only. The host may have changed back
// during a read, so even an unchanged current ID invalidates that request.
type HostConflict struct{ Current OSState }

func (*HostConflict) Error() string { return "agent OS host changed" }

// ErrOSQueue means the local deadline elapsed before contacting the agent.
var ErrOSQueue = errors.New("OS history queue wait canceled")
var errOSResponse = errors.New("invalid agent OS response")

func osState(header http.Header) (OSState, bool) {
	states, hosts := header.Values("Yama-OS-Metrics"), header.Values("Yama-OS-Host-ID")
	if len(states) == 1 {
		switch states[0] {
		case "enabled":
			if len(hosts) == 1 && source.ValidID(hosts[0]) {
				return OSState{states[0], hosts[0]}, true
			}
		case "disabled", "unsupported", "unavailable":
			if len(hosts) == 0 {
				return OSState{State: states[0]}, true
			}
		}
	}
	return OSState{State: "unavailable"}, false
}

// SourceWithOS preserves a valid SQL descriptor even when OS is unavailable.
func (c *Client) SourceWithOS(ctx context.Context) (source.Descriptor, OSState, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	desc, header, err := c.discover(ctx)
	if err != nil {
		return source.Descriptor{}, OSState{}, err
	}
	state, _ := osState(header)
	if len(header.Values("Yama-OS-Metrics")) == 0 && len(header.Values("Yama-OS-Host-ID")) == 0 {
		state.State = "unsupported"
	}
	return desc, state, nil
}

func verifyOS(resp *http.Response, sourceID, hostID string) error {
	ids := resp.Header.Values(source.IDHeader)
	if len(ids) != 1 || !source.ValidID(ids[0]) {
		return errOSResponse
	}
	if resp.StatusCode == http.StatusConflict && ids[0] != sourceID {
		return &SourceConflict{CurrentID: ids[0]}
	}
	if ids[0] != sourceID {
		return errOSResponse
	}
	state, valid := osState(resp.Header)
	if !valid {
		return errOSResponse
	}
	if resp.StatusCode == http.StatusConflict || state.State != "enabled" && resp.StatusCode != http.StatusOK {
		return &HostConflict{Current: state}
	}
	if state.HostID != hostID {
		return errOSResponse
	}
	if resp.StatusCode != http.StatusOK {
		return HTTPStatusError(resp.StatusCode)
	}
	return nil
}

// Queue both history routes together, independently of ordinary SQL and
// information requests. The timeout includes admission and body validation.
func (c *Client) readOS(ctx context.Context, sourceID, hostID, path string, q url.Values, decode func(context.Context, []byte) error) error {
	if !source.ValidID(sourceID) || !source.ValidID(hostID) {
		return errors.New("invalid OS selectors")
	}
	timeout := 30 * time.Second
	if c.hc.Timeout > 0 {
		timeout = min(timeout, c.hc.Timeout)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if path != "info" {
		select {
		case c.osSlots <- struct{}{}:
			defer func() { <-c.osSlots }()
		case <-ctx.Done():
			return fmt.Errorf("%w: %w", ErrOSQueue, ctx.Err())
		}
	}
	q.Set("source", sourceID)
	q.Set("host_id", hostID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/os/"+path+"?"+q.Encode(), nil)
	if err != nil {
		return tableTransportError{err}
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return tableTransportError{err}
	}
	defer resp.Body.Close()
	if err := verifyOS(resp, sourceID, hostID); err != nil {
		return err
	}
	if resp.ContentLength > dynamic.MaxHistoryBytes {
		return ErrResponseLimit
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, dynamic.MaxHistoryBytes+1))
	if err != nil {
		return tableTransportError{err}
	}
	if len(body) > dynamic.MaxHistoryBytes {
		return ErrResponseLimit
	}
	if !utf8.Valid(body) {
		return errOSResponse
	}
	err = decode(ctx, body)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

func osBounds(from, to time.Time) url.Values {
	return url.Values{"from": {from.UTC().Format(time.RFC3339Nano)}, "to": {to.UTC().Format(time.RFC3339Nano)}}
}

// OSHistory returns complete frames, including any gaps and measured zeros.
func (c *Client) OSHistory(ctx context.Context, sourceID, hostID string, names []string, family string, from, to time.Time) ([]osmetrics.Sample, error) {
	q := osBounds(from, to)
	if from.After(to) || (len(names) == 0) == (family == "") {
		return nil, errors.New("invalid OS history request")
	}
	if family != "" {
		if !osmetrics.IsFamily(family) {
			return nil, errors.New("invalid OS family")
		}
		q.Set("family", family)
	} else {
		for i, name := range names {
			group := osmetrics.Group(name)
			if (group != "cpu" && group != "memory") || group != osmetrics.Group(names[0]) || slices.Contains(names[:i], name) {
				return nil, errors.New("invalid OS series")
			}
			q.Add("series", name)
		}
	}
	var samples []osmetrics.Sample
	err := c.readOS(ctx, sourceID, hostID, "history", q, func(ctx context.Context, body []byte) error {
		d := json.NewDecoder(bytes.NewReader(body))
		if readHistoryDelimiter(d, '[') != nil {
			return errOSResponse
		}
		keys := make(map[string]bool)
		count := 0
		for d.More() {
			if err := ctx.Err(); err != nil {
				return err
			}
			if len(samples) >= dynamic.MaxSnapshots {
				return ErrResponseLimit
			}
			var sample osmetrics.Sample
			err := decodeHistoryObject(d, []string{"timestamp", "values"}, func(i int) error {
				if i == 0 {
					var stamp string
					if decodeHistoryString(d, &stamp) != nil || !historyTimestamp.MatchString(stamp) || !strings.HasSuffix(stamp, "Z") {
						return errOSResponse
					}
					var err error
					sample.Timestamp, err = time.Parse(time.RFC3339Nano, stamp)
					return err
				}
				var err error
				sample.Values, err = decodeOSValues(d, body, keys, names, family)
				return err
			})
			count += len(sample.Values)
			if errors.Is(err, ErrResponseLimit) || count > dynamic.MaxObservations {
				return ErrResponseLimit
			}
			if err != nil ||
				sample.Timestamp.Before(from) || sample.Timestamp.After(to) ||
				len(samples) > 0 && !sample.Timestamp.After(samples[len(samples)-1].Timestamp) {
				return errOSResponse
			}
			samples = append(samples, sample)
		}
		if readHistoryDelimiter(d, ']') != nil || !endOfJSON(d) {
			return errOSResponse
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return samples, nil
}

func decodeOSValues(d *json.Decoder, body []byte, keys map[string]bool, names []string, family string) (map[string]float64, error) {
	if readHistoryDelimiter(d, '{') != nil {
		return nil, errOSResponse
	}
	values := make(map[string]float64)
	for d.More() {
		offset := d.InputOffset()
		token, err := d.Token()
		key, ok := token.(string)
		if err != nil || !ok || !validOSKey(key, names, family) {
			return nil, errOSResponse
		}
		if strings.ContainsRune(key, utf8.RuneError) {
			raw := bytes.TrimLeft(body[offset:d.InputOffset()], ", \n\r\t")
			if !validHistorySurrogates(raw) {
				return nil, errOSResponse
			}
		}
		keys[key] = true
		if len(keys) > dynamic.MaxCategories {
			return nil, ErrResponseLimit
		}
		if _, duplicate := values[key]; duplicate {
			return nil, errOSResponse
		}
		var value *float64
		if d.Decode(&value) != nil || value == nil || *value < 0 {
			return nil, errOSResponse
		}
		values[key] = *value
	}
	return values, readHistoryDelimiter(d, '}')
}

func validOSKey(key string, names []string, family string) bool {
	if family == "" {
		return slices.Contains(names, key)
	}
	if dynamic.ValidateKey(key) != nil || strings.IndexFunc(key, unicode.IsControl) >= 0 {
		return false
	}
	var suffixes []string
	switch family {
	case "network.traffic", "network.packets":
		suffixes = []string{" IN", " OUT"}
	case "network.errors_drops":
		suffixes = []string{" RX Errors", " TX Errors", " RX Drops", " TX Drops"}
	case "io.utilization":
		return true
	default:
		suffixes = []string{" Read", " Write"}
	}
	for _, suffix := range suffixes {
		if label, ok := strings.CutSuffix(key, suffix); ok && strings.TrimSpace(label) != "" {
			return true
		}
	}
	return false
}

func validOSField(name string, p *Scalar) bool {
	if !osmetrics.IsText(name) {
		return p.Type == "gauge" && p.Value.(float64) >= 0
	}
	if p.Type != "text" {
		return false
	}
	if name == "host.boot_time" {
		stamp := p.Value.(string)
		_, err := time.Parse(time.RFC3339Nano, stamp)
		return err == nil && strings.HasSuffix(stamp, "Z") && historyTimestamp.MatchString(stamp)
	}
	return true
}

// OSInfo returns the available host fields at one inclusive cutoff.
func (c *Client) OSInfo(ctx context.Context, sourceID, hostID string, to time.Time) (map[string]*Scalar, error) {
	q := url.Values{"to": {to.UTC().Format(time.RFC3339Nano)}}
	info := make(map[string]*Scalar)
	err := c.readOS(ctx, sourceID, hostID, "info", q, func(ctx context.Context, body []byte) error {
		d := json.NewDecoder(bytes.NewReader(body))
		if readHistoryDelimiter(d, '{') != nil {
			return errOSResponse
		}
		for d.More() {
			token, err := d.Token()
			name, ok := token.(string)
			var raw json.RawMessage
			if ctx.Err() != nil || err != nil || !ok || osmetrics.Group(name) != "host_info" || info[name] != nil || d.Decode(&raw) != nil {
				return errOSResponse
			}
			p, err := decodeScalar(raw)
			if err != nil || p.Timestamp.After(to) || !validOSField(name, p) {
				return errOSResponse
			}
			info[name] = p
		}
		if readHistoryDelimiter(d, '}') != nil || !endOfJSON(d) {
			return errOSResponse
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return info, nil
}

// OSInfoHistory validates the frozen scalar page before forwarding its JSON.
func (c *Client) OSInfoHistory(ctx context.Context, sourceID, hostID, name string, from, to time.Time, cursor string) (json.RawMessage, error) {
	if !from.Before(to) || osmetrics.Group(name) != "host_info" {
		return nil, errors.New("invalid OS info history request")
	}
	q := osBounds(from, to)
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	var page json.RawMessage
	err := c.readOS(ctx, sourceID, hostID, "info/"+name+"/history", q, func(ctx context.Context, body []byte) error {
		if !decodeScalarPage(ctx, body, from, to, cursor).validReadings(func(p *Scalar) bool { return validOSField(name, p) }) {
			return errOSResponse
		}
		page = body
		return nil
	})
	if err != nil {
		return nil, err
	}
	return page, nil
}
