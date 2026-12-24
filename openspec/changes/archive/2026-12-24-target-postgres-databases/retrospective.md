# Retrospective for Per-job database selection

Written on 2026-12-24 after verification passed in the main checkout.

## 0. Evidence

- **History** `5289ba1..HEAD` contained no preliminary commits.
  The disposable range `5289ba1..2f24243` contained one.
- **Reviewed diff** 41 files changed, 1952 insertions(+), 163 deletions(-) before verification and archive.
- **Completion** 7/7 tasks and 4/4 plan steps.
- **Active time** Approximately 46 minutes including reviews and checks.
- **Subagents** 9 distinct implementation, design and review assignments.
- **Dependencies** No new external dependency.
- **Post-merge defects** No post-merge observation period at archive time.
- **Validation** Strict OpenSpec checks passed before archive.
- **Tests** The uncached Go suite, selected race tests, PostgreSQL and full browser suite passed. See [verification](verify.md).

Planned local history from `5289ba1` to one commit to select a database per PostgreSQL query within the connection cap,
including the archive.

## 1. Wins

The pool can match the required database at acquisition and retire a
different idle session within its existing budget. The segment reader
already covers predecessor state, sealed history and active data.

## 2. Misses

- 🟡 A check for the first counter baseline relied on a short startup
  phase. A longer fault test collected several snapshots before workload
  simulation started. Checking the earliest point fixed the fixture.
- 🟡 A test run started while the optional SQL examples were in their
  red phase. The complete run was repeated with both jobs present.
- 🔴 Invalid nested selectors and anchored YAML keys could be echoed
  in startup errors. Verified the actual command with malformed input.
- 🟡 A database removal during setup needs a parent incident, even if
  shared session settings normally fail fast. Added a protocol test.
- 🔴 An alias label such as name could be mistaken for the resolved
  key. The final fixtures exercise both name selection and descent
  into a private value.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| Design | Version the catalog only on first alternate assignment | A prior writer could erase unfamiliar ownership metadata. |
| 1.4 | Check rollback with the old binary | The older binary must refuse targeted directories even if its own YAML contains no targets. |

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

A session can fail after it has returned column metadata. The same
failure classification is needed on row completion, login and lease checks.

## 6. Candidates for future guidance

- [ ] 🟡 **Test target loss while a real query is active.**
  → **Promote to** project guidance for future tests.
  > **Why** A refusal at login does not exercise a failure during row consumption.
  > **How to apply** Use a temporary cluster, wait for a sleeping statement and terminate just that session. Confirm that peers advance and the interrupted group records no measurements.
