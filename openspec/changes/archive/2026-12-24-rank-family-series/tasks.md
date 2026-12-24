## 1. Plan and implementation

- [x] 1.1 Update VERSION once from 0.26.0 to 0.27.0 and run make check-version.
- [x] 1.2 Test and validate rank options in internal/web/config, including malformed and incompatible graph declarations.
- [x] 1.3 Drive original per-identity scoring, limits and correct selected plot frames with failing dense, sparse, signed, derived and reset cases in internal/web/chart.
- [x] 1.4 Verify exact refetch on range changes, legend controls, palette identity and disclosure on both views, including Chrome. Keep both binaries safe.

## 2. Integration and verification

- [x] 2.1 Update README.md, docs/graphs.md, docs/charts.md, docs/metrics.md and applicable development guidance and configuration examples. Verify the example and affected behavior with Go, Chrome and the isolated PostgreSQL table activity fixture.
- [x] 2.2 Run make build, make check-version, make lint, make test, affected race checks, whitespace and strict OpenSpec validation. Review both programs' diagnostics.
- [x] 2.3 Complete independent task and full reviews, resolve findings and verify the approved scope before archival.
