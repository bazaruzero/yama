# Retrospective for store-metrics-on-change

Written on 2026-12-17 after maintainer approval and verification in the
existing `main` checkout.

## 0. Evidence

- `git log 2a679ac..HEAD` was empty in the working repository before
  archive. The [isolated verification](verify.md) covered one commit
  with 2,729 insertions and 97 deletions in 42 files.
- [All 12 tasks](tasks.md) and [25 plan steps](plan.md) passed.
  Estimated active time was about one hour, excluding review waits.
- The five implementation tasks used five implementers and five
  independent task reviewers. Two full reviews, two fix rounds and
  two scoped reviews brought the total to 16 subagent assignments.
- No new external dependencies. Post-merge defects cannot be assessed
  before the final local commit.
- Strict OpenSpec validation passed for all ten items before archive.
  The full Go suite and six race-tested packages passed. The historical
  read fixture checked 630 cutoffs and 300 ranges against an ordered
  reference.

Isolated verification history

```text
2a679ac fix(web): show progress for manual refresh and custom period loads
5b31681 feat: store metric changes and serve historical text values
```

## 1. Wins

- `TestLatestTextSurvivesReopenAndKeepsExactChanges` verifies that a
  restarted agent can compare with durable state without moving the
  timestamp of an unchanged reading.
- `TestChangesOnlyMulti` and
  `TestSnapshotIfChangedKeepsWholeTransitionsAcrossRestart` exercise the
  two comparison rules. A stable column keeps its time and an empty
  dynamic snapshot records a real transition.
- `TestTextHistoryMixedTypes` and the unchanged dashboard client
  confirmed that charts still receive only numbers. The isolated agent
  returned exactly two text records across the simulated upgrade.

## 2. Misses

- 🟡 The first latest endpoint ignored the selected period. The version
  fixture returned 16 for a period when the server still ran 15.
  Task 5 added inclusive historical lookups and stored text ranges.
- 📌 The first text encoder allocated the entire escaped string before
  rejecting an oversized response. With a 6 MiB input, cumulative
  allocations fell from about 242 MiB to 120 MiB after bounding each
  encoding step in `internal/api/text.go`. `TestTextHistoryEncodedLimit`
  checks the exact response boundary and UTF-8 handling.

## 3. Plan deviations

- During initial review, `TestLatestTieUsesLastSavedType` and
  `TestWriteIfChangedSkipsRepeatedNaN` exposed two equality cases.
  Storage now resolves timestamp ties by commit order and skips a
  repeated scalar NaN of the same type.
- Maintainer feedback expanded the original four tasks with historical
  reads in Task 5. The optional `to` cutoff and `type=text` request
  support a later table without changing the dashboard. The minor
  version target stayed at 0.6.0.

## 4. Skill and workflow compliance

| Superpowers skill | Used |
| --- | --- |
| brainstorming | ✓ Recorded the DBA's comparison rules and historical period example in `brainstorm.md`. |
| writing-plans | ✓ Split the change into five tasks with failing and passing checks. |
| using-git-worktrees | ✓ Checked existing worktrees and followed the repository policy to use `main`. |
| subagent-driven-development | ✓ Assigned implementation and independent review for each task. |
| test-driven-development | ✓ Reproduced failed storage, collection and HTTP assertions before implementing the fixes. |
| requesting-code-review | ✓ Reviewed the complete diff and rechecked both fix rounds. |
| receiving-code-review | ✓ Reproduced the oversized text case and checked the revised output. |
| verification-before-completion | ✓ Repeated the build, tests and bridge checks after approval. |
| finishing-a-development-branch | ✓ Used the approved single local commit workflow in `AGENTS.md`. |

### Deliberately Skipped Skills

None.

## 5. Surprises

`TestTextHistorySparseWindows` returns an empty range on both sides of
a version upgrade. `TestLatestAsOf` still resolves two different values.
A stored event and the state at the end of a period answer different
questions. The examples in `docs/api.md` now show both requests.

## 6. Promote candidates

- [ ] 📌 **Test sparse periods on both sides of a change.**
  → **Promote to** the dashboard table design when work on UI-09 begins.
  > **Why** Both periods can be empty even though the known values differ.
  >
  > **How to apply** Pin the source, choose a cutoff before and after a
  > change, and check both displayed values and original timestamps.
  > Include a period before the first reading to verify the unknown state.
