## 1. Plan and implementation

- [x] 1.1 Update VERSION once from 0.28.0 to 0.29.0 and run make check-version.
- [x] 1.2 Test and implement strict top-level database selection in internal/config and propagate it to all query shapes and variants.
- [x] 1.3 Test and implement target routing in internal/postgres and internal/collect with bounded replacement, local errors, role checks and recovery.
- [x] 1.4 Reject retargeting in cmd/yama and internal/store with tests for retained history, source isolation, restart, and safe startup errors.

## 2. Integration and verification

- [x] 2.1 Update README.md, docs/metrics.md, docs/agent.md, docs/logging.md and applicable storage guidance and configuration examples. Verify the example and affected behavior with targeted Go tests and a real one-slot PostgreSQL fixture, including a database becoming unavailable and returning.
- [x] 2.2 Run make build, make check-version, make lint, make test, affected race checks, whitespace and strict OpenSpec validation. Review both programs' diagnostics.
- [x] 2.3 Complete independent task and full reviews, resolve findings and verify the approved scope before archival.
