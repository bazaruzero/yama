package agent

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
)

const (
	opening   = `{"timestamp":"2026-09-15T15:00:00.000000123Z","type":"text","value":"before"}`
	zero      = `{"timestamp":"2026-09-15T15:00:01.000000123Z","type":"counter","value":0}`
	blank     = `{"timestamp":"2026-09-15T15:00:01.000000123Z","type":"text","value":""}`
	emptyPage = `{"at_start":null,"at_end":null,"records":[],"next":""}`
	absent    = `{"error":"no stored value"}`
)

func tableClient(t *testing.T, status int, body string, ids ...string) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		for _, id := range ids {
			w.Header().Add(source.IDHeader, id)
		}
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return clientFor(t, server.URL, 5*time.Second)
}

func TestTableRequests(t *testing.T) {
	const name = " db.version/old?&% "
	const path = "/api/v1/metrics/%20db.version%2Fold%3F&%25%20/"
	const cursor = "opaque_X4-y"
	const second = `{"at_start":` + opening + `,"at_end":` + zero + `,"records":[` + blank + `],"next":""}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		want := url.Values{"source": {historyID}, "to": {"2026-09-15T15:00:01.000000123Z"}}
		w.Header().Set(source.IDHeader, historyID)
		switch r.URL.EscapedPath() {
		case path + "latest":
			io.WriteString(w, zero)
		case path + "history":
			want.Set("from", "2026-09-15T15:00:00.000000123Z")
			want.Set("cursor", cursor)
			io.WriteString(w, second)
		default:
			t.Errorf("unexpected path %s", r.URL.EscapedPath())
		}
		if r.Method != "GET" || !reflect.DeepEqual(r.URL.Query(), want) {
			t.Errorf("request %s %s, want GET with %v", r.Method, r.URL, want)
		}
	}))
	defer server.Close()
	c := clientFor(t, server.URL, time.Second)
	to := historyTo.In(time.FixedZone("east", 3600))
	got, err := c.SourceLatest(t.Context(), historyID, name, to)
	if err != nil || got == nil || !got.Timestamp.Equal(historyTo) || got.Type != "counter" || got.Value != float64(0) {
		t.Fatalf("zero latest = %+v, err = %v", got, err)
	}
	page, err := c.SourceHistory(t.Context(), historyID, name, historyFrom, to, cursor)
	if err != nil || string(page) != second {
		t.Fatalf("history = %s, err = %v", page, err)
	}
}

func TestSourceLatestValues(t *testing.T) {
	for _, tc := range []struct {
		body, kind string
		want       any
	}{
		{blank, "text", ""},
		{`{"timestamp":"2000-01-01T00:00:00Z","value":" <script>\n ","type":"text"}`, "text", " <script>\n "},
		{`{"type":"gauge","timestamp":"2026-09-15T15:00:00Z","value":-0.5}`, "gauge", -0.5},
	} {
		got, err := tableClient(t, 200, tc.body, historyID).SourceLatest(t.Context(), historyID, "role", historyTo)
		if err != nil || got == nil || got.Type != tc.kind || got.Value != tc.want {
			t.Errorf("latest = %+v, err = %v, want %s %v", got, err, tc.kind, tc.want)
		}
	}
	got, err := tableClient(t, 404, absent, historyID).SourceLatest(t.Context(), historyID, "role", historyTo)
	if err != nil || got != nil {
		t.Errorf("source-confirmed absence = %+v, err = %v", got, err)
	}
}

func TestSourceHistoryErrorProof(t *testing.T) {
	other := strings.Repeat("a", 64)
	for _, tc := range []struct {
		status     int
		ids        []string
		recognized bool
	}{
		{422, []string{historyID}, true},
		{422, nil, false},
		{422, []string{other}, false},
		{422, []string{historyID, historyID}, false},
		{404, nil, true},
		{404, []string{other}, false},
	} {
		client := tableClient(t, tc.status, "secret", tc.ids...)
		raw, err := client.SourceHistory(t.Context(), historyID, "role", historyFrom, historyTo, "")
		if err == nil || raw != nil || errors.Is(err, HTTPStatusError(tc.status)) != tc.recognized || strings.Contains(err.Error(), "secret") {
			t.Errorf("status %d, proof %v: history = %s, error = %v", tc.status, tc.ids, raw, err)
		}
	}
}

func TestSourceLatestRejectsInvalidReadings(t *testing.T) {
	for _, raw := range []string{
		`null`, `{}`, zero + `{}`, zero[:len(zero)-1],
		strings.Replace(zero, "123Z", "124Z", 1),
		strings.Replace(zero, "123Z", "1231Z", 1),
		strings.Replace(zero, "counter", "dynamic", 1),
		strings.Replace(zero, `"value":0`, `"value":1e600`, 1),
		strings.Replace(zero, `"value":0`, `"value":null`, 1),
		strings.Replace(zero, `"value":0`, `"value":"0"`, 1),
		strings.Replace(zero, `"value":0`, `"value":0,"value":1`, 1),
		strings.Replace(zero, `"value":0`, `"secret":0`, 1),
		strings.Replace(blank, `""`, `true`, 1),
		strings.Replace(blank, `""`, `"\ud800"`, 1),
		strings.Replace(blank, `""`, "\"\xff\"", 1),
	} {
		got, err := tableClient(t, 200, raw, historyID).SourceLatest(t.Context(), historyID, "role", historyTo)
		if got != nil || err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("invalid %q returned %+v and %v", raw, got, err)
		}
	}
}

func TestTableSourceProof(t *testing.T) {
	other := strings.Repeat("a", 64)
	for _, tc := range []struct {
		name     string
		status   int
		ids      []string
		body     string
		conflict bool
	}{
		{"missing header", 200, nil, "", false},
		{"wrong source", 200, []string{other}, "", false},
		{"double header", 200, []string{historyID, historyID}, "", false},
		{"legacy 404", 404, nil, "404 page not found", false},
		{"unverified absence", 404, nil, absent, false},
		{"wrong absence", 404, []string{other}, absent, false},
		{"invalid absence", 404, []string{historyID}, "404 page not found", false},
		{"private agent failure", 404, []string{historyID}, `{"error":"secret"}`, false},
		{"conflict", 409, []string{other}, "", true},
		{"spurious conflict", 409, []string{historyID}, "", false},
		{"status", 500, nil, "secret", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check := func(err error) {
				t.Helper()
				conflict, ok := errors.AsType[*SourceConflict](err)
				if err == nil || ok != tc.conflict || (ok && conflict.CurrentID != other) || strings.Contains(err.Error(), "secret") {
					t.Errorf("source verification failure = %v, want conflict %v", err, tc.conflict)
				}
				if tc.status == 500 && !errors.Is(err, HTTPStatusError(500)) {
					t.Errorf("lost HTTP status: %v", err)
				}
			}
			latest, page := tc.body, tc.body
			if tc.status == 200 {
				latest, page = blank, emptyPage
			}
			got, err := tableClient(t, tc.status, latest, tc.ids...).SourceLatest(t.Context(), historyID, "role", historyTo)
			check(err)
			raw, err := tableClient(t, tc.status, page, tc.ids...).SourceHistory(t.Context(), historyID, "role", historyFrom, historyTo, "")
			check(err)
			if got != nil || raw != nil {
				t.Error("failure returned unverified readings")
			}
		})
	}
}

func TestSourceHistoryPages(t *testing.T) {
	page := func(start, end, records, next string) string {
		return fmt.Sprintf(`{"at_start":%s,"at_end":%s,"records":[%s],"next":%q}`, start, end, records, next)
	}
	records := zero
	for i := 24; i > 0; i-- {
		records += fmt.Sprintf(`,{"timestamp":"2026-09-15T15:00:00.%02dZ","type":"gauge","value":-1}`, i)
	}
	for _, raw := range []string{
		emptyPage,
		page(opening, opening, "", ""),
		page("null", zero, zero+","+blank, ""),
		page(opening, zero, records, "opaque_cursor"),
	} {
		got, err := tableClient(t, 200, raw, historyID).SourceHistory(t.Context(), historyID, "role", historyFrom, historyTo, "")
		if err != nil || string(got) != raw {
			t.Errorf("history = %s, error = %v, want %s", got, err, raw)
		}
	}
	newer := strings.Replace(zero, "123Z", "124Z", 1)
	older := strings.Replace(zero, "123Z", "122Z", 1)
	for _, tc := range []struct{ name, raw string }{
		{"truncated", emptyPage[:len(emptyPage)-1]},
		{"trailing", emptyPage + `{}`},
		{"missing field", `{"at_end":null,"records":[],"next":""}`},
		{"duplicate field", strings.Replace(emptyPage, `"next"`, `"next":"","next"`, 1)},
		{"null records", strings.Replace(emptyPage, "[]", "null", 1)},
		{"null continuation", strings.Replace(emptyPage, `""`, "null", 1)},
		{"null point", page("null", zero, "null", "")},
		{"late start", page(zero, zero, zero, "")},
		{"late end", page(opening, newer, newer, "")},
		{"missing opening", page("null", opening, "", "")},
		{"start repeated", page(opening, opening, opening, "")},
		{"missing closing", page(opening, "null", zero, "")},
		{"missing records", page(opening, zero, "", "")},
		{"inconsistent closing", page(opening, zero, older, "")},
		{"reversed", page(opening, zero, zero+","+older+","+blank, "")},
		{"same kind tie", page(opening, zero, zero+","+zero, "")},
		{"third tie", page(opening, zero, zero+","+blank+","+zero, "")},
		{"26 records", page(opening, zero, records+","+strings.Replace(older, "01.000000122", "00.000000124", 1), "")},
		{"stray cursor", page("null", zero, zero, "cursor")},
		{"invalid point", page(opening, zero, zero+","+strings.Replace(blank, `""`, "false", 1), "")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tableClient(t, 200, tc.raw, historyID).SourceHistory(t.Context(), historyID, "role", historyFrom, historyTo, "")
			if got != nil || err == nil {
				t.Errorf("malformed page returned %s and %v", got, err)
			}
		})
	}
}

func TestTableReadLimits(t *testing.T) {
	c := tableClient(t, 200, emptyPage+strings.Repeat(" ", dynamic.MaxHistoryBytes+1-len(emptyPage)), historyID)
	if raw, err := c.SourceHistory(t.Context(), historyID, "role", historyFrom, historyTo, ""); raw != nil || err == nil {
		t.Fatal("accepted oversized history")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := c.SourceLatest(ctx, historyID, "role", historyTo); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled latest = %v", err)
	}
	if _, err := c.SourceHistory(ctx, historyID, "role", historyFrom, historyTo, "secret"); !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), "secret") {
		t.Errorf("canceled history = %v", err)
	}
}
