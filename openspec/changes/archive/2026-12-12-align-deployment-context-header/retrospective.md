# Retrospective

**Change** `align-deployment-context-header`

**Date** 2026-12-12

## 0. Evidence

- The accepted implementation was based on `dd67205` and added 35 lines and removed 5 across five tracked files before spec synchronization. The operator approved a single commit for the implementation and archive on `main`.
- All five tasks completed. One implementer and two independent reviewers participated. Active time across the operator review was untracked.
- The baseline failed the three focused browser assertions and the Go stylesheet revision assertion. The final Apply run passed 73 browser tests. Closeout passed `make lint test`, 15 source-history browser tests and strict OpenSpec validation.
- The change uses the existing dependencies and configuration.

## 1. Wins

The browser regression derives the expected center from the card rectangles. The 1826 × 671 preview put the divider at x = 913 and kept the source position, header height and chart geometry equal to the baseline.

## 2. Misses

The initial browser run exceeded the timeout in the existing unavailable pinned-source test. The subsequent source-history and combined runs passed, including at closeout.

## 3. Plan Deviations

The final preview used temporary loopback listeners on ports 8080 and 8081 so the service addresses matched the approved example. The initial comparison used dynamic ports.

## 4. Skill and Workflow Compliance

| Skill or phase | Evidence |
| --- | --- |
| Brainstorming and writing plans | The approved layout and regression checks are recorded in the change artifacts. |
| Using Git worktrees | The operator selected the existing `main` checkout for this change. |
| Subagent-driven development and code review | The implementation received a task review, a final review and a focused review of the final preview. |
| Test-driven development | The focused Go and browser checks failed on the baseline and passed after implementation. |
| Verification and finishing a development branch | The reviewed working diff went through operator acceptance and closeout checks in `main`. |

### Deliberately Skipped Skills

The request to use `main` directly superseded worktree creation. Carry forward the operator's checkout choice and use the reviewed working diff until the single commit is authorized.

## 5. Surprises

At 901 × 720 the long source hostname wrapped across three lines in the standalone header. The plot and complete legend still fit within the viewport.

## 6. Promote Candidates

- [ ] Measure shared header alignment from rendered panel edges and exercise both sides of the chart breakpoint.
  > **Promote to** future dashboard layout test plans.
  > **Why** The rendered gap remains the acceptance target when CSS dimensions round at odd viewport widths.
  > **How to apply** Check the divider against the midpoint of the actual card edges at multiple widths, then resize into the one-column layout.
