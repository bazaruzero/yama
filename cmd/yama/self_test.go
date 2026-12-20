package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/store"
)

func TestLiveSelfMonitoring(t *testing.T) {
	peer := servicePeer{}
	peer.configure(t, "debug", "text", "1s", "1h")
	ctx, stop := context.WithTimeout(t.Context(), 4*time.Second)
	defer stop()
	address := make(chan string, 1)
	sink := &eventSink{trigger: "collection_completed"}
	sink.onEvent = func() {
		sink.onEvent = nil
		_, addr, _ := strings.Cut(sink.String(), "address=")
		addr, _, _ = strings.Cut(addr, "\n")
		address <- addr
	}
	done := make(chan int, 1)
	go func() { done <- runAgent(ctx, sink) }()
	defer func() {
		stop()
		if status := <-done; status != 0 {
			t.Errorf("exit %d", status)
			return
		}
		db, err := store.OpenBadger("data")
		if err != nil {
			t.Error(err)
			return
		}
		defer db.Close()
		if err := db.RestoreLogicalUsage(); err != nil || db.LogicalUsage()[selfmon.SelfStorage] <= 0 {
			t.Errorf("missing final checkpoint: %v", err)
		}
	}()
	select {
	case addr := <-address:
		client := http.Client{Timeout: time.Second}
		r, err := client.Get("http://" + addr + "/api/v1/self-monitoring")
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		var s selfmon.Status
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil || r.StatusCode != 200 || s.Agent != "monitor" || s.Connection != "Connected" || s.Enabled != 1 || s.LastSuccess.IsZero() || s.Version == "" || s.Commit == "" {
			t.Fatalf("status %d: %+v %v", r.StatusCode, s, err)
		}
		for ctx.Err() == nil {
			r, err := client.Get("http://" + addr + "/api/v1/self-monitoring/history?series=storage_by_source&from=2020-01-01T00:00:00Z&to=2090-01-01T00:00:00Z")
			if err != nil {
				t.Fatal(err)
			}
			var h selfmon.History
			err = json.NewDecoder(r.Body).Decode(&h)
			r.Body.Close()
			if err != nil || r.StatusCode != 200 {
				t.Fatalf("storage history %d: %v", r.StatusCode, err)
			}
			if len(h.Times) > 0 {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("no storage snapshot")
	case status := <-done:
		done <- status
		t.Fatalf("early exit %d", status)
	case <-ctx.Done():
		t.Fatal("no collection")
	}
}

func TestAccountingWithSamplingDisabled(t *testing.T) {
	peer := servicePeer{}
	peer.configure(t, "debug", "text", "1s", "1h")
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, "config.yaml", string(data)+"self_monitoring: {enabled: false, storage_by_source: {enabled: false, checkpoint_interval: 10s}}\n")
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	sink := &eventSink{trigger: "collection_completed", onEvent: cancel}
	if runAgent(ctx, sink) != 0 || ctx.Err() != context.Canceled {
		t.Fatal("collection did not finish")
	}
	db, err := store.OpenBadger("data")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.RestoreLogicalUsage(); err != nil {
		t.Fatal(err)
	}
	got := db.LogicalUsage()
	if len(got) != 2 || got[selfmon.SelfStorage] != 0 {
		t.Fatalf("expected one source and no self samples: %+v", got)
	}
}
