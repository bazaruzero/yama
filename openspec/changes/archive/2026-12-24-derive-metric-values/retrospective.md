# Retrospective for Source-bound derived values

Written on 2026-12-24 after verification passed in the main checkout.

## 0. Evidence

- **History** `6001603..HEAD` contained no preliminary commits.
  The disposable range `6001603..b99c958` contained one.
- **Reviewed diff** 50 files changed, 2392 insertions(+), 109 deletions(-) before verification and archive.
- **Completion** 7/7 tasks and 4/4 plan steps.
- **Active time** Approximately 41 minutes including reviews and checks.
- **Subagents** 8 distinct implementation, design and review assignments.
- **Dependencies** No new external dependency.
- **Post-merge defects** No post-merge observation period at archive time.
- **Validation** Strict OpenSpec checks passed before archive.
- **Tests** The uncached Go suite, web race checks, browser tests and PostgreSQL fixture passed. See [verification](verify.md).

Planned local history from `6001603` to one commit to derive aligned ratios and signed changes with display units,
including the archive.

## 1. Wins

A two-database fixture distinguishes the 10 percent ratio of totals
from the average of individual percentages. Using a real temporary
sort also exercised conversion after per-member counter pairing.

## 2. Misses

- 🟡 A scalar byte input works for short ranges, but the 128-page budget
  limits a five-second series to about four hours and 27 minutes. The
  temporary I/O example now uses member counters and bounded family reads.
- 🟡 The browser originally forced the old two-decimal rate format and
  omitted the derived display unit. The typed tooltip assertions now
  cover those fields after a range change.
- 🟡 Precision zero can expose a rounding inconsistency at a half unit.
  Decimal ties now follow the existing half-away-from-zero rule.
- 🟡 A precision-only rate still needs its time basis. Tests cover both
  a base-unit label and an existing per-second label.
- 🟡 A type change kept the error message but hid series names. The
  corrected mixed-family view keeps the legend without numeric summaries.
- 🟡 Even a correct formatter could receive a number just below a decimal
  tie from the order of percentage or time normalization. Tests now
  follow these examples from raw inputs through the final display.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| 2.1 | Use per-database temp byte counters in the working template | This keeps the existing large-family range handling and reset evidence. |
| 1.3 | Apply explicit precision as an override to the existing summary and rate defaults | The old requirements specified two decimal places without an exception. |

## 4. Skill and workflow compliance

| Skill | Use |
| --- | --- |
| superpowers:brainstorming | ✓ Considered alternatives in [brainstorm](brainstorm.md) and checked the design independently |
| superpowers:writing-plans | ✓ Wrote the implementation and acceptance [plan](plan.md) |
| superpowers:using-git-worktrees | ✓ Inspected workspaces and kept the main checkout under repository policy |
| superpowers:subagent-driven-development | ✓ Assigned implementation and review independently |
| superpowers:test-driven-development | ✓ Observed failing cases before changing behavior |
| superpowers:requesting-code-review | ✓ Checked the implementation task and whole change |
| superpowers:finishing-a-development-branch | ✓ Followed the approved local commit path with integrated checks |

## 5. Surprises

A gauge opening state is useful for a step reference. The same state at a synthetic timestamp would give an incorrect baseline for a signed change.

## 6. Candidates for future guidance

- [ ] 🟡 **Test the opening timestamp separately from its value.**
  → **Promote to** project guidance for future tests.
  > **Why** A carried-forward value can look valid while the measurement itself is too old.
  > **How to apply** Use an older point with the expected value but a timestamp just outside the allowed age. Check that the result stays unknown.
