# Retrospective: reuse-samples-on-zoom

> Written: 2026-12-05, after verified apply and operator acceptance.
> Base: `838e5768a552436f5d2f248265f8dc53fab5f8b4` (UI-02).
> Checkout: `ui-enhancements-p2`; one final commit includes implementation, specification sync, and archive.

## 0. Evidence

- **Commit count:** zero intermediate UI-03 commits at verification; one final enclosing commit is authorized after archive.
- **Diff size:** +1769 / -33 lines across 21 files, measured from the final staged diff before commit.
- **Tasks done:** 7/7 OpenSpec tasks and 10/10 plan steps.
- **Active hours:** not measured. Implementation and operator review spanned December 4–5; elapsed time is not active work time.
- **Subagents:** seven distinct design, implementation and review agents; resumed turns were not separately counted.
- **New external dependencies:** none in the application. Existing Node, Playwright and Chromium installations were development-only tools.
- **Post-merge bugs:** not applicable; no merge was performed. Three material independent-review findings were corrected before acceptance.
- **OpenSpec:** 7 items validated at apply; all 6 main specifications validated after sync. Archive validation was enabled; post-archive validation passed all 6 remaining main specifications.
- **Test signal:** 43 zoom and 30 calendar browser checks passed; Go lint, 9 tested packages, native builds and the Windows build passed. Closeout refreshed lint/tests/native builds, and all 11 source hashes match the approved browser-tested tree. No coverage percentage was measured.
- **Evidence:** `verify.md`, `tasks.md`, `plan.md`, table-driven coverage tests, and `internal/web/server/testdata/reuse_samples_on_zoom.cjs`. Ignored raw logs and reports are retained under `.superpowers/sdd/plan-reuse-samples-on-zoom/`, including `final-fix-*`, `closeout-go.txt`, and the independent review reports.

Commit chain: `838e576` → one enclosing `feat(web): reuse loaded samples on zoom` commit. No push or merge is part of this delivery.

## 1. Wins

- Explicit request coverage distinguishes sparse or empty data from missing observations; the shared plotting budget bounds additional raw payloads.
- A real five-minute mouse drag proves zero browser and agent requests, exact selected instants, original hover, history, and unaffected sibling panels.
- Local/server comparisons cover actual SVG and legend structure, numeric extremes, rounding, duplicate timestamps, nanosecond boundaries, curves and non-UTC labels.
- Fresh fixed/rolling Reset, real scheduled refresh and both interrupted-request orderings are covered at browser and agent boundaries.
- Independent reviews caught correctness and accessibility gaps before acceptance; the final source remained one reviewable enhancement without intermediate commits.

## 2. Misses

- 🟡 Local replacement initially lost legend focus, and a bodyless HTTP 204 retained stale coverage. Real regressions reproduced both; shared focus restoration and no-content invalidation fixed them.
- 🟡 Aborting only at pointerdown missed a request started during the gesture. A held mouse drag plus keyboard legend activation reproduced an old response overwriting the selected period. Local commit now aborts superseded work, with a dedicated regression.
- 🟡 The user reported excessive time and token cost. Precise briefs and saved evidence should shorten coordination; unchanged passing suites should be reused, as in closeout. No numeric token total was recorded.
- 📌 A surplus blank line in the new browser test escaped its initial formatting scan; the controller's new-file Git check caught it and the implementer corrected it without changing statements.
- 📌 Dense responses still clip twice, adding a temporary full-size allocation. Both reviews classified the optimization as separable and non-blocking; no production latency or peak-memory measurement is claimed.
- No blocking findings remain.

## 3. Plan deviations

| Area | Adjustment | Reason |
| --- | --- | --- |
| Reset | Always fetch the restored range | Explicit operator choice of fresh data. |
| Browser rendering | Focused embedded helper with server agreement tests | Original SVG coordinates and formatted values cannot reproduce all raw observations. |
| Response lifecycle | Invalidate HTTP 204 and abort again at local commit | Real review probes exposed no-swap responses and requests beginning during a gesture. |
| Test ownership | Extend the existing server zoom test file | The initial Create label was incorrect and was reconciled. |
| Delivery | Named checkout, snapshot reviews and one final commit | Explicit user review/commit sequence overrides new-worktree and interim-commit defaults. |

## 4. Skill / workflow compliance

| Skill | Used |
| --- | --- |
| superpowers:brainstorming | ✓; written design, independent builder check and operator approval. |
| superpowers:writing-plans | ✓; exact interfaces, TDD steps and review focus in this change. |
| superpowers:using-git-worktrees | ✓; inspected and retained the explicitly selected checkout and branch. |
| superpowers:subagent-driven-development | ✓; implementers, independent task reviews and whole-change/scoped reviews. |
| superpowers:test-driven-development | ✓; actual missing-behavior failures before implementation and corrections. |
| superpowers:requesting-code-review | ✓; both task gates and the final whole-change review. |
| superpowers:finishing-a-development-branch | ✓; fresh Go checks and the user's selected one-commit integration. |

Systematic debugging, receiving-code-review and verification-before-completion supported the corrections. The schema's explicit direct-verification fallback was used because `openspec-verify-change` was unavailable.

### Deliberately Skipped Skills

No complete required skill was skipped. Adapted sub-steps were explicit: new-worktree creation was replaced by the user's requested checkout; intermediate commits and commit-before-verify checks were replaced by source snapshots; the finishing menu was answered by the user's explicit archive-and-commit instruction. The triggers are the original branch/single-commit requirements and final acceptance. Apply the same scope-judgment rule in future cycles: preserve declared user choices rather than asking again. No merge, push, PR or workspace deletion is implied.

## 5. Surprises

- A request can begin after pointerdown while the drag guard is active, because a focused legend control still accepts keyboard activation.
- HTTP 204 can retain old DOM without emitting a normal swap or registered error event.
- Hover formatting, means and geometry have distinct rounding rules; comparing actual Go output is stronger than independently duplicating expected arithmetic in tests.
- Complete coverage does not require a sample at either interval boundary. Upstream silent omissions cannot be detected by the UI alone; the unchanged complete-response contract remains the producer's authority.

## 6. Promote candidates → long-term learning

- [ ] 🟡 **Check request ownership at commit, not only gesture start.** → **Promote to skill**
  > **Why**: keyboard input started new work after the initial abort.
  > **How to apply**: test requests starting before and during a gesture, then release both after the new view commits.

- [ ] 🟡 **Treat no-swap responses as an explicit cache lifecycle case.** → **Promote to project guidance**
  > **Why**: HTTP 204 left old coverage eligible while retaining the old chart.
  > **How to apply**: verify successful content, errors, no-content responses, deliberate aborts and recovery separately.

- [ ] 📌 **Preserve focus across local and fetched replacements with one helper.** → **Promote to project guidance**
  > **Why**: a local optimization bypassed existing focus restoration.
  > **How to apply**: include focused controls in real-browser DOM replacement tests.

- [ ] 📌 **Bound coordination and reuse unchanged passing evidence.** → **Promote to workflow guidance**
  > **Why**: the operator explicitly reported excessive time and token cost.
  > **How to apply**: use concise task handoffs, focused regression runs, required review gates and source hashes to avoid redundant validation.
