package store

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"
)

// Only the housekeeping worker touches these operation-specific incidents.
type housekeepingEvents struct {
	log       *slog.Logger
	incidents map[string]housekeepingIncident
}

type housekeepingIncident struct {
	cause    string
	reported time.Time
}

func (e *housekeepingEvents) report(ctx context.Context, now time.Time, operation string, err error) {
	if ctx.Err() != nil || errors.Is(err, context.Canceled) {
		return
	}
	last, active := e.incidents[operation]
	if err == nil {
		if active {
			delete(e.incidents, operation)
			e.log.InfoContext(ctx, "housekeeping_recovered", "component", "housekeeping", "operation", operation, "cause", last.cause)
		}
		return
	}
	cause := housekeepingCause(err)
	if active && last.cause == cause && now.Sub(last.reported) < time.Minute {
		return
	}
	if e.incidents == nil {
		e.incidents = make(map[string]housekeepingIncident)
	}
	e.incidents[operation] = housekeepingIncident{cause, now}
	e.log.ErrorContext(ctx, "housekeeping_failed", "component", "housekeeping", "operation", operation, "cause", cause)
}

func housekeepingCause(err error) string {
	switch {
	case errors.Is(err, errNoProgress):
		return "no_progress"
	case errors.Is(err, errOwnership):
		return "invalid_ownership"
	case errors.Is(err, errSegmentPinned):
		return "segment_pinned"
	case errors.Is(err, errors.ErrUnsupported):
		return "unsupported"
	case errors.Is(err, os.ErrPermission):
		return "permission_denied"
	default:
		return "storage_error"
	}
}

func (e *housekeepingEvents) checked(ctx context.Context, elapsed time.Duration, measured, limit int64, removed int) {
	if ctx.Err() != nil {
		return
	}
	var size slog.Attr
	if measured >= 0 {
		size = slog.Int64("measured_bytes", measured)
	}
	e.log.LogAttrs(ctx, slog.LevelDebug, "housekeeping_checked",
		slog.String("component", "housekeeping"), slog.Int64("elapsed_ms", elapsed.Milliseconds()),
		size, slog.Int64("limit_bytes", limit), slog.Int("removed_segments", removed))
}

type cleanupSummary struct {
	removed, bySize int
	before, after   int64
}

func (result cleanupSummary) reason() string {
	switch result.bySize {
	case 0:
		return "age"
	case result.removed:
		return "size"
	}
	return "age_and_size"
}

func (result cleanupSummary) freedBytes() *int64 {
	if result.before < 0 || result.after < 0 {
		return nil
	}
	n := max(result.before-result.after, 0)
	return &n
}

func (e *housekeepingEvents) cleaned(ctx context.Context, elapsed time.Duration, result cleanupSummary) {
	var before, after, change slog.Attr
	if result.before >= 0 {
		before = slog.Int64("before_bytes", result.before)
	}
	if result.after >= 0 {
		after = slog.Int64("after_bytes", result.after)
	}
	if freed := result.freedBytes(); freed != nil {
		change = slog.Int64("freed_bytes", *freed)
	} else {
		change = slog.String("measurement", "unavailable")
	}
	e.log.LogAttrs(ctx, slog.LevelInfo, "housekeeping_cleaned",
		slog.String("component", "housekeeping"), slog.String("reason", result.reason()),
		slog.Int("removed_segments", result.removed), slog.Int64("elapsed_ms", elapsed.Milliseconds()),
		before, after, change)
}
