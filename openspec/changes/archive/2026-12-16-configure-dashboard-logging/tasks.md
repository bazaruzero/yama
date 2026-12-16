## 1. Configuration and ownership

- [x] 1.1 Test optional settings, mask validation, conflicting writers and protected paths in internal/web/config and internal/logging. Verify new cases fail first.
- [x] 1.2 Update VERSION from git show HEAD:VERSION once for the compatible minor feature. Verify make check-version.
- [x] 1.3 Share parsing and ownership through internal/config/logging.go, internal/logname/name.go and internal/web/config. Verify agent compatibility, web defaults, overrides and rotation with package tests.

## 2. Dashboard process and operator setup

- [x] 2.1 Add command and fixture tests in cmd/yama-web and cmd/internal/cmdtest. Verify old startup, stderr, locking, shutdown and sample behavior fail new assertions first.
- [x] 2.2 Route startup, HTTP and shutdown events through managed output in cmd/yama-web/main.go. Verify both commands, failed destinations, signals and offline versions.
- [x] 2.3 Update configs/webui.yaml.example, sandbox/webui.yaml and sandbox/run.sh. Verify both configs, bash syntax and isolation with temporary paths.

## 3. Observed failures and guidance

- [x] 3.1 Test agent-scoped field safety, repeat grouping, ordering, split requests, cancellation and recovery in internal/web/server. Verify red cases on current handlers.
- [x] 3.2 Integrate structured events at the existing source and history boundaries in internal/web/server. Verify focused and race tests and unchanged HTTP behavior.
- [x] 3.3 Update README.md, docs, AGENTS.md and openspec/config.yaml. Verify event names, settings, operating limits and migration against the tests and examples.

## 4. Review and handoff

- [x] 4.1 Verify make build, make check-version, make lint, make test, dashboard browser checks and isolated startup with temporary inputs.
- [x] 4.2 Verify OpenSpec schema and all specs strictly, check whitespace and obtain full diff review. Hold the unstaged change for operator checks and repeat make check-version before archival after approval.
