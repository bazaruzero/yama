# Retrospective for Availability evidence for optional families

Written on 2026-12-24 after verification passed in the main checkout.

## 0. Evidence

- **History** `1869153..HEAD` contained no preliminary commits.
  The disposable range `1869153..6d21110` contained one.
- **Reviewed diff** 53 files changed, 1904 insertions(+), 67 deletions(-) before verification and archive.
- **Completion** 7/7 tasks and 5/5 plan steps.
- **Active time** Approximately 31 minutes including reviews and checks.
- **Subagents** 5 distinct implementation, design and review assignments.
- **Dependencies** No new external dependency.
- **Post-merge defects** No post-merge observation period at archive time.
- **Validation** Strict OpenSpec checks passed before archive.
- **Tests** Uncached Go tests, affected race checks, browser tests and both isolated PostgreSQL configurations passed. See [verification](verify.md).

Planned local history from `1869153` to one commit to report optional outputs and collection availability,
including the archive.

## 1. Wins

A single read-only connection was enough to reproduce privilege failure,
a different query error, recovery, role exclusion and an unsupported version.
The two checksum modes proved the distinction between disabled and zero.

## 2. Misses

- 🟡 Treating failure metadata as best effort alone could leave an old
  status visible without explaining why it stopped changing. The collector
  now reports an independent bounded incident if its marker write fails.
- 🔴 Queuing each successive role marker behind a slow write could
  delay unrelated jobs and grow without bound on repeated role changes.
  Independent review caught the problem before archive.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| 1.3 | Give marker write failures a separate diagnostic | A problem recording the cause must not overwrite the original job incident. |
| 1.3 | Isolate slow role status publication per parent | A single worker must stay available for unrelated queries. |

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

A valid status can be much older than the latest snapshot because the text field can be stored only when it changes. Showing its timestamp preserves that distinction.

## 6. Candidates for future guidance

- [ ] 🟡 **Check slow marker writes with a single worker and two independent jobs.**
  → **Promote to** project guidance for future tests.
  > **Why** A test that waits for one eventual recovery misses the time lost by unrelated parents.
  > **How to apply** Advance the scheduler through role changes and count eligible executions for each parent.
