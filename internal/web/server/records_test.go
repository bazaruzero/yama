package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/config"
)

const (
	recordSchema  = `{"format":"yama.records.v1","key":"id","fields":[{"name":"id","type":"text"},{"name":"n","type":"number"},{"name":"<state>","type":"text"}],"rows":`
	recordCurrent = recordSchema + `[["A",0,""],["B",2,"<img src=x>\r\nSECRET&"]]}`
	recordDone    = recordSchema + `[]}`
)

func recordsGraph() config.Graph {
	return config.Graph{Name: "Progress", Table: true, Records: true, Metric: config.MetricList{"work"}}
}
func recordReading(at, value string) string {
	b, _ := json.Marshal(value)
	return `{"type":"text","timestamp":"` + at + `","value":` + string(b) + `}`
}

func TestRecordsLatest(t *testing.T) {
	desc := fixtureSource(t)
	var body atomic.Value
	const at = "2025-10-01T00:00:00.123Z"
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/metrics/work/latest" || r.URL.Query().Get("to") != tableTo || r.URL.Query().Get("source") != desc.ID {
			t.Errorf("wrong request %s", r.URL)
		}
		w.Header().Set(source.IDHeader, desc.ID)
		value := body.Load().(string)
		if value == "" {
			w.WriteHeader(404)
			io.WriteString(w, `{"error":"no stored value"}`)
			return
		}
		io.WriteString(w, value)
	})
	var out bytes.Buffer
	d := diagnosticDirectory(t, &out, "info", a, recordsGraph())
	path := "/agents/east/panels/Progress?source=" + desc.ID + "&" + tableBounds
	read := func(raw string) string {
		t.Helper()
		body.Store(raw)
		response := directoryRequest(d.Handler(), path)
		if response.Code != 200 || response.Header().Get(source.IDHeader) != desc.ID {
			t.Fatalf("unverified fragment: %d %v", response.Code, response.Header())
		}
		return response.Body.String()
	}
	for _, want := range []string{">id</", ">n</", "&lt;state&gt;", ">0</td>", "Empty string", "&lt;img src=x&gt;&#13;\nSECRET&amp;", `datetime="` + at + `"`, `data-updated-at="`, `data-to="` + tableTo + `"`} {
		if got := read(recordReading(at, recordCurrent)); !strings.Contains(got, want) || strings.Contains(got, "<img") || strings.Contains(got, "yama.records.v1") {
			t.Fatalf("expected %q in escaped records table, got %s", want, got)
		}
	}
	if got := read(recordReading(at, recordDone)); !strings.Contains(got, "No records") || !strings.Contains(got, "&lt;state&gt;") || !strings.Contains(got, "table-history") {
		t.Fatalf("empty set: %s", got)
	}
	if got := read(""); !strings.Contains(got, "table-missing") || !strings.Contains(got, "data-updated-at") || !strings.Contains(got, "table-history") {
		t.Fatalf("absent point: %s", got)
	}
	rows := make([]string, 257)
	for i := range rows {
		rows[i] = fmt.Sprintf(`["%03d",0,""]`, i)
	}
	broken := []string{
		"SECRET", strings.Repeat(" ", 64<<10) + recordDone,
		strings.Replace(recordCurrent, "v1", "v2", 1), strings.Replace(recordDone, "format", "Format", 1),
		strings.Replace(recordDone, `"id","fields"`, `"n","fields"`, 1),
		strings.Replace(recordDone, `"id","fields"`, `"id","extra":true,"fields"`, 1),
		strings.Replace(recordDone, `"id","fields"`, `"id","key":"id","fields"`, 1),
		strings.Replace(recordDone, `"n"`, `"id"`, 1),
		strings.Replace(recordDone, `"number"`, `"counter"`, 1),
		strings.Replace(recordDone, `"number"`, `"number","unit":"s"`, 1),
		recordSchema + "null}", recordSchema + "[" + strings.Join(rows, ",") + "]}",
		recordSchema + `[["Z",0,""],["A",1,""]]}`, recordSchema + `[["A",0,""],["A",1,""]]}`,
		recordSchema + `[[" ",1,""]]}`, recordSchema + `[[1,0,""]]}`, recordSchema + `[["id","0",""]]}`,
		recordSchema + `[["id",1e999,""]]}`, recordSchema + `[["id",0,null]]}`,
		recordSchema + `[["id",0,"\ud800"]]}`, recordSchema + `[["id",0]]}`, recordSchema + `[["id",0,"",true]]}`,
		recordSchema + `[["id",0,{}]]}`, recordDone + "{}",
	}
	for i, raw := range broken {
		if got := read(recordReading(at, raw)); !strings.Contains(got, "table-unavailable") || strings.Contains(got, "SECRET") || strings.Contains(got, "data-updated-at") || !strings.Contains(got, "table-history") {
			t.Fatalf("malformed records %d presented as data", i)
		}
	}
	if got := read(`{"type":"gauge","timestamp":"` + at + `","value":0}`); !strings.Contains(got, "table-unavailable") {
		t.Fatal("accepted gauge")
	}
	read(recordReading(at, recordCurrent))
	checkDiagnostics(t, out.String(), "operation=latest graph=Progress metric=work event=agent_request_failed cause=invalid_response", fmt.Sprintf("operation=latest graph=Progress metric=work event=agent_recovered failed_attempts=%d", len(broken)+1))
}

