# Retrospective

**Change** `add-graph-categories`

**Date** 2026-12-12

## 0. Evidence

- The operator requested a single local commit on `main`. The reviewed implementation starts at `f9668e7` (deployment context alignment). No intermediate commits were created.
- Before the OpenSpec archive, the implementation, operator documentation and tests account for 1,186 insertions and 255 deletions across 29 files. No new dependencies were added.
- All nine tasks passed. Implementation and verification took approximately one hour of active work, excluding operator review. Nine subagent assignments covered three tasks, their reviews, a whole-change review, corrections and follow-up review.
- The accepted build passed 246 checks in 13 browser and rendering suites, the Go tests, lint and both builds. Strict validation passed for all six main specifications and the change. See `verify.md` for the separate race-mode timeout.
- The operator accepted the result before archiving. Post-commit observations were unavailable at the time of writing.

## 1. Wins

- Counting real agent requests caught early reads. The original six-panel sandbox made 23 history requests on entry. The new dashboard made zero and retained the source lookup.
- The 200-graph check exercised repeated categories and a long label at 320 CSS pixels. Opening one group fetched eight graphs. Show All fetched the remaining 192. Reopening everything reused all results.
- The held-response tests in `graph_categories.cjs` distinguished valid cached results from interrupted requests. The identical fixed-period test caught unnecessary invalidation at nanosecond precision.

## 2. Misses

- 🟡 The first browser fixtures treated a completed HTTP request as a stable DOM. A sibling comparison caught temporary htmx classes. The shared helper now waits for the DOM to settle, accounting for the deliberately frozen polling clock.
- 🟡 A successful initial chart response had masked path normalization for graph names `.`, `..` and `/`. The new browser regression checks the exact selector and chart on both first expansion and refresh.
- 🟡 Delaying a completed response missed server-side cancellation. `TestCanceledHistoryDoesNotShowFailureBanner` now cancels a live read and checks both the banner and a fresh page.
- 📌 The one-second HTTP fixture in the existing large zoom test timed out under race instrumentation on both revisions. A separate test-maintenance change could isolate the fixture timeout from response size. Production timeouts were unchanged.

## 3. Plan Deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| 1.3 | Reuse the query-addressed chart fragment for three special names. | A path segment cannot reliably preserve these names across the browser and Go router. |
| 2.3 | Check cancellation at the server as well as in Chrome. | Abandoning a slow request must preserve the last verified connectivity state. |
| 3.1 | Hold the competing banner response in the source recovery test. | Either conflict can cause navigation, canceling the chart response that the test inspects. |

## 4. Skill and Workflow Compliance

| Skill | Use and evidence |
| --- | --- |
| Brainstorming | Three mockups led to panel layout A and cache policy B in `brainstorm.md`. |
| Writing plans | `plan.md` separates the server, browser and regression work. |
| Using Git worktrees | Skipped by explicit checkout choice. |
| Subagent-driven development | Three implementation tasks each received independent review. |
| Test-driven development | Configuration, history traffic, cancellation and browser checks failed before their fixes and passed afterward. |
| Requesting code review | Final review found four issues. Scoped follow-up confirmed all four fixes. |
| Verification before completion | `verify.md` records validation, load counts, regression results and operator acceptance. |
| Finishing a development branch | The existing main checkout and the accepted changes were verified for one local commit. |

### Deliberately Skipped Skills

The operator chose direct work on `main` and reserved the single commit until acceptance. This excluded a separate worktree, intermediate task commits and a branch merge. In future cycles with this constraint, compare the working files with the reviewed snapshots before staging. Keep the checkout choice and review boundary in the change plan.

## 5. Surprises

A successful source check could coexist with a stale failure banner after a canceled read. Measuring the browser request count alone could not detect that state. The end-to-end check now includes the first status response after cancellation.

## 6. Promote Candidates

- [ ] 🟡 Include a live cancellation case when changing panel loading.
  > **Promote to** future web dashboard test plans.
  > **Why** A canceled client request can change status shared across pages.
  > **How to apply** Hold the agent response until cancellation, then inspect the next status probe and a new document.
- [ ] 📌 Compare request counts before and after disclosure changes.
  > **Promote to** dashboard acceptance checks.
  > **Why** Hidden charts can still consume agent resources.
  > **How to apply** Count named and family reads separately from source discovery on entry, first open, reopen and bulk expansion.
