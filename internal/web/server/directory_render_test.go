package server

import (
	"strings"
	"testing"

	"github.com/bazaruzero/yama/internal/web/config"
)

func TestDirectoryInitialTables(t *testing.T) {
	h := directoryHandler(t, map[string]config.AgentConfig{
		"replica": {Host: "east.example", Port: 8080, Group: "East", Environment: "QA", Description: "<i>replica</i>"},
		"primary": {Host: "west.example", Port: 8081, Group: "West"},
	}, nil)
	page := directoryRequest(h, "/").Body.String()
	if strings.Contains(page, "<i>replica</i>") {
		t.Fatal("description rendered as markup")
	}
	for _, want := range []string{
		`<h1><a href="/">`, "East", "<table", ">Agent<", ">Environment<", ">Agent endpoint<", ">Agent status<", ">Metrics source<",
		`href="/agents/replica/"`, "&lt;i&gt;replica&lt;/i&gt;", "QA", "east.example:8080", ">Checking<", ">—</code>",
		"West", "<table", `href="/agents/primary/"`, "west.example:8081", ">Checking<", ">—</code>",
	} {
		_, rest, ok := strings.Cut(page, want)
		if !ok {
			t.Fatalf("missing or out of order before scripting: %q", want)
		}
		page = rest
	}
}

func TestDirectoryAssets(t *testing.T) {
	h := directoryHandler(t, map[string]config.AgentConfig{
		"default": {Host: "localhost", Port: 8080, Group: "Default"},
	}, nil)
	page := directoryRequest(h, "/").Body.String()
	for path, mime := range map[string]string{
		"/static/agents.css": "text/css", "/static/agents.js": "text/javascript",
		"/static/favicon.svg": "image/svg+xml",
	} {
		if !strings.Contains(page, `="`+path) {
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
		{name: "shipped version", query: "?v=1", want: "public, max-age=31536000, immutable"},
		{name: "unknown future version", query: "?v=2"},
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
