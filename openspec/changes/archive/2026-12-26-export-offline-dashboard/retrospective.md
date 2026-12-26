# Retrospective for offline dashboard export

Written on 2026-12-26 after [verification](verify.md) passed in the
existing `main` checkout.

## 0. Evidence

- **History** The working checkout had zero preliminary commits above
  `1976d41`. The disposable verification range `1976d41..99e9d6f` held
  one commit with 4,713 additions and 206 deletions across 59 files.
- **Completion** All 15 [tasks](tasks.md) and 26 [plan steps](plan.md)
  passed, including two rounds of maintainer feedback.
- **Time and review** About 2.5 hours of active work, excluding review
  intervals. Thirteen distinct subagents handled six implementation
  assignments, six task reviews and the full review with follow-ups.
- **Dependencies** No new external dependencies. The Makefile builds the
  browser module and includes the matching Go runtime and notices.
- **Validation** The bridge schema and all ten active OpenSpec items
  passed. No post-merge observation period was available at archive time.
- **Coverage** The checks in [section 5 of verification](verify.md)
  include 104 passing browser tests on the final feature build and 21
  passing offline checks after the last test change. A synthetic download
  of 4,830,076 bytes contained six charts and three tables.

Planned local history runs from `1976d41` to one feature commit containing
the implementation, user guides, synced specifications and archive.

## 1. Wins

- Reusing the Go renderer paid off in the dense fixture. All 36 comparisons
  across nine panels and four windows agreed with the live results.
  `TestReportChartDenseHiddenAndEmpty` protects the original chart detail.
- `TestReportTableLaterPageFailure` and `TestReportExportStopsOnFailure`
  exercise capture failures before the server offers a download.
- `offline_report.cjs` stops both fixture services before reopening the
  file in an offline browser. The test checks network requests, history
  paging, nested selections and Reset in the same workflow.

## 2. Misses

- 🟡 Opening the saved groups initially rendered nine panels twice.
  The category handling in `assets/app.js` now skips redundant draws.
  The browser test counts renderer calls after opening and after zoom.
- 🟡 An old OS host pin could block export after discovery confirmed
  disabled or unsupported OS metrics. `assets/export.js` and the two
  shared-pin tests cover both states.
- 📌 The first summary assertion identified Reset by the start alone.
  The end-only edits in `offline_report.cjs` now check both exact bounds.

## 3. Plan deviations

| Plan task | Adjustment | Reason |
| --- | --- | --- |
| 3 | Bound response writes as well as collection in `handleReport` | A context deadline cannot interrupt a blocked socket write |
| 5 | Replace the text action with a download arrow and group the three report times below the header | The maintainer wanted less header clutter |
| 6 | Put export first, display the verified database and name the file for the agent and selected times | The maintainer needed to identify reports before and after opening them |

## 4. Skill and workflow compliance

| Skill | Use |
| --- | --- |
| superpowers:brainstorming | ✓ Agreed on data scope, editor and offline interactions |
| superpowers:writing-plans | ✓ Six tasks with tests, interfaces and handoff checks |
| superpowers:using-git-worktrees | ✓ Inspected worktrees and followed the repository rule to stay on main |
| superpowers:subagent-driven-development | ✓ Separate implementers and reviewers |
| superpowers:test-driven-development | ✓ Reproduced missing behavior before implementing each revision |
| superpowers:requesting-code-review | ✓ Task, whole-change and focused follow-up reviews |
| superpowers:finishing-a-development-branch | ✓ Rechecked tests and followed the approved local commit workflow |

### Deliberately Skipped Skills

None. The repository's [isolated evidence procedure](../../../../docs/development.md#isolated-commit-evidence)
kept the review and final commit in the agreed order.

## 5. Surprises

- In the New York clock change test, both bounds display as 01:30.
  Resolving the timezone for each instant gives `0130EDT-0130EST`.
- The browser saves a blob. Changing only the HTTP attachment header
  would leave the browser's suggested filename unchanged. The Moscow
  download test compares both names and preserves the original timestamps.

## 6. Candidates for future guidance

- [ ] 📌 **Exercise the file as a recipient would.** Keep a real download
  and reopen test for changes to portable reports. → **Promote to** project guidance
  > **Why** A response test alone misses the suggested filename, offline
  > runtime and browser interaction failures.
  >
  > **How to apply** When changing export or replay, save the actual file,
  > stop the fixtures and verify the selected range with network access disabled.
