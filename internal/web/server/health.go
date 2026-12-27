package server

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
)

const maxConcurrentChecks = 12

type agentStatus struct {
	SelfMonitoring string `json:"self_monitoring"`
	Status         string `json:"status"`
	Source         string `json:"source,omitempty"`
	LastSuccess    string `json:"last_success,omitempty"`
}

// A health record belongs to one registered agent ID. Concurrent viewers
// may finish out of order. Only a newer successful check can replace a
// verified address, and dashboard requests never use this record.
type healthRecord struct {
	mu                  sync.Mutex
	started, verified   uint64
	source, lastSuccess string
}

func (d *Directory) registerStatus(s *Server) {
	var record healthRecord
	d.mux.HandleFunc("GET "+s.prefix+"/status", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), s.cfg.Agent.EffectiveTimeout())
		defer cancel()
		record.mu.Lock()
		record.started++
		seq := record.started
		record.mu.Unlock()

		address, self := d.checkSource(ctx, s)
		record.mu.Lock()
		result := agentStatus{Status: "DOWN", SelfMonitoring: "unavailable"}
		if address != "" && ctx.Err() == nil {
			result.Status = "UP"
			result.SelfMonitoring = self
			if seq > record.verified {
				record.verified = seq
				record.source = address
				record.lastSuccess = time.Now().UTC().Format(time.RFC3339Nano)
			}
		}
		result.Source, result.LastSuccess = record.source, record.lastSuccess
		record.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if err := json.NewEncoder(w).Encode(result); err != nil && r.Context().Err() == nil {
			s.log.Error("response_failed", "component", "http", "operation", "status")
		}
	})
}

// Admission counts against the agent's timeout, including across tabs.
func (d *Directory) checkSource(ctx context.Context, s *Server) (string, string) {
	select {
	case d.checkSlots <- struct{}{}:
		defer func() { <-d.checkSlots }()
	case <-ctx.Done():
		return "", ""
	}
	if ctx.Err() != nil {
		return "", ""
	}
	finish := s.observe(ctx, "source", "", "")
	desc, self, err := s.client.CheckSource(ctx)
	finish(err)
	if err != nil {
		return "", ""
	}
	return agent.FormatEndpoint(desc.Host, desc.Port) + "/" + desc.Database, self
}
