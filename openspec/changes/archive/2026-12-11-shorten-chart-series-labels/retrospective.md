# Retrospective

**Change** `shorten-chart-series-labels`

**Date** 2026-12-11

## 0. Evidence

- The reviewed implementation against `20d855c` changed 19 files with 290 insertions and 84 deletions before spec synchronization and archive. The operator authorized one local commit after acceptance. Active time was not measured.
- Five of five tasks completed. One implementer and two reviewers participated. Both reviews approved the change without findings.
- The HTTP regression has 12 cases. All 64 Chrome cases passed in Apply. Eight focused Chrome cases passed at closeout on a fresh build matching the reviewed binary.
- Lint, the Go suite, and seven strict OpenSpec checks passed. The operator confirmed the short labels worked in their configuration. The release outcome was not measured.

## 1. Wins

The HTTP and browser regressions reproduced full names in grouped charts before implementation. Their passing versions establish that a short visible label, including after local zoom, can coexist with a full identity in an agent request or chart link. The common-parent check serves both layout and labeling.

## 2. Misses

The first interval browser test hit an adjacent interval after the subpixel hit region rounded in Chrome. The focused test now uses adjacent intervals with the same rate so a rounding boundary does not change the expected label or value.

## 3. Plan Deviations

The plan incorporated the existing named-stack assertions in `dense_column_opacity.cjs`. They exercise the same label rule for measured zeros and averaged intervals. The operator requested the existing `main` checkout, and the planning artifacts were moved there before implementation.

## 4. Skill and Workflow Compliance

| Skill or phase | Evidence |
| --- | --- |
| Brainstorming and writing plans | The approved mockup, behavior, and test steps are captured in the change artifacts. |
| Using Git worktrees | The initial worktree was removed after the operator chose the existing `main` checkout. |
| Subagent-driven development and code review | An implementer, a task reviewer, and a final reviewer worked against the same baseline. |
| Test-driven development | The grouped Go and Chrome assertions failed on the baseline and passed after implementation. |
| Verification and finishing a development branch | The approved diff and fresh binary matched at closeout. Checks passed in the selected checkout before the archive commit. |
| OpenSpec verification | `verify.md` records test evidence, spec synchronization, and operator acceptance. |

### Deliberately Skipped Skills

The isolated execution and branch merge steps were omitted after the operator explicitly requested `main`. Verification used the exact reviewed working diff, with the synchronized spec and archive prepared for one commit.

## 5. Surprises

The shared browser code localizes interval accessibility descriptions after rendering. Reading the label from the matching legend row keeps the localized description consistent without changing the zoom payload.

## 6. Promote Candidates

- [ ] Use equivalent neighboring readings in caption tests that hover over subpixel intervals.
  > **Promote to** future chart inspection test plans.
  > **Why** A pointer can round to the neighboring hit region at browser scale.
  > **How to apply** Match the expected value across neighboring intervals when the case tests caption text. Use separately spaced samples when testing the choice of interval.
