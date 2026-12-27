package server

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

// Each dashboard owns its connection history. Only configured series and
// families and the single discovery operation can add entries to operations.
type agentRequests struct {
	mu         sync.Mutex
	started    uint64
	connection incident
	operations map[requestKey]*incident
}

type requestKey struct{ operation, name, graph string }

type requestFailure struct {
	cause      string
	status     int
	connection bool
}

type incident struct {
	lastSuccess, lastFailure, failedThrough uint64
	failure                                 requestFailure
	attempts, repeats                       uint64
	next                                    time.Time
}

// Observe the whole operation after local admission, including all split
// history calls. Sequence numbers order concurrent starts even on a fixed clock.
func (s *Server) observe(ctx context.Context, operation, graph, name string) func(error) {
	d := s.requests
	d.mu.Lock()
	d.started++
	seq := d.started
	d.mu.Unlock()
	start := s.now()
	return func(err error) {
		end := s.now()
		result, failure := requestResult(ctx, err)
		osRequest := operation == "os_history" || operation == "os_info" || operation == "os_info_history"
		if osRequest {
			switch failure.status {
			case http.StatusNotFound:
				result = "unavailable"
			case http.StatusUnprocessableEntity:
				result = "range_limit"
			}
		}
		if s.self && (operation == "self_history" || operation == "self_status") {
			// Open tabs can outlive an agent upgrade or a configuration change.
			switch failure.status {
			case http.StatusBadRequest:
				if operation == "self_history" && (name == selfmon.StorageBySource || strings.HasPrefix(name, "hk_")) {
					result = "unavailable"
				}
			case http.StatusNotFound:
				result = "unavailable"
			case http.StatusUnprocessableEntity:
				result = "range_limit"
			}
		}
		logger := func() *slog.Logger {
			log := s.log.With("component", "agent", "operation", operation)
			if config.SafeLogName(graph) {
				log = log.With("graph", graph)
			}
			if config.SafeLogName(name) {
				key := "metric"
				if operation == "family" || operation == "os_history" && osmetrics.IsFamily(name) {
					key = "family"
				}
				log = log.With(key, name)
			}
			if failure.cause != "" {
				log = log.With("cause", failure.cause)
			}
			if failure.status != 0 {
				log = log.With("http_status", failure.status)
			}
			return log
		}

		// Serialize each agent's transitions and their synchronous records.
		d.mu.Lock()
		defer d.mu.Unlock()
		if s.log.Enabled(ctx, slog.LevelDebug) {
			logger().Debug("agent_request", "result", result, "duration_ms", end.Sub(start).Milliseconds())
		}
		if result != "success" && result != "failure" {
			return
		}
		if failure.connection || result == "success" {
			d.connection.record(seq, d.started, end, failure, "connection", logger)
		}
		if !failure.connection {
			if d.operations == nil {
				d.operations = make(map[requestKey]*incident)
			}
			key := requestKey{operation: operation, name: name}
			if osRequest {
				key.graph = graph
			}
			if d.operations[key] == nil {
				d.operations[key] = &incident{}
			}
			d.operations[key].record(seq, d.started, end, failure, "operation", logger)
		}
	}
}

func (i *incident) record(seq, started uint64, now time.Time, failure requestFailure, scope string, logger func() *slog.Logger) {
	if seq <= i.lastSuccess {
		return
	}
	if failure.cause == "" {
		// Even a higher sequence may have been in flight when failure arrived.
		if seq <= i.failedThrough {
			return
		}
		if i.attempts > 0 {
			logger().Info("agent_recovered", "scope", scope, "failed_attempts", i.attempts)
		}
		*i = incident{lastSuccess: seq}
		return
	}
	// Every failure since the last success counts and invalidates in-flight
	// successes. A stale different cause cannot replace or repeat the latest one.
	i.failedThrough = started
	i.attempts++
	if seq < i.lastFailure && failure != i.failure {
		return
	}
	i.lastFailure = max(i.lastFailure, seq)
	if failure != i.failure {
		i.failure = failure
		i.repeats = 0
		i.next = now.Add(time.Minute)
		logger().Error("agent_request_failed", "scope", scope)
		return
	}
	i.repeats++
	if !now.Before(i.next) {
		logger().Error("agent_failure_repeated", "scope", scope, "repeats", i.repeats)
		i.next = now.Add(time.Minute)
		i.repeats = 0
	}
}

// Never log the original error, including URLs, payloads or status text.
func requestResult(ctx context.Context, err error) (string, requestFailure) {
	ctxErr := ctx.Err()
	if err == nil && ctxErr == nil {
		return "success", requestFailure{}
	}
	if ctxErr == context.Canceled || errors.Is(err, context.Canceled) {
		return "canceled", requestFailure{}
	}
	if _, ok := errors.AsType[*agent.SourceConflict](err); ok {
		return "source_changed", requestFailure{}
	}
	if _, ok := errors.AsType[*agent.HostConflict](err); ok {
		return "host_changed", requestFailure{}
	}
	if errors.Is(err, agent.ErrOSQueue) {
		return "queued", requestFailure{}
	}
	if errors.Is(err, agent.ErrDynamicRange) || errors.Is(err, agent.ErrGaugeRange) || errors.Is(err, agent.ErrNumericRange) {
		return "range_limit", requestFailure{}
	}

	netErr, _ := errors.AsType[net.Error](err)
	_, networkFailure := errors.AsType[*net.OpError](err)
	status, hasStatus := errors.AsType[agent.HTTPStatusError](err)
	var failure requestFailure
	switch {
	case ctxErr == context.DeadlineExceeded || errors.Is(err, context.DeadlineExceeded) || netErr != nil && netErr.Timeout():
		failure.cause = "timeout"
	case errors.Is(err, agent.ErrDynamicBusy):
		failure.cause, failure.status = "dynamic_busy", http.StatusServiceUnavailable
	case errors.Is(err, agent.ErrDynamicUnsupported):
		failure.cause, failure.status = "dynamic_unsupported", http.StatusNotFound
	case hasStatus:
		failure.cause, failure.status = "http_status", int(status)
	case errors.Is(err, syscall.ECONNREFUSED) || runtime.GOOS == "windows" && errors.Is(err, syscall.Errno(10061)): // WSAECONNREFUSED
		failure.cause, failure.connection = "connection_refused", true
	case networkFailure:
		failure.cause, failure.connection = "connection_failed", true
	default:
		failure.cause = "invalid_response"
	}
	return "failure", failure
}

func (s *Server) zoomFailure(ctx context.Context, graph config.Graph) {
	if ctx.Err() != nil {
		return
	}
	log := s.log.With("component", "dashboard")
	if config.SafeLogName(graph.Name) {
		log = log.With("graph", graph.Name)
	}
	if config.SafeLogName(graph.Family) {
		log = log.With("family", graph.Family)
	}
	log.Error("zoom_encoding_failed")
}
