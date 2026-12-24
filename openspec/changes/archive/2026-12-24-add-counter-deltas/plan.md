# Observed counter deltas Implementation Plan

**Goal** Show the actual count, including zero, over each observed interval.

**Architecture** Use the existing named and dynamic pair calculations, the bounded sum accumulator and the verified client zoom paths. One integration task keeps Go and browser interval metadata consistent.

**Tech stack** Go, PostgreSQL, YAML, embedded dashboard assets and Node browser tests.

## Global Constraints

Use English throughout. Follow AGENTS.md on the current main checkout.
Preserve existing settings, source isolation, bounded queries and history,
read-only HTTP, on-demand loading, diagnostic redaction and cancellation.
No new dependencies. Keep unrelated local template files outside the commit.
The controller owns VERSION, integration and the single local commit after
the two reviews and archival. Use test-driven development throughout.
See [design](design.md), [tasks](tasks.md) and the capability deltas in specs/.

## Review Focus

Verify first and last invalid pairs, key loss, reset evidence, numeric zero and sum coverage at a bucket edge. Check original and zoomed plots at the same bounds. Keep aggregate reset uncertainty explicit.

## Task 1: Observed counter deltas

**Files** internal/web/config/config.go, internal/web/chart/{rate,resolution,stacked,dynamic_rate,zoom}.go, related chart helpers, internal/web/server and its embedded assets and testdata, README.md, docs/graphs.md and docs/charts.md and the corresponding examples and tests.

**Interfaces** Use `delta: true` and `reset_family` on family delta or rate charts. Reject both enabled transforms and invalid types. Cover all existing PostgreSQL line, column and area forms for named and dynamic data. Show observed start and end, never append /s to a count, and mark incomplete sums.

- [x] Write failing table tests for strict delta, enabled rate conflicts, reset_family on delta and invalid selectors. Run go test ./internal/web/config -run Delta. Add validation and rerun.
- [x] Using seconds [0,5,15,20,25] and counters [7,8,10,0,0], expect [absent,1,2,absent,0]. Add grouped and standalone dynamic cases, decreases, gauge markers, missing and returning keys, invalid time and a peer. Run go test ./internal/web/chart -run Delta before and after pairing changes.
- [x] Force dense plots with more than 3,000 positions. Expect 1+2=3 and a partial indication for a bucket containing a reset, zero for a measured zero and no hit for a gap. Keep source and per-key continuity through coarsening. Check raw hit interval metadata, legend and latest values. Run go test ./internal/web/chart.
- [x] Add browser cases in internal/web/server/testdata for named and dynamic deltas. Confirm local zoom to 15..25 yields only the last zero with no new request, matches fresh fetch and survives Reset, refresh and standalone. Run against the previous binary, wire the server and embedded assets, rebuild and repeat. Check visible interval labels and incomplete sums.
- [x] Check existing named rate, dynamic and raw behavior. Document and test an optional, self-contained Deadlocks column example in configs/graphs.yaml.example with its counter in configs/metrics.yaml.example. Run go test . -run TestGroupedTemplates. The controller owns the local template panel.

## Acceptance and handoff

The controller runs the integrated checks in tasks.md, confirms review
coverage and records verification and retrospective results. Run
make check-version while the proposal is active. Archive the change,
inspect the synchronized requirements and make one scoped local commit
under the maintainer's authorization. Do not publish.
