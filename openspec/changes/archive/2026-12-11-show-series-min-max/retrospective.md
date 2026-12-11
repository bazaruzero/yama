# Retrospective

**Change** `show-series-min-max`

**Date** 2026-12-11

## 0. Evidence

- The implementation diff against `44a51a0` changed 10 files with 74 insertions and 37 deletions before spec sync and archive. The operator requested one local commit after acceptance, with no intermediate commits.
- All five tasks passed. About 13 minutes elapsed between the task brief and the last serial browser report during Apply. Active effort was not measured separately.
- Three agents handled implementation, task review and final review. Neither review found a blocker. No dependencies were added. Post-release results are not yet available.
- All 224 distinct browser cases passed across the full run and retries. The six closeout regressions passed on a matching fresh build. Lint, the Go suite, uncached chart and server tests and all seven strict OpenSpec checks passed.

## 1. Wins

The control data reproduced missing minima and maxima on all 13 rows while the existing means matched the hand calculations. This narrowed the fix to the two legend renderers. The rate zoom test in `graph_rate.cjs` excludes an earlier peak without a request and checks the result again after reloading.

## 2. Misses

- **Minor**. The first Go web run found that `TestChartScriptOrder` also pinned the zoom script version. Its expectation now tracks the updated zoom script separately from the unchanged stacked script.
- **Test reliability**. One dense-column test exceeded 30 seconds in a parallel run. It passed in isolation, in the serial suite and at closeout without a timeout change.

## 3. Plan Deviations

The additional script order assertion required a small edit in `internal/web/server/server_test.go`. The original plan named only the delivery test in `zoom_test.go`. No change to the arithmetic mean was necessary.

## 4. Skill and Workflow Compliance

| Skill or phase | Evidence |
| --- | --- |
| Systematic debugging, brainstorming and writing plans | The baseline comparison identified the single-visible-series restriction in both rendering paths. The change captures the design and test plan. |
| Test-driven development | The Go and Chrome regressions failed against the reviewed legend version and passed after the restriction was removed. |
| Subagent-driven development and code review | One implementer and two independent reviewers evaluated the change against `44a51a0`. |
| Verification before completion and finishing a development branch | The reviewed diff and fresh binary matched at closeout. The project suite and focused checks passed in the selected checkout. |
| OpenSpec verification | The schema checks, synchronized requirements and operator acceptance are recorded in `verify.md`. |

### Deliberately Skipped Skills

The operator explicitly requested development in the existing `main` checkout. That rules out creating a separate worktree and merging a feature branch. For the same workflow, record the baseline commit and compare the reviewed working diff before committing.

## 5. Surprises

The new legend made an older restriction visible. The named legend in `chart.go` and its counterpart in `zoom.js` already omitted both extrema for multiple visible series before the layout change.

## 6. Promote Candidates

- [ ] Test each displayed statistic on the same selected window in both renderers.
  > **Promote to** future dashboard summary test plans.
  > **Why** An unchanged current value can conceal stale extrema after zoom.
  > **How to apply** Put a peak outside the narrower selection, assert the exact per-row results and reload the selected URL to check the server view.
