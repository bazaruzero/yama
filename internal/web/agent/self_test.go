package agent

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/source"
)

func TestHousekeepingResponses(t *testing.T) {
	at := time.Now().UTC()
	badSize := int64(-1)
	for _, tc := range []struct {
		name  string
		hk    *selfmon.HousekeepingStatus
		valid bool
	}{
		{"older agent", nil, true},
		{"disabled", &selfmon.HousekeepingStatus{}, true},
		{"enabled", &selfmon.HousekeepingStatus{Enabled: true, LastCheck: at}, true},
		{"negative size", &selfmon.HousekeepingStatus{Enabled: true, FreedBytes: &badSize}, false},
		{"negative segments", &selfmon.HousekeepingStatus{Enabled: true, RemovedSegments: -1}, false},
		{"negative duration", &selfmon.HousekeepingStatus{Enabled: true, DurationMS: -1}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				json.NewEncoder(w).Encode(selfmon.Status{PID: 1, Interval: 5, Launch: selfmon.Launch{Started: at}, Housekeeping: tc.hk})
			}))
			defer server.Close()
			c := Client{baseURL: server.URL, hc: server.Client()}
			s, err := c.SelfStatus(t.Context())
			if (err == nil) != tc.valid || (s.Housekeeping == nil) != (tc.hk == nil) {
				t.Errorf("status: %+v, %v", s, err)
			}
		})
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		val := -1.0
		json.NewEncoder(w).Encode(selfmon.History{Times: []time.Time{at}, Series: map[string][]*float64{"hk_active": {&val}}})
	}))
	defer server.Close()
	c := Client{baseURL: server.URL, hc: server.Client()}
	if _, err := c.SelfHistory(t.Context(), at, at, []string{"hk_active"}); err == nil {
		t.Error("accepted a negative segment count")
	}
}

func TestLogicalHistoryValidation(t *testing.T) {
	d, _ := source.New("db", 5432, "orders")
	wrong := d
	wrong.Database = "other"
	at := time.Now().UTC()
	for _, tc := range []struct {
		name    string
		sources []source.Descriptor
		amount  float64
		valid   bool
	}{
		{"valid", []source.Descriptor{d}, 1, true},
		{"missing", nil, 1, false},
		{"forged", []source.Descriptor{wrong}, 1, false},
		{"duplicate", []source.Descriptor{d, d}, 1, false},
		{"negative", []source.Descriptor{d}, -1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				json.NewEncoder(w).Encode(selfmon.History{Times: []time.Time{at}, Sources: tc.sources, Series: map[string][]*float64{
					selfmon.SelfStorage: {&tc.amount}, d.ID: {&tc.amount},
				}})
			}))
			defer server.Close()
			c := Client{baseURL: server.URL, hc: server.Client()}
			_, err := c.SelfHistory(t.Context(), at, at, []string{selfmon.StorageBySource})
			if (err == nil) != tc.valid {
				t.Errorf("valid=%v, err=%v", tc.valid, err)
			}
		})
	}
}

func TestStorageStateValidation(t *testing.T) {
	at := time.Now()
	for _, tc := range []struct {
		state, query, key string
		valid             bool
	}{
		{"initializing", "storage_by_source", "self_monitoring", true},
		{"disabled", "storage_by_source", "self_monitoring", true},
		{"unavailable", "storage_by_source", "self_monitoring", true},
		{"unavailable", "cpu_total", "cpu_total", false},
		{"unknown", "storage_by_source", "self_monitoring", false},
		{"disabled", "cpu_total", "cpu_total", false},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			json.NewEncoder(w).Encode(map[string]any{"storage_state": tc.state, "times": []string{}, "series": map[string][]float64{tc.key: {}}})
		}))
		c := Client{baseURL: server.URL, hc: server.Client()}
		_, err := c.SelfHistory(t.Context(), at, at, []string{tc.query})
		server.Close()
		if (err == nil) != tc.valid {
			t.Errorf("invalid state handling %v %v", tc, err)
		}
	}
}

func TestUnavailableStorageRejectsSamples(t *testing.T) {
	at := time.Now().UTC()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"storage_state": "unavailable", "times": []time.Time{at},
			"series": map[string][]float64{"self_monitoring": {1}},
		})
	}))
	defer server.Close()
	c := Client{baseURL: server.URL, hc: server.Client()}
	if _, err := c.SelfHistory(t.Context(), at, at, []string{selfmon.StorageBySource}); err == nil {
		t.Error("accepted a sample while accounting was unavailable")
	}
}
