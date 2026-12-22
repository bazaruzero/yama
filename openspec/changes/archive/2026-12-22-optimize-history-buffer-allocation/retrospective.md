# Retrospective for optimize-history-buffer-allocation

Written on 2026-12-22 after [verification](verify.md) passed on the
maintainer-approved B1 change.

## 0. Evidence

- The isolated evidence range was `6e7bc53..05ecd90`, one temporary
  commit with 408 insertions and two deletions across ten files.
  The chain was `6e7bc53` (storage compression) → `05ecd90` (B1 with
  version 0.17.1). The working checkout had no commits after the base
  before archival. Both reports and the synced specification belong to
  the same final local commit.
- All four [tasks](tasks.md) and seven [plan steps](plan.md) passed.
  About 0.7 hours elapsed between planning and final verification,
  including tests, review, measurements and operator feedback. Active
  coding time was not metered separately.
- Four agents handled implementation, task review, whole-change review
  and version review. The implementer and task reviewer revisited the
  threshold and buffer retention findings.
- No new dependencies were introduced. Post-integration defects cannot
  be assessed before the final commit.
- Pre-archive strict validation passed all ten items. The full Go suite
  and focused store race tests passed. Four new regression tests and
  eight benchmark cases exercise the shared reader.

## 1. Wins

- `TestHistoryBufferReuse` reproduced backing array growth on the
  baseline. At 900 self samples, the three-run median fell from
  525,749 to 278,709 B/op. At 128 mixed widths it fell from 321,123
  to 130,146 B/op.
- The two ten-panel runs in [verification section 7](verify.md#7-deferred-manual-checks-and-automated-coverage)
  reproduced the reduction across all three compression modes.
  Peak RSS dropped from 99.5–100.9 MiB to 71.1–74.4 MiB.

## 2. Misses

- 🟡 The initial five-row scan allocated 104,433 B/op against 18,416
  on the baseline. Delaying the first reservation restored 18,416 B/op.
  The final reader still spends extra bytes for scans ending at row
  nine (32,560 → 54,320 B/op) or row 33 (125,873 → 149,169 B/op).
- 🟡 The first staged implementation retained two mostly empty buffers
  when widths collapsed. `TestHistoryBufferWideThenNarrow` failed
  before the second reservation was restricted to a value that no longer
  fits the first buffer. Re-review found no blocking issues.

## 3. Plan deviations

| Task | Adjustment | Evidence |
| --- | --- | --- |
| 1.1 | Size in two steps and expand short-range and refill coverage. | The five-row measurements and skew regression above guided both changes. |
| 2.3 | Treat the measured memory overhead as a compatible fix. | The maintainer requested 0.17.1 during finalization. The original internal-only classification left VERSION untouched. The patch update was applied once and the checks were rerun. |

## 4. Skill and workflow compliance

| Skill | Applied |
| --- | --- |
| superpowers:brainstorming | Yes, [scope and alternatives](brainstorm.md) |
| superpowers:writing-plans | Yes, [implementation plan](plan.md) |
| superpowers:using-git-worktrees | Yes, existing main checkout per repository policy |
| superpowers:subagent-driven-development | Yes, separate implementation and independent reviews |
| superpowers:test-driven-development | Yes, regressions reproduced before fixes |
| superpowers:requesting-code-review | Yes, task, whole-change and version review |
| superpowers:verification-before-completion | Yes, fresh checks on the approved patch |
| superpowers:finishing-a-development-branch | Yes, maintainer chose the local main commit |

## 5. Surprises

The first matched run reduced allocation per refresh by about 50% and
average peak RSS by about 28%. The 128 KiB speculative reservation
bound applies to a stream. Whole-process RSS includes other allocations
and resident pages retained after collection.

## 6. Candidates for future changes

- [ ] 📌 Measure both sides of every buffer growth threshold → **Promote to** storage performance review guidance.
  > **Why** A singleton and a full page both missed the five-row cost.
  > **How to apply** Benchmark the last row before growth, the first row after growth, and a refill with changing widths.
