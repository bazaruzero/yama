# Dashboard Logging Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development and TDD.
> Keep each reviewed checkpoint unstaged for a single commit after approval.

**Goal:** Give yama-web quiet, useful diagnostics and bounded managed logs.

**Architecture:** Reuse the existing synchronous logging output, archive worker
and validated names with a dashboard-specific identity. Observe the existing
source and history boundaries independently of browser status.

**Tech Stack:** Go 1.27.1, slog, yaml.v3, net/http and existing OS locks.

**Spec:** This change's design.md, specs/*/spec.md and tasks.md.

## Global Constraints

Use the existing main checkout. No new dependencies or UI changes.
Preserve collector settings and events. Use English in all project files.
Run Go and Make from the repository root. Avoid the shared sandbox launcher.
The controller updates VERSION once to 0.3.0 during apply and records checks.
At each checkpoint submit the unstaged diff for spec and quality reviews.

## Review Focus

- A dashboard and a collector with distinct identities share one directory.
- A per-agent graph file can have the same name as a planned archive.
- A foreign lock or disk failure can invalidate startup or an active writer.
- Overlapping requests and split history can produce false recoveries.
- Upstream URLs, HTTP bodies and browser arguments can contain private data.

---

## Task 1: Strict configuration and shared file ownership

Files: internal/web/config/{config,agents,logging_test}.go,
internal/config/logging.go, internal/logname/name.go and tests,
internal/logging/output.go and ownership tests as needed.

- [x] Write TestDashboardLogging with tables for both legacy and directory forms.
  Assert `cfg.Log.Output == "stderr"`, `cfg.Log.Level == "info"`, text,
  no reports, override and invalid override, explicit and default names,
  reordered masks, missing separators, unknown or duplicate settings, nulls,
  invalid size and interval including overflow. Verify file and field in errors.
- [x] Write TestDashboardLogOwnership with real temp paths, matching names and
  changed masks, noncolliding agent and web writers, reserved support paths,
  and resolved global and per-agent graph inputs including a collision.
- [x] Run `go test ./internal/web/config ./internal/logname ./internal/logging`.
  Observe missing behavior before production changes. Add smaller red cases
  before changing further behavior.
- [x] Extend SystemConfig with UI.Name, Log (shared config.LogConfig) and
  InstanceName() string. Parse optional fields in parseSystem. Factor strict
  common readers out of the existing agent path, preserving its own fields.
  Use YAMA_WEB_LOG_LEVEL for the dashboard. Validate via the same mask rules
  with {ui.name}. Set FileAgent to web- plus the resolved filename identity.
- [x] Expose `func (cfg *SystemConfig) LogInputs(configPath, graphsPath string) ([]string, error)`
  in internal/web/config/agents.go, sharing resolution with LoadAgentGraphs.
  Include system, CLI and effective overrides. Exercise it with OpenOutput.
- [x] Confirm `go test ./internal/config ./internal/logname ./internal/logging ./internal/web/config ./cmd/yama`
  passes, including the preexisting agent contract. Review checkpoint 1.

## Task 2: Lifecycle and launcher

Files: cmd/yama-web/main.go, cmd/yama-web/logging_test.go,
cmd/internal/cmdtest/version.go, internal/web/config and the shared
internal/config/config.go YAML diagnostic for safe input errors,
configs/webui.yaml.example,
sandbox/webui.yaml and sandbox/run.sh.

- [x] Write TestDashboardOutput and update CheckVersionCommand. Assert
  `strings.Count(stderr, "event=startup_failed") == 1` on missing input,
  identity fields, no leaks, no files for --version, file-only silence,
  valid JSON, identical both streams, error filtering, locked log exit 1,
  protected overrides, readiness and signal shutdown. Exercise fatal write
  handling with a controlled failure. Check shipped and sandbox examples.
- [x] Run `go test ./cmd/yama-web` to see the old behavior fail.
- [x] Wire a testable run path to settings, LogInputs, logging.OpenOutput,
  logging.New and StartMaintenance. Use build.WithIdentity, startup_failed,
  logging_failed, ready and shutdown events. Preserve the readiness phrase
  `dashboard listening` as a field for existing browser fixtures. Bound HTTP
  shutdown to ten seconds. Check Failed, Err and Close. Keep safe stderr
  fallback for early failures and avoid raw HTTP diagnostics. Test invalid
  private values and redact them in input validation, preserving field names.
- [x] Add ui.name, level info, file, ./logs, default dashboard mask, text and
  all six rotation settings to both YAML files. Follow the agent redirection
  in the launcher. Preserve unrelated user config.
- [x] Verify `go test ./cmd/... ./internal/web/config` and
  `bash -n sandbox/run.sh`. Review checkpoint 2.

## Task 3: Request diagnostics and operator contract

Files: internal/web/server/{diagnostics,diagnostics_test,server,directory,source_context,dynamic_panel,health}.go,
internal/web/agent if typed causes are needed, README.md, docs/{README,dashboard,development,logging}.md,
AGENTS.md and openspec/config.yaml.

- [x] Add TestDashboardDiagnostics with a captured logger, fake time, HTTP
  fixtures and text/JSON tables. Check one ERROR for concurrent refused
  connections, one notice with repeats after a minute, one INFO recovery
  with failed_attempts, independent agents, stale completions, safe causes
  and DEBUG duration_ms. Check no INFO on routine success, no credential
  or raw response in any record and no ERROR on a canceled request.
- [x] Add focused tests for series-local failures, split family partial
  success, expected conflicts and queue cancellation. Run
  `go test ./internal/web/server -run 'Diagnostics|Incident'` and observe red.
- [x] Add bounded per-agent observation state with an injected clock.
  Start an observation before discovery, a series request or a complete
  family request. Complete it once with success or a safe failure category.
  Reuse the existing handler call sites. Keep the directory UI unchanged.
- [x] Replace raw render, zoom and response errors with scoped events.
  Test all three levels and existing HTTP behavior with
  `go test -race ./internal/web/...`. Expect all packages to pass.
- [x] Document the tested fields, masks, lifecycle, incident policy, limitations,
  migration and launcher for operators. Extend future change guidance for both
  binaries. Check documentation against the samples. Review checkpoint 3.

## Integration and review

- [x] Run make build, make check-version, make lint and make test. Use
  docs/development.md for browser tests. Run isolated subprocess smoke checks.
- [x] Run openspec schema validate superpowers-bridge and openspec validate
  --all --strict, check tracked and new file whitespace and review all edits.
  Require green results and resolve review issues. Stop for maintainer review.
  After approval, repeat make check-version before archival and follow AGENTS.md.
