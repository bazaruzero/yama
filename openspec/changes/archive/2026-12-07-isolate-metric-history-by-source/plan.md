# Source-aware metric history implementation plan

> **For agentic workers:** Use `superpowers:subagent-driven-development` under the OpenSpec schema. Each checked step must have observed evidence.

**Goal**

Keep each PostgreSQL target's measurements separate and identify the source of every displayed chart.

**Architecture**

An immutable descriptor derived from connection settings binds a Badger store view. The agent discovers and enforces that source at the API boundary. The frontend pins every page and fragment to the verified source and uses the same binding for local zoom and links.

**Tech stack**

Go 1.27.1, Badger v4, existing pgx pool, net/http, Go templates, embedded HTMX and JavaScript, Playwright with Chromium.

**Spec**

Read [design.md](design.md), [tasks.md](tasks.md), and the six capability deltas under `openspec/changes/isolate-metric-history-by-source/specs/`.

## Global constraints

- Use the isolated fresh clone on `feature/source-aware-metric-history` at base `0f984a532e9174a8e84ad4c4773ed932cfcdddd1`. Make source snapshots including new files for review during apply.
- Verify real RED for each new behavior before production changes, then GREEN and focused regressions. Keep runtime dependencies and configuration fields as defined in the proposal.
- Go commands run in Debian WSL from `/mnt/c/Users/admin/Documents/ChatGPT/YAMA-DEV/yama`. Native Node drives Chromium and the Windows web binary. The baseline `make lint` and `make test` passed after restoring the recorded LF Go sources.
- Keep changes reviewable through apply. Review each implementation task and the integrated change. Record verification and pause for operator testing before closing and committing.

## Review focus

1. A selector with a valid value and a malformed duplicate must fail before reading data. Task 2 `TestSourceSelectorValidation`.
2. A legacy metric name resembling an attributed namespace must remain disjoint. Task 1 `TestScopedStoreLegacyCoexistence`.
3. A discovered source can change twice during parallel loading. Task 3 `TestSourceConflictDuringInitialRender`.
4. A held fragment can arrive after a source switch begins. Task 4 `source conflict invalidates held refresh and zoom`.
5. Reopening the live view's bound address must require a switch on mismatch, including a browser history restoration. Tasks 3 and 4 `TestBoundChartLinkSourceMismatch` and `source-bound history remains pinned`.

## Task 1. Source identity and Badger isolation

**Maps to** tasks 1.1–1.3.
**Files** `internal/source/source.go`, `internal/source/source_test.go`, `internal/store/scoped.go`, `internal/store/scoped_test.go`, `internal/store/badger.go`, `internal/postgres/postgres.go`, `internal/postgres/postgres_test.go`, `internal/collect/collect_test.go`, and `cmd/yama/main.go`.

**Interfaces**
`source.Descriptor` exposes `ID`, `Host`, `Port`, and `Database` with the discovery JSON names. `source.New(host string, port int, database string) (Descriptor, error)` implements D1. `Descriptor.Validate() error` checks the tuple and recomputed ID. `source.ValidID(id string) bool` checks the wire representation. `(*store.BadgerStore).ForSource(d source.Descriptor) (*store.ScopedStore, error)` registers the descriptor and returns a view implementing `store.Store` and `Source() source.Descriptor`. The process owns and closes the underlying Badger handle once.

