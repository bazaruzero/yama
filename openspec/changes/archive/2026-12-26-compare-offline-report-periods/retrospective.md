# Retrospective for offline period comparison

Written on 2026-12-26 after [verification](verify.md) passed.

## 0. Evidence

| Measure | Result |
| --- | --- |
| Working checkout | `main` at `795c16c`. The range from the base to HEAD contained zero early commits, as requested. |
| Isolated evidence | `795c16c..b478194` contained one temporary commit matching all reviewed paths. |
| Reviewed diff | 44 files, 3,294 additions and 270 deletions before verification, retrospective and archive. Of these, 36 files were outside OpenSpec. |
| Completion | 23/23 [tasks](tasks.md), 27/27 [plan steps](plan.md), no deferred checks |
| Active time | Approximately four hours of implementation and review, excluding the wait for approval |
| Delegation | Eight implementation assignments, eight independent task reviews, one full review and two focused re-reviews |
| New external dependencies | None |
| Post-merge bugs | None observed at write time. No release or remote integration took place. |
| Archive readiness | All ten OpenSpec items passed strict validation. Both capability deltas needed synchronization. |
| Test evidence | Go suite, web race checks, 62 browser checks on the approved build and four additional offline acceptance checks passed. |

The local history starts at `795c16c feat: export interactive offline dashboard reports`. One approved commit will include this change and its archive.

## 1. Wins

- Keeping the two histories independent let the same report handle disjoint runs, overlapping windows and separate table cutoffs. The capture and replay cases in `report_compare_test.go` exercise these boundaries.
- The real download made alignment easy to check. In the Wait Event Types example, +35 minutes gave 28 sessions in A and 16 in B. The grid showed a difference of +12 and retained measured zeros.
- A browser check for a date wrapping only in B exposed a vertical offset at 320 pixels. Sharing the heading row and moving inline containment inside it restored alignment in the narrow layout.

## 2. Misses

- 🟡 The first version of the paired details changed panel height on hover. A resize callback then cancelled the drag that cleared those details. The paired navigation check in `offline_report.cjs` reproduced this. The final layout keeps the statistics control in place and the drag check uses plot dimensions.
- 🟡 Concurrent Chrome and Go runs triggered timeouts under load. Running the suites separately gave a clean final result without weakening assertions or raising timeouts.
- 📌 The initial comparison repeated point values below a grid that already showed them. Task 8 removed the duplicate text and its formatting after maintainer review.

## 3. Plan deviations

| Plan section | Change | Reason |
| --- | --- | --- |
| 5 | Set the shared version once during apply and rechecked it before archive. | The repository requires the approved target to remain stable throughout review. |
| 6 | Changed vertically arranged plots to equal-width columns. | The maintainer preferred A on the left and B on the right after testing the file. |
| 7 and 8 | Adopted the live dashed crosshair on both axes and retained only the A/B grid for point readings. | The maintainer wanted consistent inspection and a simpler legend. |

## 4. Skill and workflow compliance

| Superpowers skill | Use |
| --- | --- |
| brainstorming | ✓ Recorded the mockup choices and interval rules in [brainstorm.md](brainstorm.md). |
| writing-plans | ✓ Tracked eight sections in the change plan. |
| using-git-worktrees | ✓ Checked the existing worktrees and used the main checkout required by the repository. |
| subagent-driven-development | ✓ Separated implementation and review for each task. |
| test-driven-development | ✓ Reproduced failures before implementation, including the reviewed layout and legend changes. |
| requesting-code-review | ✓ Checked individual changes, integration and corrections. |
| verification-before-completion | ✓ Compared the complete approved tree to isolated evidence and reran the project checks. |
| finishing-a-development-branch | ✓ Applied the maintainer's local commit choice to the existing checkout. |

The repository's [isolated evidence procedure](../../../../docs/development.md#isolated-commit-evidence) allowed the bridge to check a clean commit while preserving the requested single commit in the working repository.

## 5. Surprises

The two plots can have the same duration and width but different label heights. A midnight crossing in just one period was enough to move a plot. The paired 13-digit counter test now combines the date boundary with a long reading.

## 6. Promote candidates

- [ ] 🟡 **Exercise drag immediately after hover when a chart legend changes.** Promote to the dashboard browser checks in the development guide if this interaction recurs.
  > A layout change outside the plot can cancel pointer capture. Test the complete hover, drag and reset sequence in both directions on a narrow viewport.
