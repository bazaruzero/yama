# Retrospective for automatic PostgreSQL byte units

Written on 2026-12-25 after maintainer approval and [verification](verify.md).

## 0. Evidence

- `git log --oneline d2e9d5f..HEAD` returned zero preliminary commits.
  The isolated comparison `d2e9d5f..35c14ba` contained one commit.
- The reviewed diff covered 41 files, 1,536 insertions and 90 deletions
  before the two closing reports and synchronization.
- All 7 tasks and 9 plan steps passed. About 0.7 hours of active work
  from change creation through verification, excluding maintainer review.
  Eight distinct subagents contributed design checks, implementation,
  reviews and the wording correction.
- The change added no external dependencies. There was no post-merge
  observation period at the time of writing.
- All 10 OpenSpec items passed validation. Verification covered uncached
  Go tests, four race-tested web packages, 523 browser tests, four
  PostgreSQL versions and both programs together on PostgreSQL 18.
- Planned local history from `d2e9d5f` to one feature commit containing
  automatic byte units, the template, synchronized specs and the archive.

## 1. Wins

Using the extrema already retained for each visible family member kept
the renderer within its existing history limits. In
`TestAutoBytePeakBeforeReduction` a 1,024-byte spike still selected KiB
after averaging reduced the plotted value to 0.5 KiB.

The fresh-copy check exercised the eight public files without the local
connection file. The PostgreSQL fixtures then verified the units and the
independent temporary byte total that offline type checks cannot infer.

## 2. Misses

- 🟡 The first race run overlapped other tests and exceeded the zoom
  test deadline. The isolated case and both sequential runs passed
  without extending the timeout.
- 📌 Review found that the original XID Age description referred to
  disabled lines. The template now tells operators how to enable them.

## 3. Plan deviations

The maintainer included the working template in the scope before
implementation. [Task 2](plan.md#task-2-distribute-consistent-templates-and-operating-instructions)
covered its public settings and all four SQL files. The verification
also exercised both running programs with real temporary writes. The
approved feature scope and version remained unchanged during review.

## 4. Skill and workflow compliance

| Superpowers skill | Use |
| --- | --- |
| brainstorming | ✓ Compared approaches in [brainstorm.md](brainstorm.md) and reviewed the design. |
| writing-plans | ✓ Linked [plan.md](plan.md) to the tasks and specifications. |
| using-git-worktrees | ✓ Inspected existing checkouts and followed the main checkout policy. |
| subagent-driven-development | ✓ Assigned the renderer and template work separately with independent review. |
| test-driven-development | ✓ Observed rejection of the new targets and failures against the old MB examples before implementation. |
| requesting-code-review | ✓ Reviewed both tasks, the full diff and the final wording change. |
| systematic-debugging | ✓ Isolated the zoom test timeout and checked the unchanged time limit. |
| verification-before-completion | ✓ Compared all reviewed files and ran the tests in an isolated checkout. |
| finishing-a-development-branch | ✓ Followed the maintainer's choice of one local commit on main after archival. |

## 5. Surprises

Two decimals can hide a valid reading on a shared axis. A 16 MiB
database beside a TiB-scale peak would show zero. The formatter keeps
the reading at 0.0000153 TiB while preserving measured zero. Isolating
that database restores a MiB scale.

## 6. Candidates for future guidance

- [ ] 🟡 **Include one real nonzero measurement when checking a unit migration.**
  → **Promote to** project guidance for template tests.
  > **Why** A numeric SQL result can pass type checks in either MB or bytes.
  > **How to apply** Compare a fixture reading with its PostgreSQL source and the displayed value after conversion.
- [ ] 📌 **Exercise mixed magnitudes before approving display precision.**
  → **Promote to** dashboard testing guidance.
  > **Why** Rounding a tiny series can conceal the distinction between zero and a small value.
  > **How to apply** Test a small series next to a large one, isolate it, then restore the original selection.
