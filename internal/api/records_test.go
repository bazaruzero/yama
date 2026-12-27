package api

import (
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/store"
)

func TestRecordsThroughTextEndpoints(t *testing.T) {
	const prefix = `{"format":"yama.records.v1","key":"id","fields":[{"name":"id","type":"text"}],"rows":`
	const active, done = prefix + `[["A"]]}`, prefix + `[]}`
	const path = "/api/v1/metrics/work/"
	db := newTestDB(t)
	st := scope(t, db, "db-a")
	for i := range 27 {
		v := active
		if i == 26 {
			v = done
		}
		p := store.Point{Name: "work", Type: "text", Text: v, Timestamp: fixedNow.Add(time.Duration(i-26) * time.Nanosecond)}
		if err := st.WriteGroup(t.Context(), store.Group{Points: []store.GroupPoint{{Point: p}}}); err != nil {
			t.Fatal(err)
		}
	}
	h := newTestServer(t, st).Handler()
	id := st.Source().ID
	for _, tc := range []struct{ to, value string }{
		{"2026-09-15T14:59:59.999999999Z", active},
		{"2026-09-15T15:00:00Z", done},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path+"latest?source="+id+"&to="+tc.to, nil))
		assertSourceHeader(t, rec, id)
		var got map[string]any
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &got) != nil || !reflect.DeepEqual(got, map[string]any{"timestamp": tc.to, "type": "text", "value": tc.value}) {
			t.Fatalf("latest at %s: %d %s", tc.to, rec.Code, rec.Body)
		}
	}
	url := path + "history?source=" + id + "&from=2026-09-15T14:59:59.999999974Z&" + historyTo
	first := getMetricHistory(t, h, url, id)
	next := first["next"].(string)
	if next == "" || len(first["records"].([]any)) != 25 {
		t.Fatalf("missing records page or continuation: %v", first)
	}
	second := getMetricHistory(t, h, url+"&cursor="+next, id)
	if len(second["records"].([]any)) != 1 || second["next"] != "" {
		t.Fatalf("wrong final page %v", second)
	}
	for _, page := range []map[string]any{first, second} {
		if page["at_start"].(map[string]any)["value"] != active || page["at_end"].(map[string]any)["value"] != done {
			t.Errorf("lost snapshot endpoints %v", page)
		}
	}
	rec := httptest.NewRecorder()
	newTestServer(t, scope(t, db, "db-b")).Handler().ServeHTTP(rec, httptest.NewRequest("GET", url, nil))
	assertMetricHistoryError(t, rec, 409)
}
