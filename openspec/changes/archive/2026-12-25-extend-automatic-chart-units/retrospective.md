# Retrospective for automatic units across PostgreSQL charts

## 0. Evidence

The work started at `e91f33995946d5121933d2ec56d256ae307b8f96` on main.
The local range from that base to HEAD contains zero interim commits.
[Verification](verify.md) records one disposable evidence commit
(`5203ab8b0047c7ec6cbbd55df6de2b59c81f290b`), 43 files changed, 1229 insertions(+), 122 deletions(-).
The change took about 30 minutes through verification. All seven tasks
and five plan steps are checked. All ten OpenSpec items validated.

Five agents handled design review, implementation, task review,
whole-change review and final corrections. The implementer and task
reviewer returned for the missing-baseline regression and its scoped
review. The final reviewer confirmed that the fractional totals and
legend corrections addressed both findings. No dependencies were added.
There is no post-release observation window. The planned commit is
`feat: scale PostgreSQL comparisons and stacked charts together`.

## 1. Wins

- The same chart definitions exercised the existing IEC, SI and duration
  scales. A 528-case matrix distinguished simultaneous and separate peaks,
  including rate, change and delta series.
- A single panel timeout and the existing verified numeric reader covered
  multiple visible inputs. The controls remained usable after an error.
- Each optional example passed on both PostgreSQL statistics layouts.
  The paired counters use one poll. The area shares existing history.

## 2. Misses

- 🟡 Simply plotting the remaining points bridged an unavailable gauge
  change. The named area joined the endpoints and the family area
  tapered to a false zero. The fix preserves both the break and the
  isolated positive marks in the original plot and after browser redraw.
- 🟡 An overwritten value can still appear in the legend. A test exposed
  overflow on conversion to a finer unit and verified the fallback.
- 🟡 Sequential floating point addition selected the finer unit for ten
  equal fractional layers at a boundary. The final implementation uses
  the existing compensated arithmetic for automatic stack totals.
  A rejected stack also now preserves precision and units in the legend.
- 📌 One instrumented zoom test reached its original request timeout.
  Separate runs and the final complete run passed with the same deadline.

## 3. Plan deviations

The existing unit selectors and formatters were sufficient. The change
also touched the family palette walk and the browser area renderer to keep
continuity, smoothing and visible marks consistent. Additional independent
checks exercised the running agent and dashboard against PostgreSQL 18.

## 4. Skill and workflow compliance

| Superpowers skill | Use |
| --- | --- |
| brainstorming | ✓ Compared options and recorded the chosen approach in [brainstorm.md](brainstorm.md). |
| writing-plans | ✓ Connected [plan.md](plan.md), the design and the task checklist. |
| using-git-worktrees | ✓ Checked existing worktrees and followed the main checkout policy. |
| subagent-driven-development | ✓ Reviewed the design, one vertical implementation task and the complete change independently. |
| test-driven-development | ✓ Reproduced rejected settings, incomplete histories, wrong stack scales, estimated values and gap failures before the fixes. |
| requesting-code-review | ✓ Independent task and whole-change review, including follow-up on findings. |
| systematic-debugging | ✓ Traced the timeout to the original full-day history request and repeated it three times without changing the deadline. |
| verification-before-completion | ✓ Ran the tests and compared commit evidence with all reviewed files. |
| finishing-a-development-branch | ✓ Followed the requested single local commit on main after archival. |

## 5. Surprises

Two 600 KiB peaks should use MiB only if their values combine at one
instant or a displayed interval sum reaches the boundary. Reducing a busy
area first loses that distinction. Retaining a running maximum avoids
duplicating the series history.

## 6. Candidates for future guidance

- [ ] 🟡 **Test one missing baseline between two valid results.**
  → **Promote to** dashboard testing guidance.
  > **Why** A missing final observation alone cannot reveal a misleading connecting path.
  > **How to apply** Assert distinct isolated marks and no smoothed values crossing the gap after resize.
- [ ] 📌 **Compare independent, simultaneous and disjoint peaks.**
  → **Promote to** rendering test guidance.
  > **Why** An incorrect sum of separate maxima can accidentally pass a simultaneous-only fixture.
  > **How to apply** Move one peak to a different timestamp and compare units and both thresholds again.
