# Dynamic Counter Rates Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development
> to implement this plan task-by-task. Steps use checkbox syntax for tracking.

**Goal:** Let a DBA chart each database's transaction rate without counting an interval containing a known statistics reset.

**Architecture:** Fetch the existing dynamic counter and optional reset histories on one source. Project per-key rates once on the server before the normal plot pipeline. Preserve bounded membership and aligned pair results for local clipping.

**Tech Stack:** Go 1.27.1, yaml.v3, embedded JavaScript, Node and Playwright.

**Spec:** [Design](design.md), [UI configuration](specs/ui-config/spec.md), [dashboard](specs/web-dashboard/spec.md), [operator guidance](specs/project-documentation/spec.md), [tasks](tasks.md).

## Global Constraints

- Work on existing main. English only. No staging, commit, archive or publication before explicit DBA approval. Each task ends in a review checkpoint in the same working tree.
- Preserve the read-only API, source verification, on-demand loading, existing limits, raw history, schedules, named rates and OS charts. No new runtime dependencies.
- Use TDD. Confirm each new failing behavior before implementing it. Check both binaries' diagnostics. Never log SQL, connection details, keys, samples or raw errors.
- Use exact category keys. Preserve zero and absence separately. Only adjacent successful counter snapshots inside one inclusive range may form a pair.
- A matching reset gauge observation collected in (p, t] with Unix seconds greater than p invalidates that member's pair. Unreported and old timestamps supply no reset evidence.
- After each task run the affected tests. The controller handles VERSION, local PostgreSQL and template acceptance, the full suite, strict validation and handoff.

## Review Focus

- A sparse gauge repeated for another member must not discard an old unaffected key.
- A first, hidden or returning member must not acquire a synthetic zero or stale Current.
- A response split must preserve a pending reset across the cut.
- A conflict during the companion read must invalidate previously retrieved data.
- A zoom starting on a previously valid pair must exclude that pair while retaining subsequent observations.

---

## Task 1: Project dynamic rates and preserve bounded zoom coverage

**Files:** internal/web/chart/stacked.go, internal/web/chart/dynamic_rate.go, internal/web/chart/dynamic_rate_test.go and related family rendering helpers as needed.

**Interfaces:** Consume Options.Rate and DynamicPlot.Add(dynamic.Snapshot). Provide (*DynamicPlot).AddReset(dynamic.Snapshot) for companion gauges in timestamp order before each Add at the same instant. For rate coverage, supply JSON rates as one array per original snapshot in sorted observation order, one nullable number per key. Omit rates for ordinary charts.

- [x] Add TestDynamicRatePairs with times [0,5,15,20,25], A=[100,125,155,4,14], B=[40,40,absent,80,85], expecting A=[nil,5,3,nil,2], B=[nil,0,absent,nil,1]. Change row order, visibility and plot kind. Check the original keys, current and summaries.
- [x] Run go test ./internal/web/chart -run DynamicRate and see cumulative values fail.
- [x] Derive each valid pair before the render accumulator. Use the existing elapsed and rate helpers. Store only the immediately preceding frame and relevant pending evidence, retaining original coverage within existing limits. Keep categories without rates in the legend without statistics.
- [x] Add failing cases for an empty frame, fractional and non-increasing time, non-finite rate, wrong types, 100 to 130 across a reset while B stays valid, old and sparse markers, latest reset and recovery. Check the coverage shape and clipping inputs. Implement AddReset and panel type messages and rerun the focused tests.
- [x] Test dense rates 5 and 0 averaging to 2.5, a line discontinuity across a bucket edge and unavailable oversize local coverage. Verify Go rendering and inspection use rate precision. Run go test ./internal/web/chart and submit for review.

## Task 2: Validate and fetch both histories

**Files:** internal/web/config/config.go, internal/web/config/config_test.go, internal/web/server/dynamic_panel.go and internal/web/server/dynamic_rate_test.go. Reuse the existing server request fixtures.

**Interfaces:** Produce Graph.ResetFamily string for reset_family. Use Task 1's AddReset and Add in ascending order, reset first on ties. Preserve the existing source transition and failure paths.

- [x] Adapt TestGraphRate cases to accept family charts. Add validation cases for omitted, false, true, malformed rate and invalid reset_family including table, OS, named, blank, wrong YAML type, self and no rate. Run go test ./internal/web/config -run Rate and see the old family restriction fail.
- [x] Decode the optional field strictly and validate without probing the agent. Check errors include the file, graph and field. Run go test ./internal/web/config.
- [x] Exercise a source-bound grouped or standalone history through a real panel. Expect one family call by default and one additional gauge read when configured. Test split windows, pending markers, timeout or busy, conflict, later failure, safe diagnostics, recovery and empty sparse history. Run go test ./internal/web/server -run DynamicRate and confirm missing companion handling fails.
- [x] Extend the existing history fold to fetch bounded pieces under one slot and deadline. Split on either size refusal. Merge in time order. Keep one diagnostic result for each logical request, avoiding premature success or partial display. Run go test ./internal/web/server and submit for review.

## Task 3: Match browser behavior and document operation

**Files:** internal/web/server/assets/stacked.js, internal/web/server/assets/app.js, internal/web/server/testdata/dynamic_fixture.cjs, internal/web/server/testdata/dynamic_rate.cjs, README.md, docs/graphs.md, configs/graphs.yaml.example. Update related chart or logging guidance if needed.

**Interfaces:** Consume Task 1's rates aligned to sorted original observations, data-rate on the panel body, and Task 2's reset_family graph field.

- [x] Extend the browser fixture to serve a separate reset family. Write a browser test for A=[100,125,155,4,14], B=[40,40,absent,80,85] over seconds [0,5,15,20,25]. Assert rates, measured zero, unavailable current, a rising counter across a reset, hover and standalone parity. Show a local zoom from second 15 gives only A=2 and B=1 without a new request. Compare a fresh fetch, Reset, selection and refresh.
- [x] Build the embedded dashboard and run node --test internal/web/server/testdata/dynamic_rate.cjs. Confirm missing local rate support fails.
- [x] Validate rate coverage, dimensions, mode, source, range, finite values and original membership. Reject malformed payloads for reuse. Skip the first selected frame's rates. Render gaps, zero, latest, legend and tooltips from valid pairs. Verify a malformed payload triggers a fetch and raw family graphs still work.
- [x] Rebuild and run the new suite and dynamic_history.cjs. Document the minimum version, opt-in, rollback, limits and the sample family graph in the tracked guides and example. Submit for review.
- [x] Resolve the integration failure from TestGroupedTemplates. Pair the commented panel with a commented two-output pg_stat_database group in configs/metrics.yaml.example. Verify counter and reset references in grouped_examples_test.go, run go test -count=1 . -run TestGroupedTemplates and exercise the optional examples together on the private fixture.
- [x] Reproduce the final review finding in dynamic_rate_test.go and dynamic_rate.cjs. Check smoothing across a decrease between occupied intervals and across a reported reset with a continuing peer. Carry bounded reset information into the area filter on both server output and local redraw. Run the focused Go and browser cases and review the fix.

## Acceptance and handoff

The controller updates VERSION once to 0.20.0 at apply entry and runs make check-version. Add the Transaction Rate by Database stacked area in tx/s in local template/graphs.yaml after the existing chart. Use an isolated least-privilege fixture. Preserve template/config.yaml and template/webui.yaml. Run the commands in tasks.md including browser checks and verify the full diff. Stop after Apply for DBA review. Only after approval run the version recheck, verify, retrospective, archive and one scoped commit.
