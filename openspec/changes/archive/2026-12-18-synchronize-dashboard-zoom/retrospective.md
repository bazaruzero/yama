# Retrospective for synchronized dashboard zoom and agent status

Written on 2026-12-18 after [verification](verify.md) passed in the main checkout.

## 0. Evidence

- **Commit range** — `3703886..HEAD` had zero commits before archival.
  The isolated review range `3703886..0438fbc` contained one temporary
  commit. The maintainer requested one final local commit on main.
- **Reviewed diff** — 37 files, 1,640 additions and 169 deletions before
  the reports, archive and specification sync.
- **Progress** — 10 of 10 tasks and 19 of 19 plan steps complete.
- **Active time** — approximately 1.5 hours including checks, excluding
  the wait for maintainer approval.
- **Delegation** — three implementation tasks, three independent task
  reviews and integrated review, with follow-ups after feedback.
- **New dependencies** — none. Post-merge defects cannot be assessed
  before the local commit.
- **Validation** — the change and nine specifications passed strict
  validation before archival. All 339 browser checks passed. Both
  programs built and all four web packages passed the race detector.

Commit sequence at verification time

```text
3703886  Move YAMA default TCP ports to 19260 and 19269
0438fbc  Verify reviewed dashboard zoom and Agents changes in isolation (disposable copy)
```

## 1. Wins

- Keeping one pair above the saved ranges let a second drag narrow the
  view without changing Reset. The 100-category fixture recorded no
  extra reads for closed panels on selection.
- The directory tests check both header order and the values under each
  heading. A failed API check keeps DOWN in column four and any last
  known address in column five.

## 2. Misses

- 🟡 Closing the calendar on drag shifted a plot by 113 pixels in the
  threshold crossing test. Preserving the form's visibility kept the
  pointer over the sample and restored both guides.
- 🟡 The first implementation lost a visible calendar draft on preset
  changes and consumed table scroll state while clearing stale readings.
  Regression tests in `graph_categories.cjs` and `metric_table.cjs` now
  check the surviving timestamp, row focus and scroll offsets.
- 📌 One 86,400-sample race test exceeded its five-second deadline during
  parallel browser runs. Three isolated runs took 2.08 to 2.12 seconds.
  The full race suite passed without changing the deadline.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| 2.2 | Added explicit checks for queued refreshes, calendar disclosure and table position. | Review exposed state lost while replacing a view. |
| 3.1–3.2 | Extended the same change to the Agents directory. | After testing zoom, the maintainer requested a clearer label and column order in this commit. |

## 4. Skill and workflow compliance

| Skill | Used | Evidence |
| --- | --- | --- |
| superpowers:brainstorming | ✓ | [Selection and restoration decisions](brainstorm.md) |
| superpowers:writing-plans | ✓ | [Implementation steps](plan.md) |
| superpowers:using-git-worktrees | ✓ | Checked worktrees and kept the main checkout per `AGENTS.md`. |
| superpowers:subagent-driven-development | ✓ | Separate implementations and independent reviews for the three tasks. |
| superpowers:test-driven-development | ✓ | Range, browser and directory assertions failed against prior builds before implementation. |
| superpowers:requesting-code-review | ✓ | Task and integrated reviews confirmed the fixes. |
| superpowers:finishing-a-development-branch | ✓ | Rechecked tests and the approved scope for the requested local commit. |

### Deliberately Skipped Skills

None. The numbered OpenSpec checks used the isolated evidence procedure
from `docs/development.md`.

## 5. Surprises

Aborting an active htmx request could start the last queued refresh.
The test for active and queued refreshes in `graph_categories.cjs`
caught a ninth read where eight were expected. Suppressing that obsolete
request also protects charts that can redraw entirely from local samples.

## 6. Promote candidates → long-term learning

- [ ] 🟡 **Check the state between removing old data and showing its replacement.** → **Promote to** the dashboard browser checks in `docs/development.md`.
  > **Why** — A correct final time axis can conceal a stale cutoff or lost focus.
  > **How to apply** — Hold the response, inspect the pending view, then verify focus, scroll position and bounds after the swap.
