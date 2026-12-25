# Verification report for automatic PostgreSQL byte units

Codex verified `auto-scale-postgres-bytes` on 2026-12-25 at 14:43 UTC
after the maintainer tested the implementation and approved local archival.

## 1. Structural validation

- [x] `openspec validate --all --json` returned `valid: true` for the
  active change and all nine specifications. All ten passed strict
  validation. The superpowers-bridge schema also passed validation.
- [x] After approval, `make check-version` confirmed the active minor
  proposal and the shared version change from 0.32.0 to 0.33.0.

## 2. Task completion

- [x] All seven tasks and nine implementation steps are complete.
- [x] Both task reviews and the whole-change review are complete.
  Re-review confirmed the missing-current assertions and the clarification
  that the XID reference lines are optional. No findings remain open.
- [x] The reviewed files passed `make build`, `make lint` and `make test`.
  A clean local copy also passed `go test -count=1 -p=2 ./...`.
  The public template passed offline with 10 graphs, 4 jobs and no SQL
  execution. The copy contained no private connection settings.

## 3. Delta spec sync state

Compared each requirement with its published text before archival.

| Capability | State | Changes to publish |
| --- | --- | --- |
| ui-config | Needs sync | Revise typed graph settings and the units for both threshold sources. |
| web-dashboard | Needs sync | Revise derived chart presentation and coverage for visible byte values. |
| project-documentation | Needs sync | Add portable byte monitoring examples and migration guidance. |

## 4. Design and specification checks

- `TestAutoByteUnits`, `TestInvalidDerivedGraph` and
  `TestCheckTemplateAutoBytes` cover both conversion targets, time
  suffixes and rejected combinations. Both programs rejected an explicit
  unit and an unknown target with the existing configuration diagnostics.
- `TestAutoByteBoundaries`, `TestAutoByteVisibility` and
  `TestAutoBytePeakBeforeReduction` cover promotion, zero, tiny values,
  ranking, visibility and the original peak before averaging.
  `TestAutoByteCounterDelta`, `TestAutoByteSignedChange` and
  `TestAutoByteRateThresholds` cover baseline gaps, resets, negative
  changes, member totals, literal and sampled limits and repeated renders.
- All 523 browser tests passed during implementation. The derived chart
  suite exercised zoom, Reset, refresh and standalone views. With the
  shipped graph definitions and synthetic observations, isolating a
  database changed the common axis from TiB to GiB or MiB. Restoring
  all databases restored TiB. The same peak displayed as 7.45 TiB and
  8.19 TB. A rate of 12.00 MiB/s displayed as 12.58 MB/s in SI.
- The first concurrent race run timed out in the existing server test
  `TestZoomRefetchesDetailAndRefitsAxis`. The case passed alone and
  two sequential runs of all four web packages passed under the race
  detector. The timeout and production limits remained unchanged.
- Reviewed both binaries against the logging rules. The programs reuse
  startup validation, the existing verified history reads and their
  failure and recovery paths. No new log events, probes or access logs.

The implementation and the three specification changes agree with the
design. Fixed decimal MB and GB conversions remain supported.

## 5. Implementation evidence

The [isolated commit procedure](../../../../docs/development.md#isolated-commit-evidence)
produced a clean disposable local checkout with one commit above its
`origin/main` and seven checked tasks. The merge base matched the
recorded starting point. The complete patch, tree and contents of all
41 reviewed paths matched, including 18 additions and the eight public
template files. The disposable checkout was removed.

- Evidence range `d2e9d5f388dceb787a2fb851f0202bb03dfe0858..35c14baf99fbd3fc24f325d32620a14bcae60c7a`
- Reviewed tree `93287c98720c37d14bb66a7c49e942b24e7584ab`

The working repository retains the reviewed files for one local commit
with the final reports, synchronized specifications and archive.

## 6. Artifact locations

The brainstorm and design are in this change directory. The check for
`docs/superpowers/specs/*.md` returned no files.

## 7. Deferred manual checks

No plan step was deferred. During implementation, disposable PostgreSQL
13.22, 15.14, 17.6 and 18.0 clusters ran the template and the two optional
groups under a non-superuser role. Version 13 correctly skipped the
14+ setting. Each cluster confirmed the raw database size, partial
privilege reporting and a nonzero temporary write total. On PostgreSQL 18
both running programs also confirmed MiB and MiB/s through the agent API
and dashboard. The maintainer then tested the result.

## Overall decision

- [x] PASS. Proceed to the retrospective and archive.
