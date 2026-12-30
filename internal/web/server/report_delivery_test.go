package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/config"
)

func attachmentLoader(page string) func(int) ([]byte, error) {
	return func(id int) ([]byte, error) {
		_, tail, found := strings.Cut(page, `id="report-block-`+strconv.Itoa(id)+`" type="application/octet-stream">`)
		if !found {
			return nil, errInvalidReport
		}
		encoded, _, ok := strings.Cut(tail, "</script>")
		if !ok {
			return nil, errInvalidReport
		}
		return base64.StdEncoding.DecodeString(encoded)
	}
}

func openAttachment(t *testing.T, page string) (*ReportReader, error) {
	t.Helper()
	return OpenReportBlocks(reportAttachment(t, page, "report-data"), attachmentLoader(page))
}

func TestReportAttachmentLimits(t *testing.T) {
	if _, err := fs.Stat(reportFiles, "reader/yama-report.wasm.gz"); errors.Is(err, fs.ErrNotExist) {
		t.Skip("make report is required for a complete attachment")
	}
	desc := fixtureSource(t)
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, desc.ID)
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		fmt.Fprint(w, "[]")
	})
	download := func(limit int64, timeout time.Duration) (int, string, http.Header) {
		cfg := config.SystemConfig{Agents: map[string]config.AgentConfig{"east": ep}, Export: config.ExportConfig{MaxSize: limit}}
		if timeout > 0 {
			cfg.Export.Timeout = &config.Duration{Duration: timeout}
		}
		dir, err := NewDirectory(cfg, map[string]config.GraphsConfig{"east": {Graphs: []config.Graph{{Name: "Example", Metric: config.MetricList{"a"}}}}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		w := postReport(t.Context(), dir.Handler(), comparisonRoute, comparisonRequest(desc.ID, endA, endB))
		return w.Code, w.Body.String(), w.Header()
	}
	code, page, header := download(0, 0)
	if code != 200 || header.Get("Content-Length") != strconv.Itoa(len(page)) || header.Get("Yama-Report-Bytes") != strconv.Itoa(len(page)) || !strings.HasSuffix(strings.TrimSpace(page), "</html>") {
		t.Fatalf("incomplete attachment: %d, length %s for %d bytes", code, header.Get("Content-Length"), len(page))
	}
	if strings.Count(page, `id="report-block-`) != 1 {
		t.Fatal("identical evidence was not shared")
	}
	for _, tc := range []struct {
		limit   int64
		timeout time.Duration
		status  int
		field   string
	}{
		{int64(len(page)) - 1024, 0, 413, "export.max_size"},
		{0, time.Nanosecond, 504, "export.timeout"},
	} {
		status, text, headers := download(tc.limit, tc.timeout)
		if status != tc.status || !strings.Contains(text, tc.field) || headers.Get("Content-Disposition") != "" {
			t.Errorf("%s expected no attachment, status %d, bytes %d", tc.field, status, len(text))
		}
	}
}

func TestReportIndexedSelection(t *testing.T) {
	if _, err := fs.Stat(reportFiles, "reader/yama-report.wasm.gz"); errors.Is(err, fs.ErrNotExist) {
		t.Skip("make report required")
	}
	desc := fixtureSource(t)
	var rows []chartReading
	for i := 0; i <= 80; i++ {
		rows = append(rows, chartReading{chartTime(i), "gauge", float64(i)})
		if i == 40 {
			rows = append(rows, chartReading{chartTime(i), "text", "second"})
		}
	}
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		w.Header().Set(source.IDHeader, desc.ID)
		window := requestedWindow(r)
		if window.to.Sub(window.from) > 20*time.Second {
			w.WriteHeader(422)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/history") {
			json.NewEncoder(w).Encode(walkPage(r, rows))
			return
		}
		fmt.Fprint(w, "[]")
	})
	g := []config.Graph{{Name: "Trend", Metric: config.MetricList{"m"}}, {Name: "Rows", Table: true, Metric: config.MetricList{"m"}}}
	h := directoryHandler(t, map[string]config.AgentConfig{"east": ep}, map[string][]config.Graph{"east": g})
	ts := func(i int) string { return chartTime(i).Format(time.RFC3339Nano) }
	w := postReport(t.Context(), h, comparisonRoute, fmt.Sprintf(`{"source":%q,"from":%q,"to":%q}`, desc.ID, ts(0), ts(80)))
	if w.Code != 200 {
		t.Fatalf("split export status %d", w.Code)
	}
	page := w.Body.String()
	manifest := reportAttachment(t, page, "report-data")
	load := attachmentLoader(page)
	reads := 0
	damaged := false
	reader, err := OpenReportBlocks(manifest, func(id int) ([]byte, error) {
		reads++
		if damaged {
			return nil, io.ErrUnexpectedEOF
		}
		return load(id)
	})
	if err != nil || reads != 0 {
		t.Fatalf("expected metadata only: %d %v", reads, err)
	}
	if reader.Panel("Rows", ts(10), ts(40), "") == "" || reads != 1 {
		t.Fatalf("table cutoff loaded %d blocks", reads)
	}
	var originals reportReadings
	for i := len(rows) - 1; i >= 0; i-- {
		p := rows[i]
		originals = append(originals, reportReading{p.At, p.Type, p.Value})
	}
	whole := reportTable{From: chartTime(0), To: chartTime(80), Metrics: map[string]reportReadings{"m": originals}}
	for _, window := range [][2]int{{0, 80}, {15, 40}, {40, 71}, {17, 63}, {30, 55}} {
		for n := 0; n < 5; n++ {
			want, _ := whole.history("m", chartTime(window[0]), chartTime(window[1]), n)
			got := reader.History("Rows", "m", ts(window[0]), ts(window[1]), n)
			if got != string(want) {
				t.Fatalf("window %v page %d: %s vs %s", window, n, got, want)
			}
		}
	}
	if reader.Panel("Trend", ts(3), ts(8), "") == "" {
		t.Fatal("empty chart failed to render")
	}
	damaged = true
	if reader.Panel("Rows", ts(1), ts(80), "") != "" || reader.Panel("Trend", ts(20), ts(80), "") != "" || reader.History("Rows", "m", ts(0), ts(80), 0) != "" {
		t.Fatal("damaged block produced a partial result")
	}
}

