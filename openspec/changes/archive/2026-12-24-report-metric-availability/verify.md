# Verification Report

**Change** `report-metric-availability`

**Verified at** 2026-12-24 12:00 UTC

**Verifier** Codex, using the Superpowers bridge with maintainer authorization for local completion.

## 1. Structural validation

- [x] `openspec validate --all --json` returned valid results for every item.
  Strict validation and the superpowers-bridge schema check passed.
- [x] With the proposal active, `make check-version` confirmed the minor
  change from 0.24.0 to 0.25.0.

## 2. Task completion

- [x] All 7 tasks and 5 plan steps are complete.
- [x] The build, lint, Go test and scoped race checks passed.
- [x] Independent implementation and whole-change reviews completed.
  A scheduling blocker found in task review was reproduced and fixed.
  An independent recheck verified bounded writes and progress for other
  jobs. The full review covered the integrated change.

## 3. Delta spec sync state

Compared with the published specifications before archive.

| Capability | State | Scope |
| --- | --- | --- |
| agent-config | Needs sync | 1 added, 1 revised. Bind optional dynamic outputs to unique sibling text statuses. |
| metric-collection | Needs sync | 2 added, 3 revised. Validate states and record version, role and failure evidence. |
| metric-storage | Needs sync | 1 added, 0 revised. Retain observed statuses atomically in ordinary source history. |
| agent-logging | Needs sync | 1 added, 0 revised. Keep diagnostic metadata distinct from job accounting. |
| ui-config | Needs sync | 1 added, 0 revised. Accept a source-bound status reference on family graphs. |
| web-dashboard | Needs sync | 1 added, 0 revised. Display a dated, verified state without overwriting data. |
| project-documentation | Needs sync | 1 added, 0 revised. Explain optional outputs, query examples and upgrade steps. |

## 4. Design and specification checks

- Invalid bindings, disabled jobs, unknown and conflicting states, SQL
  NULL, JSON null and a corrupt required sibling were checked. A valid
  peer survives an explicitly unavailable optional family.
- Selection, marker ordering, cancellation and failed-poll tests cover
  the difference between suspension metadata and a measurement. A real
  SQLSTATE 42501 is distinct from a generic failure.
- The same source and cutoff apply to status and family history. An
  optional state does not replace the observed series or convert a
  missing member to zero.
- Fourteen Chrome cases passed across family identity, availability
  and sampled thresholds. The two tracked SQL examples ran under the
  restricted role with checksums both on and off.
- The scheduler now coalesces pending role markers and skips waiting
  groups while dispatching ready work. Ten repeated race runs covered
  rapid role changes, two parents with slow storage, withdrawal on
  SQLSTATE 55000 and a single worker. The full Go suite passed after
  the fix with additional race checks for configuration, PostgreSQL,
  collection, storage, dynamic snapshots and the dashboard.

The collector reports a separate bounded availability write incident
and a single recovery on a confirmed write. The original parent outcomes
and query diagnostic rules remain independent. The dashboard reuses the
verified scalar-read diagnostics. Both binaries were checked for private
inputs and untrusted text.

No unresolved design drift blocks archival.

## 5. Implementation evidence

The [isolated commit procedure](../../../../docs/development.md#isolated-commit-evidence)
verified one commit and 7 checked tasks in a clean disposable local
clone. Its merge base with origin/main matched the starting revision.
The complete diff and contents of all 53 files including 19 additions
matched the reviewed checkout. The private template was excluded.
The clone was removed. The approved local commit includes the archive.

- Disposable range `18691532fb67c48f56adb36088060c44b4b65e30..6d21110bac6e5ce31ecd0c618ee3d01db3109d75`
- Reviewed tree `c9f56b07a2d2fd5e641d47ef926204e3f41424e8`

## 6. Artifact locations

All design artifacts stayed in this change. No design files appeared under
`docs/superpowers/specs/`.

## 7. Deferred manual checks

No plan step was deferred. Two private PostgreSQL 17.6 fixtures tested checksums on and off
with the same unprivileged role. The empty disabled family and the
populated family of zeros had their respective timestamped statuses.
Withdrawing CONNECT from a test database kept the other sizes available.
Restoring it gave complete coverage. A version gap and a replica-only
query on the primary were distinguishable. Denied SELECT and a controlled
division error produced separate reasons with expected redacted SQLSTATE
42501 and 22012. Both jobs recovered. The earlier failure remained
retrievable through its original cutoff.

## Overall decision

**PASS.** Proceed to the retrospective and archive.
