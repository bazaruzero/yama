# Retrospective for select-metrics-by-server-role

Written on 2026-12-23 in the main checkout after [verification](verify.md) passed.

## 0. Evidence

- The isolated evidence chain was `bf50b6d` (0.17.1) → `4bc6f05`
  (reviewed 0.18.0 implementation). That single temporary commit changed
  57 files with 4,182 insertions and 225 deletions. Of those, 12 Go test
  files accounted for 1,884 insertions and five deletions.
- `git log --oneline bf50b6d..HEAD` was empty in the working checkout.
  The single local commit will include both reports and the five
  synchronized specifications. Post-integration defects cannot yet be assessed.
- All 20 [tasks](tasks.md) and 27 [plan steps](plan.md) passed. Work spanned
  December 22–23 with an overnight pause. Roughly two hours of active work
  is an estimate from the implementation and test sessions.
- The execution log records 18 distinct subagent assignments across
  implementation, review and corrections. No module or dependency changes.
- Pre-archive validation passed all ten items. The full Go suite passed.
  [Verification section 7](verify.md#7-deferred-manual-checks-and-automated-coverage)
  covers two PostgreSQL releases, two pool limits, the race detector and
  dashboard checks.

## 1. Wins

- `TestRoleCheckSessionHandoff` forces a waiting worker to acquire the
  session immediately on release. The failing case exposed SQL sent under
  the previous decision. Publishing the check result before release fixed
  both promotion and check failure.
- `TestVersionAllExcludedDetectsRestart` and the PostgreSQL 15 to 17
  endpoint switch established that a running agent can restart collection
  even when no job was compatible before reconnecting.
- `TestGroupedTemplates` and `TestGroupedSandbox` cover the three panels
  across both configurations. The Chrome checks also verified the displayed
  LSN, 0/1 samples, missing data and the calculated rate in ms/s.

## 2. Misses

- 🟡 Early validation protected job names but missed aliases in result
  fields. `TestSelectorSQLAliasesStayPrivate` now exercises names, columns,
  group outputs and cross-job aliases. All 22 CLI error cases passed.
- 🟡 Self Monitoring initially reported two workers for a single compatible
  job with a connection limit of two. `TestVersionWorkerLimitAcrossUpgrades`
  covers the updated count. The live history check also confirmed zero
  workers when all jobs were excluded.
- 📌 A test deadline at 15 seconds coincided with a second poll, failing
  five times in 100 runs. Ending the test at 14 seconds kept the 10-second
  restart assertion and passed 250 race-enabled repetitions.
- 📌 The first example update omitted the matching dashboard panels.
  The new checks in `grouped_examples_test.go` failed on all three
  missing mappings before the graph files were updated.

## 3. Plan deviations

| Tasks | Change | Reason |
| --- | --- | --- |
| 3.1–3.4 | Added working `pg_version` selection to the role change. | The maintainer wanted to deploy one working file across versions and roles. |
| 4.3 | Enabled `zstd-1` in the two agent examples. | Compression belongs in agent storage settings. The existing default stays Snappy. |
| 4.4 and 5.3 | Added the WAL and Checkpoints examples and rendered them during review. | The maintainer requested panels for the new SQL examples. The UAT override kept its separate panel selection. |

## 4. Skill and workflow compliance

| Skill | Use in this cycle |
| --- | --- |
| superpowers:brainstorming | ✓ Recorded the local connection model and parent selectors in [brainstorm.md](brainstorm.md). |
| superpowers:writing-plans | ✓ Split the work into five implementation tasks and final checks. |
| superpowers:using-git-worktrees | ✓ Reused the main checkout per `AGENTS.md` and left the other checkout untouched. |
| superpowers:subagent-driven-development | ✓ Assigned separate implementation and review tasks. |
| superpowers:test-driven-development | ✓ Observed failures for missing selectors, dispatch ordering, telemetry and panel coverage before fixes. |
| superpowers:requesting-code-review | ✓ Reviewed the individual tasks, full change, corrections and panel feedback. |
| superpowers:receiving-code-review | ✓ Reproduced the missing mappings in both graph files. |
| superpowers:systematic-debugging | ✓ Isolated the overlapping test timer with a deadline-only experiment. |
| superpowers:verification-before-completion | ✓ Repeated project checks and compared the complete approved snapshot byte for byte. |
| superpowers:finishing-a-development-branch | ✓ Confirmed the passing suite, existing main checkout and explicit decision to commit locally. |

### Deliberately Skipped Skills

None. The bridge's seven manual checks supplied the verification procedure.

## 5. Surprises

A successful role read on one connection did not guarantee safe reuse
by a worker already waiting for it. The session marker was visible before
the scheduler's decision. The ordering in `internal/collect/role.go` now
keeps the session until publication and releases it before log output.

## 6. Candidates for future guidance

- [ ] 🟡 **Test the instant a pooled session becomes reusable.** → **Promote to** project guidance for scheduler changes.
  > **Why** — The handoff test exposed an outdated decision between a successful probe and dispatch.
  > **How to apply** — When a session check gates later SQL, let a waiting worker run immediately on release after both success and failure.
- [ ] 📌 **Check each new example metric against its intended panel.** → **Promote to** project guidance for dashboard examples.
  > **Why** — Validating references in existing panels missed three absent panels.
  > **How to apply** — Check both the opt-in and active configurations for expected metrics, formats and units.
