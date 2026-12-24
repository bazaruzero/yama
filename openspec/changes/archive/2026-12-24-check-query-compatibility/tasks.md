## 1. Plan and implementation

- [x] 1.1 Update VERSION once from 0.29.0 to 0.30.0 and run make check-version.
- [x] 1.2 Test and implement strict optional extensions on jobs in internal/config and propagate them through all version variants.
- [x] 1.3 Drive the same-session check and parent failure behavior with internal/postgres and internal/collect tests covering deadlines, role, cancellation and database routing.
- [x] 1.4 Test and implement the missing_extension reason in internal/dynamic and internal/web/server on both bound panel paths, preserving historical cutoffs.

## 2. Integration and verification

- [x] 2.1 Update README.md, docs/metrics.md, docs/graphs.md, docs/logging.md and applicable status guidance and configuration examples. Verify the example and affected behavior with Go and Chrome tests, plus installation, removal, permission denial and recovery on a private PostgreSQL instance.
- [x] 2.2 Run make build, make check-version, make lint, make test, affected race checks, whitespace and strict OpenSpec validation. Review both programs' diagnostics.
- [x] 2.3 Complete independent task and full reviews, resolve findings and verify the approved scope before archival.