func TestReportDeliveryFailure(t *testing.T) {
	s := newReportSpool(0)
	defer s.Close()
	if _, err := s.Write(make([]byte, reportMemoryLimit+1)); err != nil {
		t.Fatal(err)
	}
	blocks := &reportBlocks{spool: s}
	if _, err := blocks.add(reportEvidence{Chart: &reportChart{Disabled: true}}); err != nil {
		t.Fatal(err)
	}
	doc := preparedReport{blocks: blocks}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := doc.send(ctx, io.Discard); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation lost: %v", err)
	}
	if err := doc.send(t.Context(), failedDelivery{}); err == nil {
		t.Error("write failure lost")
	}
}

type stalledReportSocket struct{ net.Conn }

func (stalledReportSocket) Header() http.Header { return make(http.Header) }
func (stalledReportSocket) WriteHeader(int)     {}

func TestReportDeliveryInterruptsStalledWrite(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	doc := preparedReport{before: make([]byte, 128<<10), blocks: &reportBlocks{}}
	done := make(chan error, 1)
	go func() { done <- doc.send(ctx, stalledReportSocket{server}) }()
	// net.Pipe blocks the write until the entire chunk has been read.
	_ = client.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.ReadFull(client, make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("canceled transfer reported success")
		}
	case <-time.After(2 * time.Second):
		client.Close()
		t.Fatalf("cancellation left a blocked write until disconnect: %v", <-done)
	}
}

func TestReportErrorsAreActionable(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		hint   string
	}{
		{errReportAgentTimeout, 504, "agent request"},
		{errReportStorage, 507, "free space"},
		{errReportScratch, 413, "Temporary chart data"},
		{errReportSize, 413, "HTML file"},
		{context.DeadlineExceeded, 504, "export.timeout"},
	} {
		w := httptest.NewRecorder()
		reportError(w, fmt.Errorf("private message: %w", tc.err))
		message := w.Body.String()
		if w.Code != tc.status || !strings.Contains(message, tc.hint) || strings.Contains(message, "private") || w.Header().Get("Content-Disposition") != "" {
			t.Errorf("%s: %d %q", tc.err, w.Code, message)
		}
	}
}

