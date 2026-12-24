# Verification Report

**Change** `check-monitoring-templates`

**Verified at** 2026-12-24 15:00 UTC

**Verifier** Codex, using the Superpowers bridge with maintainer authorization for local completion.

## 1. Structural validation

- [x] `openspec validate --all --json` returned valid results for every item.
  Strict validation and the superpowers-bridge schema check passed.
- [x] With the proposal active, `make check-version` confirmed the minor
  change from 0.30.0 to 0.31.0.

## 2. Task completion

- [x] All 7 tasks and 4 plan steps are complete.
- [x] The build, lint, Go test and scoped race checks passed.
- [x] Independent implementation and whole-change reviews completed.
  The task review caught a lost server error after an early result
  rejection. Reproduced with four shapes, added protocol coverage and
  verified terminal SQLSTATE 22012 with all five shapes on PostgreSQL.
  The scoped and complete reviews covered the correction.

## 3. Delta spec sync state

Compared with the published specifications before archive.

| Capability | State | Scope |
| --- | --- | --- |
| agent-config | Needs sync | 1 added, 0 revised. Add two explicit check modes and graph path selection. |
| ui-config | Needs sync | 1 added, 0 revised. Match graph references to real declared agent outputs. |
| metric-collection | Needs sync | 1 added, 0 revised. Verify eligible queries once inside read-only transactions. |
| agent-logging | Needs sync | 1 added, 0 revised. Define safe one-shot check reports. |
| project-documentation | Needs sync | 1 added, 0 revised. Provide editing, testing and rollback instructions. |

## 4. Design and specification checks

- The previous version rejected both check flags. Verified nonzero
  exits for missing files, unknown and disabled outputs, multi parents,
  text in numeric positions, incompatible counters and gauges, reset,
  companion, denominator and conversion mismatches. Checked the standard
  configuration examples and the working PostgreSQL dashboard.
- The offline run succeeded with a nonexistent socket. A loopback
  listener accepted no connections during offline validation or a
  fixture request with an invalid graph. The fixture verified the
  matching PostgreSQL major and filtered role-ineligible work.
- Exercised a genuine permission denial, duplicate and incorrect aliases,
  type and cardinality errors, a missing prerequisite, a multi-statement
  input and timeout. The corrected fixture succeeded after the failures.
- All 512 Chrome tests passed. Checked CLI decoder line numbers and
  the distinction between alias and value errors on the built program.

Check output uses safe summaries and context. The fixture enabled
service file logging and inline SQL debugging. Neither log nor data
directories appeared, no configuration changed and the check returned
no credential, query text, result value or untrusted result alias.
The dashboard retains its server behavior and diagnostic policy.

No unresolved design drift blocks archival.

## 5. Implementation evidence

The [isolated commit procedure](../../../../docs/development.md#isolated-commit-evidence)
verified one commit and 7 checked tasks in a clean disposable local
clone. Its merge base with origin/main matched the starting revision.
The complete diff and contents of all 40 files including 16 additions
matched the reviewed checkout. The private template was excluded.
The clone was removed. The approved local commit includes the archive.

- Disposable range `4cd3bdc68851111138b5116c57ecdd27425a8fe8..150bd6768737898683e577db60f92c5fdbe0e34e`
- Reviewed tree `aab7b9ac6628917bcfc4f323cbce1258132feeb7`

## 6. Artifact locations

All design artifacts stayed in this change. No design files appeared under
`docs/superpowers/specs/`.

## 7. Deferred manual checks

No plan step was deferred. Tested temporary PostgreSQL 13.22, 15.14,
17.6 and 18.0 clusters. The role had a single connection and no
pg_monitor membership. The group requiring two extensions and the real
pg_stat_statements example passed. On 17.6 the account had UPDATE
permission on a temporary fixture table and the default transaction
mode allowed writes. The selected SQL confirmed read-only mode and
the attempted persistent update failed with SQLSTATE 25006. The test
row remained unchanged and the session closed. No production connection
or credential store was used. Tested all 42 example panels
and all 20 jobs in enabled copies, including role exclusions and the
PostgreSQL 14 threshold boundary. A temporary physical standby on 17.6
ran the replica job and skipped the primary job. After promotion the
same files selected the primary job and skipped the replica job.

## Overall decision

**PASS.** Proceed to the retrospective and archive.
