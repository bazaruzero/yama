package server

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"html/template"
	"io"
	"net/http"
	"strconv"
	"sync"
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

func (s *Server) reportHTML(ctx context.Context, endpoint string, ungrouped []*panelView, groups []categoryView, state reportState, data []byte, blocks *reportBlocks) (*preparedReport, error) {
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
	doc := &preparedReport{blocks: blocks}
	limit := s.cfg.Export.EffectiveMaxSize()
	for id, part := range blocks.parts {
		length := int64(len(blockStart(id))+len(blockEnd)) + 4*((part.length+2)/3)
		if length > limit-doc.size {
			return nil, errReportSize
		}
		doc.size += length
	}
	// Render the shell on either side of the large data section. A second
	// complete HTML buffer is never materialized.
	var shell bytes.Buffer
	out := &reportWriter{ctx: ctx, dst: &shell, remaining: limit - doc.size}
	if err := s.tmpl.ExecuteTemplate(out, "report.tmpl", page); err != nil {
		return nil, err
	}
	offset := shell.Len()
	if err := s.tmpl.ExecuteTemplate(out, "report-tail", page); err != nil {
		return nil, err
	}
	doc.before, doc.after = shell.Bytes()[:offset], shell.Bytes()[offset:]
	doc.size += int64(shell.Len())
	if err := blocks.verify(ctx); err != nil {
		return nil, err
	}
	return doc, nil
}

type preparedReport struct {
	before, after []byte
	blocks        *reportBlocks
	size          int64
}

func blockStart(id int) string {
	return `  <script id="report-block-` + strconv.Itoa(id) + `" type="application/octet-stream">`
}

const blockEnd = "</script>\n"

type reportDelivery struct {
	ctx        context.Context
	out        io.Writer
	controller *http.ResponseController
	deadlineMu sync.Mutex
}

// Serialize renewal with cancellation, never with the write itself. A
// renewal arriving after cancellation must not rearm a stalled socket.
func (d *reportDelivery) setDeadline(at time.Time) {
	d.deadlineMu.Lock()
	defer d.deadlineMu.Unlock()
	if d.ctx.Err() != nil {
		at = time.Now()
	}
	_ = d.controller.SetWriteDeadline(at)
}

func (d *reportDelivery) Write(p []byte) (int, error) {
	total := 0
	for len(p) > 0 {
		if err := d.ctx.Err(); err != nil {
			return total, err
		}
		if d.controller != nil {
			d.setDeadline(time.Now().Add(reportWriteIdle))
		}
		chunk := p[:min(len(p), 64<<10)]
		n, err := d.out.Write(chunk)
		total += n
		if err != nil {
			return total, err
		}
		if n != len(chunk) {
			return total, io.ErrShortWrite
		}
		p = p[n:]
	}
	return total, nil
}

func (doc *preparedReport) send(ctx context.Context, w io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d := &reportDelivery{ctx: ctx, out: w}
	if response, ok := w.(http.ResponseWriter); ok {
		d.controller = http.NewResponseController(response)
		stopWrite := interruptReportIO(ctx, func() { d.setDeadline(time.Now()) })
		defer stopWrite()
	}
	out := bufio.NewWriterSize(d, 64<<10)
	if _, err := out.Write(doc.before); err != nil {
		return err
	}
	buf := make([]byte, 48<<10)
	for id, part := range doc.blocks.parts {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := out.WriteString(blockStart(id)); err != nil {
			return err
		}
		encoded := base64.NewEncoder(base64.StdEncoding, out)
		n, err := io.CopyBuffer(encoded, doc.blocks.section(id), buf)
		if err != nil {
			return err
		}
		if n != part.length {
			return io.ErrUnexpectedEOF
		}
		if err := encoded.Close(); err != nil {
			return err
		}
		if _, err := out.WriteString(blockEnd); err != nil {
			return err
		}
	}
	if _, err := out.Write(doc.after); err != nil {
		return err
	}
	if err := out.Flush(); err != nil {
		return err
	}
	// Flush net/http's own tail while cancellation can still interrupt it.
	if d.controller != nil {
		if err := d.controller.Flush(); err != nil && !errors.Is(err, http.ErrNotSupported) {
			return err
		}
	}
	return ctx.Err()
}
