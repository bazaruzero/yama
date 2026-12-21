package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/source"
)

var osHost = strings.Repeat("a", 64)

func osClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	return clientFor(t, server.URL, 5*time.Second)
}

func osProof(w http.ResponseWriter, id, host string) {
	w.Header().Set(source.IDHeader, id)
	w.Header().Set("Yama-OS-Metrics", "enabled")
	w.Header().Set("Yama-OS-Host-ID", host)
}

func TestOSDiscovery(t *testing.T) {
	desc, _ := source.New("db", 5432, "orders")
	for _, tc := range []struct{ state, host, want string }{
		{"", "", "unsupported"},
		{"disabled", "", "disabled"},
		{"unsupported", "", "unsupported"},
		{"unavailable", "", "unavailable"},
		{"enabled", osHost, "enabled"},
		{"enabled", "short", "unavailable"},
		{"disabled", osHost, "unavailable"},
	} {
		var calls atomic.Int32
		c := osClient(t, func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			if r.URL.Path != "/api/v1/source" {
				t.Error(r.URL.Path)
			}
			if tc.state != "" {
				w.Header().Set("Yama-OS-Metrics", tc.state)
			}
			if tc.host != "" {
				w.Header().Set("Yama-OS-Host-ID", tc.host)
			}
			json.NewEncoder(w).Encode(desc)
		})
		got, state, err := c.SourceWithOS(t.Context())
		if err != nil || got.ID != desc.ID || state.State != tc.want || (state.HostID == osHost) != (tc.want == "enabled") ||
			calls.Load() != 1 {
			t.Errorf("%+v => %+v %v %v", tc, got, state, err)
		}
	}
}

const osFirst = `{"timestamp":"2026-09-15T15:00:00.000000123Z","values":{"cpu.user":0}}`
const osLast = `{"timestamp":"2026-09-15T15:00:01.000000123Z","values":{}}`

func TestOSHistory(t *testing.T) {
	var labels []string
	for i := range 513 {
		labels = append(labels, fmt.Sprintf(`"eth%d IN":1`, i))
	}
	for _, tc := range []struct {
		body, family string
		valid        bool
	}{
		{"[" + osFirst + "," + osLast + "]", "", true},
		{"[" + osFirst + "," + osLast, "", false},
		{"[" + osLast + "," + osFirst + "]", "", false},
		{"[" + osFirst + "," + osFirst + "]", "", false},
		{"[" + strings.Replace(osFirst, "cpu.user", "cpu.system", 1) + "]", "", false},
		{"[" + strings.Replace(osFirst, ":0}", ":null}", 1) + "]", "", false},
		{"[" + strings.Replace(osFirst, ":0}", `:0,"cpu.user":1}`, 1) + "]", "", false},
		{"[" + strings.Replace(osFirst, `"cpu.user":0`, `"eth0 OUT":0`, 1) + "]", "network.traffic", true},
		{"[" + strings.Replace(osFirst, `"cpu.user":0`, `"eth0 OUT":-1`, 1) + "]", "network.traffic", false},
		{"[" + strings.Replace(osFirst, "cpu.user", "eth0 RX Errors", 1) + "]", "network.traffic", false},
		{"[" + strings.Replace(osFirst, "cpu.user", `eth\ud800 IN`, 1) + "]", "network.traffic", false},
		{"[" + strings.Replace(osFirst, "cpu.user", `eth\n IN`, 1) + "]", "network.traffic", false},
		{"[" + strings.Replace(osFirst, `"cpu.user":0`, strings.Join(labels, ","), 1) + "]", "network.traffic", false},
	} {
		c := osClient(t, func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if r.URL.Path != "/api/v1/os/history" || q.Get("host_id") != osHost || q.Get("source") != historyID ||
				q.Get("family") != tc.family || (q.Get("series") == "cpu.user") != (tc.family == "") ||
				q.Get("from") != historyFrom.Format(time.RFC3339Nano) || q.Get("to") != historyTo.Format(time.RFC3339Nano) {
				t.Error(r.URL)
			}
			osProof(w, historyID, osHost)
			fmt.Fprint(w, tc.body)
		})
		var names []string
		if tc.family == "" {
			names = []string{"cpu.user"}
		}
		samples, err := c.OSHistory(t.Context(), historyID, osHost, names, tc.family, historyFrom, historyTo)
		if !tc.valid {
			if len(samples) != 0 || err == nil {
				t.Errorf("accepted %.100s, %v", tc.body, err)
			}
		} else if err != nil || len(samples) == 0 || len(samples[0].Values) != 1 || tc.family == "" && (len(samples) != 2 ||
			samples[1].Values == nil || len(samples[1].Values) != 0) {
			t.Errorf("lost zero or gap: %v %v", samples, err)
		}
	}
}

