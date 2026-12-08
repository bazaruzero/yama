# Dynamic Metric Families Implementation Plan

> Use Superpowers subagent-driven development and test-driven development. The operator approved this design and authorized Apply.

**Goal** Collect variable category/value rows into source-bound snapshots and inspect their history in ranked stacked columns or a configured area chart.

**Architecture** A shared snapshot contract connects the collector, scoped Badger store, agent HTTP endpoints, and both chart renderers. Keep the existing source-proof, panel refresh, and zoom paths in use for both chart modes.

**Stack** Go, pgx, Badger, strict YAML, embedded SVG, and the existing Node and Chromium test tools.

**Spec** [Design](design.md), [tasks](tasks.md), and the [six spec deltas](specs/).

## Global constraints

- Use `feature/dynamic-metrics` at `a2eac415216f271cdb4b33dd6c188697061746ba` in the existing YAMA clone. The checkout includes DATA-01. Keep legacy records, point endpoint responses, static configs, existing line charts and controls compatible.
- Preserve one PostgreSQL connection ceiling and the existing timeout, UTC cycle and shutdown behavior. Use the current Badger persistence model. Use the approved bounds of 256 key bytes and 256 rows, 100,000 snapshots, 500,000 observations, 512 categories, 32 MiB encoded, and two dynamic histories per process. Preserve atomic snapshot visibility and source verification.
- Use the existing project dependencies and static Go binaries. Runtime browser assets remain embedded, self-hosted, and vanilla JavaScript.
- Run Go in Debian WSL from `/mnt/c/Users/admin/Documents/ChatGPT/YAMA-DEV/yama`. Use Windows Node, the built Windows web binary, and the installed Chromium for browser tests. Baseline `make test` and `make lint` passed.
- Write each behavior test and record meaningful RED before the corresponding production change. Implement the smallest satisfying behavior, run GREEN, then capture a scoped diff, hashes, and saved test output for review. The operator will review Apply before spec sync, archive, and one final feature commit.

## Review focus

- A final cursor error following valid rows cannot become an empty snapshot. Task 2 covers it.
- Family digests, legacy prefixes and source restarts cannot mix histories. Task 1 checks pathological exact names and on-disk A→B→A.
- A size limit, cancellation or invalid payload must not leak a prefix or a slot. Task 3 checks bounds, encoding and cancellation and task 5 checks panel recovery.
- Zero and per-layer spikes remain inspectable even when a total is flat and several categories share a timestamp. Task 4 checks topology, extrema, raw data and summary parity.
- Source changes and Back/Forward can interleave with dynamic zoom or a held fragment. Task 6 verifies that the original verified source and URL pin cannot be overridden.

## Task 1. Snapshot model and scoped Badger storage

**Maps to** 2.1. **Files** `internal/dynamic/snapshot.go`, `snapshot_test.go`, `internal/store/snapshots.go`, `snapshots_test.go`.

**Interfaces**

```go
type ValueType string // dynamic.Gauge and dynamic.Counter
type Observation struct { Key string; Value float64 }
type Snapshot struct { Timestamp time.Time; ValueType ValueType; Observations []Observation }
func ValidateKey(key string) error
func ValidateObservations(observations []Observation) error
func (s *ScopedStore) WriteSnapshot(ctx context.Context, family string, snapshot dynamic.Snapshot) error
func (s *ScopedStore) VisitSnapshots(ctx context.Context, family string, from, to time.Time, visit func(dynamic.Snapshot) error) error
```

Use JSON names `key`, `value`, `timestamp`, `value_type`, and `observations`. Export the limits as `MaxCategoryBytes`, `MaxRows`, `MaxSnapshots`, `MaxObservations`, `MaxCategories`, `MaxHistoryBytes` and `MaxConcurrentHistories` in `internal/dynamic`. Expose `dynamic.ErrRangeLimit` for storage budgets. The ordered visitor uses one read transaction. A caller buffers the response until the visitor succeeds.

