# Retrospective for stacked areas and dynamic colors

Written on 2026-12-19 after [verification](verify.md) passed on `main`.

## 0. Evidence

- **Commit range** — `git log --oneline 1aa4618..HEAD` was empty in the
  main checkout at verification. The isolated range `1aa4618..2642762`
  contained one temporary commit. The maintainer requested one local
  commit after archival.
- **Reviewed scope** — 58 files with 6,107 additions and 452 deletions
  before the two reports and synchronization of the main specifications.
- **Completion** — 29 of 29 [tasks](tasks.md) across ten [plan](plan.md)
  tasks. No manual check was deferred.
- **Time** — approximately 3.25 hours across the three implementation
  and review periods, estimated from the first task brief through the
  last fix report for each period. This excludes waits for maintainer
  feedback and the final approval checks.
- **Delegation** — at least 29 assignments across ten implementations,
  ten independent task reviews, three integrated reviews, three final
  fixes and three reviews of those fixes. This excludes follow-up turns.
- **Dependencies and defects** — no new dependencies. Post-merge defects
  cannot be measured before the final local commit.
- **Validation** — all ten OpenSpec items passed before archival. Both
  programs built. The Go suites, all four web packages under the race
  detector and 402 Node, Chromium and SVG checks passed.

Evidence chain in the disposable copy

```text
1aa4618  Synchronize dashboard zoom and clarify agent status
2642762  Verify approved stacked area changes in isolation
```

## 1. Wins

- A paired fixture showed whether individual event layers still added
  up to the wait totals. After the common window change, all 360 time
  positions agreed at two plot widths. The 192 quiet positions stayed
  at zero. The tests in `area_smoothing.cjs` also compare irregular
  inputs against an independent calculation.
- `TestGroupedWaitShades` and `dynamic_history.cjs` check that legend
  selection, plot order and colors survive changing membership. The
  grouped browser test hides a key whose group position differs from
  its alphabetical position and repeats the check after a server fetch.

## 2. Misses

- 🟡 Independent smoothing gave intermittent keys different averaging
  windows. A sparse fixture reached 15.25 while the same counts grouped
  by type peaked at 11.64. Decision D7 in [design.md](design.md)
  introduced a shared denominator for panels that opt in.
- 🟡 The initial divider disappeared between very light fills.
  `TestGroupedWaitNeighborsAndDividers` and the inherited white and blue
  case in `dynamic_history.cjs` now check both neutral strokes.
- 📌 `TestChartScriptOrder` still referenced revision 4 after the divider
  fix moved `stacked.js` to revision 5. Checking both that test and
  `TestZoomAssetDelivery` caught the inconsistent expectation.
- 📌 The 86,400-sample zoom test exceeded its HTTP deadline during a
  parallel race run. Both isolated runs and the serial package run
  passed without a timeout change, as recorded in [verification](verify.md).

## 3. Plan deviations

| Scope | Reason and outcome |
| --- | --- |
| Plan tasks 5–7 | The maintainer found the five-second data too spiky at a 30-minute scale. The browser now selects a centered window from the measured plot width. |
| Plan tasks 8–10 | Sparse Wait Events still differed from Wait Event Types. The maintainer selected a common window, inherited group order, contrasting shades and explicit missing readings. |
| Final review | The maintainer retained the existing low-contrast dividers. The approved scope keeps the contact rule in D4 and D6. |

## 4. Skill and workflow compliance

| Skill | Use in this cycle |
| --- | --- |
| `superpowers:brainstorming` | The [decisions](brainstorm.md) record the selected shapes, weights, colors and missing readings. |
| `superpowers:writing-plans` | The [plan](plan.md) separates configuration, geometry, projection and inspection. |
| `superpowers:using-git-worktrees` | Reviewed worktrees and followed the repository policy to stay in the existing main checkout. |
| `superpowers:subagent-driven-development` | Separate implementers and reviewers covered all ten tasks. |
| `superpowers:test-driven-development` | Failing configuration, geometry and browser checks preceded their respective changes. |
| `superpowers:requesting-code-review` | Independent task and integrated reviews identified the issues in section 2 and checked their fixes. |
| `superpowers:verification-before-completion` | Rebuilt the approved state and reran the Go, browser and OpenSpec checks. |
| `superpowers:finishing-a-development-branch` | The bridge places this step after this report and archival. The maintainer chose one local commit on main. |

### Deliberately Skipped Skills

None. The numbered OpenSpec verification procedure used a local disposable
copy for commit evidence under the repository's single-commit policy.

## 5. Surprises

A visible estimate can exist where no measurement was reported. Reapplying
the filter could turn that estimate into a measurement. The reprojection
test in `area_smoothing.cjs` checks that the filter discards previous
estimates and preserves real zeros. The browser also restores all original
targets when an expanded window would exceed the 48,000-value limit.

## 6. Promote candidates for future changes

- [ ] 🟡 **Compare the top of a stack with the same observations grouped independently.**
  → **Promote to** the dashboard testing guidance in `docs/development.md`.

  > **Why** — Individual layers can look plausible while the total is inflated.
  >
  > **How to apply** — When changing aggregation or smoothing, include sparse
  > members, measured zeros and empty frames at two or more widths.

- [ ] 📌 **Check all consumers of a changed asset revision.**
  → **Promote to** the dashboard asset review checklist.

  > **Why** — Delivery and page ordering have separate assertions.
  >
  > **How to apply** — When changing an embedded script URL, run both
  > `TestChartScriptOrder` and `TestZoomAssetDelivery` on the final template.
