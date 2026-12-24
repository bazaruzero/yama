# Retrospective for Range ranking for PostgreSQL families

Written on 2026-12-24 after verification passed in the main checkout.

## 0. Evidence

- **History** `d99e72c..HEAD` contained no preliminary commits.
  The disposable range `d99e72c..ac89ecb` contained one.
- **Reviewed diff** 38 files changed, 1356 insertions(+), 40 deletions(-) before verification and archive.
- **Completion** 7/7 tasks and 4/4 plan steps.
- **Active time** Approximately 20 minutes including reviews and checks.
- **Subagents** 4 distinct implementation, design and review assignments.
- **Dependencies** No new external dependency.
- **Post-merge defects** No post-merge observation period at archive time.
- **Validation** Strict OpenSpec checks passed before archive.
- **Tests** Uncached Go, dashboard race, Chrome, example and private PostgreSQL checks passed. See [verification](verify.md).

Planned local history from `d99e72c` to one commit to filter and rank family series over the selected range,
including the archive.

## 1. Wins

Using different winners for maximum and mean made the exercise sensitive
to the scoring rule. A rename followed by a drop and recreation checked
both continuity and isolation with real relation identifiers.

## 2. Misses

- 🟡 A member without a valid pair has no score. Carrying all observed
  keys into the ranked legend would obscure this distinction.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| Design | Track resets and visibility per member before replay | A losing series must not change the selected series' chart or smoothing. |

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

The member that dominated a narrow period had a much lower first sample.
Reusing a rank position as identity would have supplied the wrong first
value and incorrect statistics.

## 6. Candidates for future guidance

- [ ] 🟡 **Use distinct leaders for each scoring rule.**
  → **Promote to** project guidance for future tests.
  > **Why** A monotone fixture can pass even if the wrong calculation is used.
  > **How to apply** Place a spike beside a consistently busy member and include an even larger series outside the filter.
