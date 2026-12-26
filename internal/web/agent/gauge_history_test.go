package agent

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/source"
)

func TestGaugeHistory(t *testing.T) {
	const before = `{"timestamp":"2026-09-15T14:50:00Z","type":"gauge","value":200000000}`
	const later = `{"timestamp":"2026-09-15T15:00:00.5Z","type":"gauge","value":400000000}`
	initial := Point{Timestamp: historyFrom, Value: 200000000}
	changed := Point{Timestamp: time.Date(2026, 9, 15, 15, 0, 0, 500000000, time.UTC), Value: 400000000}
	for _, tc := range []struct {
		name, start, end, records string
		want                      []Point
		invalid                   bool
	}{
		{"sparse", before, before, "", []Point{initial}, false},
		{"change", before, later, later, []Point{initial, changed}, false},
		{"no opening", "null", later, later, []Point{changed}, false},
		{"empty", "null", "null", "", nil, false},
		{"text opening", opening, later, later, nil, true},
		{"counter", before, zero, zero, nil, true},
		{"mixed", before, zero, zero + "," + later, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := fmt.Sprintf(`{"at_start":%s,"at_end":%s,"records":[%s],"next":""}`, tc.start, tc.end, tc.records)
			c := tableClient(t, 200, raw, historyID)
			got, err := c.SourceGaugeHistory(t.Context(), historyID, "freeze", historyFrom, historyTo, &GaugeBudget{})
			if !reflect.DeepEqual(got, tc.want) || (err != nil) != tc.invalid {
				t.Errorf("history=%v err=%v", got, err)
			}
		})
	}
}

func TestGaugeHistoryPageConsistency(t *testing.T) {
	var points []string
	for i := 99; i > 0; i-- {
		points = append(points, fmt.Sprintf(`{"timestamp":"2026-09-15T15:00:00.%02dZ","type":"gauge","value":%d}`, i, i))
	}
	page := func(records []string, cursor string) string {
		return fmt.Sprintf(`{"at_start":null,"at_end":%s,"records":[%s],"next":%q}`, points[0], strings.Join(records, ","), cursor)
	}
	last := page(points[25:26], "")
	for _, tc := range []struct {
		name, second, third string
		valid               bool
	}{
		{"complete", last, "", true},
		{"overlap", page(points[24:26], ""), "", false},
		{"new opening", strings.Replace(last, "null", `{"timestamp":"2026-09-15T14:59:00Z","type":"gauge","value":5}`, 1), "", false},
		{"new closing", strings.Replace(last, points[0], points[1], 1), "", false},
		{"malformed", last[:len(last)-1], "", false},
		{"cursor cycle", page(points[25:50], "older"), page(points[50:75], "next"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set(source.IDHeader, historyID)
				switch r.URL.Query().Get("cursor") {
				case "":
					fmt.Fprint(w, page(points[:25], "next"))
				case "next":
					fmt.Fprint(w, tc.second)
				case "older":
					fmt.Fprint(w, tc.third)
				default:
					t.Error("unexpected page request")
				}
			}))
			defer s.Close()
			c := clientFor(t, s.URL, time.Second)
			got, err := c.SourceGaugeHistory(t.Context(), historyID, "freeze", historyFrom, historyTo, &GaugeBudget{})
			if tc.valid {
				if err != nil || len(got) != 26 || got[0].Value != 74 || got[25].Value != 99 {
					t.Errorf("history=%v err=%v", got, err)
				}
			} else if err == nil || got != nil {
				t.Errorf("partial history=%v err=%v", got, err)
			}
		})
	}
}

func TestGaugeHistoryLimits(t *testing.T) {
	c := tableClient(t, 200, emptyPage, historyID)
	budget := &GaugeBudget{}
	for range 64 {
		if _, err := c.SourceGaugeHistory(t.Context(), historyID, "freeze", historyFrom, historyTo, budget); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.SourceGaugeHistory(t.Context(), historyID, "failsafe", historyFrom, historyTo, budget); !errors.Is(err, ErrGaugeRange) {
		t.Errorf("shared budget error=%v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := c.SourceGaugeHistory(ctx, historyID, "freeze", historyFrom, historyTo, &GaugeBudget{}); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled history error=%v", err)
	}
}

func TestReportChartStatusSeparateFromNumericHistory(t *testing.T) {
	const reading = `{"timestamp":"2026-09-15T15:00:00Z","type":"text","value":"ok"}`
	c := tableClient(t, 200, `{"at_start":`+reading+`,"at_end":`+reading+`,"records":[],"next":""}`, historyID)
	rows, err := c.SourceStatusHistory(t.Context(), historyID, "state", historyFrom, historyTo)
	if err != nil || len(rows) != 1 || rows[0].Value != "ok" {
		t.Fatalf("text status failed: %v", err)
	}
	if _, err := c.SourceNumericHistory(t.Context(), historyID, "state", historyFrom, historyTo, "text"); !errors.Is(err, ErrNumericType) {
		t.Fatalf("numeric chart accepted a text input: %v", err)
	}
}
