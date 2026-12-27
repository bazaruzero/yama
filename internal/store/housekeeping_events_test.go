package store

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
)

func TestHousekeepingEvents(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		for _, level := range []string{"error", "info", "debug"} {
			t.Run(format+"/"+level, func(t *testing.T) {
				var buf bytes.Buffer
				log, _ := logging.New(config.LogConfig{Level: level, Format: format}, "db", &buf)
				e := housekeepingEvents{log: log}
				ctx := t.Context()
				now := time.Unix(123, 0)
				fail := fmt.Errorf("postgres://secret SELECT sensitive_value: %w", os.ErrPermission)
				e.report(ctx, now, "measurement", fail)
				e.report(ctx, now.Add(59*time.Second), "measurement", fail)
				e.report(ctx, now.Add(time.Minute), "measurement", fail)
				e.report(ctx, now.Add(time.Minute), "measurement", errors.ErrUnsupported)
				e.report(ctx, now.Add(time.Minute), "rotation", errors.New("secret"))
				e.report(ctx, now, "removal", nil)
				canceled, cancel := context.WithCancel(ctx)
				cancel()
				e.report(canceled, now, "rotation", nil)
				e.report(canceled, now, "measurement", context.Canceled)
				e.checked(ctx, 5*time.Millisecond, -1, 1000, 0)
				e.report(ctx, now, "measurement", nil)
				e.report(ctx, now, "measurement", nil)
				e.checked(ctx, 7*time.Millisecond, 923, 1000, 2)

				for _, secret := range []string{"secret", "SELECT", "sensitive_value"} {
					if strings.Contains(buf.String(), secret) {
						t.Fatalf("leaked %q in %s", secret, buf.String())
					}
				}
				want := []string{
					"ERROR housekeeping_failed measurement permission_denied",
					"ERROR housekeeping_failed measurement permission_denied",
					"ERROR housekeeping_failed measurement unsupported",
					"ERROR housekeeping_failed rotation storage_error",
				}
				if level == "debug" {
					want = append(want, "DEBUG housekeeping_checked 5 <nil> 1000 0")
				}
				if level != "error" {
					want = append(want, "INFO housekeeping_recovered measurement")
				}
				if level == "debug" {
					want = append(want, "DEBUG housekeeping_checked 7 923 1000 2")
				}
				lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
				if len(lines) != len(want) {
					t.Fatalf("wanted %d events, got %s", len(want), buf.String())
				}
				for i, line := range lines {
					fields := housekeepingFields(t, format, line)
					got := fmt.Sprint(fields["level"], " ", fields["event"])
					if fields["event"] == "housekeeping_checked" {
						got += " " + fmt.Sprintln(fields["elapsed_ms"], fields["measured_bytes"], fields["limit_bytes"], fields["removed_segments"])
					} else {
						got += " " + fmt.Sprint(fields["operation"])
						if fields["event"] == "housekeeping_failed" {
							got += " " + fmt.Sprint(fields["cause"])
						}
					}
					if fields["component"] != "housekeeping" || strings.TrimSpace(got) != want[i] {
						t.Errorf("want housekeeping %q, got %s", want[i], line)
					}
				}
			})
		}
	}
}

func housekeepingFields(t *testing.T, format, line string) map[string]any {
	t.Helper()
	fields := map[string]any{}
	if format == "json" {
		if err := json.Unmarshal([]byte(line), &fields); err != nil {
			t.Fatal(err)
		}
	} else {
		for _, field := range strings.Fields(line) {
			k, v, _ := strings.Cut(field, "=")
			fields[k] = v
		}
	}
	return fields
}
