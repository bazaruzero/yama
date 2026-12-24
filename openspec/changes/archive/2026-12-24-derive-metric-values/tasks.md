## 1. Plan and implementation

- [x] 1.1 Update VERSION once from 0.23.0 to 0.24.0 and run make check-version.
- [x] 1.2 Test then implement typed graph validation and complete bounded scalar and dynamic reads in internal/web/config, internal/web/agent and internal/web/server.
- [x] 1.3 Test then implement aligned ratios, signed lookbacks, byte conversion and precision in internal/web/chart and internal/web/server.
- [x] 1.4 Verify browser behavior and diagnostics, add affected integration coverage and align the configuration examples.

## 2. Integration and verification

- [x] 2.1 Update README.md, docs/graphs.md, docs/charts.md and docs/development.md and configuration examples. Verify the example and affected behavior with a disposable PostgreSQL gauge and counter fixture and Chrome inspection.
- [x] 2.2 Run make build, make check-version, make lint, make test, affected race checks, whitespace and strict OpenSpec validation. Review both programs' diagnostics.
- [x] 2.3 Complete independent task and full reviews, resolve findings and verify the approved scope before archival.
