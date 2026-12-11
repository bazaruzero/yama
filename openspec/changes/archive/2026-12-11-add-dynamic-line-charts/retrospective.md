# Retrospective

**Change** `add-dynamic-line-charts`

**Date** 2026-12-11

## 0. Evidence

- The implementation, tests and operator documentation changed 19 files by +1247 / −116 lines before spec sync and archive. All nine OpenSpec tasks passed verification.
- Base and pre-commit HEAD were both `576f9f4`. The operator requested one local commit on `main` after acceptance and archive.
- Eight distinct subagents handled implementation and independent review, with scoped follow-ups. Active engineering time was unmeasured.
- `make lint` and `make test` passed in Debian WSL before archive. The final browser run passed 42 of 42 scenarios. Strict OpenSpec validation passed all seven items after spec sync.
- The change uses existing dependencies. The operator accepted the corrected graph on 2026-12-11.

## 1. Wins

- The existing `family` snapshot path supports independent lines, gaps, and measured zeros. `TestDynamicLineMembership` verifies the recorded coordinates against the inspection targets.
- The raw and interval tests use the existing plot limits. The browser scenarios verify both a local redraw with complete history and an exact fetch from an interval view.

## 2. Misses

- 🟡 The initial family line renderer carried over the stroke and interpolation. The operator's comparison with a named chart exposed the missing gradient fill. `TestDynamicLineGradientFollowsEachRun` and the browser gradient scenario verified the corrected shared style.
- 🟡 The operator built from `main` while the initial implementation was in a separate worktree. Startup rejected the new mode in that checkout. All 27 files were transferred into the primary `main` checkout and verified by SHA-256 before the temporary branch and worktree were removed.

## 3. Plan deviations

| Change | Reason |
| --- | --- |
| Continue in the primary `main` checkout | The operator asked to build and review from `main`. |
| Add the shared gradient and regression checks as task 4 | The operator expected family lines to match the named line presentation. |
| Hold the implementation and archive for one commit | The operator asked to review the change before its final commit. |

## 4. Skill and workflow compliance

| Skill | Evidence |
| --- | --- |
| Superpowers brainstorming and writing plans | The intent, design and test-first plan are included in this change. |
| Superpowers using git worktrees | The initial Apply used an isolated checkout, followed by the operator-selected transfer to `main`. |
| Superpowers subagent-driven development | The initial tasks used focused implementation and independent review. |
| Superpowers test-driven development and requesting code review | The parser, renderer, browser behavior and gradient correction all recorded a failing test before the corresponding fix. Independent reviews checked the resulting changes. |
| Superpowers finishing a development branch | The final suite ran in the operator's selected checkout before the single local commit. |
| OpenSpec Verify | The numbered checks were recorded directly. The working-tree diff provided evidence at the operator's pre-commit checkpoint. |

## 5. Surprises

Exact nanosecond readings can project onto the same horizontal coordinate. The server and browser now share the projection behavior for family lines. The wide-window browser regression checks that both readings retain their own inspection targets and visible marks.

## 6. Promote candidates

- [ ] 🟡 Honor the operator's stated checkout choice before starting Apply.
  > **Why** The operator built from `main` while the first implementation was isolated.
  >
  > **How to apply** Carry the requested checkout preference into the next plan.

- [ ] 🟡 Include the fill and opacity when matching an existing chart's line style.
  > **Why** A matching stroke alone left the family line visually different during acceptance.
  >
  > **How to apply** Verify the expected paint in both the initial render and an interactive redraw.
