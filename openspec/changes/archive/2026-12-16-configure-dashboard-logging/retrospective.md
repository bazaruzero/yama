# Dashboard logging retrospective

Written on 2026-12-16 11:05 MSK after [verification](verify.md) passed with
non-blocking warnings.

## 0. Evidence

- The working checkout stayed on `main` at `b540cc4`. Before archival,
  `git log --oneline b540cc4..HEAD` returned zero commits there.
  The isolated evidence chain was `b540cc4` → `3d50599` (one disposable
  commit for the approved implementation). The final local commit also
  includes both reports, the synchronized specifications and the archive.
- The approved change covered 42 paths with 2,857 insertions and 203
  deletions. Five Go test files accounted for 1,336 added lines.
  Neither `go.mod` nor `go.sum` changed. No dependency was added.
- All 11 [tasks](tasks.md) and 18 [plan steps](plan.md) were checked.
  Work spanned December 15 and 16 with an overnight pause. The first
  briefs and the verification report were about 17 hours apart. Active
  time was not measured separately.
- Three implementation tasks each received independent review. Two
  task corrections and one whole-change correction received scoped
  reviews. The exact dispatch count including the interrupted review
  was not tracked.
- All ten pre-archive OpenSpec items passed. The full uncached Go suite,
  eight packages under the race detector and 297 browser tests passed.
  No post-commit observation period had elapsed.

## 1. Wins

- Reusing `internal/logging/output.go` preserved ownership through
  rotation. `TestDashboardLogOwnership` exercised a second dashboard
  with a different mask and an independent collector in one directory.
- A 61-second process check in [verification](verify.md) grouped 21
  failed attempts into an initial error and one repeat notice. A later
  successful request reported the total. Idle time produced no records.
- `TestDashboardClientDiagnostics` checks the actual child process
  stderr alongside the managed file. This kept a successful status
  response and prevented private bytes from reaching either stream.

## 2. Misses

- 🟡 Two overlapping failures with different HTTP statuses could yield
  one failed attempt and a premature recovery. `TestIncidentStaleMixedCauses`
  reproduced both problems. The fix counts the late response before
  checking whether its cause can replace the current cause.
- 🟡 Initial redaction tests missed the standard HTTP transport and the
  path repeated by an underlying file error. The subprocess regression
  observed 106 bytes on stderr. The path tests in
  `cmd/yama-web/logging_test.go` now cover overrides, flags and writer
  errors in addition to invalid field values.
- 📌 Nine native Windows path assertion groups already failed at the
  baseline. The comparison in [verification](verify.md) found the same
  failing names after the change.
- 📌 The startup section of `docs/logging.md` could state the scope of
  path masking more precisely. Archive failures may include a local
  path. Operators should keep credentials out of filesystem paths.

## 3. Plan deviations

| Task | Adjustment | Reason |
| --- | --- | --- |
| 1 | Kept the existing production writer and added protection tests. | The existing input checks already accepted the full list of graph paths. |
| 2 | Extended parser diagnostics and isolated the standard logger in the dashboard command. | Invalid values and unsolicited HTTP response bytes could bypass ordinary event filtering. |
| 3 | Added a typed HTTP status and a regression for connection resets. | The incident policy needs numeric statuses and safe categories without logging upstream text. |
| 4 | Repeated the race run sequentially. | The 86,400-point zoom test exceeded its timeout during a concurrent browser run. It passed separately and in the sequential suite without changing the timeout. |

## 4. Skill and workflow compliance

| Practice | Use in this cycle |
| --- | --- |
| superpowers:brainstorming | ✓ [Decision record](brainstorm.md) covers the optional dashboard name and shared output. |
| superpowers:writing-plans | ✓ [Plan](plan.md) defines the three review boundaries and integration checks. |
| superpowers:using-git-worktrees | ✓ Applied the existing checkout policy in `AGENTS.md` and resumed on the same baseline. |
| superpowers:subagent-driven-development | ✓ Independent implementers and reviewers covered the tasks in section 0. |
| superpowers:test-driven-development | ✓ Failing regressions preceded the changes to parsing, lifecycle, incident counts and redaction. |
| superpowers:requesting-code-review | ✓ Task reviews and the final review identified the defects in section 2. |
| superpowers:verification-before-completion | ✓ Repeated build, version, test, race and privacy checks after approval. |
| superpowers:finishing-a-development-branch | ✓ The maintainer chose one local commit on main. The isolated procedure in `docs/development.md` supplied the pre-archive evidence. |

### Deliberately Skipped Skills

None of the required skills were skipped. The optional OpenSpec verification
integration was unavailable in this checkout. The bridge's seven checks
were performed directly and recorded in [verify.md](verify.md).

## 5. Surprises

The server's error logger only covers inbound HTTP. Go's client transport
can independently print bytes from an idle connection even after a valid
response. `TestDashboardClientDiagnostics` demonstrates why checking the
application's logger alone missed this path.

## 6. Promote candidates

- [ ] 🟡 Check real process streams when introducing a managed destination. → **Promote to** project guidance.
  > **Why** The HTTP transport wrote private bytes directly to stderr during a file-only run.
  > **How to apply** Capture both process streams and the configured destination in a loopback test.
- [ ] 🟡 Exercise different failure causes in reverse completion order. → **Promote to** project guidance.
  > **Why** An old cause must not hide a failed attempt or imply recovery.
  > **How to apply** Start two failing requests and a third request between their completions. Verify the cause, total, repeat count and first eligible recovery.
