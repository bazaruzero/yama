# Retrospective

**Change** `add-horizontal-chart-crosshair`

**Date** 2026-12-12

## 0. Evidence

- The implementation started from `91f0756` on `main`. The accepted application diff added 307 lines and removed 42 across nine tracked files. The archive and implementation share one operator-authorized commit.
- Four of four tasks completed. One implementer and two reviewers received five task or review dispatches, including two follow-up turns. The change added zero dependencies.
- The baseline reproduced six missing-guide failures. Review added one failing tooltip case before its fix. Apply passed 138 browser checks. The closeout build passed 13 focused Chrome checks and matched the approved Windows binary byte for byte.
- The active change and six main specifications passed strict OpenSpec validation before archiving. The operator confirmed acceptance on 2026-12-12.

## 1. Wins

- The shared inspection path provides the same guide in both views and both renderers. The same-hit test in `reuse_samples_on_zoom.cjs` proved that pointer height updates while the tooltip retains its sample.
- The standalone fixture in `chart_tab.cjs` exercised pointer alignment through resize, refresh and both local and fetched zoom. The review fix received a regression test, scoped review and final review.

## 2. Misses

- The first implementation kept both guides visible when the pointer moved from the plot to the scrollable part of a tooltip outside it. `graph_thresholds.cjs` reproduced the problem and verified dismissal, scrolling, replacement and return to the plot after the fix.
- The broader browser run exposed a baseline failure at `Default shows the grid` in `dense_column_opacity.cjs`. It reproduced on the accepted binary and is recorded in `verify.md`.

## 3. Plan Deviations

The plan gained the scrollable-tooltip regression during task review. Formal verification used the approved working diff so the operator could inspect implementation before archival and the single commit.

## 4. Skill and Workflow Compliance

| Skill or phase | Evidence |
| --- | --- |
| Brainstorming and writing plans | The operator approved the illustrated behavior. The change directory contains its design, spec and implementation plan. |
| Using Git worktrees | Checked the existing checkout and followed the operator's choice to work directly on `main`. |
| Subagent-driven development and code review | Task review, scoped re-review and final review examined the working diff. |
| Test-driven development | The browser checks failed on the baseline behavior and passed on each rebuilt dashboard. |
| Verification and finishing a development branch | Closeout used the accepted file hashes and fresh Go, browser and OpenSpec checks before the authorized local commit. |

## 5. Surprises

A fixed tooltip can receive pointer events outside the SVG while remaining a descendant of the panel. Panel exit alone could not detect that transition. The fix tracks the reading anchor and the actual pointer separately during tooltip interaction.

## 6. Promote Candidates

- [ ] 📌 Include an outside-plot scrollable tooltip in review plans for chart hover changes. → **Promote to** future dashboard inspection test plans.
  > **Why** The tooltip can retain a reading when guide visibility changes.
  > **How to apply** Exercise the native pointer transition, wheel scrolling and a panel refresh with the pointer stationary over the tooltip.