- [x] **Step 1** Write `TestScopedSnapshotsReopen`, `TestScopedSnapshotReplay`, `TestScopedSnapshotLimits`, and model vectors. Assert A→B→A, empty and zero, differing types over time, exact string and legacy key isolation, final atomicity, idempotence, concurrent reads, and cancellation.
- [x] **Step 2** Run `go test ./internal/dynamic ./internal/store -run 'Snapshot|Dynamic' -count=1` and observe failing assertions for unwritten or invalidly merged results. Minimal missing-interface stubs may establish behavioral RED.
- [x] **Step 3** Implement shared validation, the versioned record, and transactional family exact-name registration and write. Use distinct record kinds, the existing sign-ordered suffix and collision checks. Preserve sorted exact keys, UTC type metadata and an empty array. Validate before the write and observe context during reads and admission.
- [x] **Step 4** Run `go test ./internal/dynamic ./internal/store -count=1` with real Badger reopen tests and the scoped storage race checks. Capture the reviewed contract.

## Task 2. Configuration, pgx, and scheduling

**Maps to** 1.1–1.3. **Files** `internal/config/config.go` and tests, `internal/postgres/dynamic.go` and tests, `internal/collect/collector.go` and collection tests.

**Interfaces** Use `MetricTypeDynamic` and fields `ValueType`, `KeyColumn`, `ValueColumn`. `(*postgres.Pool).QueryDynamic(ctx context.Context, query, keyColumn, valueColumn string) ([]dynamic.Observation, error)` validates fields and rows. The collector uses the pool and source-scoped writer through narrow dynamic interfaces while keeping the scalar and multi entry points. Task 1 supplies `WriteSnapshot`.

- [x] **Step 1** Write `TestLoadDynamicMetrics`, `TestReadDynamicRows` and `TestDynamicCollection` cases. Cover both base types, exact aliases in either order, valid typed empty results, SQL row types (including smallint and numeric), duplicate keys, nulls, non-finite values, the 256 and 257 boundaries, a final cursor error, storage failure, shared timestamp, and deadline.
- [x] **Step 2** Run `go test ./internal/config ./internal/postgres ./internal/collect -run 'Dynamic' -count=1` to capture the missing behavior.
- [x] **Step 3** Apply type-dependent config validation, inspect aliases and PostgreSQL OIDs before scanning, and use the snapshot writer only after every row and final cursor status succeeds. Keep the existing scheduler and timeout path, including later eligible jobs. Confirm the production pool and scoped store satisfy the dynamic interfaces.
- [x] **Step 4** Run `go test ./internal/config ./internal/postgres ./internal/collect ./cmd/yama -count=1` and capture the reviewed changes.

## Task 3. Agent history API and frontend client

**Maps to** 2.2 and 3.2. **Files** `internal/api/api.go`, `dynamic.go` and API tests, `internal/web/agent/dynamic.go` and tests.

**Interfaces** Extend the existing agent store reader with Task 1's `VisitSnapshots`. Add `(*agent.Client).DynamicHistory(ctx context.Context, sourceID, family string, from, to time.Time) ([]dynamic.Snapshot, error)`. Reuse `*agent.SourceConflict`. Export typed sentinel errors `agent.ErrDynamicRange`, `agent.ErrDynamicBusy`, and `agent.ErrDynamicUnsupported` for expected panel states.

- [x] **Step 1** Add `TestDynamicHistoryEndpoint` and `TestDynamicHistoryClient`. Assert exact historical family names, inclusive timestamps, strict selectors, no query on 409, typed 422/503 with proof, two occupied slots plus cancellation, point API compatibility, bounded response emission, and client rejection of reordered or partial payloads, missing values, bad headers or redirects.
- [x] **Step 2** Run `go test ./internal/api ./internal/web/agent -run 'Dynamic' -count=1` against the prior route/client and capture RED.
- [x] **Step 3** Add the read-only route. Reuse source and time parsing and cap the response during incremental serialization. Hold two admission slots through emission and apply cancellation and a 30-second admitted deadline. Validate complete client responses within the existing timeout and body budget. Preserve successful arrays and source proof on the ordinary routes.
- [x] **Step 4** Run `go test ./internal/api ./internal/web/agent ./cmd/yama -count=1` and capture the reviewed API and client contract.

