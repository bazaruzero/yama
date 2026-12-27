package agent

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
)

// SelfStatus uses the same trusted endpoint and timeouts as database charts.
func (c *Client) SelfStatus(ctx context.Context) (selfmon.Status, error) {
	var status selfmon.Status
	err := c.readSelf(ctx, "", &status, 4<<20)
	if err == nil && (status.PID <= 0 || status.Interval < 1 || status.Started.IsZero() || status.Uptime < 0) {
		err = errors.New("invalid self-monitoring status")
	}
	if hk := status.Housekeeping; err == nil && hk != nil &&
		(hk.RemovedSegments < 0 || hk.DurationMS < 0 || hk.FreedBytes != nil && *hk.FreedBytes < 0) {
		err = errors.New("invalid housekeeping status")
	}
	return status, err
}

// SelfHistory fetches all visible lines of one panel in one aligned response.
func (c *Client) SelfHistory(ctx context.Context, from, to time.Time, names []string) (selfmon.History, error) {
	q := url.Values{"series": names, "from": {from.UTC().Format(time.RFC3339Nano)}, "to": {to.UTC().Format(time.RFC3339Nano)}}
	var h selfmon.History
	if err := c.readSelf(ctx, "/history?"+q.Encode(), &h, 32<<20); err != nil {
		return selfmon.History{}, err
	}
	invalid := errors.New("invalid self-monitoring history")
	usage := len(names) == 1 && names[0] == selfmon.StorageBySource
	if h.StorageState != "" {
		switch h.StorageState {
		case selfmon.StorageDisabled, selfmon.StorageInitializing, selfmon.StorageUnavailable:
		default:
			return selfmon.History{}, invalid
		}
		if !usage || len(h.Times) != 0 || len(h.Sources) != 0 || len(h.Series) != 1 {
			return selfmon.History{}, invalid
		}
	}
	if usage {
		names = []string{selfmon.SelfStorage}
		seen := make(map[string]bool, len(h.Sources))
		for _, d := range h.Sources {
			if d.Validate() != nil || seen[d.ID] {
				return selfmon.History{}, invalid
			}
			seen[d.ID] = true
			names = append(names, d.ID)
		}
		if _, ok := h.Series[selfmon.UnassignedStorage]; ok {
			names = append(names, selfmon.UnassignedStorage)
		}
		if _, ok := h.Series[selfmon.OSStorage]; ok {
			names = append(names, selfmon.OSStorage)
		}
	} else if len(h.Sources) != 0 {
		return selfmon.History{}, invalid
	}
	if h.Times == nil || len(h.Times) > 100000 || len(h.Series) != len(names) {
		return selfmon.History{}, invalid
	}
	for _, name := range names {
		if h.Series[name] == nil || len(h.Series[name]) != len(h.Times) {
			return selfmon.History{}, invalid
		}
		if usage || strings.HasPrefix(name, "hk_") {
			for _, value := range h.Series[name] {
				if value != nil && *value < 0 {
					return selfmon.History{}, invalid
				}
			}
		}
	}
	for i, at := range h.Times {
		if at.Before(from) || at.After(to) || i > 0 && !at.After(h.Times[i-1]) {
			return selfmon.History{}, invalid
		}
	}
	for i, l := range h.Launches {
		if l.Started.Before(from) || l.Started.After(to) || i > 0 && !l.Started.After(h.Launches[i-1].Started) {
			return selfmon.History{}, invalid
		}
	}
	for _, o := range h.Outages {
		if o.From.Before(from) || o.To.After(to) || o.From.After(o.To) {
			return selfmon.History{}, invalid
		}
	}
	return h, nil
}

func (c *Client) readSelf(ctx context.Context, suffix string, target any, limit int64) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/self-monitoring"+suffix, nil)
	if err != nil {
		return err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return HTTPStatusError(resp.StatusCode)
	}
	body := &io.LimitedReader{R: resp.Body, N: limit + 1}
	if err = decodeResponse(body, target); err != nil {
		return err
	}
	if body.N == 0 {
		return errors.New("oversized self-monitoring response")
	}
	return nil
}
