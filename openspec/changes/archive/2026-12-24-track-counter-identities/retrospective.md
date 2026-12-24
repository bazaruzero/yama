# Retrospective for Member continuity and totals

Written on 2026-12-24 after verification passed in the main checkout.

## 0. Evidence

- **History** `1260ca4..HEAD` contained no preliminary commits.
  The disposable range `1260ca4..05f8dbe` contained one.
- **Reviewed diff** 34 files changed, 1116 insertions(+), 105 deletions(-) before verification and archive.
- **Completion** 7/7 tasks and 5/5 plan steps.
- **Active time** Approximately 25 minutes including reviews and checks.
- **Subagents** 5 distinct implementation, design and review assignments.
- **Dependencies** No new external dependency.
- **Post-merge defects** No post-merge observation period at archive time.
- **Validation** Strict OpenSpec checks passed before archive.
- **Tests** The uncached Go suite, dashboard race checks, focused Chrome runs and a disposable PostgreSQL test passed. See [verification](verify.md).

Planned local history from `1260ca4` to one commit to track counter identities and aggregate compatible changes,
including the archive.

## 1. Wins

A real rename and replacement confirmed the same continuity rules as
`TestIdentityKeysRenameAndReplacement`. The query continued to report
the older aggregate without an extra poll.

## 2. Misses

- 🟡 An early assertion counted empty inspection regions as measurements.
  The test now checks series hits with numeric readings.
- 🟡 Two finite member changes can overflow in combination. The initial
  panel treated this like a selection without readings. The overflow
  test now requires an explicit message.
- 🟡 A valid peer could keep the total present across a reset. This
  let an independent smoothing window blend through the reset. Two
  Chrome regressions now cover the reset and both adjacent estimates.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| 1.3 | Test overflow of a single member total as well as dense sums | A valid member pair alone cannot guarantee a finite total. |
| 1.4 | Add a legend title for identity-bearing labels | Two database lifetimes may share a readable name in one view. |

## 4. Skill and workflow compliance

| Skill | Use |
| --- | --- |
| superpowers:brainstorming | ✓ Considered alternatives in [brainstorm](brainstorm.md) and checked the design independently |
| superpowers:writing-plans | ✓ Wrote the implementation and acceptance [plan](plan.md) |
| superpowers:using-git-worktrees | ✓ Inspected workspaces and kept the main checkout under repository policy |
| superpowers:subagent-driven-development | ✓ Assigned implementation and review independently |
| superpowers:test-driven-development | ✓ Observed failing cases before changing behavior |
| superpowers:requesting-code-review | ✓ Checked the implementation task and whole change |
| superpowers:finishing-a-development-branch | ✓ Followed the approved local commit path with integrated checks |

## 5. Surprises

A renamed member and a newly created one can have identical visible text in the same selection. Keeping the canonical key in the legend title lets an operator distinguish them without exposing it in every label.

## 6. Candidates for future guidance

- [ ] 🟡 **Check real object lifetimes during fixture testing.**
  → **Promote to** project guidance for future tests.
  > **Why** Distinct labels alone do not exercise name reuse.
  > **How to apply** Rename a fixture database, replace it with a new object of the same name, and check the baseline after each transition.
