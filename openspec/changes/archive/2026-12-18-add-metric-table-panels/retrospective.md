# Retrospective for add-metric-table-panels

Written on 2026-12-18 after maintainer approval and verification in the
existing `main` checkout.

## 0. Evidence

- `git log 6979d6e..HEAD` was empty before archive. The
  [verification copy](verify.md) had one commit with 4,919 insertions and
  169 deletions in 49 files, including 10 test files.
- [All 18 tasks](tasks.md) and [29 plan steps](plan.md) were complete.
  Active work took roughly two hours, excluding review waits.
- The eight implementation tasks used eight implementers and eight
  independent task reviews. Including follow-up and integration reviews,
  the execution record covers at least 21 assignments.
- No new external dependencies. Post-merge defects cannot be assessed
  before the approved local commit.
- Strict validation passed for the change and nine specifications. The
  full Go suite, six packages under the race detector and 327 browser
  checks passed. The isolated agent served 180 mixed readings in eight
  pages.

The disposable checkout had the following history.

```text
6979d6e feat: store metric changes and serve historical text values
e83c899 Verify approved metric tables in a disposable checkout
```

## 1. Wins

- `TestMetricHistorySparseWindows` covers the previous cycle's suggested
  check. An operator can see the role known at a cutoff even when the
  selected window contains no new readings.
- `TestScalarHistoryResumeAfterBothKinds` checks a page boundary at a
  shared timestamp. The timestamp and kind in the cursor let the reader
  resume without dropping either observation.
- `metric_table.cjs` checks that rolling refresh can advance the visible
  table while an operator pages through the original interval. It also
  rejects stale results after the drawer closes or the source changes.

## 2. Misses

- 🟡 The first layout shortened the PostgreSQL version despite available
  width. Task 5 added measurements of all three cells and a full version
  string in both views.
- 📌 Matching a chart's height left 148 px unused beneath two rows at a
  window width of 1500 px. Task 8 reduced that panel from 345 to 197 px.
- 📌 The zoom fixture hit its HTTP timeout during concurrent browser
  and race tests. Running the same test twice alone and then running all
  six packages separately from Chrome passed without changing the code.

## 3. Plan deviations

| Plan task | Adjustment and reason |
| --- | --- |
| 3 | Preserve exact line endings through HTML parsing. `TestTableEscapedLineEndings` reproduced the loss of carriage returns. |
| 5 | Enforce 27%, 50% and 23% widths after the maintainer's version example exposed premature clipping. |
| 6–7 | Add Boolean `category: false` and put Server State above all sandbox sections. The string `no` remains available as a category. |
| 8 | Size short panels to their content. Measuring the header in `table.js` keeps the first row readable below wrapped controls. |

## 4. Skill and workflow compliance

| Superpowers skill | Use in this change |
| --- | --- |
| brainstorming | ✓ Compared three layouts and documented the selected cutoff and history behavior in `brainstorm.md`. |
| writing-plans | ✓ Split the implementation and feedback into eight tasks in `plan.md`. |
| using-git-worktrees | ✓ Checked existing worktrees and applied the repository rule to work on `main`. |
| subagent-driven-development | ✓ Assigned each implementation task and its independent review. |
| test-driven-development | ✓ Observed failing storage, API, configuration and browser checks before implementing the corresponding behavior. |
| requesting-code-review | ✓ Reviewed the complete change and each follow-up adjustment. |
| verification-before-completion | ✓ Repeated the project checks after approval and compared all 49 reviewed files. |
| finishing-a-development-branch | ✓ Applied the maintainer's choice of one local commit in the existing checkout. |

### Deliberately Skipped Skills

None. The OpenSpec CLI supplied the seven verification checks under
the repository's documented procedure.

## 5. Surprises

At 320 × 520 px, wrapped controls left only 39 px for the standalone
table, including its headings. The browser tests now check that the
first row fits. The panel uses the measured header height and lets CSS
size the rows as values wrap or expand.

## 6. Promote candidates

- [ ] 📌 **Measure visible cell boundaries when reviewing a table.**
  → **Promote to** the dashboard browser checks in `docs/development.md`.
  > **Why** A full-width panel still clipped a normal server version
  > and left unused space under two rows.
  >
  > **How to apply** Check the last row against the panel padding and
  > measure a representative long value at desktop and phone widths.
  > Repeat with a tall heading and enough rows to force scrolling.
