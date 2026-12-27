package api

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/store"
)

type failedReader struct{ *store.ScopedStore }

func (failedReader) VisitPoints(_ context.Context, _ string, _, _ time.Time, visit func(store.Point) error) error {
	if err := visit(store.Point{Timestamp: fixedNow, Value: 12345}); err != nil {
		return err
	}
	return errors.New("secret")
}
func (failedReader) VisitSnapshots(context.Context, string, time.Time, time.Time, func(dynamic.Snapshot) error) error {
	return errors.New("secret")
}

type failedDeadline struct{ *httptest.ResponseRecorder }

func (failedDeadline) SetWriteDeadline(time.Time) error { return errors.New("secret") }

func TestAPIDiagnosticsOmitPrivateData(t *testing.T) {
	st := failedReader{scope(t, newTestDB(t), "fixture")}
	for _, tc := range []struct {
		path, event string
		deadline    bool
	}{
		{"/api/v1/metrics/private/data", "metric_read_failed", false},
		{historyPath + "?family=private", "dynamic_history_failed", false},
		{historyPath + "?family=private", "write_deadline_failed", true},
	} {
		var out bytes.Buffer
		log, _ := logging.New(config.LogConfig{Level: "debug"}, "fixture", &out)
		handler := NewServer(st, log.With("component", "api")).Handler()
		rec := httptest.NewRecorder()
		var w http.ResponseWriter = rec
		if tc.deadline {
			w = failedDeadline{rec}
		}
		handler.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if tc.event == "metric_read_failed" && rec.Body.String() != "{\"error\":\"internal error\"}\n" {
			t.Errorf("late failure returned %q, want only a safe JSON error", rec.Body)
		}
		got := out.String()
		if rec.Code != 500 || !strings.Contains(got, "event="+tc.event) || !strings.Contains(got, "cause=") || strings.Contains(got, "private") || strings.Contains(got, "secret") {
			t.Errorf("status=%d diagnostic=%s", rec.Code, got)
		}
	}
}
