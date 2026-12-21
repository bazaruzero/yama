# Retrospective for add-linux-os-metrics

Written on 2026-12-21 after [verification](verify.md) passed.
The maintainer approved the revised implementation on the existing
`main` checkout.

## 0. Evidence

- The isolated range `4c7580c..afcfb7c` contained one snapshot of the
  reviewed implementation. `git log 4c7580c..HEAD` in the working
  checkout was empty before archival. The maintainer requested a single
  local commit with the entire cycle.
- The snapshot changed 105 files with 9,148 insertions and 256 deletions
  before the two reports and main spec updates. See verification section 5.
- [Tasks](tasks.md) completed 24 of 24 items. The [plan](plan.md)
  completed 42 steps in seven groups. No manual check was deferred.
- About three hours elapsed between the first change artifact and
  verification, including test and review waits. Active hours were
  not tracked separately.
- At least 24 subagent assignments covered seven implementations, separate
  specification and quality checks for each, two whole-change reviews and
  an integrated correction. This count excludes repeat reviews.
- No new external dependencies. The module files stayed unchanged.
  Post-merge defects cannot be assessed before integration.
- Strict OpenSpec validation passed 10 of 10 items before archive.
  Verification sections 2 and 7 record the Go, race, Linux, Windows and
  browser checks. No statement coverage percentage was collected.

The local evidence chain was `4c7580c` (global housekeeping) to
`afcfb7c` (Linux host metrics). The disposable checkout was removed
after verification.

## 1. Wins

- `TestOSHostReturnsDuringRead` covers a host switch and return during
  one request. The generation in `internal/monitor/os_metrics.go` lets
  the API reject that reply even when the final name matches.
- `TestOSCPUTotalFromStoredModes` and the previous-frame check in
  verification section 4 confirm that deriving Total at read time kept
  historical CPU points usable without changing the stored frame.
- The 90-second trials in the plan recorded store growth of 0, 20 and
  108 KiB with collection off, at 5s and at 1s respectively. They show
  why interval choice matters for this fixture. Production retention
  also depends on device counts, SQL activity and segment cleanup.

## 2. Misses

- 🟡 The first browser run after changing network directions still used an
  older embedded dashboard. Three revised cases failed. Rebuilding the
  binary and rerunning the suite produced 468 passes. Rebuild before
  testing changes to `internal/web/server/assets` or templates.
- 🟡 A host-only transition could affect valid SQL panel freshness. The
  integration review also found ambiguous labels for memory and swap.
  The fixes in `internal/web/server` were checked with the 66-case
  browser run and a mixed-series tooltip check.
- 📌 More boundary fixtures would make the client limits easier to audit.
  Extend `TestOSReadLimits` with explicit oversized chunked responses
  and sample and value counts just past the limits in design D6.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| 3 | Extended the worker and API checks to cover an identity returning during a read and a timeout during refresh. | Comparing the first and last host alone missed an intermediate change. Refresh also needed to preserve unrelated baselines. |
| 5 | Displayed IN and OUT as nonnegative lines in every network chart. | The maintainer revised the direction convention during implementation. The sampled magnitudes already supported it. |
| 7 | Placed OS after ungrouped tables and moved the template's Connectivity chart into Activity. | The default group would otherwise appear first. The existing dashboard ordering rules stayed intact. |
| 7 | Changed CPU Utilization to ordinary lines and added a derived Total. | The maintainer wanted an independently visible aggregate. Summing all seven stored shares keeps the aggregate stable during selection. |

## 4. Skill and workflow compliance

| Skill | Use in this change |
| --- | --- |
| superpowers:brainstorming | ✓ Recorded product decisions in [brainstorm.md](brainstorm.md). |
| superpowers:writing-plans | ✓ Defined test-first steps and shared contracts in the plan. |
| superpowers:using-git-worktrees | ✓ Inspected checkout state and followed the repository policy to retain the existing main checkout. |
| superpowers:subagent-driven-development | ✓ Assigned the implementation groups and tracked review corrections. |
| superpowers:test-driven-development | ✓ Started with failing cases for each behavior, including the feedback on Total and panel order. |
| superpowers:requesting-code-review | ✓ Used independent specification and quality reviews, including the integrated result and the feedback changes. |
| superpowers:verification-before-completion | ✓ Repeated the version, build, lint, test and OpenSpec checks before archive. |
| superpowers:finishing-a-development-branch | ✓ Checked the checkout and test results and followed the maintainer's explicit local commit choice. |

### Deliberately Skipped Skills

None. The project directs work on the current main checkout and the
maintainer chose local completion without publication.

## 5. Surprises

- A previously ungrouped example chart could put Default above OS even
  with OS first in the file. `checkOSPanels` in `grouped_examples_test.go`
  checks the supplied configurations and the browser tests verify ordering.
- An idle direction can have zero throughput without a latency observation.
  `TestDeviceTopologyAndDiskRates` and `TestOSDenseGaps` protect the
  distinction from sampling through chart preparation.

## 6. Candidates for future guidance

- [ ] 🟡 Rebuild the dashboard before rerunning browser checks after changes to embedded assets.
  → **Promote to** the dashboard browser checks in `docs/development.md`.

  > **Why**: Three revised direction cases ran against an older binary.
  >
  > **How to apply**: When templates or embedded assets change, rebuild the exact binary selected by the browser fixture.

- [ ] 📌 Include a switch back to the initial identity in asynchronous history tests.
  → **Promote to** the source consistency checks in the contributor guide.

  > **Why**: A delayed response can cross two identity changes and still match the original name.
  >
  > **How to apply**: For new source-bound reads, hold a response across both transitions and check that it cannot repopulate the current panel.