func TestReportManifestRejectsMissingCoverage(t *testing.T) {
	from, mid, to := chartTime(0), chartTime(2), chartTime(4)
	for _, table := range []bool{true, false} {
		store := reportBlocks{spool: newReportSpool(0)}
		defer store.spool.Close()
		index := new(reportIndex)
		g := config.Graph{Name: "OS", OS: true, Table: table, Metric: config.MetricList{"m"}}
		e := reportEvidence{Index: index}
		pieces := []timeRange{{from: from, to: mid}, {from: mid.Add(time.Nanosecond), to: to}}
		if table {
			pieces[0], pieces[1] = pieces[1], pieces[0]
			e.Table = &reportTable{From: from, To: to}
		} else {
			e.Chart = &reportChart{}
		}
		for _, bounds := range pieces {
			part := reportEvidence{Chart: &reportChart{}}
			if table {
				part = reportEvidence{Table: &reportTable{From: from, To: to, Metrics: map[string]reportReadings{"m": {}}}}
			}
			if err := store.stage(index, bounds, part); err != nil {
				t.Fatal(err)
			}
		}
		refs := index.Charts
		if table {
			refs = index.Tables["m"]
		}
		open := func() error {
			manifest := reportManifest{Version: reportVersion, Count: 1, State: reportState{From: from, To: to},
				Panels: []reportPanel{{Graph: g, reportEvidence: e}}}
			raw, err := json.Marshal(manifest)
			if err != nil {
				t.Fatal(err)
			}
			_, err = OpenReportBlocks(raw, func(id int) ([]byte, error) { t.Fatal("manifest inspection fetched a block"); return nil, nil })
			return err
		}
		if err := open(); err != nil {
			t.Fatal(err)
		}
		if table {
			refs[0].Bounds.From = mid
		} else {
			refs[0].To = mid.Add(-time.Nanosecond)
		}
		if !errors.Is(open(), errInvalidReport) {
			t.Fatalf("accepted discontinuous piece sequence, table=%t", table)
		}
	}
}

type failedDelivery struct{}

func (failedDelivery) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestReportDayAndSparseRange(t *testing.T) {
	if _, err := fs.Stat(reportFiles, "reader/yama-report.wasm.gz"); errors.Is(err, fs.ErrNotExist) {
		t.Skip("make report required")
	}
	desc := fixtureSource(t)
	const count = 5760
	var rows []chartReading
	for i := 1; i <= count; i++ {
		value := 0
		if i == count/2 {
			value = 9123
		}
		rows = append(rows, chartReading{chartTime(i * 15), "gauge", value})
	}
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		w.Header().Set(source.IDHeader, desc.ID)
		json.NewEncoder(w).Encode(walkPage(r, rows))
	})
	g := config.Graph{Name: "Blocking", Metric: config.MetricList{"blocking"}, Derived: &config.Derived{Precision: new(0)}}
	h := directoryHandler(t, map[string]config.AgentConfig{"east": ep}, map[string][]config.Graph{"east": {g}})
	ts := func(i int) string { return chartTime(i).Format(time.RFC3339Nano) }
	for _, from := range []int{0, -366 * 86400} {
		req := fmt.Sprintf(`{"from":%q,"to":%q,"source":%q}`, ts(from), ts(86400), desc.ID)
		w := postReport(t.Context(), h, comparisonRoute, req)
		if w.Code != 200 {
			t.Fatalf("period from %d: status %d", from, w.Code)
		}
		reader, err := openAttachment(t, w.Body.String())
		if err != nil {
			t.Fatal(err)
		}
		var points, zeros int
		refs := reader.panels[g.Name].Index.Charts
		err = reader.visitCharts(g, refs, timeRange{from: chartTime(from), to: chartTime(86400)}, func(d *reportChart) error {
			for _, p := range d.Inputs["blocking"] {
				points++
				if p.Timestamp != chartTime(points*15) {
					t.Fatal("lost timestamp or continuity")
				}
				if p.Value == 0 {
					zeros++
				}
			}
			return nil
		})
		if err != nil || points != count || zeros != count-1 || len(refs) < 2 {
			t.Fatalf("points %d, zeros %d, pieces %d: %v", points, zeros, len(refs), err)
		}
		// The isolated zero after the peak starts the next piece at midday.
		body := reader.Panel(g.Name, ts(43200-15), ts(43200+15), "")
		if !strings.Contains(body, "9123") || !strings.Contains(body, `data-time="`+ts(43215)) {
			t.Fatalf("spike or zero missing across a block boundary (start %d)", from)
		}
	}
}
