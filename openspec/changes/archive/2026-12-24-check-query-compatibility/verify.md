# Verification Report

**Change** `check-query-compatibility`

**Verified at** 2026-12-24 14:33 UTC

**Verifier** Codex, using the Superpowers bridge with maintainer authorization for local completion.

## 1. Structural validation

- [x] `openspec validate --all --json` returned valid results for every item.
  Strict validation and the superpowers-bridge schema check passed.
- [x] With the proposal active, `make check-version` confirmed the minor
  change from 0.29.0 to 0.30.0.

## 2. Task completion

- [x] All 7 tasks and 4 plan steps are complete.
- [x] The build, lint, Go test and scoped race checks passed.
- [x] Independent implementation and whole-change reviews completed.
  Reviewed the parent contract, exact-name query, shared connection
  and deadline, missing-feature status and diagnostic behavior.

## 3. Delta spec sync state

Compared with the published specifications before archive.

| Capability | State | Scope |
| --- | --- | --- |
| agent-config | Needs sync | 1 added, 2 revised. Declare shared prerequisites per parent. |
| metric-collection | Needs sync | 1 added, 1 revised. Guard each eligible poll on the correct database session. |
| agent-logging | Needs sync | 1 added, 0 revised. Retain safe per-job diagnostics for a missing requirement. |
| web-dashboard | Needs sync | 0 added, 1 revised. Show the confirmed missing extension state on bound panels. |
| project-documentation | Needs sync | 1 added, 0 revised. Explain file reuse, cost, privileges and recovery. |

## 4. Design and specification checks

- Tested strict lists and malformed, disabled and nested selectors.
  Version selection retains the same output and extension declarations.
- Verified the parameterized check, lease ownership, cancellation,
  terminal errors, group validation, cadence and the absence of routine
  checks on unguarded or excluded jobs.
- A previous dashboard showed no confirmed status for the new reason.
  Rebuilt the dashboard and checked the selected cutoff through zoom,
  Reset, refresh and standalone navigation in Chrome.

The agent uses the existing throttled parent incident with a fixed
cause for missing extensions. A denied catalog read preserves SQLSTATE
42501. The dashboard recognizes the new status with the existing
verified latest read. The live fixture found no SQL or sample values
in either binary's diagnostics.

No unresolved design drift blocks archival.

## 5. Implementation evidence

The [isolated commit procedure](../../../../docs/development.md#isolated-commit-evidence)
verified one commit and 7 checked tasks in a clean disposable local
clone. Its merge base with origin/main matched the starting revision.
The complete diff and contents of all 41 files including 16 additions
matched the reviewed checkout. The private template was excluded.
The clone was removed. The approved local commit includes the archive.

- Disposable range `beff731f84f3d19b997b90db2c1704ccbae5c202..f57a1ae35f006d9ae2409f2da754b2273439763e`
- Reviewed tree `2cf94ac5fed12e52ced66c2cb44aab8e743d0889`

## 6. Artifact locations

All design artifacts stayed in this change. No design files appeared under
`docs/superpowers/specs/`.

## 7. Deferred manual checks

No plan step was deferred. Built the matching pg_stat_statements module
from local PostgreSQL sources under each disposable installation.
Ran the working template and one versioned group requiring both plpgsql
and pg_stat_statements on PostgreSQL 13.22, 15.14, 17.6 and 18.0.
The role was unprivileged with one slot and no pg_monitor membership.
Each run selected the right major variant and database and retained
the declared fields. The checked-in statement inventory query returned
a count matching the sum of its frequency groups on all four versions. On 17.6 a second scenario covered an absent
extension, installation with a bad SQL alias, corrected alias, measured
zero, catalog denial, removal and reinstallation. The peer file ran at
two cadences. Both panel views distinguished earlier failures and the
current successful poll.

## Overall decision

**PASS.** Proceed to the retrospective and archive.
