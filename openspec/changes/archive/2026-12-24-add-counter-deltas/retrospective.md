# Retrospective for plot counter increases per observed interval

Written on 2026-12-24 after verification passed in the main checkout.

## 0. Evidence

- **History** `478dbe7..HEAD` contained no preliminary commits.
  The disposable range `478dbe7..8ed7da9` contained one.
- **Reviewed diff** 38 files changed, 1217 insertions(+), 148 deletions(-) before verification and archive.
- **Completion** 7/7 tasks and 5/5 plan steps.
- **Active time** Approximately 28 minutes including reviews and checks.
- **Subagents** 6 distinct implementation, design and review assignments.
- **Dependencies** No new external dependency.
- **Post-merge defects** No post-merge observation period at archive time.
- **Validation** Strict OpenSpec checks passed before archive.
- **Tests** The uncached Go suite, dashboard race checks, 78 browser and numerical cases and the PostgreSQL fixture passed. See [verification](verify.md).

Planned local history from `478dbe7` to one commit to plot counter increases per observed interval,
including the archive.

## 1. Wins

The same counter history drove the raw and dense checks in
`delta_test.go`. A reset left the valid sum of three intact, and
`counter_delta.cjs` checked both local and fetched inspection.

## 2. Misses

- 🟡 The first localized interval description omitted the partial flag.
  The Europe/Moscow case now checks the accessible label.
- 🟡 A duplicate instant joined two valid segments on the server.
  `TestDeltaDuplicateTimestampBreaksAfterValidEndpoint` now separates
  coverage at the rejected timestamp from continuity at the next reading.
- 📌 `TestGroupedSandbox` exposed a misplaced example assertion. Moving
  it to `TestGroupedTemplates` kept the sandbox independent.
- 📌 The initial coverage note implied no samples were present when only
  a baseline and a reset preceded the last valid count. The server and local
  zoom now describe the absence of valid deltas.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| 1.3 | Reject backwards named delta histories with a panel explanation | Reordering raw samples would invent adjacent pairs. |
| 1.4 | Assert the existing named Reset fetch separately from covered family Reset | Local zoom reuses both forms, while Reset has distinct contracts. |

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

Two observations can have the same timestamp. A single timestamp for both a rejected pair and a rendering break cannot express which side of a valid endpoint to disconnect.

## 6. Candidates for future guidance

- [ ] 🟡 **Test equal observation times and localized inspection together.**
  → **Promote to** project guidance for future tests.
  > **Why** A valid sum can still be drawn or described incorrectly.
  > **How to apply** For new transformations, exercise an equal timestamp in a fresh render and a covered zoom, then inspect both in a non-UTC timezone.
