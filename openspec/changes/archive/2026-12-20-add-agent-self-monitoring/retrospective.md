# Retrospective for add-agent-self-monitoring

## 0. Evidence

- The 2026-12-20 verification chain was `e142919 → d47f0d2` in the
  disposable copy. It contained one implementation commit with 8,115
  insertions and 159 deletions across 118 files. The working checkout
  stayed at `e142919` for the single approved commit including the archive.
- [Tasks](tasks.md) records 33 of 33 completed items. [The plan](plan.md)
  records 36 of 36 steps. The elapsed implementation and feedback window
  was about six hours. Active work was not timed separately. At least
  eight distinct worker or review assignments covered collection, the
  directory, settings, recovery, delivery checks and rollback guidance.
- [Verification](verify.md) records ten valid OpenSpec items, two builds,
  Go tests, lint, version and web race checks. [Apply checks](checks.md)
  records 453 initial browser checks and 53 focused checks after feedback.
  No dependency changed. No post-release data exists at local closeout.

## 1. Wins

- Six launches using both binaries exercised retained history, target
  changes, outages and a shorter retention period. The test caught an
  outage overlay incorrectly extending through downtime.
- The forced shutdown trials compared the reconstructed totals for three
  owners with an independent live record count. The final recovery path in
  `internal/store/recovery.go` seeks past the stored boundary for each series.
- The checkpoint trial in [checks.md](checks.md) measured one transaction
  with two records for the single-series case. The normal append path
  still used one point transaction per reading.

## 2. Misses

- 🟡 The original storage graph was confusing on sparse files. One value
  log had a length of 2,147,483,646 bytes and occupied 4,096 bytes. Task 5
  introduced allocated block counts and separate descriptions.
- 🟡 The initial accounting approach touched historical data at startup.
  Review of memory consumption led to tasks 8 and 9. The last revision
  requires a trusted catalog or a fresh store to show owner totals.
- 🟡 An optional larger trial spent about 30 minutes generating and
  compacting test data. The maintainer stopped it before the first
  restart. It establishes no recovery cost for 10 GiB. A future trial
  should use a prepared copy and time startup and recovery separately.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| 3, 5, 6 | Measure allocated storage each minute and choose shared display units per window | The operator compared the panels with Linux disk usage and requested readable large values. |
| 7 | Add a thirtieth panel | Compare logical data for each source with self history. |
| 8, 9 | Replace scanning with checkpoints, catalog entries and replay of outstanding data | The maintainer confirmed fresh initial stores and requested low recovery overhead even when sampling is off. |
| 9 | Use Self monitor on desktop and mobile | Preserve the requested directory wording. |

## 4. Skill and workflow compliance

| Superpowers skill | Application |
| --- | --- |
| brainstorming | Twenty operator decisions in [brainstorm.md](brainstorm.md) |
| writing-plans | Nine tasks in the implementation plan |
| using-git-worktrees | Existing checkout selected under the repository rule |
| subagent-driven-development | Scoped implementation and independent reviews |
| test-driven-development | Failing tests for the sampler, accounting, shutdown and dashboard preceded fixes |
| requesting-code-review | Review caught overlapping legacy prefixes and disabled shutdown behavior |
| verification-before-completion | Fresh checks and isolated evidence in [verify.md](verify.md) |
| finishing-a-development-branch | Local completion after archive under explicit maintainer instructions |

### Deliberately skipped skills

The project requires the existing main checkout and the maintainer
requested a single local commit. Branch creation, merging and publication
are outside that workflow. Future cycles should check the branch and
delivery instructions in `AGENTS.md` before choosing those steps.

## 5. Surprises

The early RSS observations in [checks.md](checks.md) exceeded 90 MiB on
some launches even with sampling disabled. Short observations cannot
establish an upper memory bound. The same review showed that a series
boundary can overlap a longer legacy name containing a zero byte. The
recovery tests now cover both prefix directions.

## 6. Candidates for future guidance

- [ ] 🟡 Separate store preparation from measured recovery.
  → **Promote to** project performance guidance

  > **Why**: The large trial ended during compaction before any restart.
  > **How to apply**: Start from a settled copy, record allocated size and cache state, and time opening Badger separately from replay.

- [ ] 📌 Compare each storage chart with the corresponding operating system measurement.
  → **Promote to** operator review guidance

  > **Why**: Sparse lengths, allocated blocks and logical key sizes answer different questions.
  > **How to apply**: Check sparse files and mixed-source tables whenever changing the storage panels.
