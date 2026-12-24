## 1. Plan and implementation

- [x] 1.1 Update VERSION once from 0.27.0 to 0.28.0 and run make check-version.
- [x] 1.2 Drive group output configuration and strict PostgreSQL JSONB decoding with failing tests, then implement the bounded ordered envelope.
- [x] 1.3 Test atomic write, changes_only, source isolation and latest and paged history with an empty completion boundary. Keep the outer wire and storage formats stable.
- [x] 1.4 Validate records graphs, render all states safely, verify all snapshots before success and test history inspection on the dashboard and standalone view.

## 2. Integration and verification

- [x] 2.1 Update README.md, docs/metrics.md, docs/api.md, docs/graphs.md, docs/charts.md and applicable diagnostic and development guides and configuration examples. Verify the example and affected behavior with targeted Go and Chrome tests, a PostgreSQL progress query and a least-privilege operation fixture.
- [x] 2.2 Run make build, make check-version, make lint, make test, affected race checks, whitespace and strict OpenSpec validation. Review both programs' diagnostics.
- [x] 2.3 Complete independent task and full reviews, resolve findings and verify the approved scope before archival.
