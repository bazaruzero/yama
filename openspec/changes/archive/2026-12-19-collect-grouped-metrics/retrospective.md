# Retrospective for grouped metrics

Written on 2026-12-19 after [verification](verify.md) passed on `main`.

## 0. Evidence

- **Commit range** — `git log --oneline 2bc8531..HEAD` was empty at verification. The disposable copy contained one commit in `2bc8531..6df6dec`. The maintainer approved a single local commit after archival.
- **Reviewed diff** — 47 paths, 2,634 insertions and 336 deletions before adding the two closing reports and synchronizing the five specifications.
- **Progress** — 9 of 9 [tasks](tasks.md) and 14 of 14 [plan](plan.md) steps complete, with no deferred checks.
- **Active time** — about one hour from the first design artifact at 10:00 UTC to handoff at 10:58 UTC, excluding maintainer review and closeout.
- **Delegation** — nine initial assignments across a design check, three implementations, three task reviews, an integrated review and a final set of fixes. Follow-up reviews reused the original reviewers.
- **Dependencies** — none added. Post-merge defects cannot be assessed before the local commit.
- **Validation** — all 10 OpenSpec items passed before archival. Both builds, lint, Go tests, race checks and all 402 JavaScript and browser tests passed. The PostgreSQL 17.12 runs are recorded in [verification](verify.md).

The isolated evidence chain was `2bc8531` (stacked areas and group colors) → `6df6dec` (approved grouped metrics).

## 1. Wins

- `sandbox/sql/activity.sql` preserved all six formulas on identical inputs. The execution plan read activity once. With 1,950 lock acquisitions, all 880 comparisons across two agents agreed.
- `TestGroupStorage` forced a conflict after earlier records had been staged. `TestGroupStorageRetriesBadgerConflict` then proved that an automatic retry repeats change detection against fresh data.
- `TestGroupedSandbox` loads the UAT graph override explicitly. An accidental fallback to the larger dashboard would have passed the original subset check.

## 2. Misses

- 🟡 Two different LATIN1 keys collapsed into a single replacement character during JSON decoding. The adapter now checks raw JSONB first. `TestGroupRowsPreserveReplacementCharacter` protects a legitimate U+FFFD key.
- 🟡 A merged YAML mapping could reuse SQL as a group name and expose it in diagnostics. `TestGroupConfigParentNameAliases` covers both valid and invalid output lists.
- 📌 The new namespace check changed the existing duplicate-name message. `TestRunInvalidMetricsBeforeFileLogging` caught the regression. Restoring the top-level diagnostic preserved the command contract.

## 3. Plan deviations

| Plan task | Adjustment | Reason |
| --- | --- | --- |
| 1 | Check JSONB bytes before decoding and resolve query aliases before indexing anchored SQL. | The final review reproduced two cases where checking decoded values alone lost information. |
| 2 | Add a competing write to the permanent Badger tests. | A failed application snapshot and an engine retry exercise different paths. |
| 3 | Extend migration guidance to the API, chart links, dashboard upgrades and development guide. | The expanded names appear in URLs and operator examples as well as graph files. |

## 4. Skill and workflow compliance

| Skill | Use in this change |
| --- | --- |
| `superpowers:brainstorming` | [Compared](brainstorm.md) transaction snapshots, derived totals and one shared activity query. |
| `superpowers:writing-plans` | Defined three test-first packages in [plan.md](plan.md). |
| `superpowers:using-git-worktrees` | Inspected the existing checkouts. The repository requires the current `main` checkout. |
| `superpowers:subagent-driven-development` | Separate implementations and independent reviews for all three packages. |
| `superpowers:test-driven-development` | Observed failures before adding the group reader, publication path, examples and review corrections. |
| `superpowers:requesting-code-review` | Task and full reviews covered new and tracked files. All four final findings passed re-review. |
| `openspec-verify-change` | Checked the implementation, scenarios and design against the approved diff in [verify.md](verify.md). |
| `superpowers:verification-before-completion` | Rebuilt and repeated the checks before handoff and again after approval. |
| `superpowers:finishing-a-development-branch` | Scheduled after archive by the bridge. The approved outcome is one local commit on `main`. |

### Deliberately Skipped Skills

No required skill was omitted. The existing checkout rule in `AGENTS.md` takes precedence over creating a separate feature branch. The isolated commit procedure in `docs/development.md` supplied the evidence while preserving the single-commit workflow.

## 5. Surprises

- A wait changed inside a repeatable read transaction on the same connection. The two original queries produced a total of one and zero matching details. The shared query returned one for both.
- Preserving timestamps alone cannot make separate chart requests observe the same most recent poll. The [verification](verify.md) comparisons used matching source IDs and timestamps.

## 6. Promote candidates for future changes

- [ ] 🟡 **Test keys before decoding.** Lossy decoding can merge distinct categories.
  → **Promote to** project testing guidance.
  > **Why** — Two LATIN1 byte sequences became the same key in the PostgreSQL fixture.
  >
  > **How to apply** — When introducing a structured result type, test malformed wire bytes and a valid replacement character separately.

- [ ] 📌 **Verify the selected graph file.** Check the entire override when one dashboard contains a subset of another.
  → **Promote to** configuration review guidance.
  > **Why** — The three UAT panels also exist on the main dashboard.
  >
  > **How to apply** — Compare each resolved override with the graph file supplied for that agent.
