# Retrospective

**Change** `redesign-deployment-context-header`

**Date** 2026-12-11

## 0. Evidence

- `main` was at `a7015cf` before closeout. The approved working diff added 212 lines and removed 48 across eight tracked files before spec synchronization. The operator authorized one commit containing the implementation and archive.
- Five of five tasks completed. Two implementers and three reviewers participated, with two follow-up turns. Active time is untracked across the review checkpoint.
- `TestSourceHeaderRoles` and the focused Chrome layout checks failed against the previous behavior. The fresh Go suite and all 54 Chrome checks passed at closeout. Strict OpenSpec validation passed the active change and six capabilities.
- The change uses the existing runtime dependencies. The operator accepted the implementation before the final commit.

## 1. Wins

The shared template gives both views the same source-first layout. The HTTP test and the Windows smoke check verified the bound port independently from proxy headers. The 320 px browser fixture exercises the full selectable IPv6 value in both views.

## 2. Misses

- The first layout added 41 pixels to the dense standalone chart with the date picker open at 1280×720. Placing the timezone beside the date inputs restored viewport fit with the original plot minimum.
- The added mobile header height moved the description trigger below the magnified viewport in an existing browser case. Tighter spacing in the stacked panel restored that case.
- One Apply browser run timed out in the held-refresh source-conflict case. Later Apply runs and the fresh serial closeout run passed.

## 3. Plan Deviations

The plan added the compact desktop picker adjustment and updated the existing same-origin asset assertion to cover the new stylesheet version. Final review restored equal narrow-address assertions for the dashboard and standalone chart.

## 4. Skill and Workflow Compliance

| Skill or phase | Evidence |
| --- | --- |
| Brainstorming and writing plans | The selected variant and the test steps are captured in the change artifacts. |
| Using Git worktrees | Direct `main` checkout by operator choice. |
| Subagent-driven development and code review | Each implementation task received a scoped review. A final feature review and follow-up checked the fix for narrow dashboard coverage. |
| Test-driven development | The Go and Chrome assertions reproduced the missing port and old layout before implementation. |
| Verification and finishing a development branch | Closeout used the approved working diff and fresh tests in the selected checkout. `verify.md` records the evidence and acceptance. |

### Deliberately Skipped Skills

The operator explicitly selected the existing `main` checkout, so this change used it directly. When an operator names the integration checkout and requests one final commit, use that checkout and review its working diff before committing.

## 5. Surprises

The custom-period picker and dense legend consumed the remaining height at 720 pixels. The ordinary standalone fixture fit before the compact picker update. Both were needed to expose the difference.

## 6. Promote Candidates

- [ ] Include the opened period picker and dense legend in early checks for shared header layout changes.
  > **Promote to** future dashboard layout test plans.
  > **Why** The extra header height becomes visible when the plot is already at its minimum.
  > **How to apply** Run the existing dense `chart_tab.cjs` case at 1280×720 alongside the ordinary viewport cases.
