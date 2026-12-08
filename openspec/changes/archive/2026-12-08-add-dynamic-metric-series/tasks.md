## 1. Configuration and collection

- [x] 1.1 Extend `internal/config/config.go` and its table-driven tests for dynamic base types, distinct aliases, duplicate names, and invalid cross-type fields.
- [x] 1.2 Add a variable-row result reader in `internal/postgres/` with tests for column order and types, empty results, explicit zero, exact keys, invalid rows, final cursor errors, and limit boundaries.
- [x] 1.3 Wire dynamic execution through `internal/collect/collector.go` and `cmd/yama/main.go`. Verify one scheduled job per family, the shared UTC timestamp, cancellation and timeout, and later collection after failure in collector and scheduler tests.

## 2. Storage and agent API

- [x] 2.1 Extend the source-scoped Badger implementation in `internal/store/`. Verify atomic publication, replay and conflict, empty and zero, type changes, source/family isolation, and legacy coexistence against a reopened store.
- [x] 2.2 Add family history retrieval in `internal/api/` and its tests. Verify range ordering, exact selectors and source proofs, existing point responses, every size limit, admission saturation, cancellation, and source conflicts before storage access.

## 3. Frontend data and chart

- [x] 3.1 Add the family/stacked chart form to `internal/web/config/config.go` with tests for invalid combinations and existing graph configuration compatibility.
- [x] 3.2 Implement bounded family history decoding and source proof in `internal/web/agent/`. Verify malformed bodies, empty arrays, value presence, ordered bounds, conflict, unsupported route, and typed limit and busy states.
- [x] 3.3 Route dynamic panels through `internal/web/server/server.go` and `source_context.go`. Test single-family requests, bounded concurrent processing, scope changes affecting mixed dashboards, and panel-local errors and recovery.
- [x] 3.4 Add stack geometry and legends in `internal/web/chart/`. Verify true stack totals, the T1–T5 fixture, raw readings, absent/zero layers, stable colors, per-category extrema, dense limits, and signed and mixed-type states.

## 4. Browser controls

- [x] 4.1 Wire dynamic visibility and native links through `internal/web/server/chart_view.go` and `internal/web/server/assets/app.js`. Verify exact filter identity, loss and return of categories, URL bounds, keyboard and modifier controls, and independent graph tabs.
- [x] 4.2 Add complete source-bound dynamic coverage and local zoom in `internal/web/chart/`, `internal/web/server/templates/panelbody.tmpl` and the browser assets. Verify local and fetched zoom, Reset, compact labels, no polling when Off, and no late or foreign-source swap.
- [x] 4.3 Use a Chromium fixture under `internal/web/server/testdata/` to verify T1–T5, mixed static and dynamic panels, fixed and rolling ranges, stale refresh, history, tooltip values and narrow standalone layout. Run the existing scoped browser regressions.

## 5. Verification and handoff

- [x] 5.1 Update `README.md` and the tracked examples under `sandbox/` with an opt-in wait-category family and its graph. Verify existing and example config loads. Document source ownership, range limits, and the upgrade sequence.
- [x] 5.2 Run `make test`, `make lint`, Linux and Windows builds, the browser cases, and strict OpenSpec validation. Record verification and present the change for operator review before synchronization, archive, and the single feature commit.
