## 1. Plan and implementation

- [x] 1.1 Update VERSION once from 0.25.0 to 0.26.0 and run make check-version.
- [x] 1.2 Drive paired field validation in internal/config with failing tests for enabled and disabled jobs, limits, types and shared counts.
- [x] 1.3 Test and enforce selected keys, native integer count and atomic validation in internal/postgres. Demonstrate bounded SQL without filtering out totals.
- [x] 1.4 Drive graph loading, verified historical omission evidence, safe diagnostics and range interaction with tests in internal/web and Chrome.

## 2. Integration and verification

- [x] 2.1 Update README.md, docs/metrics.md, docs/graphs.md, docs/charts.md and relevant development and logging notes and configuration examples. Verify the example and affected behavior with targeted Go and Chrome tests and an isolated PostgreSQL query with 257 candidates.
- [x] 2.2 Run make build, make check-version, make lint, make test, affected race checks, whitespace and strict OpenSpec validation. Review both programs' diagnostics.
- [x] 2.3 Complete independent task and full reviews, resolve findings and verify the approved scope before archival.
