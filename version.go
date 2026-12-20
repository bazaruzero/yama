// Package yama reports the build identity shared by the YAMA commands.
package yama

import (
	_ "embed"
	"fmt"
	"log/slog"
	"runtime/debug"
	"strings"
)

//go:embed VERSION
var productVersion string

const apiVersion = "v1"

// BuildInfo describes a YAMA executable's version and source revision.
type BuildInfo struct {
	program string
	version string
	commit  string
	dirty   bool
}

// CurrentBuild returns the executable's embedded build identity.
func CurrentBuild(program string) BuildInfo {
	var settings []debug.BuildSetting
	if info, ok := debug.ReadBuildInfo(); ok {
		settings = info.Settings
	}
	return buildInfo(program, strings.TrimSpace(productVersion), settings)
}

func buildInfo(program, version string, settings []debug.BuildSetting) BuildInfo {
	build := BuildInfo{program: program, version: version, commit: "unknown"}
	for _, setting := range settings {
		switch setting.Key {
		case "vcs.revision":
			if setting.Value != "" {
				build.commit = setting.Value[:min(7, len(setting.Value))]
			}
		case "vcs.modified":
			build.dirty = setting.Value == "true"
		}
	}
	if build.dirty {
		build.version += "-dev"
	}
	return build
}

// VersionAndCommit returns the same build identifiers used by startup logs.
func (build BuildInfo) VersionAndCommit() (string, string) {
	return build.version, build.commit
}

// String formats the identity as one line for the version flag.
func (build BuildInfo) String() string {
	var marker string
	if build.dirty {
		marker = ", dirty"
	}
	return fmt.Sprintf("%s %s (commit: %s%s, api: %s)", build.program, build.version, build.commit, marker, apiVersion)
}

// Log writes the identity as an INFO record with structured fields.
func (build BuildInfo) Log(log *slog.Logger) {
	build.WithIdentity(log).Info("build identity")
}

// WithIdentity attaches the build fields to a startup or failure record.
func (build BuildInfo) WithIdentity(log *slog.Logger) *slog.Logger {
	return log.With(
		"program", build.program, "version", build.version, "commit", build.commit,
		"dirty", build.dirty, "api", apiVersion)
}
