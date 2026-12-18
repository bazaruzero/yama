# Retrospective for adopt-yama-default-ports

Written on 2026-12-18 after verification passed and the maintainer
confirmed the new ports worked. The change used the existing main checkout.

## 0. Evidence

- **Commit range** — `7ec84e9..HEAD` contained zero commits in the working
  repository at verification. The isolated check in [verify.md](verify.md)
  used one temporary commit, `7ec84e9..53be393`.
- **Reviewed diff** — 29 files, 613 insertions and 93 deletions before
  the reports and specification sync. All 29 file digests matched.
- **Completion** — 7/7 tasks in [tasks.md](tasks.md) and 9/9 steps in
  [plan.md](plan.md).
- **Active time** — approximately 0.6 hours excluding maintainer review.
- **Subagent dispatches** — seven assignments across six agents, including
  a follow-up to address two review comments and a separate recheck.
- **New external dependencies** — none.
- **Post-merge bugs** — no merge took place. The maintainer reported no
  problems during testing.
- **OpenSpec** — all ten items passed strict validation before archive.
  The bridge schema passed validation.
- **Test coverage** — the uncached Go suite passed, four web packages
  passed with the race detector and 327 browser checks passed in 16 suites.
  Both agents appeared UP. Each program exited with status 1 on a busy port.

Commit chain at verification

```text
7ec84e9 main → 53be393 isolated verification only (discarded)
```

The approved local commit will include the reports, synchronized
specifications and archive together with the reviewed implementation.

## 1. Wins

- `TestLoadAgentAPIListen` and `TestLoadSystemLegacyRegistry` distinguish
  omitted settings from explicit overrides. The latter let an operator
  pin the old ports during a rolling upgrade.
- `TestDashboardExamples` checks both ends of each connection against a
  fixed port for each agent ID. Swapping the sandbox agents would fail
  the test even with two healthy listeners on the same host.
- The loopback checks in [verify.md](verify.md) exercised both real
  programs without running the shared sandbox launcher.

## 2. Misses

- 📌 The first PostgreSQL fixture expected an empty ping query. Accepting
  the driver's `-- ping` in the fixture allowed both agents to start.
- 📌 A combined assertion in `TestDashboardExamples` printed the instance
  even for a filename or rotation mismatch. Review led to separate
  diagnostics for each setting.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| 2.3 | Corrected the launcher warning in `docs/development.md` while updating the port list. | `sandbox/run.sh` runs `pkill yama` without a working-directory filter. The script itself stayed unchanged. |
| 2.3 | Added a note about retaining older dashboard logs in `docs/logging.md`. | An unnamed dashboard uses the listener port in its file identity. |

## 4. Skill / workflow compliance

| Skill | Used | Evidence |
| --- | --- | --- |
| superpowers:brainstorming | ✓ | [Port selection](brainstorm.md) |
| superpowers:writing-plans | ✓ | [Two implementation tasks](plan.md) |
| superpowers:using-git-worktrees | ✓ | Checked the worktrees and retained main as directed by `AGENTS.md`. |
| superpowers:subagent-driven-development | ✓ | Separate implementations and reviews for both tasks. |
| superpowers:test-driven-development | ✓ | New loader and example assertions failed on the previous ports before the changes. |
| superpowers:requesting-code-review | ✓ | Both tasks and the full diff passed review. The two minor findings were resolved and rechecked. |
| superpowers:finishing-a-development-branch | ✓ | Verified the approved checkout for a single local commit on main. |

### Deliberately Skipped Skills

None. Verification followed the numbered OpenSpec CLI instructions
using the isolated evidence procedure in `docs/development.md`.

## 5. Surprises

The port also affects log discovery and retention. With a blank
`ui.name`, the move to 19269 changes the instance, filename and startup
marker. Archive maintenance for the new identity leaves the previous
identity's files alone. `TestDashboardLogging` covers both port choices.

## 6. Promote candidates → long-term learning

- [ ] 📌 **Check file identities when changing listener defaults.** → **Promote to** project guidance in `AGENTS.md`
  > **Why**: A service can be reachable while log collectors still follow the previous marker.
  > **How to apply**: When a listener changes, check automatic and explicit names, marker paths and retention in the migration guide.
