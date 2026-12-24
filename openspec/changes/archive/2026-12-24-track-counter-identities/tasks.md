## 1. Plan and implementation

- [x] 1.1 Update VERSION once from 0.21.0 to 0.22.0 and run make check-version.
- [x] 1.2 Test graph settings and structured keys in internal/web/config and internal/web/chart, including unsafe and malformed labels. Add strict validation and identity handling.
- [x] 1.3 Test per-member reset and compatible interval sums, partial coverage, dense reduction and no-data cases in internal/web/chart. Implement the shared calculation.
- [x] 1.4 Test local and server views and aggregate notices in internal/web/server and testdata. Preserve zoom, source, bounds and inspection parity.

## 2. Integration and verification

- [x] 2.1 Update README.md, docs/graphs.md and docs/charts.md and configuration examples. Verify the example and affected behavior with targeted browser tests and a disposable PostgreSQL fixture showing a reset and a peer.
- [x] 2.2 Run make build, make check-version, make lint, make test, affected race checks, whitespace and strict OpenSpec validation. Review both programs' diagnostics.
- [x] 2.3 Complete independent task and full reviews, resolve findings and verify the approved scope before archival.
