package yama

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"runtime/debug"
	"testing"
)

func TestBuildInfo(t *testing.T) {
	for _, tt := range []struct {
		name     string
		program  string
		settings []debug.BuildSetting
		line     string
		version  string
		commit   string
		dirty    bool
	}{
		{
			name:    "clean",
			program: "yama",
			settings: []debug.BuildSetting{
				{Key: "vcs.revision", Value: "4f8a2bc9a22e5ffabb370112334f661122221111"},
				{Key: "vcs.modified", Value: "false"},
			},
			line:    "yama 0.1.0 (commit: 4f8a2bc, api: v1)",
			version: "0.1.0",
			commit:  "4f8a2bc",
		},
		{
			name:    "dirty",
			program: "yama-web",
			settings: []debug.BuildSetting{
				{Key: "vcs.modified", Value: "true"},
				{Key: "vcs.revision", Value: "a076fec95bcdafba12341122456767fabcd12345"},
			},
			line:    "yama-web 0.1.0-dev (commit: a076fec, dirty, api: v1)",
			version: "0.1.0-dev",
			commit:  "a076fec",
			dirty:   true,
		},
		{
			name:    "missing settings",
			program: "yama",
			line:    "yama 0.1.0 (commit: unknown, api: v1)",
			version: "0.1.0",
			commit:  "unknown",
		},
		{
			name:    "modified setting without a revision",
			program: "yama-web",
			settings: []debug.BuildSetting{
				{Key: "vcs.modified", Value: "true"},
			},
			line:    "yama-web 0.1.0-dev (commit: unknown, dirty, api: v1)",
			version: "0.1.0-dev",
			commit:  "unknown",
			dirty:   true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			build := buildInfo(tt.program, "0.1.0", tt.settings)
			if v, c := build.VersionAndCommit(); v != tt.version || c != tt.commit {
				t.Errorf("reported build %q %q", v, c)
			}
			if got := build.String(); got != tt.line {
				t.Errorf("version line = %q, want %q", got, tt.line)
			}

			var output bytes.Buffer
			build.Log(slog.New(slog.NewJSONHandler(&output, nil)))
			var entry map[string]any
			if err := json.Unmarshal(output.Bytes(), &entry); err != nil {
				t.Fatalf("decode startup log %q: %v", output.String(), err)
			}
			for key, want := range map[string]any{
				"level":   "INFO",
				"program": tt.program,
				"version": tt.version,
				"commit":  tt.commit,
				"dirty":   tt.dirty,
				"api":     "v1",
			} {
				if got := entry[key]; got != want {
					t.Errorf("log %s = %#v, want %#v", key, got, want)
				}
			}
		})
	}
}
