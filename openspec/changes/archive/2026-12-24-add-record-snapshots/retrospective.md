# Retrospective for Typed current and historical operation snapshots

Written on 2026-12-24 after verification passed in the main checkout.

## 0. Evidence

- **History** `3ecefa1..HEAD` contained no preliminary commits.
  The disposable range `3ecefa1..88ff09e` contained one.
- **Reviewed diff** 52 files changed, 1826 insertions(+), 47 deletions(-) before verification and archive.
- **Completion** 7/7 tasks and 4/4 plan steps.
- **Active time** Approximately 36 minutes including reviews and checks.
- **Subagents** 6 distinct implementation, design and review assignments.
- **Dependencies** No new external dependency.
- **Post-merge defects** No post-merge observation period at archive time.
- **Validation** Strict OpenSpec checks passed before archive.
- **Tests** Uncached Go, affected race, operator examples, Chrome and one-connection PostgreSQL checks passed. See [verification](verify.md).

Planned local history from `3ecefa1` to one commit to display typed operation snapshots and their history,
including the archive.

## 1. Wins

The group writer already gave one statement and a single atomic
publication. A self-contained schema kept a historical observation
interpretable after a later empty result.

## 2. Misses

- 🟡 Looking only at the final empty state would miss an operation
  that was never captured. The fixture verifies a live row first and
  then reads the earlier cutoff after completion.
- 🟡 The shared collection fixture gained an output. Its telemetry
  expectation still counted six values. Both storage modes now check
  that the two-row snapshot counts as one stored point on first use.
- 🔴 An anchored query used as a name could be revealed on a new error
  path. Checked both misplaced fields through the command itself.
- 🟡 A generic history reader permits ties for different scalar kinds.
  A records-only page cannot start with another point at the closing
  timestamp. Checked this separately without changing mixed histories.
- 🟡 The generic unknown-type path could also echo an aliased name
  when records was selected at the top level without fields. Added an
  early check for the new kind.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| Design | Reuse a versioned text envelope and existing history pages | The source, time, retention and read-only contract already apply to text points. |
| 1.4 | Validate the first continuation timestamp against the closing point | A records series permits one text envelope per instant. |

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

Reordering SQL rows is common even when work has not changed. Sorting
by the declared key makes changes_only independent of that ordering.

## 6. Candidates for future guidance

- [ ] 🟡 **Verify a completed operation at the original observation time.**
  → **Promote to** project guidance for future tests.
  > **Why** An empty current state cannot confirm that earlier records survived.
  > **How to apply** Keep the observed time of an active row. Check the empty result and read the old snapshot again at that exact cutoff.
