# Retrospective for keep-chart-zoom-at-edges

## 0. Evidence

This change took roughly 0.8 hours of active work on 2026-12-19,
excluding the wait for maintainer testing. All six tasks and eight
plan steps passed. Three agents handled implementation, task review
and integrated review across seven assignments including follow-ups.

The working checkout had zero new commits at verification. The isolated
range `5326954..a286672` contained one temporary commit with 396 lines
added and 35 removed across 16 files before reports and sync. The
maintainer authorized one local commit for the complete change.

Both builds, the version check, lint, Go tests, schema validation and
strict OpenSpec checks passed. The final browser and JavaScript run
passed 425 checks without skips. No dependency changed. The maintainer
confirmed the behavior. No post-release observations are available yet.

## 1. Wins

- The failing browser cases reproduced the disappearing rectangle at
  both edges before the fix. They now verify the visible band, exact
  URL bounds and history count on both layouts.
- One endpoint calculation serves both the preview and release. The
  existing start and hover rules remain strict.

## 2. Misses

- 🟡 The initial minimum distance check kept an old screen coordinate.
  A resize could accept a visible selection shorter than eight pixels.
  Review caught this before handoff. Both endpoints now use the current
  screen transform and a regression covers the resize.
- 🟡 Two timing checks in the agent directory suite failed under concurrent
  load. The same build passed all 16 checks in isolation. The final run
  scheduled that file separately with the original time limits.

## 3. Plan deviations

| Plan task | What changed | Why |
| --- | --- | --- |
| 1.2 | Added a standalone test at the natural grid width. | The fixed-width fixture hid scaling effects. |
| 2.2 | Added the resize regression and repeated acceptance. | Integrated review found the stale coordinate. |

## 4. Skill and workflow compliance

Brainstorming and writing-plans produced the OpenSpec artifacts. The
repository's checkout rule kept the work on main when applying
using-git-worktrees. Subagent-driven-development used a dedicated
implementer and independent reviewers. Test-driven-development covered
the original bug, static asset revision and follow-up regressions.
Requesting-code-review and receiving-code-review covered both review
rounds and corrections. Verification-before-completion included the
rebuilt browser suite. The OpenSpec CLI guided the seven verification
checks with isolated evidence. Finishing-a-development-branch follows
the maintainer's local integration choice after archive.

### Deliberately Skipped Skills

None.

## 5. Surprises

The browser automation bounding box included a pixel of SVG stroke.
Measuring the rectangle's own screen geometry gave a stable comparison
between the held band and the plot across display scales.

## 6. Promote candidates

- [ ] 🟡 **Exercise the natural plot size in gesture tests** → **Promote to project guidance** (`docs/development.md`, dashboard browser checks)
  > **Why** Fixed plot sizes make exact timestamps easy to test but can hide stale screen coordinates.
  > **How to apply** Pair precise time assertions with one interaction in the normal responsive layout when changing pointer handling.
