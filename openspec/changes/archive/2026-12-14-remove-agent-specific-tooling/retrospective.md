# Retrospective

**Change** `remove-agent-specific-tooling` on 2026-12-14

## 0. Evidence

- The maintainer approved a single local commit on `main`. At verification,
  the commit above `00710fd` added 341 lines and removed 3,610 across 48
  files. The verification report and retrospective join that commit at archive.
- All seven [tasks](tasks.md) and nine [plan steps](plan.md) were complete.
  The work took about 0.6 active hours, excluding the review pause.
  Three workers, three task reviewers and one final reviewer participated.
- Strict validation passed for the six product specifications and the
  active change. The [verification report](verify.md) records the CLI
  rehearsal, lint and twelve passing Go packages with uncached tests.
- There are no new dependencies. No regressions surfaced during the
  transfer to `main`. Post-release outcomes are unknown.

## 1. Wins

Regenerating all twelve original command and skill files confirmed that
the checkout carried no unique modifications to them. The rehearsal also
exercised a normal product delta, which this documentation change could
not exercise on its own.

## 2. Misses

- 📌 The first archive edit removed the verifier's role from seven reports.
  Review restored neutral attribution and preserved maintainer acceptance.
- 📌 The first setup check counted the CLI's target marker as an extra
  workflow. The repeated check counted skill files and verified the marker
  separately.

## 3. Plan deviations

After reviewing the isolated checkout, the maintainer requested direct
integration on `main`. All 48 paths matched the accepted files or deletions
before the local commit. The product scope stayed unchanged.

## 4. Skill and workflow compliance

| Skill | Evidence |
| --- | --- |
| Brainstorming and writing plans | [Approaches](brainstorm.md) and [implementation steps](plan.md) captured the agreed scope. |
| Using Git worktrees | Review took place in isolation. Integration and the final checks ran on `main`. |
| Subagent-driven development | Three tasks covered contributor setup, historical records and workflow testing. |
| Test-driven development | The initial scan caught 42 affected files. The same check passed after cleanup. |
| Requesting code review | Two focused follow-up reviews confirmed the corrections. The final review had no blocking findings. |
| Verification before completion and finishing a development branch | The maintainer approved local integration after apply. The [verification report](verify.md) records the evidence checks. |

### Deliberately Skipped Skills

None. The change used the documentation-only metadata supported by
OpenSpec. No product requirements needed synchronization.

## 5. Surprises

The six default workflows omit the verification skill. Adding verification
in an isolated user profile generated all seven skills without changing
shared project settings.

## 6. Promote candidates

- [ ] 📌 Rehearse new contributor setup after bridge upgrades. → **Promote to** project guidance.
  > **Why** The schema can validate even when a local workflow is missing.
  > **How to apply** Use a disposable profile and check both skill generation and task tracking on a sample change.
