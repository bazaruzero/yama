# PostgreSQL connection recovery retrospective

Written on 2026-12-16 after [verification](verify.md) passed with the
sandbox warning. Work stayed in the existing `main` checkout.

## 0. Evidence

- Before archival, `git log --oneline e398f91..HEAD` was empty on
  `main`. The isolated evidence chain was `e398f91` → `7f65543`.
  The approved snapshot covered 37 files with 3,431 insertions and
  143 deletions. The single final commit also includes both reports,
  the archived artifacts and the synchronized specifications.
- All 17 [tasks](tasks.md) and 21 [plan steps](plan.md) were complete.
  About 2.6 hours elapsed between opening the change and verification,
  including operator review. Active hours were not tracked separately.
- Six implementation assignments each received independent review.
  The integrated review led to one corrective assignment and a scoped
  recheck. Both operator revisions received integrated review. The
  total dispatch count including follow-ups was not recorded.
- No new dependencies. `go.mod` and `go.sum` were unchanged. There
  was no post-commit observation period at writing time.
- All 10 OpenSpec items passed before archival. The four dedicated
  `reconnect_test.go` and `connection_test.go` files add 34 top-level
  tests. The full Go suite passed with the race detector in Debian.

## 1. Wins

- The [brainstorm](brainstorm.md) called for measuring actual login
  attempts. PostgreSQL 17.12 recorded one denial after six sessions
  were terminated following a credential change. The HBA case also
  stopped before a plaintext fallback.
- `TestLateLoginDenialAfterJobTimeout` and `TestReconnectShutdown`
  exercised decisions that outlive the caller or coincide with a log
  failure. A confirmed denial kept its exit status.
- In the minute-long process check, six retry starts agreed with
  `repeats=6` and `failed_attempts=7`. A separate rotation check
  preserved all four retries across two files.

## 2. Misses

- 🟡 A restart between ten-second cycles originally produced just one
  reported outage across two disruptions. The built-in acquisition ping
  silently replaced a stale session. Both outages and recoveries were
  visible after the correction in `internal/postgres/postgres.go`.
- 🟡 Early reminders carried a relative delay that was already partly
  spent. The operator log review led to the absolute schedule in task 5.
  `TestReconnectDeadlineIncludesLoggingTime` also exposed extra waiting
  after a slow write.
- 📌 The approved sandbox launcher and the development guide differ
  on process scope. Before using the launcher on a shared host, check
  which processes its name match can reach. A future sandbox change
  should reconcile the guide and launcher together.

## 3. Plan deviations

| Task | Change | Reason |
| --- | --- | --- |
| 2 | Preserve cancellation on established sessions and disable implicit acquisition pings. | The driver reuses its dial function for cancellation and can replace a failed idle connection internally. |
| 3 | Include the shared version command test and per-job interruption diagnostics. | The agent now exits 78 on configuration failure. The dashboard keeps status 1. A single source event still needs safe DEBUG detail for each interrupted job. |
| 4 | Add a dedicated operator guide with a six-session example. | The maintainer requested detailed behavior for each setting and scenario. |
| 5 and 6 | Add cumulative totals, absolute times and one INFO event per retry. | Operator testing showed that minute summaries alone made the actual pauses hard to verify. |
| Final scope | Include both maintainer edits under `sandbox/`. | The maintainer requested the configuration and launcher in the same commit and declined additional guide changes. |

## 4. Skill and workflow compliance

| Skill | Applied |
| --- | --- |
| superpowers:brainstorming | ✓ Recorded operator constraints and alternatives in this change. |
| superpowers:writing-plans | ✓ Developed the six tasks in [plan.md](plan.md). |
| superpowers:using-git-worktrees | ✓ Inspected existing worktrees and followed the explicit main checkout policy. |
| superpowers:subagent-driven-development | ✓ Assigned focused work and separate reviews. |
| superpowers:test-driven-development | ✓ Captured failing tests before production fixes, including both logging revisions. |
| superpowers:requesting-code-review | ✓ Checked each task, the integrated change and corrections. |
| superpowers:receiving-code-review | ✓ Checked the operator's observations against incident state and real process logs. |
| superpowers:verification-before-completion | ✓ Repeated the build, version, test and race checks on the approved files. |
| superpowers:finishing-a-development-branch | ✓ Followed the explicit choice of a single local commit on main and the project's isolated evidence procedure. |

### Deliberately Skipped Skills

No required bridge skill was skipped. The optional
`openspec-verify-change` integration was unavailable. The seven checks
from the CLI are recorded in [verify.md](verify.md).

## 5. Surprises

- A slow connection counted toward the driver's idle ping threshold.
  `TestSlowStartupVerifiesOnce` originally observed two logins and
  two pings during a single startup.
- Time between retry starts includes the previous connection attempt.
  The independent socket fixture added 120 ms of response latency.
  The agent measured about 301 ms for a planned 300 ms wait, keeping
  that latency out of the pause.

## 6. Promote candidates

- [ ] 🟡 Exercise recovery on both active and idle connections. → **Promote to** project guidance.
  > **Why** Frequent queries missed an implicit login on idle acquisition.
  > **How to apply** Repeat the restart test between ordinary collection cycles and count actual connection starts and recoveries.
- [ ] 🟡 Check reported retry timing against an independent clock. → **Promote to** project guidance.
  > **Why** A scheduled delay alone gives an incomplete picture of elapsed time.
  > **How to apply** Delay a fixture response, measure the interval from failure to the next connection and compare it with the log across rotation.
