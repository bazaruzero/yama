# Retrospective for dynamic counter rates

Written on 2026-12-24 after verification passed in the existing `main` checkout.

## 0. Evidence

- **Commit range** `ba4c277..HEAD` had zero commits before archival. The
  isolated verification range `ba4c277..b22f6fb` had one. The maintainer
  authorized one local commit including the archive.
- **Reviewed diff** 1,871 insertions and 133 deletions across 35 files before
  verification, retrospective and specification sync.
- **Completion** 13 of 13 tasks and 15 of 15 plan steps.
- **Active time** Approximately 1.1 hours including verification, excluding
  the approval interval.
- **Subagents** 11 distinct assignments for design, implementation, reviews
  and corrections.
- **Dependencies** No new external dependency.
- **Post-merge defects** No post-merge observation period at archive time.
- **OpenSpec** All ten items passed strict pre-archive validation.
- **Tests** The Go suite and dashboard race tests passed. The browser and
  numerical suite passed 482 cases. The [verification report](verify.md)
  records the follow-up checks and PostgreSQL 17.6 results.

The local history starts at `ba4c277` (protect local PostgreSQL passwords
on Linux). The next planned entry contains the dynamic rate feature and
this archive. The disposable evidence commit stayed outside that history.

## 1. Wins

- The real reset exercise in [verification](verify.md) proved that a
  growing counter can cross a reset. The companion gauge protected the
  busy database while the peer continued reporting.
- `TestDynamicRateSplitFailures` exercised the server's bounded history
  reads. The browser cases in `dynamic_rate.cjs` verified that clipping
  a selection locally produces the same first valid pair as a fresh read.

## 2. Misses

- 🟡 `TestGroupedTemplates` found that the first example referenced metrics
  available only in the local template. The tracked examples now include
  a matching optional group. Both outputs passed an isolated database run.
- 🟡 Whole-change review found that smoothing could turn a reset into a
  2.15/s estimate. `TestDynamicRateDenseInteriorReset` and three browser
  regressions now cover adjacent means, mixed intervals and a visible peer.
- 📌 The initial baseline-only selection lacked a way to show hidden
  readings. The line and column tests now exercise **Show all series**.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| 4.1 | Added an optional group to `configs/metrics.yaml.example` and a regression in `grouped_examples_test.go` | The graph must be reproducible without local configuration. |
| 3.3 | Extended area metadata and local smoothing tests during final review | A peer can keep a frame occupied while another member has no valid pair. |

## 4. Skill and workflow compliance

| Skill | Use |
| --- | --- |
| superpowers:brainstorming | ✓ Compared decrease detection with the selected companion gauge option |
| superpowers:writing-plans | ✓ Planned three implementation tasks and acceptance checks |
| superpowers:using-git-worktrees | ✓ Inspected workspaces and retained the existing main checkout under repository policy |
| superpowers:subagent-driven-development | ✓ Assigned separate implementation and review work |
| superpowers:test-driven-development | ✓ Reproduced pairing, configuration, browser and smoothing failures before fixes |
| superpowers:requesting-code-review | ✓ Reviewed each task, the full change and the final correction |
| superpowers:finishing-a-development-branch | ✓ Rechecked the suite and followed the approved single local commit workflow |

## 5. Surprises

An absent key and a reset both yield a missing rate. Only the reset must
block the shared smoothing window. The original adjacent membership and
nullable rates already preserved enough information for a local redraw.
Dense charts also needed the contributing frame bounds and count to
isolate an interval containing a discontinuity.

## 6. Candidates for future guidance

- [ ] 🟡 **Check discontinuities with a continuing peer.** Repeat the same
  input through raw, reduced and smoothed displays.
  → **Promote to** project guidance on chart tests.
  > **Why** A completely empty frame can hide a per-member smoothing error.
  > **How to apply** For the next counter calculation, place a reset inside
  > a bucket and at a bucket edge, then compare a local zoom with a fresh read.
- [ ] 📌 **Run paired examples without local templates.** Exercise optional
  graph and metric definitions together.
  → **Promote to** project guidance on configuration examples.
  > **Why** The local dashboard supplied an output missing from the example.
  > **How to apply** Run `TestGroupedTemplates` when adding a graph that
  > consumes multiple outputs and confirm the default schedule stays intact.
