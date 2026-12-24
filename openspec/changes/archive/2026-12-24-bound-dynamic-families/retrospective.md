# Retrospective for Bounded family collection with visible omissions

Written on 2026-12-24 after verification passed in the main checkout.

## 0. Evidence

- **History** `a3361aa..HEAD` contained no preliminary commits.
  The disposable range `a3361aa..949c219` contained one.
- **Reviewed diff** 43 files changed, 1236 insertions(+), 128 deletions(-) before verification and archive.
- **Completion** 7/7 tasks and 4/4 plan steps.
- **Active time** Approximately 27 minutes including reviews and checks.
- **Subagents** 5 distinct implementation, design and review assignments.
- **Dependencies** No new external dependency.
- **Post-merge defects** No post-merge observation period at archive time.
- **Validation** Strict OpenSpec checks passed before archive.
- **Tests** Uncached Go tests, scoped race checks, Chrome, example loading and private PostgreSQL fixtures passed. See [verification](verify.md).

Planned local history from `a3361aa` to one commit to bound large dynamic families and report omissions,
including the archive.

## 1. Wins

Deterministic selection before the JSON aggregation kept the row
bounded. A large value on the last database exposed any accidental
filtering of instance totals.

## 2. Misses

- 🟡 An omission count can describe several families only if their
  selected keys agree. An optional reset subset cannot satisfy that
  condition, so its query uses the same population with a separate
  non-null filter.
- 🟡 A preliminary example removed databases refusing connections from
  checksum coverage. The fixture exposed the difference and separate
  candidate selection restored those readings.
- 🟡 A malformed history response with a tiny nonzero fraction could
  become zero when decoded as a floating point number. Review identified
  the boundary outside the values emitted by the agent.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| Design | Validate shared keys and count once per selection | Aligned outputs can share evidence without conflating privileges and capacity. |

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

When a database became unreadable the omitted count could fall to zero.
The privilege state was still partial, so the two notices must coexist.

## 6. Candidates for future guidance

- [ ] 🟡 **Vary population, access and activity independently in fixtures.**
  → **Promote to** project guidance for future tests.
  > **Why** A test that checks only the number of retained members misses incorrect totals.
  > **How to apply** Give the first omitted candidate most of the work. Remove access to one retained member and check totals, omissions and status separately.
