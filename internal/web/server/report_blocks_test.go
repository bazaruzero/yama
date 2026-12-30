package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

func reportTemp(t *testing.T, dir string) {
	t.Helper()
	for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(key, dir)
	}
}

func TestReportSpool(t *testing.T) {
	dir := t.TempDir()
	reportTemp(t, dir)
	s := newReportSpool(reportMemoryLimit + 1)
	defer s.Close()
	body := bytes.Repeat([]byte{'x'}, reportMemoryLimit)
	if _, err := s.Write(body); err != nil || s.file != nil {
		t.Fatalf("small data unexpectedly spilled: %v", err)
	}
	if _, err := s.Write([]byte{'y'}); err != nil || s.file == nil {
		t.Fatalf("expected spill: %v", err)
	}
	if st, err := s.file.Stat(); err != nil || runtime.GOOS != "windows" && st.Mode().Perm()&0077 != 0 {
		t.Fatalf("private file: %v %v", st, err)
	}
	if _, err := os.Open(s.file.Name()); err == nil {
		t.Error("published temporary file")
	}
	if _, err := s.Write([]byte{'z'}); !errors.Is(err, errReportSize) || s.Size() != reportMemoryLimit+1 {
		t.Fatalf("overflow accepted: %v", err)
	}
	got, err := io.ReadAll(io.NewSectionReader(s, reportMemoryLimit-1, 2))
	if err != nil || string(got) != "xy" {
		t.Fatalf("spill boundary = %q, %v", got, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatalf("leftover files: %v, %v", files, err)
	}
	reportTemp(t, filepath.Join(dir, "absent"))
	failed := newReportSpool(0)
	defer failed.Close()
	if _, err := failed.Write(make([]byte, reportMemoryLimit+1)); !errors.Is(err, errReportStorage) {
		t.Fatalf("temporary storage error = %v", err)
	}
}

func TestReportBlockIndex(t *testing.T) {
	store := reportBlocks{spool: newReportSpool(0)}
	defer store.spool.Close()
	index := reportIndex{}
	period := timeRange{from: chartTime(1), to: chartTime(30)}
	rows := reportReadings{
		{chartTime(21), "text", "0"}, {chartTime(21), "gauge", 0.0}, {chartTime(-10), "text", "opening"},
	}
	e := reportEvidence{Table: &reportTable{From: period.from, To: period.to, Metrics: map[string]reportReadings{"m": rows}}}
	if err := store.stage(&index, period, e); err != nil {
		t.Fatal(err)
	}
	var other reportIndex
	if err := store.stage(&other, period, reportEvidence{Chart: &reportChart{Inputs: map[string][]agent.Point{"other": nil}}}); err != nil {
		t.Fatal(err)
	}
	page := index.Tables["m"][0]
	if page.Bounds == nil || page.Bounds.From != period.from || page.Bounds.To != period.to {
		t.Error("table lost its coverage independently of the preceding opening")
	}
	if page.Count != 3 || page.From != chartTime(-10) || page.To != chartTime(21) {
		t.Fatalf("invalid table index %+v", page)
	}
	read := func(id int) ([]byte, error) { return io.ReadAll(store.section(id)) }
	got, err := page.load(read)
	if err != nil || !reflect.DeepEqual(got.Table.Metrics["m"], rows) {
		t.Fatalf("table order lost %v %v", got, err)
	}
	page.ID = other.Charts[0].ID
	if _, err := page.load(read); !errors.Is(err, errInvalidReport) {
		t.Fatalf("accepted a valid block from another panel: %v", err)
	}
}

func TestReportTableRejectsDamagedRef(t *testing.T) {
	store := reportBlocks{spool: newReportSpool(0)}
	defer store.spool.Close()
	from, mid, to := chartTime(0), chartTime(5), chartTime(10)
	index := new(reportIndex)
	panel := reportPanel{
		Graph:          config.Graph{Name: "Rows", Table: true, Metric: config.MetricList{"m"}},
		reportEvidence: reportEvidence{Index: index, Table: &reportTable{From: from, To: to}},
	}
	for _, piece := range []timeRange{{from: mid.Add(time.Nanosecond), to: to}, {from: from, to: mid}} {
		// Both ends coincide with the coverage. Dropping Count would
		// otherwise turn this page into a plausible empty reference.
		rows := reportReadings{{piece.to, "text", "latest"}, {piece.from, "text", "first"}}
		part := reportEvidence{Table: &reportTable{From: from, To: to, Metrics: map[string]reportReadings{"m": rows}}}
		if err := store.stage(index, piece, part); err != nil {
			t.Fatal(err)
		}
	}
	manifest := reportManifest{Version: reportVersion, Count: len(store.parts), State: reportState{From: from, To: to}, Panels: []reportPanel{panel}}
	open := func() error {
		raw, err := json.Marshal(manifest)
		if err != nil {
			t.Fatal(err)
		}
		_, err = OpenReportBlocks(raw, func(int) ([]byte, error) { t.Fatal("manifest inspection fetched a block"); return nil, nil })
		return err
	}
	if err := open(); err != nil {
		t.Fatal(err)
	}
	latest := &index.Tables["m"][0]
	for _, count := range []int{0, 1} {
		latest.Count = count
		if !errors.Is(open(), errInvalidReport) {
			t.Errorf("accepted altered row count %d, allowing an incomplete table history", count)
		}
	}
}

func TestReportBlockStorageVerification(t *testing.T) {
	s := newReportSpool(0)
	defer s.Close()
	if _, err := s.Write(make([]byte, reportMemoryLimit+1)); err != nil {
		t.Fatal(err)
	}
	store := reportBlocks{spool: s}
	if _, err := store.add(reportEvidence{Chart: &reportChart{Disabled: true}}); err != nil {
		t.Fatal(err)
	}
	if err := store.verify(t.Context()); err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if err := store.verify(canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation ignored: %v", err)
	}
	if err := s.file.Truncate(s.Size() - 1); err != nil {
		t.Fatal(err)
	}
	if err := store.verify(t.Context()); !errors.Is(err, errReportStorage) {
		t.Fatalf("truncated spool: %v", err)
	}
}

func TestReportBlock(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 321, time.UTC)
	e := reportEvidence{Chart: &reportChart{Inputs: map[string][]agent.Point{
		"repeat": {{Timestamp: t0}, {Timestamp: t0, Value: math.SmallestNonzeroFloat64},
			{Timestamp: t0.Add(17*time.Second + time.Nanosecond), Value: math.MaxFloat64}},
		"empty": nil,
	}}}
	s := newReportSpool(0)
	defer s.Close()
	store := reportBlocks{spool: s}
	id, err := store.add(e)
	if err != nil {
		t.Fatal(err)
	}
	size := s.Size()
	if same, err := store.add(e); err != nil || same != id || size == 0 || s.Size() != size {
		t.Fatalf("duplicate block: %d, %d, %v", id, same, err)
	}
	data, err := io.ReadAll(store.section(id))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := decodeReportBlock(data); err != nil || !reflect.DeepEqual(got, e) {
		t.Fatalf("lossy round trip: %+v %v", got.Chart, err)
	}
	data[len(data)-1] ^= 1
	if _, err := decodeReportBlock(data); err == nil {
		t.Fatal("accepted a corrupt block")
	}
}

