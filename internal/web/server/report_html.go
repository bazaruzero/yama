package server

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"html/template"
	"time"
)

var errReportAssets = errors.New("offline reader assets unavailable")

type reportView struct {
	AgentID, Endpoint, From, To, GeneratedAt, Nonce string
	Compare                                         bool
	Ungrouped                                       []*panelView
	Categories                                      []categoryView
	Style                                           template.CSS
	Scripts                                         []template.JS
	WASM, Data                                      template.HTML
	License, Notices                                string
}

// A script with a non-JavaScript MIME type is raw text. The base64 alphabet
// cannot terminate it, and HTML entity escaping would corrupt '+' bytes.
func reportBlob(raw []byte) template.HTML {
	return template.HTML(base64.StdEncoding.EncodeToString(raw))
}

func (s *Server) reportHTML(ctx context.Context, endpoint string, ungrouped []*panelView, groups []categoryView, state reportState, data []byte) ([]byte, error) {
	binary, err := reportFiles.ReadFile("reader/yama-report.wasm.gz")
	if err != nil || len(binary) == 0 {
		return nil, errReportAssets
	}
	runtime, err := reportFiles.ReadFile("reader/wasm_exec.js")
	if err != nil || len(runtime) == 0 {
		return nil, errReportAssets
	}
	license, err := reportFiles.ReadFile("reader/LICENSE")
	if err != nil {
		return nil, errReportAssets
	}
	notices, err := reportFiles.ReadFile("reader/THIRD_PARTY_NOTICES.md")
	if err != nil {
		return nil, errReportAssets
	}
	bootstrap, err := reportFiles.ReadFile("reader/start.js")
	if err != nil {
		return nil, errReportAssets
	}
	style, err := assetsFS.ReadFile("assets/app.css")
	if err != nil {
		return nil, errReportAssets
	}
	page := reportView{
		AgentID: cmp.Or(s.id, "default"), Endpoint: endpoint,
		Ungrouped: ungrouped, Categories: groups, Nonce: rand.Text(),
		From: state.From.Format(time.RFC3339Nano), To: state.To.Format(time.RFC3339Nano),
		Compare:     state.Compare != nil,
		GeneratedAt: state.GeneratedAt.Format(time.RFC3339Nano), Style: template.CSS(style),
		WASM: reportBlob(binary), Data: reportBlob(data), License: string(license), Notices: string(notices),
	}
	// Only build-time assets can be executable. The dashboard shares its
	// interactions with the reader. Do not include htmx or the export client.
	scripts := []string{"axis-labels.js", "zoom.js", "area-smoothing.js", "stacked.js", "column-paint.js", "panel-description.js", "table.js"}
	if page.Compare {
		scripts = append(scripts, "chart-layout.js")
	}
	for _, name := range append(scripts, "app.js") {
		script, err := assetsFS.ReadFile("assets/" + name)
		if err != nil {
			return nil, errReportAssets
		}
		page.Scripts = append(page.Scripts, template.JS(script))
	}
	if page.Compare {
		comparison, err := reportFiles.ReadFile("reader/compare.js")
		if err != nil {
			return nil, errReportAssets
		}
		page.Scripts = append(page.Scripts, template.JS(comparison))
	}
	page.Scripts = append(page.Scripts, template.JS(runtime), template.JS(bootstrap))
	var document bytes.Buffer
	out := &reportWriter{ctx: ctx, dst: &document, remaining: maxReportHTML}
	if err := s.tmpl.ExecuteTemplate(out, "report.tmpl", page); err != nil {
		return nil, err
	}
	return document.Bytes(), ctx.Err()
}