## Task 4. Stacked renderer and original coverage

**Maps to** 3.4 and the renderer side of 4.2. **Files** `internal/web/chart/stacked.go`, `stacked_test.go`, `internal/web/server/assets/stacked.js`, and a focused Node vector file under `internal/web/server/testdata/`. Reuse existing axis and zoom formatting functions as needed.

**Interfaces** Export `chart.RenderStacked(family string, snapshots []dynamic.Snapshot, visible func(string) bool, opts chart.Options) chart.StackedView` with `Chart`, `Legend`, and `Message` string fields. `Chart` is SVG only. `Options.Columns` selects column mode. Return an explanatory message if no plot is possible. Export `chart.StackedZoomSnapshot(family string, snapshots []dynamic.Snapshot, opts chart.Options, sourceID string) ([]byte, error)`. A reusable response contains version `1`, `sourceId`, `panel`, `family`, `from`, `to` and the complete `snapshots`. Use `script.dynamic-zoom-data`. Return a nil payload for excessive coverage. Browser `YamaStacked.read(body, panel, family, parseInstant, sourceId)` returns verified coverage or null. `YamaStacked.render({family, panel, snapshots, from, to, visible, parseInstant, compact, columns, updatedAt})` produces a detached fragment root with the same chart, legend, or message semantics. Expose stable raw category identity on legend controls with `data-series`, and retain the existing SVG time, plot, label and hit data attributes.

Complete local coverage already fits both plot limits. The browser can render its exact selected subset without duplicating dense Go reduction. Reuse the existing axis math and caption/reading formatters in each language, and give a zero-only stack a non-negative visible domain with room for its mark. Put the stack geometry in a direct SVG group so the existing focused layout transforms it together with the axes and hit regions.

- [x] **Step 1** Write `TestStackedMembership`, `TestStackedExtrema`, `TestStackedStates` and `TestStackedCoverage`. Use T1–T5 from the design. Assert stack totals 10/3/6/gap/0, separate Lock segments, distinct empty and zero states, fixed colors, summary over observed values only, a composition spike in a flat total, and domain and resource errors. Compare the Go and browser models on the same saved inputs.
- [x] **Step 2** Run `go test ./internal/web/chart -run 'Stacked' -count=1` and the focused Node vectors to capture the missing geometry and coverage behavior before implementing them.
- [x] **Step 3** Generate layered paths and hit areas from shared selected timestamps, with boundaries and extrema chosen before plotting. Derive colors deterministically from each family and category identity. Use measured values for legend and tooltip. Handle zero-height coincident readings and large finite values. Reuse axes, timezone attributes and compact formatting. Implement the same rules for complete local coverage and bound both renderers by 1,000 timestamps and 16,000 observations.
- [x] **Step 4** Run the chart package and both renderer vector sets. Capture the reviewed geometry and browser API.

## Task 5. Graph configuration and source-bound panel assembly

**Maps to** 3.1, 3.3 and the server side of 4.1. **Files** `internal/web/config/config.go` and tests, `internal/web/server/server.go`, `source_context.go`, `chart_view.go`, new `dynamic_panel.go` and tests, and the dashboard and panel body templates.

**Interfaces** A dynamic graph uses `Family` and defaults to a stacked area. Fetch via Task 3 and render via Task 4. Use `data-family` on dynamic panels and `data-column-chart` on opted-in panels. Use `script.dynamic-zoom-data` only for complete data. Preserve `p.<panel>.dynamic_series` in chart-link projection. One field has mode, canonical base64url family and canonical base64url category tokens as defined in D6. Put the dynamic renderer script before `app.js`.

- [x] **Step 1** Add `TestLoadDynamicGraphs`, `TestDynamicPanelSourceConflict`, `TestDynamicPanelErrors`, and `TestDynamicNativeLink`. Assert one source-scoped fetch, two frontend admissions, exact query and pinned standalone state, a canceled mixed-source page, no fake freshness or global outage on a verified limit, two panel sources never mixed, and an older agent can still serve an ordinary panel.
- [x] **Step 2** Run `go test ./internal/web/config ./internal/web/server -run 'Dynamic' -count=1` and record RED.
- [x] **Step 3** Add strict graph shape validation and source-bound panel assembly with the approved admission and deadline. Preserve browser source metadata, server raw filter parsing and exact native links. Use distinct panel feedback for range, domain, and capacity states. Keep numeric markup and snapshots unavailable on unverified results.
- [x] **Step 4** Run `go test ./internal/web/config ./internal/web/server ./cmd/yama-web -count=1` and capture the reviewed panel contract.

