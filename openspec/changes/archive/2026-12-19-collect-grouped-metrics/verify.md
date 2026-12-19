# Verification report for grouped metrics

Codex checked `collect-grouped-metrics` on 2026-12-19 at 11:17 UTC after
the maintainer approved the implementation. The checkout remained on `main`.

| Dimension | Result |
| --- | --- |
| Completeness | All 9 tasks and 14 plan steps complete. The six delta requirements cover 32 scenarios. |
| Correctness | All six requirements have implementation and test evidence. |
| Coherence | All five design decisions match the implementation. No open review findings. |

## 1. Structural validation

- [x] `openspec validate --all --json` reported `valid: true` for the change and all nine specifications. All 85 notices were informational.
- [x] `openspec schema validate superpowers-bridge` passed. Strict validation passed all 10 items.
- [x] `make check-version` passed after approval while the proposal was active. Both programs use `0.11.0`, a minor increase from `0.10.0`.

## 2. Task completion

- [x] [Tasks](tasks.md) completed 9 of 9. OpenSpec reported `all_done`.
- [x] The [plan](plan.md) has 14 checked steps and no incomplete or deferred steps.
- [x] Independent reviews covered each of the three work packages and the complete diff. The final reviewer confirmed both corrections and both additional regression tests.

## 3. Delta spec sync state

| Capability | Before archive | Expected result |
| --- | --- | --- |
| [Agent configuration](specs/agent-config/spec.md) | Needs sync | Replace the metrics file contract while retaining its 18 scenarios. Add group output declarations. 14 to 15 requirements. |
| [Agent logging](specs/agent-logging/spec.md) | Needs sync | Add group diagnostics. 11 to 12 requirements. |
| [Metric collection](specs/metric-collection/spec.md) | Needs sync | Add one result for a group. 12 to 13 requirements. |
| [Metric storage](specs/metric-storage/spec.md) | Needs sync | Add atomic grouped observations. 9 to 10 requirements. |
| [Project documentation](specs/project-documentation/spec.md) | Needs sync | Add grouped collection examples. 14 to 15 requirements. |

The replacement matches a single existing requirement. All five additions have new names in their respective capabilities.

## 4. Design and specification checks

| Decision and contract | Implementation and evidence |
| --- | --- |
| 1. Metrics configuration file and group declarations | `internal/config/config.go:316` and `internal/config/group.go:20` validate the parent, outputs and shared namespace. The loader suites cover ordinary queries, disabled entries, file resolution, timing and filtering. `TestGroupConfigNameCollisions` and `TestGroupConfigParentNameAliases` cover both declaration orders and YAML merges. |
| 2. One result for a group | `internal/postgres/group.go:44` checks raw JSONB encoding before decoding. `TestGroupRows` and its negative cases cover reordered aliases, row count, types, limits, empty objects and cursor errors. `internal/collect/group.go:24` and `TestGroupCollection` cover one deadline, a common UTC time, overlap, timeout and recovery. |
| 3. Atomic grouped observations | `internal/store/group.go:31` shares the existing point and snapshot writers within one transaction. `TestGroupStorage` checks late rollback, cancellation, source separation and filtering after restart. `TestGroupStorageRetriesBadgerConflict` forces a competing commit and a fresh comparison on retry. |
| 4. Group diagnostics | `TestGroupCollectionLogging` checks parent attribution, SQLSTATE, redaction, suppression, recovery and one statistics entry across text and JSON at every level. Dashboard diagnostics remain unchanged. |
| 5. Grouped collection examples | `grouped_examples_test.go:16` loads both sets of graphs and compares the UAT override with its file. `TestGroupedTemplates` and `TestGroupInAgentTemplate` exercise both optional snippets. `docs/metrics.md` maps each old name and explains how to preserve historical access. |

With PostgreSQL 17.12, the original queries returned one lock in the
total and none in the details after a release inside a repeatable read
transaction. The grouped query returned one in each. Its execution plan
showed one call to `pg_stat_get_activity`. All six calculations matched
the previous SQL on identical inputs with a lock, mixed states and no
other sessions.

The final stress run used three competing sessions, 1,950 advisory lock
acquisitions and two agents with connection limits of one and two.
All 880 comparisons of ten fixed categories against the event breakdown
agreed across 88 observations. This checks stored readings. A poll can
miss brief activity and separate charts can aggregate readings differently.

## 5. Implementation evidence

- [x] The isolated evidence procedure in `docs/development.md` used the starting commit `2bc8531cc4d8526266a33ab132214f58a56fc9bc` as the merge base with the copy's `origin/main`.
- [x] The bridge prechecks returned one isolated commit and nine completed tasks. The copy's working tree and index were clean.

The disposable range `2bc8531..6df6dec` contained 47 changed paths,
2,634 insertions and 336 deletions. The approved content and isolated
commit had the same tree `96644e3de0f53495eca82879dcb0b8175b76a0de`.
The complete binary diffs matched, as did the bytes of 45 files and
both deletions. The copy was removed. The working repository keeps
verification, retrospective and archive in the single approved commit.
No push is part of this change.

After approval, `make build`, `make lint` and `make test` passed.
Race tests passed for the affected packages and the dashboard. A web
timeout on the initial parallel run cleared in isolation, on a serial
run and on the standard rerun. All 402 JavaScript and browser tests
passed across 18 files. No dependencies, HTTP routes or storage formats
changed.

## 6. Design artifact routing

- [x] No Markdown files were found in `docs/superpowers/specs/`.
  The [brainstorm](brainstorm.md) and [design](design.md) are in this change.

## 7. Manual checks and coverage

No manual checks were deferred. The isolated agent and dashboard runs
exercised both template examples and all 12 configured panels across
the two dashboards. Exceeding 256 categories, timing out and dividing
by zero each produced a single incident with no partial write.
Independent jobs continued and the next successful poll reported recovery.
Four starts against one store preserved old histories through grouping,
renaming and rollback. Malformed LATIN1 keys rejected the entire result.
Valid UTF-8 keys, including U+FFFD, remained distinct.

## Overall Decision

- [x] ✅ PASS

No critical issues, warnings or outstanding suggestions. Proceed to the
retrospective and archival.