func TestRecordsHistory(t *testing.T) {
	desc, other := fixtureSource(t), testSource(t, "other", "SECRET")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var body atomic.Value
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("cursor") {
		case "cancel":
			cancel()
			<-r.Context().Done()
			return
		case "switch":
			w.Header().Set(source.IDHeader, other.ID)
			w.WriteHeader(409)
			return
		}
		w.Header().Set(source.IDHeader, desc.ID)
		io.WriteString(w, body.Load().(string))
	})
	var out bytes.Buffer
	d := diagnosticDirectory(t, &out, "info", a, recordsGraph())
	h := d.Handler()
	path := "/agents/east/table-history?panel=Progress&metric=work&source=" + desc.ID + "&" + tableBounds
	first := recordReading(tableFrom, recordCurrent)
	last := recordReading(tableTo, recordDone)
	middle := recordReading("2026-10-12T00:00:00.5Z", `{"format":"yama.records.v1","key":"slot","fields":[{"name":"slot","type":"text"}],"rows":[["SECRET"]]}`)
	page := func(start, end, values string) string {
		return `{"at_start":` + start + `,"at_end":` + end + `,"records":[` + values + `],"next":""}`
	}
	for _, raw := range []string{
		page(recordReading(tableFrom, "SECRET"), last, middle),
		page(first, recordReading(tableTo, "SECRET"), middle),
		page(first, last, recordReading("2026-10-12T00:00:00.5Z", "SECRET")),
		page(first, last, `{"type":"gauge","timestamp":"2026-10-12T00:00:00.5Z","value":1}`),
		page(first, last, recordReading(tableTo, recordCurrent)),
		page(first, last, last),
	} {
		body.Store(raw)
		r := directoryRequest(h, path+"&cursor=prior")
		if r.Code != 502 || strings.Contains(r.Body.String(), "SECRET") || r.Header().Get(source.IDHeader) != "" {
			t.Fatalf("invalid history escaped validation: %d %s", r.Code, r.Body)
		}
	}
	body.Store(page(first, last, middle))
	if r := directoryRequest(h, path+"&cursor=prior"); r.Code != 200 || r.Body.String() != page(first, last, middle) {
		t.Fatalf("strictly older continuation returned %d", r.Code)
	}
	for _, raw := range []string{page(first, last, last+","+middle), page(first, first, ""), page("null", "null", "")} {
		body.Store(raw)
		r := directoryRequest(h, path)
		if r.Code != 200 || r.Body.String() != raw || r.Header().Get(source.IDHeader) != desc.ID {
			t.Fatalf("missing verified page: %d %s", r.Code, r.Body)
		}
	}
	if r := directoryRequest(h, strings.Replace(path, "metric=work", "metric=other", 1)); r.Code != 404 {
		t.Error("accepted unrelated metric")
	}
	if r := directoryRequest(h, path+"&cursor=switch"); r.Code != 409 || r.Header().Get(source.IDHeader) != other.ID || r.Body.Len() != 0 {
		t.Error("lost source switch")
	}
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, "GET", path+"&cursor=cancel", nil))
	checkDiagnostics(t, out.String(), "operation=history graph=Progress metric=work event=agent_request_failed cause=invalid_response", "operation=history graph=Progress metric=work event=agent_recovered failed_attempts=6")
}
