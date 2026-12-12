# Retrospective

**Change** `align-empty-chart-panels`

**Date** 2026-12-12, after operator acceptance and verification on `main`

## 0. Evidence

- The operator requested one local commit after reviewing Apply. At verification, `git log 5b97e31..HEAD` listed zero intermediate commits. The reviewed code, tests and README account for 757 insertions and 90 deletions across 20 files. The synchronized dashboard specification adds 38 lines and removes five.
- All seven tasks and eleven plan steps are complete. Active work took about 0.9 hours excluding the operator review interval. Eleven assignments covered three implementation tasks, reviews and follow-up fixes.
- No external dependencies were added. The change has no post-merge history at the time of writing.
- Strict OpenSpec validation passed all seven items before archive. `verify.md` records the Go checks, 255 passing browser checks in 14 files, nine focused empty-panel cases and the comparison with the accepted executable.
- Commit sequence from the approved base is `5b97e31 feat(web): load dashboard graphs on demand by category` followed by one planned `fix(web): keep empty dashboard charts aligned` commit containing this archive.

## 1. Wins

- Reproducing the Vacuum pair gave a measurable baseline. At 1520 CSS pixels the cards measured 348.17 and 273.59 pixels high. Both now measure 348.17 pixels and the time labels line up. The browser tests also compare the neighboring card after each legend opens.
- `TestEmptyFixedRateAndMeasuredZero` and the browser cases caught missing legend entries without turning unavailable values into zeros. The first grid uses the requested interval and has no inspection targets.
- The earlier category retrospective recommended checking cancellation and history counts. The category suite covered interrupted requests, and the Vacuum check counted zero reads at page entry and three on first expansion.

## 2. Misses

- 🟡 The first layout stretched the neighboring card by 61.23 pixels when a legend opened. Balancing only the headers fixed the geometry. At a fractional viewport of 900.8 pixels, a separate breakpoint still left a 23.4 pixel mismatch. Both columns now follow the same breakpoint.
- 🟡 The first failure tests started with unloaded panels. After an empty success, a failed range change could leave old ticks under the new selection. The new regression in `empty_chart_panels.cjs` covers failure and retry with the prior successful timestamp.
- 📌 `TestChartScriptOrder` caught a stale expectation after the final asset revision. The corrected test now distinguishes the app script from its helper scripts.

## 3. Plan Deviations

| Task | Adjustment | Evidence |
| --- | --- | --- |
| 2.2 | Covered valid fractional timestamp input during loading and a transport error after an empty success. | The custom-period and failed-range cases reproduced both gaps. |
| 2.3 | Included the oversized-filter warning and its recovery action in the space below a plot. | Before the fix, the extra content increased the closed card height by 68.84 pixels with readings and 30.84 pixels after an empty refresh. |
| 3.1 | Extended the existing oversized URL test with row geometry checks. | `dynamic_history.cjs` checks 1280 and 901 pixel viewports and retains its keyboard recovery assertions. |

## 4. Skill and Workflow Compliance

| Skill | Use |
| --- | --- |
| `superpowers:brainstorming` | Recorded the operator's choices for the axes, legends and independent height. |
| `superpowers:writing-plans` | Defined three implementation tasks with reproducible tests. |
| `superpowers:using-git-worktrees` | Skipped by explicit operator direction. |
| `superpowers:subagent-driven-development` | Applied task reviews, a whole-change review and scoped follow-up reviews. |
| `superpowers:test-driven-development` | Observed failures in Go and Chrome before implementing the corresponding fixes. |
| `superpowers:requesting-code-review` | Checked the full working diff including new files. Follow-up review confirmed both final findings were addressed. |
| `superpowers:finishing-a-development-branch` | Rebuilt, checked the checkout and ran the full suite. The operator selected local completion on main. |

### Deliberately Skipped Skills

#### What was skipped

The work used the existing checkout without creating or merging a development branch. Verification used the reviewed index as implementation evidence.

#### Why this cycle

The operator explicitly requested development on `main` and one post-acceptance commit. The common Git directory and checkout Git directory were identical. At verification, HEAD equaled the upstream base.

#### How to prevent recurrence

Establish the integration mode before planning. For an explicitly requested single commit on the current branch, record the base, compare the reviewed patch including new files and verify the staged scope. Use the standard branch checks for separate development branches.

## 5. Surprises

- Chrome can report an integer window width of 901 while evaluating the grid at 900.8 CSS pixels. Testing both integer endpoints alone missed the gap.
- A rejected filter edit can still show a warning after the next empty response. `dynamic_history.cjs` and the follow-up browser check exercised the message with the table closed.

## 6. Candidates for Future Work

- [ ] 🟡 Exercise a transport failure after a successful empty response.
  > **Promote to** dashboard test plans.
  > **Why** A successful timestamp can keep the preceding empty interval on screen when the next request fails.
  > **How to apply** Change the period, fail the request and verify bounds, freshness and retry behavior.
- [ ] 📌 Use the same layout condition for grid columns and row alignment.
  > **Promote to** dashboard responsive layout reviews.
  > **Why** Fractional pixel widths can fall between separate integer conditions.
  > **How to apply** Check both sides of the breakpoint and a fractional viewport with wrapped headers.
- [ ] 📌 Document the single-commit verification path for operator-reviewed changes.
  > **Promote to** the project workflow guidance.
  > **Why** This change and the previous graph category archive used the same approved checkout and review sequence.
  > **How to apply** Record the approved scope, staged implementation and verification evidence before the combined archive commit.
