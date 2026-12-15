# Retrospective for configure-agent-logging

Written on 2026-12-15 after [verification](verify.md) passed.

## 0. Evidence

- The main checkout stayed at `d32bed1` through approval. The range
  `d32bed1..HEAD` contained zero commits before archival. The isolated
  evidence chain was `d32bed1` → one disposable commit with 77 paths,
  7,402 insertions and 305 deletions. The final local commit also
  includes both closing reports, the archive and the synced specs.
- [Tasks](tasks.md) finished 23 of 23 and the [plan](plan.md) finished
  43 of 43 steps. About five hours elapsed between the first task
  brief and verification, including review pauses. Active time was
  not measured separately.
- Eleven implementation assignments had independent task reviews.
  Additional reviews covered the full change and corrections. The
  exact count of follow-up dispatches was not tracked.
- No new modules were added. `go.mod` moved `golang.org/x/sys` v0.41.0
  to direct use. Both executables matched the 21 documented module versions.
- The pre-archive OpenSpec check passed all nine items. The uncached Go
  suite passed, as did race checks for eight packages. No post-merge
  observation period had elapsed.

## 1. Wins

- The two sandbox agents used the same log settings. Both reached
  `ready` with separate files. In a separate contention trial, one
  of five processes sharing an identity acquired the log. See
  `TestLogOwnership` and [verification](verify.md).
- `internal/logname/name_test.go` exercises exact matches and numeric
  selection in isolation. The executable then selected sequence 11
  after finding compressed sequences 2 and 10.
- The Bash example in `docs/logging.md` located the right record for
  each running sandbox fixture. The original launcher stayed intact
  throughout the filename change.

## 2. Misses

- 🟡 The first input checks missed aliases of absent SQL files. A
  case-insensitive volume and a newly created directory followed by
  `..` exposed separate failures. `TestRunProtectsSQLInputs` and
  `TestRunDoesNotCreateMissingSQLAsDirectory` cover the corrections.
- 🟡 A Windows reader could let gzip publication succeed while denying
  deletion of the source. Subsequent maintenance failed against the
  existing gzip. `TestArchivesRetryAfterSourceRemovalFailure` now
  exercises interruption and a Windows reader, including a successful retry.
- 📌 Initial assertions expected raw paths in quoted errors.
  `internal/config/logging_test.go` and `internal/logging/lock_test.go`
  now check the quoted form on both operating systems.

## 3. Plan deviations

| Tasks | Change | Reason |
| --- | --- | --- |
| 6–7 | Added nonblocking ownership and input checks before opening logs | Review reproduced two writers and showed that an incomplete metric inventory could expose a query file to writes. |
| 8 | Kept support files hidden and included the supplied sandbox launcher and settings | The maintainer wanted routine listings to show agent logs and archives. |
| 9–11 | Replaced the development-only fixed path with filenames generated at open time | The maintainer chose one shared log section for several agents. The guard now survives date, sequence and mask changes. |

## 4. Skill and workflow compliance

| Practice | Use in this cycle |
| --- | --- |
| superpowers:brainstorming | ✓ Recorded operator decisions in [brainstorm.md](brainstorm.md). |
| superpowers:writing-plans | ✓ Kept one plan and extended it after feedback. |
| superpowers:using-git-worktrees | ✓ Checked the worktree and baseline. The repository policy in `AGENTS.md` selects the existing main checkout. |
| superpowers:subagent-driven-development | ✓ Separate implementers and independent reviews covered the eleven plan tasks. |
| superpowers:test-driven-development | ✓ Failing tests preceded implementation and the final corrections. |
| superpowers:requesting-code-review | ✓ Scoped reviews and whole-change review identified the issues in section 2. |
| superpowers:verification-before-completion | ✓ Repeated build, test, race and version checks after approval. |
| superpowers:finishing-a-development-branch | ✓ The maintainer chose a single local commit on main. The isolated procedure in `docs/development.md` supplied the bridge evidence. |

### Deliberately Skipped Skills

None. The bridge's seven manual checks supplied the verification report
because the optional OpenSpec verification integration was unavailable.

## 5. Surprises

`internal/logging/output.go` needs to compare missing names on the
actual filesystem. A Linux binary running on a Windows mount encountered
case-insensitive paths. The operating system alone did not predict the
lookup behavior. The final executable rejected the alias before creation.

## 6. Promote candidates

- [ ] 🟡 Include cross-platform failure recovery in file lifecycle tests. → **Promote to** project guidance.
  > **Why** The Windows reader trial failed only after publishing a complete gzip.
  > **How to apply** When changing publication or cleanup, hold a reader open, release it, rerun maintenance and verify the surviving bytes.
- [ ] 🟡 Exercise output and input collisions before creating directories. → **Promote to** project guidance.
  > **Why** Two missing paths can become aliases during directory creation.
  > **How to apply** Test the real destination volume with a missing input, alternate case, parent traversal and symbolic links.