- [x] **Step 1** Add `TestSourceIdentity` table cases for defaulted vs explicit config, distinct host/port/database, case, Unicode, IPv6 text, and delimiter-like values. Pin one independently computed digest to guard the ID format. Add a pool parsing test for a database name containing a space and quote.
- [x] **Step 2** Run `go test ./internal/source ./internal/postgres -count=1` and observe RED for missing identity behavior and connection argument round-tripping.
- [x] **Step 3** Implement the shared descriptor and have the pool pass the effective field values using the existing connection-value quoting helper. Validate the source before startup. Rerun the Step 2 command and require GREEN.
- [x] **Step 4** Add `TestScopedStoreLegacyCoexistence`, `TestScopedStoreReopen`, and `TestScopedStoreRegistrationFailure`. Write a legacy value and A/B values at the same metric/instant. Scope A and B, retain all three records, reopen the directory, rebind A, and check inclusive chronological reads and that a conflicting descriptor is rejected.
- [x] **Step 5** Run `go test ./internal/store -count=1` to establish RED. Implement D2 registration and disjoint keys. Keep the underlying raw legacy methods usable by existing store tests. Scope production writes and reads through one bound view. Use a signed sortable encoding for new Unix-nanosecond point keys while preserving existing value bytes.
- [x] **Step 6** Add `TestSourceBoundCollection` with existing query fakes and the scoped store. Collect one gauge, one counter, and a multi metric at one cycle timestamp. Verify their names, types, values and timestamps only in the collecting source. Check `go test ./internal/source ./internal/postgres ./internal/store ./internal/collect ./cmd/yama -count=1` passes and capture the first review snapshot.

## Task 2. Source discovery and verified reads

**Maps to** tasks 2.1–2.2.
**Files** `internal/source/selector.go`, `internal/source/selector_test.go`, `internal/api/api.go`, `internal/api/api_test.go`, `internal/web/agent/agent.go`, `internal/web/agent/agent_test.go`, and `cmd/yama/main.go`.

**Interfaces**
`source.ParseSelector(rawQuery string) (id string, present bool, err error)` implements D3 for API and web routes. `source.IDHeader` is `Yama-Source-ID`. The API constructor accepts a reader with `Query(name string, from, to time.Time) ([]store.Point, error)` and `Source() source.Descriptor`. The web agent client exposes `CurrentSource(ctx context.Context) (source.Descriptor, error)` and `SourcePoints(ctx context.Context, sourceID, name string, from, to time.Time) ([]Point, error)`. A typed `agent.SourceConflict` provides the valid differing current ID for controlled recovery.

- [x] **Step 1** Write `TestSourceSelectorValidation` and API tests for discovery without points, current-source defaults, empty result header, wrong ID, malformed duplicate, and rejected write methods. Use real scoped Badger reads and assert that a conflict performs no data query.
- [x] **Step 2** Run `go test ./internal/source ./internal/api -count=1` and record RED. Implement selector validation, API descriptors, unchanged response arrays, and headers. Wire the scoped store into the agent API constructor and rerun for GREEN.
- [x] **Step 3** In `agent_test.go` exercise discovery 404, malformed descriptor or ID mismatch, agent timeout, exact selector/series/range projection, missing or duplicate source headers, and a 409 with a valid differing ID. Run `go test ./internal/web/agent -count=1` and record RED.
- [x] **Step 4** Implement verified client calls and typed conflicts. Keep the current `Points` entry point until Task 3 migrates its call sites to `SourcePoints`. Rerun the API and client checks and capture the second review snapshot.

## Task 3. Source-bound server rendering

**Maps to** tasks 3.1–3.2.
**Files** `cmd/yama-web/main.go`, `internal/web/server/source_context.go`, `internal/web/server/source_context_test.go`, `internal/web/server/server.go`, `internal/web/server/chart_view.go`, `internal/web/server/templates/dashboard.tmpl`, `internal/web/server/templates/banner.tmpl`, and `internal/web/server/assets/app.css`. Migrate existing server test agents to emit verified discovery and data headers, with explicit legacy fixtures for negative cases.

**Interfaces**
A full render receives one verified descriptor and the entry mode. A fragment fetch uses the valid ID in the view selector. Successful panel fragments carry `Yama-Source-ID` matching their rendered scope. A verified conflict propagates as 409 with its current ID. When no source is established, a next fetch that successfully discovers one responds with a 409 and the discovered ID as a signal to establish the view. That response contains no chart data. The dashboard element exposes `data-source-id` and `data-follow-source`. Source-specific failure and notice text is rendered in the existing header and banner regions.

