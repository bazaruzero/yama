## 1. Source identity and collection

- [x] 1.1 Define the shared source descriptor in `internal/source/source.go` and wire effective startup values in `cmd/yama/main.go`. Verify deterministic IDs, defaults, distinct tuple fields, and PostgreSQL connection argument handling with Go tests.
- [x] 1.2 Add source registration and scoped point operations in `internal/store/badger.go` and `internal/store/scoped.go`. Verify legacy coexistence, failure behavior, collisions, same-instant points on two sources, and reopening the store.
- [x] 1.3 Bind the collector and API to the registered source in `cmd/yama/main.go`. Verify current-source scalar and multi writes with the existing collection harness and a shared Badger fixture.

## 2. Agent API and frontend client

- [x] 2.1 Add discovery and strict source-bound reads in `internal/api/api.go`. Verify discovery before points, current-source defaults, mismatch and invalid selectors, unchanged point arrays, and read-only methods.
- [x] 2.2 Verify descriptor and point-response ownership in `internal/web/agent/agent.go`. Cover older agents, invalid metadata, absent or duplicated headers, conflicts, and request timeouts.

## 3. Source-aware web pages

- [x] 3.1 Bind full-page and fragment loads in `internal/web/server/server.go`, `source_context.go`, and `chart_view.go`. Verify concurrent loads, bounded conflict recovery, no fallback data, same-source recovery, and native source-bound links.
- [x] 3.2 Render the three header identities and source status in `internal/web/server/templates/dashboard.tmpl` and `internal/web/server/assets/app.css`. Verify distinct addresses, accessible text, unavailable state, and focused chart fit.
- [x] 3.3 Enforce source ownership in `internal/web/server/assets/app.js`, `zoom.js`, and the snapshot contract in `internal/web/chart/zoom.go`. Verify late-response rejection, local zoom, paused revalidation, live following, pinned history, and independent chart tabs in Chromium.

## 4. Verification and handoff

- [x] 4.1 Document the API, deployment order, legacy data, and rollback behavior in `README.md`. Update example comments only where needed to explain the existing configuration fields used in the header.
- [x] 4.2 Run `make lint`, `make test`, Linux and Windows builds, the browser scenarios, and OpenSpec validation on the integrated result. Complete the required reviews and `verify.md` before operator review.