## Task 6. Browser interactions and fixture

**Maps to** 4.1–4.3. **Files** `internal/web/server/assets/app.js`, `app.css` and the template asset revision and tests. Add `internal/web/server/testdata/dynamic_history.cjs` with a loopback source-aware fixture. Consume Tasks 4 and 5.

- [x] **Step 1** Write a Chromium fixture for T1–T5, two sources, and a named-series sibling panel. Test latest missing and zero, inclusion/exclusion as categories retire and return, Unicode keys, URL size, independent native tabs, exact local and fetched zoom and Reset, paused refresh, Back, and rejection of held or mismatched old source fragments.
- [x] **Step 2** Build the pre-browser Windows web binary and run `node --test internal/web/server/testdata/dynamic_history.cjs` to observe missing controls and local ownership behavior. Save the observed RED.
- [x] **Step 3** Add the exact dynamic filter grammar and interactions, preserve raw query fields and the chart link, and use complete source-bound coverage through the existing suspension and restore paths. Keep accessible control names, tooltips, compact labels and focused layout. Revise cacheable asset URLs for the modified assets.
- [x] **Step 4** Build the Windows web binary and verify dynamic Chromium and the existing source, chart, calendar, compact, and reused-sample browser scenarios. Capture the reviewed final browser state.

## Task 7. Documentation and Apply verification

**Maps to** 5.1–5.2.

- [x] **Step 1** Add opt-in sandbox and README examples, including a source-preserving deployment and rollback note. Verify tracked examples with configuration loaders.
- [x] **Step 2** Verify complete Go lint/tests/builds, Windows builds and the matching renderer/Chromium evidence. Run strict OpenSpec validation, check JSON and whitespace, and review the integrated source. Verify the generated two-source wait-activity preview where possible.
- [x] **Step 3** Record verified evidence in `verify.md` and present the candidate for operator review.
- [x] **Closeout** Record operator acceptance, complete the retrospective, and archive after validating the six synchronized main specs. Include the archive and the reviewed implementation in the single feature commit.

### Operator review refinement

- [x] Reproduce holes caused by a lower category disappearing in Chromium. Probe the painted stack and the inspected observations on both sides of the membership change.
- [x] Use shared midpoint transitions in the server and local SVG renderers. Preserve linear boundaries for stable membership, true empty sections, and exact observation marks.
- [x] Verify the revised chart after initial load and local zoom. Update the preview and record the result.
- [x] Reproduce the `Client` and `Lock` color collision, expand the identity-derived color range for dynamic charts, and verify the legend and local zoom in the representative wait-activity stack.
- [x] Verify both stacked chart modes and that each observed sample ranks its visible categories by descending value.
- [x] Rank retained observations after reduction. Draw timestamp-aligned columns in column mode and use the selected graph mode in both renderers.
- [x] Test changing ranks, ties, empty snapshots, reported zeros, local zoom, and the focused chart. Refresh the examples, preview, and verification report.
- [x] Reproduce single-reading hover on a shared timestamp. Show each visible observation at that timestamp, highlight its category, and verify filtering, empty samples, local redraw, and named-series charts.
- [x] Verify two-place means in named and dynamic legends, including fractional and halfway values, after both server and browser-local rendering. Keep mean precision at the display boundary.
- [x] Accept `column_chart: true` and `column_chart: false` on either graph form. Resolve omission, preview compatibility, and invalid input through `LoadGraphs`. Pass the selected mode through both render paths, using ranked stacks for families and side-by-side columns for named series.
- [x] Verify default panels, per-panel column choices, exact readings on hover, refresh, local zoom, and the focused chart. Update the examples and record the checks.