func TestReportBlockOSStates(t *testing.T) {
	period := timeRange{from: chartTime(0), to: chartTime(30)}
	for _, tc := range []struct {
		name, state string
		table       bool
	}{
		{"disabled chart", "disabled", false},
		{"unsupported table", "unsupported", true},
		{"disabled chart group", "enabled", false},
		{"disabled table group", "enabled", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := config.Graph{Name: "Host", Table: tc.table, OS: true, Metric: config.MetricList{"memory.used"}}
			if tc.table {
				g.Metric[0] = "host.memory"
			}
			s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
				if tc.state != "enabled" {
					t.Error("unexpected OS request")
				}
				w.WriteHeader(http.StatusNotFound)
			})
			store := reportBlocks{spool: newReportSpool(0)}
			defer store.spool.Close()
			var index reportIndex
			_, err := s.walkReport(t.Context(), g, period, fixtureSource(t).ID, agent.OSState{State: tc.state, HostID: chartHost}, func(piece timeRange, e reportEvidence) error {
				return store.stage(&index, piece, e)
			})
			if err != nil {
				t.Fatal(err)
			}
			// Check the serialized index that the reader receives.
			raw, err := json.Marshal(index)
			var saved struct {
				OSState  string
				Disabled bool
			}
			if err != nil || json.Unmarshal(raw, &saved) != nil {
				t.Fatal("invalid OS index")
			}
			if tc.state == "enabled" && (!saved.Disabled || saved.OSState != "") || tc.state != "enabled" && (saved.OSState != tc.state || saved.Disabled) {
				t.Fatalf("lost OS availability: %s", raw)
			}
			if len(index.Charts)+len(index.Tables) != 0 || store.spool.Size() != 0 {
				t.Fatal("stored a data block for a disabled OS input")
			}
		})
	}
}
