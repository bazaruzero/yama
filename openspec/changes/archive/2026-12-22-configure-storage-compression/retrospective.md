# Retrospective for configure-storage-compression

Written on 2026-12-22 after the maintainer approved the implementation
and [verification](verify.md) passed on the existing `main` checkout.

## 0. Evidence

- The isolated evidence chain was `a484155` (Linux host metrics) →
  `02d80e5` (reviewed storage compression snapshot). One temporary commit
  covered 25 files, 1,098 insertions and 14 deletions before the two
  reports and main specification updates. See verification section 5.
- `git log a484155..HEAD` was empty in the working repository. The
  maintainer requested one local commit for the entire cycle.
- All 11 [tasks](tasks.md) and 11 steps in the two [plan](plan.md)
  groups are complete. No checks were deferred.
- The interval from change creation to the apply handoff was about
  0.54 hours, including checks and review. Finalization followed
  approval the next day. Active time was not metered separately.
- Ten subagent assignments covered the plan check, two implementations,
  two task reviews, two portability reviews, the integrated review,
  its corrections and their review. The original implementers also
  handled their respective portability fixes.
- No new dependencies were introduced. Post-integration defects cannot
  be assessed before the final commit.
- Pre-archive strict validation passed all ten items. The full Go suite
  and three packages under the race detector passed. The [apply checks](checks.md)
  record native Windows tests and two 32-bit Linux compile checks.
  No statement coverage percentage was collected.

## 1. Wins

- `TestStorageCompressionEvent` checked persisted table codecs against
  the selected method. The startup event alone could have masked an
  opener that always selected Snappy.
- The nine-process run in [checks.md](checks.md) retained every previously
  observed self-monitoring sample through all six settings, omission and
  rollback to 0.16.0. Each start used the same disposable directory.
- The 18 runs documented in `docs/storage-compression.md` held the input
  constant and checked readback. The control pass reproduced all six
  allocation totals despite variations in timing and peak RSS.

## 2. Misses

- 🟡 Two path assertions initially failed on Windows. The configuration
  diagnostic quotes backslashes and the agent resolves the storage path.
  `TestStorageCompression` and `TestStorageCompressionEvent` now check
  those representations and pass on both test hosts.
- 🟡 The first Linux benchmark assumed a 64-bit maximum RSS field.
  A Linux/386 build reproduced the type mismatch. The conversion in
  `compressionUsage` preserves the unit and also compiles for Linux/ARM.
- 📌 A simulated successful login could have kept the invalid-setting
  test running if parsing ever silently fell back. The peer now rejects
  logins and `TestInvalidStorageCompressionStartup` still requires zero
  attempts.

## 3. Plan deviations

The six presets and storage boundaries from the [brainstorm](brainstorm.md)
stayed intact. Review added Windows and 32-bit Linux checks to the original
Linux test plan. The extra checks exposed the portability issues above.
The compatibility run extended coverage to an actual older agent binary.

## 4. Skill and workflow compliance

| Superpowers skill | Use in this cycle |
| --- | --- |
| brainstorming | ✓ Recorded the selected presets and excluded value-log changes. |
| writing-plans | ✓ Defined two test-first groups and their shared interfaces. |
| using-git-worktrees | ✓ Inspected worktrees and retained the existing main checkout under repository policy. |
| subagent-driven-development | ✓ Assigned the two implementation groups separately and tracked corrections. |
| test-driven-development | ✓ Reproduced rejected valid YAML, the wrong writer codec and missing retained samples before implementing the corresponding changes. |
| requesting-code-review | ✓ Reviewed both tasks and the complete change, then rechecked the fixes. |
| receiving-code-review | ✓ Confirmed the test peer behavior and documented the process-wide Zstd encoder. |
| verification-before-completion | ✓ Repeated project checks and compared the isolated snapshot with the approved bytes. |
| finishing-a-development-branch | ✓ Confirmed the checkout, test results and explicit decision to keep the commit local. |

### Deliberately skipped skills

None. The repository's CLI procedure supplied the seven verification
checks in [verify.md](verify.md).

## 5. Surprises

The value log occupied 2,936,832 bytes in every trial. On the mixed
fixture, `zstd-1` saved 652 KiB over Snappy across the whole directory.
Moving to `zstd-10` saved just 28 KiB more while adding about 0.53 seconds
of process CPU. The relative proportions of table and value-log data
matter when applying these results to another workload.

## 6. Candidates for future guidance

- [ ] 🟡 **Run each compression preset in a fresh process.** → **Promote to** project guidance for storage benchmarks.
  > **Why** — The pinned Badger version selects a Zstd encoder on first use.
  > **How to apply** — When comparing levels, follow the separate-process commands in `docs/storage-compression.md` and check retained data before comparing allocation.
- [ ] 📌 **Compile native resource counters for a 32-bit target.** → **Promote to** project guidance for Linux tests.
  > **Why** — A benchmark helper prevented compilation of the whole store test package on Linux/386.
  > **How to apply** — When a test uses operating-system structures, cross-compile the affected test package for an architecture with a different word size.
