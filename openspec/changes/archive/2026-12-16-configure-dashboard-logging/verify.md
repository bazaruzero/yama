# Dashboard logging verification

**Change** `configure-dashboard-logging`

**Verified** 2026-12-16 11:04 MSK by Codex after maintainer approval

**Baseline** `b540cc4d6695b9fa58198b2e1fa1d3c9be890da6` on `main`

## 1. Structural validation

- [x] `openspec validate --all --json` returned `valid: true` for all
  nine published specifications and the active change.
- [x] `openspec schema validate superpowers-bridge` and
  `openspec validate --all --strict` passed. The latter reported ten
  passes and zero failures.

## 2. Task completion

All 11 [tasks](tasks.md) and 18 [plan steps](plan.md) are complete.
OpenSpec reported `all_done`. The maintainer reviewed the result and
authorized archival and a single local commit. The review snapshot
and the approved files matched apart from four completion checkboxes.

## 3. Delta spec sync state

Compared each delta requirement with its published counterpart before
archival. Six additions and two modifications need synchronization.

| Capability | State | Requirements |
| --- | --- | --- |
| product-versioning | Needs sync | Update offline version and startup logging behavior. |
| project-documentation | Needs sync | Add dashboard logging guidance and update the shared launcher scenario. |
| ui-config | Needs sync | Add dashboard identity, output settings, filename rules and rotation. |
| web-dashboard | Needs sync | Add structured events, observed failures and recovery, and managed files. |

## 4. Design and implementation checks

| Decision in [design.md](design.md) | Requirement and evidence |
| --- | --- |
| 1. Strict optional settings | `TestDashboardLogging` covers existing configurations, independent overrides and unsupported collector options. `TestDashboardLogNames` checks the dashboard mask. |
| 2. Shared output and exclusive ownership | `TestDashboardLogOwnership` and `TestDashboardGraphProtection` cover competing writers, hidden support files and protected graph inputs. |
| 3. Lifecycle and version | `TestDashboardOutput` checks destinations, level filtering and shutdown. `CheckVersionCommand` exercises both offline commands and startup failures. |
| 4. Observed incidents | `TestDashboardDiagnostics`, `TestIncidentStaleMixedCauses` and `TestIncidentRequiresCompleteFamily` cover repeat limits, overlapping requests, counts and split history. |
| 5. Safe diagnostics | `TestDashboardClientDiagnostics` captures process stderr separately. `TestDashboardPrivatePaths` and `TestDashboardPrivateConfigPath` check failure context in startup diagnostics. |

Independent review covered each task and the integrated change. Follow-up
reviews confirmed the fixes for sensitive fields, stale attempts and
raw HTTP client output. No blocking design discrepancy remains.

One wording caveat applies to the operating guide. Startup and fatal
output errors hide URL-like paths. The shared archive worker can name a
local path in `archive_maintenance_failed`. Use non-sensitive directories.

## 5. Implementation evidence

The isolated procedure in `docs/development.md` used the same baseline
for the temporary clone's `origin/main` and merge base. The bridge
prechecks returned one commit and 11 completed tasks. The disposable
range `b540cc4..3d50599` contained 42 files, 2,857 insertions and 203
deletions. The complete path set, Git blob IDs, file modes and SHA-256
hashes matched the approved checkout. The clone was clean and was
removed after comparison. The working repository stayed at the baseline
to include both reports, the archive and synced specifications in the
single approved commit. No publication was requested.

After approval, `make build`, `make check-version` with the proposal
active, `make lint`, `make test` and `go test -count=1 ./...` passed in
Debian. The sequential uncached race run passed all eight packages in
`./cmd/yama-web ./internal/config ./internal/web/... ./internal/logname ./internal/logging`.
The shared target remains 0.3.0. Seven subprocess checks confirmed
that the private fixtures did not reach file or stderr output.

## 6. Design artifact locations

The [decision record](brainstorm.md), [design](design.md) and plan
are in this change directory. No Markdown files were found in
`docs/superpowers/specs/`.

## 7. Deferred manual checks

The plan has no deferred checks. During apply all 297 browser tests
passed on the reviewed build. Isolated processes exercised six level
and format combinations, lock refusal, restart, rotation, gzip, archive
limits and failure on a displaced active file. A 61-second observation
produced a single repeat notice and one recovery after 21 failed
attempts. The launcher passed `bash -n sandbox/run.sh`. The process
checks used private temporary directories and local HTTP fixtures.

Focused Windows checks passed. Three cases that create files containing
`?` ran on Linux because Windows disallows those names. The same nine
Windows path assertion groups failed on the baseline and reviewed
build, with identical sets of 155 failing test and subtest names.
The Linux suite passed those checks.

## Overall Decision

- [x] ⚠️ PASS WITH WARNINGS

The existing Windows assertions and the archive path wording are
non-blocking. Proceed to the retrospective, check the active version
again, synchronize all four specifications and archive this change.
