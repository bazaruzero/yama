// Package logging provides structured diagnostics for the agent.
package logging

import (
	"io"
	"log/slog"
	"sync"

	"github.com/bazaruzero/yama/internal/config"
)

// New creates event and statistics loggers that write to the same destination.
func New(cfg config.LogConfig, instance string, w io.Writer) (events, stats *slog.Logger) {
	level := slog.LevelInfo
	switch cfg.Level {
	case "debug":
		level = slog.LevelDebug
	case "error":
		level = slog.LevelError
	}
	destination := &serializedWriter{writer: w}
	build := func(level slog.Level) *slog.Logger {
		options := &slog.HandlerOptions{Level: level, ReplaceAttr: recordAttribute}
		var handler slog.Handler
		if cfg.Format == "json" {
			handler = slog.NewJSONHandler(destination, options)
		} else {
			handler = slog.NewTextHandler(destination, options)
		}
		return slog.New(handler).With("instance", instance)
	}
	return build(level), build(slog.LevelInfo)
}

func recordAttribute(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) == 0 {
		switch attr.Key {
		case slog.MessageKey:
			attr.Key = "event"
		case slog.TimeKey, "last_attempt_at", "next_attempt_at":
			if attr.Value.Kind() == slog.KindTime {
				attr.Value = slog.StringValue(attr.Value.Time().UTC().Format("2006-01-02T15:04:05.000Z"))
			}
		}
	}
	return attr
}

// The two slog handlers each have their own lock, so serialize at the destination too.
type serializedWriter struct {
	mu     sync.Mutex
	writer io.Writer
}

func (w *serializedWriter) Write(record []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.writer.Write(record)
}