- [x] **Step 1** Create `TestSourceConflictDuringInitialRender` with held series and simulated A→B and A→B→A discovery. Capture `TestBoundChartLinkSourceMismatch`, `TestSourceHeaderRoles`, and same-source recovery cases. Assert one discovery per successful initial load, all point selectors agree, one retry at most after conflict, and source-specific chart link and mismatch states.
- [x] **Step 2** Run `go test ./internal/web/server -run 'Source|BoundChart' -count=1` and observe RED.
- [x] **Step 3** Bind initial concurrent loads and panel/standalone fragments using `SourcePoints`, then remove the obsolete frontend client's unbound `Points` entry point. Resolve raw source selectors consistently. Share the transition response with existing banner cadence, including empty pages. Preserve the navigation query apart from deliberate source/notice changes. Surface unavailable or mismatched state before starting chart requests.
- [x] **Step 4** Render **Web UI**, **Agent**, and **Metrics source** with accessible descriptive text. Derive process hostname at startup and use the configured effective agent endpoint. Support long labels and narrow wrapping. Keep title, controls and focused plot fit.
- [x] **Step 5** Run `go test ./internal/web/server ./cmd/yama-web -count=1`. Check restart races and compact/no-data presentation with real template output and record the third review snapshot.

## Task 4. Browser ownership, zoom and shared links

**Maps to** tasks 3.3 and browser aspects of 3.2.
**Files** `internal/web/chart/zoom.go`, `internal/web/chart/zoom_test.go`, `internal/web/server/assets/app.js`, `internal/web/server/assets/zoom.js`, `internal/web/server/templates/dashboard.tmpl`, `internal/web/server/testdata/source_history.cjs`, and fixtures in existing calendar/zoom/chart/compact browser suites.

**Interfaces**
Original sample snapshots include `sourceId` and a version that requires it. The browser rejects missing or different source IDs. All page projections preserve `source`, including native links before script initialization. In a transition, the browser stops old swaps and chart operations before navigating. Live documents remove the old selector and send a transient source-change notice. Source-bound documents keep their selector while navigating to the mismatch view.

- [x] **Step 1** Add Chromium cases with on/off metrics, two independent sources and a gated fragment. Pin `source conflict invalidates held refresh and zoom`, `source-bound history remains pinned`, recovery from initial unavailable state, paused zero background requests, and native links that work without scripts. Use distinguishable A/B readings over overlapping time bounds.
- [x] **Step 2** Build the current Windows web binary and run `node --test internal/web/server/testdata/source_history.cjs`. Observe failure for missing browser guard, snapshot scope, or source-bound navigation.
- [x] **Step 3** Add the source field at snapshot production and check it at read and reuse. Wire pre-swap status and header handling, idempotent transition cancellation, source-aware history/link writes, and the live/pinned navigation rules. Bump changed embedded asset URLs so stale frontend files cannot bypass the new contract.
- [x] **Step 4** Run the Go chart and server packages and fresh Chromium source checks. Verify the visible context on ordinary desktop and 320 px views. Check same-source local zoom remains zero-request, and complete the four existing browser suites on the integrated build. Capture the fourth review snapshot.

## Task 5. Deployment notes and apply verification

**Maps to** tasks 4.1–4.2.

- [x] **Step 1** Document source identity, example discovery and scoped reads, and deployment and rollback in `README.md`. Confirm the example configs still parse.
- [x] **Step 2** Run `make lint`, `make test`, and `make build` on the integrated source. Cross-build both Windows binaries with `CGO_ENABLED=0 GOOS=windows go build`. Run the Node formatter vectors and the integrated browser checks if their verified input changed. Run `openspec validate --all --strict --json` and the changed-file whitespace check.
- [x] **Step 3** Complete the independent integrated review and `verify.md`, documenting the fixture and PostgreSQL coverage. Present the verified candidate for operator review.

After operator acceptance, sync the main specs, complete the retrospective, archive the change, and commit the implementation and OpenSpec artifacts together.

For native browser runs set `PLAYWRIGHT_MODULE` to the available Playwright installation, `CHROME_PATH` to the installed Chromium executable, and `YAMA_WEB_BINARY` to the fresh Windows build if it is outside the standard `bin` path. The local CLI is available at `../.tools/node_modules/.bin/openspec.cmd`.

For new interfaces, a missing symbol establishes the initial contract gap. Supply a minimal stub where needed and observe a behavior assertion fail before implementing the contract.
