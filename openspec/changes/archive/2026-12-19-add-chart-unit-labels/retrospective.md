# Retrospective for add-chart-unit-labels

## 0. Evidence

The change took about half an hour of active work on 2026-12-19,
excluding the wait for maintainer review. All eight tasks and eleven
plan steps passed. Five agents handled seven assignments across
implementation, task reviews, the orientation fix and integrated review.

The working branch had no commits beyond `d93aa2c` at verification.
The isolated chain `d93aa2c → 988b40e` contained one temporary commit
with 687 insertions and 14 deletions across 25 files before the reports
and specification sync. The maintainer approved one local commit.

Both binaries built. The version policy, lint and Go tests passed.
All ten OpenSpec entries were valid. The 425 existing JavaScript and
browser checks passed. All four scenarios in `chart_units.cjs` passed
on the final build. No dependencies changed. No post-release observations
are available yet.

## 1. Wins

- The old loader rejected valid labels in `TestLoadGraphsUnit`. The
  revised tests cover omitted fields, invalid types and safe errors.
- The shared escaped template in `panelbody.tmpl` kept unit text intact
  across server renders and local redraws. The long label containing
  markup remained plain text.
- At widths of 375 and 1280 pixels the unlabeled dashboard and focused
  chart kept the same paths, ticks, plot coordinates and legends.

## 2. Misses

- 🟡 A multiline label initially took the entire 321-pixel content
  width on a narrow screen. Confining it to one line left 302 pixels
  for the chart. The full label remains available on hover.
- 🟡 Mixed text orientation turned some symbols upside down. A browser
  check reproduced the issue with a Celsius symbol. Task review led
  to a consistent sideways orientation and a mixed-script regression.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| 2.2 | Clone the escaped label template for local redraws. | Keep the visible label and full title consistent. |
| 2.3 | Remove the percent sign from the sandbox chart title and use `tx/sec` on Transaction Rate. | The maintainer requested both refinements during review. |

## 4. Skill and workflow compliance

| Skill or step | Result |
| --- | --- |
| brainstorming and writing-plans | ✓ Recorded decisions and the test plan in the OpenSpec change. |
| using-git-worktrees | ✓ Applied the repository rule to use the existing main checkout. |
| subagent-driven-development | ✓ Separate implementers and reviewers covered both tasks and the integrated change. |
| test-driven-development | ✓ Captured failing loader, asset and browser checks before the corresponding fixes. |
| requesting-code-review and receiving-code-review | ✓ Resolved the orientation finding and obtained independent approval. |
| verification-before-completion | ✓ Rechecked the version, Go suite, lint and final configuration after feedback. |
| OpenSpec verification | ✓ Completed the seven CLI checks and compared the isolated evidence with the working files. |
| finishing-a-development-branch | The maintainer chose one local commit after archive. |

### Deliberately Skipped Skills

None.

## 5. Surprises

The percentage and rate examples did not expose the default orientation
of all glyphs. The mixed-script case in `chart_units.cjs` now exercises
both a family filter and a narrow resize.

## 6. Promote candidates

- [ ] 🟡 **Test vertical captions with line breaks and mixed glyphs** → **Promote to project guidance** (`docs/development.md`, dashboard browser checks)
  > **Why** A long single line and a multiline label can consume different amounts of horizontal space.
  > **How to apply** When changing vertical chart text, compare the label width and remaining plot width at a narrow viewport and inspect a caption containing a unit symbol.
