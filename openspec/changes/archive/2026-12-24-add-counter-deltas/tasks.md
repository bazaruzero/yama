## 1. Plan and implementation

- [x] 1.1 Update VERSION once from 0.20.0 to 0.21.0 and run make check-version.
- [x] 1.2 Test configuration, pairing, dense sums and inspection in internal/web/config and internal/web/chart. Run focused Delta tests before implementation.
- [x] 1.3 Implement graph validation, bounded deltas and interval indicators in internal/web/config and internal/web/chart. Verify both Go packages.
- [x] 1.4 Add local and fetched regressions in internal/web/server/testdata and observe them fail. Implement the matching server and browser paths in internal/web/server. Run the panel and browser tests.

## 2. Integration and verification

- [x] 2.1 Update README.md, docs/graphs.md and docs/charts.md and configuration examples. Verify the example and affected behavior with the delta browser suite, grouped examples and a disposable PostgreSQL fixture.
- [x] 2.2 Run make build, make check-version, make lint, make test, affected race checks, whitespace and strict OpenSpec validation. Review both programs' diagnostics.
- [x] 2.3 Complete independent task and full reviews, resolve findings and verify the approved scope before archival.
