## 1. Plan and implementation

- [x] 1.1 Update VERSION once from 0.22.0 to 0.23.0 and run make check-version.
- [x] 1.2 Write failing threshold and scalar history tests, implement validation and bounded typed reads in internal/web/config and internal/web/agent.
- [x] 1.3 Cover missing, changing and inconsistent references, then add source-bound retrieval and steps in internal/web/server and internal/web/chart.
- [x] 1.4 Add browser tests for inspection, zoom and standalone. Implement the matching behavior in internal/web/server/assets and templates.

## 2. Integration and verification

- [x] 2.1 Update README.md, docs/graphs.md, docs/charts.md and docs/development.md and configuration examples. Verify the example and affected behavior with Chrome threshold regressions, checked examples and isolated PostgreSQL gauges.
- [x] 2.2 Run make build, make check-version, make lint, make test, affected race checks, whitespace and strict OpenSpec validation. Review both programs' diagnostics.
- [x] 2.3 Complete independent task and full reviews, resolve findings and verify the approved scope before archival.
