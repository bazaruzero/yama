package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/bazaruzero/yama/internal/web/config"
)

func TestDirectoryInitialTables(t *testing.T) {
	h := directoryHandler(t, map[string]config.AgentConfig{
		"replica": {Host: "east.example", Port: 8080, Group: "East", Environment: "QA", Description: "<i>replica</i>"},
		"primary": {Host: "west.example", Port: 8081, Group: "West"},
	}, nil)
	page := directoryRequest(h, "/").Body.String()
	for _, removed := range []string{"<i>replica</i>", "data-state=", "tallies", "Last known", "<details open"} {
		if strings.Contains(page, removed) {
			t.Errorf("unexpected directory content %q", removed)
		}
	}
	for _, part := range []string{`<details class="grouped">`, `<summary`, "<table", "(1)", `aria-label="Checking"`, `title="Checking"`} {
		if got := strings.Count(page, part); got != 2 {
			t.Errorf("%q count = %d, want 2", part, got)
		}
	}
	for _, want := range []string{
		`<h1><a href="/">`, ">Agents<", `id="search"`, `id="env"`, `id="group"`, "Web UI", "Last check", `id="expand"`, `id="refresh"`,
		"East", "<table", ">Agent<", ">Environment<", ">Agent endpoint<", ">Agent status<", ">Metrics source<", ">Self monitor<",
		`href="/agents/replica/"`, "&lt;i&gt;replica&lt;/i&gt;", "QA", "east.example:8080", `aria-label="Checking"`, "<circle", ">—</code>",
		"West", "<table", `href="/agents/primary/"`, ">—</span>", "west.example:8081", `aria-label="Checking"`, "<circle", ">—</code>",
	} {
		_, rest, ok := strings.Cut(page, want)
		if !ok {
			t.Fatalf("missing or out of order before scripting: %q", want)
		}
		page = rest
	}
}

func TestDirectoryInitialStatus(t *testing.T) {
	var up atomic.Bool
	source := fixtureSource(t)
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if !up.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		json.NewEncoder(w).Encode(source)
	})
	agents := map[string]config.AgentConfig{"one": a}
	h := directoryHandler(t, agents, nil)
	for _, tc := range []struct {
		name, status string
		verified     bool
	}{
		{"no source", "DOWN", false},
		{"verified", "UP", true},
		{"remembered", "DOWN", true},
		{"recovered", "UP", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			up.Store(tc.status == "UP")
			result := readStatus(t, directoryRequest(h, "/agents/one/status"))
			if result.Status != tc.status || (result.Source != "") != tc.verified || (result.LastSuccess != "") != tc.verified {
				t.Fatalf("unexpected check result %+v", result)
			}
			// A fresh document must await its own check even if the frontend remembers this agent.
			page := directoryRequest(h, "/").Body.String()
			if !strings.Contains(page, `role="img" aria-label="Checking"`) || strings.Contains(page, "test-metrics") {
				t.Error("initial check must have an accessible pending icon and no cached address")
			}
		})
	}
}

func TestDirectoryAssets(t *testing.T) {
	h := directoryHandler(t, map[string]config.AgentConfig{
		"default": {Host: "localhost", Port: 8080, Group: "Default"},
	}, nil)
	page := directoryRequest(h, "/").Body.String()
	for path, mime := range map[string]string{
		"/static/app.css?v=chart-details-1": "text/css",
		"/static/agents.css?v=copper-2":     "text/css",
		"/static/agents.js?v=copper-1":      "text/javascript",
		"/static/yama.svg?v=4":              "image/svg+xml",
		"/static/favicon.svg?v=2":           "image/svg+xml",
	} {
		if !strings.Contains(page, `="`+path+`"`) {
			t.Errorf("missing local asset %s", path)
		}
		response := directoryRequest(h, path)
		if response.Code != 200 || !strings.HasPrefix(response.Header().Get("Content-Type"), mime) || response.Body.Len() == 0 {
			t.Errorf("failed loading %s: %d %s", path, response.Code, response.Header().Get("Content-Type"))
		}
	}
}

func TestVersionedTabIconCache(t *testing.T) {
	h := staticHandler()
	for _, test := range []struct {
		name  string
		query string
		want  string
	}{
		{name: "shipped version", query: "?v=2", want: "public, max-age=31536000, immutable"},
		{name: "previous version", query: "?v=1"},
		{name: "unknown future version", query: "?v=3"},
		{name: "unversioned"},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := directoryRequest(h, "/static/favicon.svg"+test.query)
			if got := response.Header().Get("Cache-Control"); got != test.want {
				t.Errorf("tab icon Cache-Control = %q, want %q", got, test.want)
			}
		})
	}
}
