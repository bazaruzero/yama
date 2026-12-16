## 1. Settings and version

- [x] 1.1 Set VERSION once from 0.3.0 to 0.4.0 and verify with make check-version.
- [x] 1.2 Add failing configuration tests under internal/config for defaults, overrides, validation and safe errors. Verify the focused failure.
- [x] 1.3 Implement PostgreSQL timing settings in internal/config/config.go and update configs/config.yaml.example. Verify go test ./internal/config.

## 2. Physical login protection

- [x] 2.1 Add failing protocol and classification tests in internal/postgres for concurrent and fallback login, deadlines, SQLSTATE boundaries and capacity. Verify focused failures.
- [x] 2.2 Guard creation, classify login outcomes and report loss across all query shapes in internal/postgres. Verify go test -race ./internal/postgres.

## 3. Supervision and diagnostics

- [x] 3.1 Add failing tests in internal/collect and cmd/yama for timing, suspension, recovery, API, cancellation, redaction and statuses. Verify failures before behavior changes.
- [x] 3.2 Manage one retry schedule and statistics across pool lifetimes in internal/collect. Verify go test -race ./internal/collect.
- [x] 3.3 Integrate service lifetime, safe events and terminal statuses in cmd/yama. Verify go test -race ./cmd/yama and the combined affected packages.

## 4. Operations and handoff

- [x] 4.1 Update both README files, docs/agent.md and docs/logging.md. Add docs/postgres-connections.md with detailed scenarios, operator actions and timing examples. Check links, the complete systemd unit and YAML alignment.
- [x] 4.2 Review the full diff, check the example and run fixture smoke checks. Verify make build, make check-version, make lint, make test, race tests, both whitespace checks and strict OpenSpec validation.
- [x] 4.3 Leave the active change unstaged in main for operator review. Require approval and a fresh make check-version before archival.

## 5. Review feedback on minute reminders

- [x] 5.1 Cover the revised connection_unavailable event with failing text and JSON tests.
- [x] 5.2 Report cumulative outage totals and the UTC attempt schedule, keep retry_in_ms only on connection_lost and update the operator guides.
- [x] 5.3 Review and retest the revision, check the built agent during a minute-long outage and leave the work unstaged for operator review.

## 6. Review feedback on retry visibility

- [x] 6.1 Capture failing tests for retry timing, numbering, log levels, cancellation and recovery.
- [x] 6.2 Log each supervised retry at INFO with its number and planned and actual delay, then update both operator guides.
- [x] 6.3 Review the updated diff, verify live logs against actual retries and rerun project checks. Keep the active change unstaged.
