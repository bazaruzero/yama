# Verification report for automatic PostgreSQL durations

Codex verified `auto-scale-postgres-durations` on 2026-12-25 19:08 UTC under the
maintainer's instruction to complete and archive this change separately.

## 1. Structural validation

- [x] `openspec validate --all --json` returned `valid: true` for the
  active change and nine specifications. Strict validation passed.
  The superpowers-bridge schema is valid.
- [x] With the proposal active, `make check-version` confirmed the
  shared minor change from 0.33.0 to 0.34.0.

## 2. Task completion

- [x] All 7 tasks and 5 implementation steps are complete.
- [x] The reviewed checkout passed `make build`, `make lint` and
  `make test` with uncached Go tests. The web packages passed
  `go test -count=1 -p=1 -race ./internal/web/...`.
- [x] Independent task and whole-change reviews have no open findings.

## 3. Delta spec sync state

The requirement comparison before archival found the following updates.

| Capability | State | Scope |
| --- | --- | --- |
| ui-config | Needs sync | Extend typed conversions and threshold inputs. |
| web-dashboard | Needs sync | Extend visible peak selection and formatting to durations. |
| project-documentation | Needs sync | Document the source scale and optional checkpoint rate. |

## 4. Design and specification checks

- `TestAutoDurationUnits` and the invalid graph tests exercise all four
  input units, invalid pairings, periods and explicit labels. The checker
  and the dashboard share strict validation.
- The chart tests cover promotion at each exact boundary, zero, rates,
  gaps, summed changes, signs, rankings, repeated selection and thresholds.
  The overflow test reproduced a hidden infinite reading and an invalid
  axis. Falling back to the source unit keeps the whole view finite.
- Independent review identified decimal ties in both directions. A
  0.5005 ms observation now reads 501 µs at precision zero. A 71.1 s
  observation reads 1.19 min at precision two. Regressions cover both
  signs and both threshold sources. Fitted labels leave positive plot
  width even for the tested extreme finite value.
- Seven browser files passed 51 tests before the last rounding fixes.
  The final derived chart suite passed all nine cases, including zoom,
  Reset, refresh, standalone inspection and both kinds of thresholds.
  Separate panel checks covered 101 duration cases. A Chrome check
  selected successively shorter queries on a family chart and confirmed
  min, ms, µs and a return to min.

Both programs retain their existing configuration diagnostics. No new
log events, probes, source types or shutdown paths were added. Existing
history, timeout, source verification, incident and recovery rules apply.
The implementation and specifications agree.

## 5. Implementation evidence

The [isolated commit procedure](../../../../docs/development.md#isolated-commit-evidence)
reported one commit and 7 checked tasks in a clean disposable local clone.
Its merge base with origin/main matched the recorded start. The diff,
tree and complete contents of all 29 paths matched the working copy.
The disposable clone was removed. The working repository reserves its
single commit for the synchronized specifications and archived change.

- Isolated range `09dee752ec6d4f4a83628e03fa7c2fa567be77f9..1281a244e002c4e4ad2fbdf410e06444fb90c167`
- Reviewed tree `6f149302c45c2731d096343176bb298384d2d45d`

## 6. Artifact locations

The brainstorm and design are in this change directory. No files were
found under `docs/superpowers/specs/*.md`.

## 7. Deferred manual checks

No plan task was deferred. Both sets of optional checkpoint examples ran with
a non-superuser role on temporary PostgreSQL 13.22, 15.14, 17.6 and
18.0 clusters. The versioned counter queries succeeded for both catalog
layouts. The template passed offline with 10 graphs and four jobs by
default and 11 graphs and five jobs with the example enabled.

## Overall decision

- [x] PASS. Proceed to the retrospective and archive.
