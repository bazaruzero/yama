## 1. Plan and implementation

- [x] 1.1 Update VERSION once from 0.24.0 to 0.25.0 and run make check-version.
- [x] 1.2 Use failing configuration and group tests to drive optional status binding and strict payload consistency in internal/config, internal/postgres and internal/collect.
- [x] 1.3 Test version, role, failed poll, permission, cancellation, atomicity, diagnostics and recovery. Record only known states under the verified source, using bounded storage outside scheduler locks.
- [x] 1.4 Cover cutoff, missing evidence, empty frames and source conflict on both dashboard views. Implement the family graph option, verified latest read and safe status message.

## 2. Integration and verification

- [x] 2.1 Update README.md, docs/metrics.md, docs/graphs.md, docs/charts.md and the affected diagnostic and development guides and configuration examples. Verify the example and affected behavior with focused Chrome, group and scheduler checks plus the unprivileged PostgreSQL fixture.
- [x] 2.2 Run make build, make check-version, make lint, make test, affected race checks, whitespace and strict OpenSpec validation. Review both programs' diagnostics.
- [x] 2.3 Complete independent task and full reviews, resolve findings and verify the approved scope before archival.
