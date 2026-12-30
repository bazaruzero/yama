# Retrospective for scale-offline-report-export

Written on 2026-12-30 after verification passed. The work stayed in the
existing `main` checkout through review and approval.

## 0. Evidence

- The [verification report](verify.md) covers one isolated evidence commit
  in `7536c979a12c065935edb7258675b0a7c63f02cb..134e876505902aa469295d723eae73988535a0a6`.
  The working branch remained at the base throughout verification.
- The reviewed change added 5,686 lines and removed 590 across 70 files.
  These figures exclude finalization documents and synchronized specs.
- All 9 tasks and 14 plan steps passed. Estimated active time was 1.5 hours.
- Nine distinct agents assisted with design, implementation, review and
  corrections. This count excludes repeat assignments to the same agent.
- No external dependencies were added. Post-merge bugs were not yet observable.
- Strict OpenSpec validation passed for all 10 items before archive.
- The Go suite, race checks and 580 browser checks passed. The offline
  suite accounted for 57 of the browser checks.

```text
7536c97 v1.0.7: add physical replication category metrics and charts
134e876 Verify approved offline report export changes in isolation
```

## 1. Wins

- The 24-hour cases in `offline_report.cjs` reproduced HTTP 413 on the
  base and checked every timestamp and value after the fix. A 31-day
  loopback run verified 178,560 readings with peaks on three separate days.
- The family workload in the implementation checks returned a 19,792,591-byte
  HTML file from 1,105,920 observations. The Windows process reached a
  71,962,624-byte peak working set in that run. Both interrupted preparation
  and interrupted delivery released the temporary files.
- The full review caught a possible false source incident.
  `TestReportSourceDeadlineDiagnostics` now exercises both deadline orders.

## 2. Misses

- 🟡 The first numeric request could still force the agent to buffer a
  whole month. `TestWalkReportBoundsPlainSeriesBeforeRequest` caught this.
  The dashboard now limits each plain numeric request to eight hours
  before sending it. Memory for an individual call still depends on density.
- 🟡 A compressed transfer could pass a closing-tag check without a
  verifiable decoded size. The new proxy cases in `offline_report.cjs`
  cover missing and malformed sizes as well as a successful retry.
- 📌 A race run alongside Chromium hit the live zoom fixture's timeout.
  Three isolated repeats and the complete race suite passed with the
  original timeout.

## 3. Plan deviations

| Task | Adjustment | Reason |
|---|---|---|
| 1.3 | Apply the configured size independently to one chart's provisional compressed inputs. | Filtering can remove most of a chart after capture. The attachment limit alone cannot bound temporary writes. |
| 2.2 | Send `Yama-Report-Bytes` and validate the decoded size and closing tag. | Proxy compression can replace the HTTP content length. |
| 3.2 | Set both export defaults explicitly in `sandbox/configs/webui.yaml`. | The maintainer requested visible, active settings at approval. |

## 4. Skill / workflow compliance

| Skill | Used | Evidence |
|---|---|---|
| superpowers:brainstorming | ✓ | `brainstorm.md` and the approved lossless approach |
| superpowers:writing-plans | ✓ | `plan.md` |
| superpowers:using-git-worktrees | ✓ | Checked the existing worktree and applied the repository's main-branch rule. |
| superpowers:subagent-driven-development | ✓ | Three implementation tasks with independent reviews |
| superpowers:test-driven-development | ✓ | Failing baseline downloads and focused regression tests before fixes |
| superpowers:requesting-code-review | ✓ | Task reviews, full review and scoped rechecks |
| superpowers:finishing-a-development-branch | ✓ | Full suite and local integration path selected by the maintainer |

### Deliberately Skipped Skills

## 5. Surprises

The precision setting on Blocking Sessions selects the typed history
route. As recorded in `brainstorm.md`, 3,200 zero readings succeeded
and 3,201 failed. Even very compressible data could hit that page limit
before reaching the independent JSON limit.

## 6. Promote candidates for future changes

No prior archived retrospective was present in this checkout.

- [ ] 🟡 **Check the first upstream request when testing memory bounds.** → **Promote to project guidance** in `docs/development.md`.
  > **Why** — The agent buffers numeric responses before the dashboard can inspect them.
  > **How to apply** — Record the first request and every retry in a long-range fixture. Check inclusive joins and the exact count of returned observations.
- [ ] 📌 **Exercise transformed responses in download tests.** → **Promote to project guidance** in the dashboard browser checks.
  > **Why** — A proxy can change the transfer length while preserving decoded HTML.
  > **How to apply** — Test valid and incomplete compressed transfers and confirm a retry can save the original bytes.
