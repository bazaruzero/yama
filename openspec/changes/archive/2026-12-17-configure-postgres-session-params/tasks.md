## 1. Configuration and shipped settings

- [x] 1.1 Derive 0.5.0 from HEAD 0.4.0, run make check-version to see the expected failure, update VERSION once and verify make check-version before the first Apply suite.
- [x] 1.2 Add failing table tests under internal/config for session_params, migration, defaults, validation, privacy and shipped configurations. Verify the failures with go test ./internal/config.
- [x] 1.3 Implement strict session parsing in internal/config/config.go and internal/config/session.go. Verify the acceptance and rejection tables.
- [x] 1.4 Update configs/config.yaml.example, sandbox/config.yaml and sandbox/config_uat.yaml. Verify both sandboxes and template with go test ./internal/config.

## 2. Session setup and safe diagnostics

- [x] 2.1 Extend protocol tests in internal/postgres for application, reuse, expansion, connection budget, dotted names, refusals and recovery. Verify failure before implementation.
- [x] 2.2 Configure all physical sessions in internal/postgres under the login guard. Verify go test ./internal/postgres.
- [x] 2.3 Write failing tests for safe diagnostics, startup, later failures and temporary recovery in internal/collect and cmd/yama. Verify failures at the expected phase.
- [x] 2.4 Classify session errors in internal/postgres and report via internal/collect/reconnect.go. Verify targeted tests, redaction, retry decisions and go test -race ./internal/postgres ./internal/collect ./cmd/yama.
- [x] 2.5 Align README.md, docs/agent.md, docs/postgres-connections.md and docs/logging.md with configs/config.yaml.example. Verify the migration, defaults and error examples against tests.

## 3. Apply checks and handoff

- [x] 3.1 Verify make build, make check-version, make lint and make test. Exercise session settings with an isolated fixture and check both binaries.
- [x] 3.2 Verify openspec schema validate superpowers-bridge, openspec validate --all --strict and Git whitespace checks including new files.
- [x] 3.3 Resolve independent task and full diff reviews. Leave the change active, unstaged and uncommitted for maintainer testing. Repeat make check-version after feedback and before archival.
