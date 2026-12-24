# Retrospective for Offline and fixture template validation

Written on 2026-12-24 after verification passed in the main checkout.

## 0. Evidence

- **History** `4cd3bdc..HEAD` contained no preliminary commits.
  The disposable range `4cd3bdc..150bd67` contained one.
- **Reviewed diff** 40 files changed, 1218 insertions(+), 21 deletions(-) before verification and archive.
- **Completion** 7/7 tasks and 4/4 plan steps.
- **Active time** Approximately 26 minutes including reviews and checks.
- **Subagents** 5 distinct implementation, design and review assignments.
- **Dependencies** No new external dependency.
- **Post-merge defects** No post-merge observation period at archive time.
- **Validation** Strict OpenSpec checks passed before archive.
- **Tests** The uncached Go suite, affected race checks, CLI and browser tests and four PostgreSQL major versions passed. See [verification](verify.md).

Planned local history from `4cd3bdc` to one commit to check monitoring templates offline and against a read-only fixture,
including the archive.

## 1. Wins

Reusing the ordinary query path kept version, database, role,
extension and output checks coherent. Executing each job inside a
read-only transaction on its selected session preserved the connection
budget and left the fixture unchanged.

## 2. Misses

- 🟡 A duplicate SQL alias can disappear when scanned into a map.
  The live check verifies that the original column count still matches
  the result, without changing how the running service interprets
  previously accepted inputs.
- 🔴 A late PostgreSQL error could be discarded after a decoder had
  already rejected a row. Preserve the terminal error before rollback.
  The real fixture and protocol tests cover the case.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| Design | Reuse ordinary restart and rollback procedures | Applying changes live would require coordinated session, schedule, identity and graph updates outside this validation scope. |
| 1.3 | Preserve terminal SQLSTATE on early fixture rejection | A failed result can carry stronger evidence when its cursor closes. |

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

A test with an account lacking write permission cannot prove that
the transaction itself blocked a write. The isolated check gave the
account one deliberate grant and verified the resulting SQLSTATE.

## 6. Candidates for future guidance

- [ ] 🟡 **Verify an offline check with a listening observer.**
  → **Promote to** project guidance for future tests.
  > **Why** Failing to connect to an unreachable address does not establish that no connection was attempted.
  > **How to apply** Use a temporary loopback listener and assert zero accepted connections for offline checks and failed preflight.