func TestOSProof(t *testing.T) {
	for _, tc := range []struct {
		status           int
		id, host, change string
	}{
		{200, historyID, "", ""},
		{200, "", osHost, ""},
		{200, historyID, historyID, ""},
		{409, historyID, historyID, "host"},
		{409, historyID, osHost, "host"},
		{409, osHost, historyID, "source"},
		{409, "", osHost, ""},
	} {
		c := osClient(t, func(w http.ResponseWriter, r *http.Request) {
			osProof(w, tc.id, tc.host)
			w.WriteHeader(tc.status)
			fmt.Fprint(w, "{}")
		})
		got, err := c.OSInfo(t.Context(), historyID, osHost, historyTo)
		_, sql := errors.AsType[*SourceConflict](err)
		_, host := errors.AsType[*HostConflict](err)
		if got != nil || err == nil || sql != (tc.change == "source") || host != (tc.change == "host") {
			t.Errorf("%+v => %v %v", tc, got, err)
		}
	}
}

func TestOSInfo(t *testing.T) {
	for _, tc := range []struct {
		body  string
		valid bool
	}{
		{`{"host.kernel":` + opening + "}", true},
		{`{"host.kernel":` + zero + "}", false},
		{`{"host.cpu":` + opening + "}", false},
		{`{"host.kernel":` + blank + "}", false},
		{`{"host.boot_time":` + opening + "}", false},
		{`{"host.other":` + opening + "}", false},
	} {
		c := osClient(t, func(w http.ResponseWriter, r *http.Request) {
			osProof(w, historyID, osHost)
			if r.URL.Path != "/api/v1/os/info" || r.URL.Query().Get("to") != historyFrom.Format(time.RFC3339Nano) {
				t.Error(r.URL)
			}
			fmt.Fprint(w, tc.body)
		})
		info, err := c.OSInfo(t.Context(), historyID, osHost, historyFrom)
		if (err == nil) != tc.valid || tc.valid && (info["host.kernel"] == nil || info["host.kernel"].Value != "before") ||
			err != nil && info != nil {
			t.Errorf("%v %v", info, err)
		}
	}
	for _, record := range []string{blank, zero} {
		page := `{"at_start":` + opening + `,"at_end":` + record + `,"records":[` + record + `],"next":""}`
		c := osClient(t, func(w http.ResponseWriter, r *http.Request) {
			osProof(w, historyID, osHost)
			if r.URL.Path != "/api/v1/os/info/host.kernel/history" || r.URL.Query().Get("cursor") != "opaque&" {
				t.Error(r.URL)
			}
			fmt.Fprint(w, page)
		})
		got, err := c.OSInfoHistory(t.Context(), historyID, osHost, "host.kernel", historyFrom, historyTo, "opaque&")
		if record == blank && (err != nil || string(got) != page) || record == zero && (err == nil || got != nil) {
			t.Errorf("%s %v", got, err)
		}
	}
}

func TestOSReadLimits(t *testing.T) {
	c := osClient(t, func(w http.ResponseWriter, r *http.Request) {
		osProof(w, historyID, osHost)
		if r.URL.Path == "/api/v1/os/info" {
			w.Header().Set("Content-Length", "33554433")
			fmt.Fprint(w, "{}")
			return
		}
		<-r.Context().Done()
	})
	if got, err := c.OSInfo(t.Context(), historyID, osHost, historyFrom); err == nil || got != nil {
		t.Errorf("oversized data %v %v", got, err)
	}
	c.hc.Timeout = 50 * time.Millisecond
	if got, err := c.OSHistory(t.Context(), historyID, osHost, nil, "io.iops", historyFrom, historyTo); !errors.Is(err, context.DeadlineExceeded) ||
		got != nil {
		t.Errorf("deadline %v %v", got, err)
	}
}

func TestOSQueue(t *testing.T) {
	started := make(chan struct{}, 3)
	release := make(chan struct{})
	c := osClient(t, func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-release
		osProof(w, historyID, osHost)
		fmt.Fprint(w, "[]")
	})
	done := make(chan error, 2)
	for range 2 {
		go func() {
			_, err := c.OSHistory(t.Context(), historyID, osHost, nil, "io.iops", historyFrom, historyTo)
			done <- err
		}()
	}
	for range 2 {
		select {
		case <-started:
		case <-time.After(time.Second):
			close(release)
			t.Fatal("two reads failed to start")
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	_, err := c.OSInfoHistory(ctx, historyID, osHost, "host.kernel", historyFrom, historyTo, "")
	close(release)
	if len(started) != 0 || !errors.Is(err, ErrOSQueue) {
		t.Errorf("history was not queued: %v", err)
	}
	for range 2 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
}

func TestOSStorage(t *testing.T) {
	c := osClient(t, func(w http.ResponseWriter, r *http.Request) {
		val := 23.0
		json.NewEncoder(w).Encode(selfmon.History{Times: []time.Time{historyFrom}, Series: map[string][]*float64{
			selfmon.SelfStorage: {&val}, selfmon.OSStorage: {&val},
		}})
	})
	h, err := c.SelfHistory(t.Context(), historyFrom, historyTo, []string{selfmon.StorageBySource})
	if err != nil || len(h.Series) != 2 {
		t.Errorf("logical OS data %v %v", h, err)
	}
}
