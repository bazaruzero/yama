# Verification Report

**Change** `scale-offline-report-export`
**Verified at** 2026-12-30 16:27 UTC+03:00
**Verifier** Codex

## 1. Structural Validation (`openspec validate --all --json`)

- [x] All ten items reported `"valid": true` (nine specifications and the active change).

The strict JSON run contained only informational messages. The
`superpowers-bridge` schema passed validation. No items failed.

## 2. Task Completion (`tasks.md`)

- [x] All 9 tasks and 14 plan steps are complete. OpenSpec reported `all_done`.

The maintainer approved finalization and requested explicit settings in
`sandbox/configs/webui.yaml`. The dashboard loader confirmed a configured
1,000,000,000-byte limit, a 30-minute preparation timeout and the unchanged
5-second agent timeout. The sandbox graph set loaded successfully.

## 3. Delta Spec Sync State

| Capability | Sync state before archive | Changes |
|---|---|---|
| project-documentation | Needs sync | Update the offline dashboard guide. |
| ui-config | Needs sync | Add dashboard export settings. |
| web-dashboard | Needs sync | Update ranked history, complete reports and offline investigation. Add bounded resource handling. |

## 4. Design / Specs Coherence Spot Check

| Design decision | Requirement or scenario | Evidence |
|---|---|---|
| Bound each input and preserve exact joins | Bounded upstream histories, A day of readings | `TestWalkReportBoundsPlainSeriesBeforeRequest`, `TestWalkReportPrecision`, `TestWalkReportSplitTypedAndTable` |
| Keep independent evidence and re-evaluate the selection | Independent capture, Inspect a boundary | `TestReplayBlocksFamily`, `TestReplayBlocksCounter`, `TestReportComparisonReplay` and the offline browser checks |
| Reject damaged or incomplete results | Damaged evidence, Proxy compression | `TestReportTableRejectsDamagedRef`, `TestReportManifestRejectsMissingCoverage` and plain and encoded download tests in `offline_report.cjs` |
| Bound the attachment and provisional inputs separately | Dashboard export settings, Provisional storage | `TestExportConfig`, `TestReportAttachmentLimits`, `TestWalkReportScratchLimit` |
| Clean up after cancellation and shutdown | Interrupted large download | `TestReportSpool`, `TestShutdownInterruptsStalledExportBody`, `TestReportDeliveryInterruptsStalledWrite` |
| Keep capacity failures out of agent incidents | Complete agent report | `TestReportSourceDeadlineDiagnostics` and `TestWalkReportDeadlineDiagnostics` distinguish local expiration from upstream timeouts. |
| Document resource planning and recovery | Plan a large download | `docs/dashboard.md`, `docs/charts.md`, `docs/development.md` and both example configurations |

No design drift or unresolved review findings. Both binaries retain the
existing event, redaction, grouping and recovery policies. No agent API,
storage or metric format changed.

## 5. Implementation Signal

- [x] The isolated evidence copy was clean. Its merge base against `origin/main` matched the recorded starting commit.
- [x] The complete diff and all 70 files matched the approved checkout byte for byte. The change modified 46 files, added 24 and deleted none.

**Isolated evidence range** `7536c979a12c065935edb7258675b0a7c63f02cb..134e876505902aa469295d723eae73988535a0a6`

The bridge prechecks counted one evidence commit and nine completed tasks.
A temporary index built from the original base and approved paths produced
the same tree (`e552acd12a457b083c7249529f9788631f630e9f`) as the clean copy.
The full binary diffs were identical at 311,564 bytes. Each committed blob
also matched its working file. The disposable copy was removed. The
working repository stayed at the base for the single archive commit.

- After approval, `make check-version` passed at 1.1.0 with the proposal active.
  `make build`, `make lint`, `make test` and a fresh `TestExportConfig` run passed.
- During apply, `go test -race ./internal/web/... ./cmd/yama-web` passed.
  The browser suites passed 57 offline checks and 523 other dashboard checks.
  Both the task reviews and the full review closed with no open findings.
- A synthetic 31-day plain series returned 178,560 readings in 128
  contiguous calls. The saved file exposed individual spikes on days 1,
  16 and 31 without network access. The typed history fixture also passed.
  A loopback gzip proxy test verified rejection without the decoded size
  and a byte-identical retry with it. No production database was used.

## 6. Front-Door Routing Leak Detector

- [x] `ls docs/superpowers/specs/*.md` returned no matches. The design and brainstorm are in the change directory.

## 7. Deferred Manual Dogfood vs Automated Test Equivalence

The plan has no deferred manual checks. All planned fixture and offline
browser exercises ran during apply.

## Overall Decision

- [x] ✅ PASS — proceed to the retrospective and archive.
- [ ] ⚠️ PASS WITH WARNINGS
- [ ] ❌ FAIL

Complete the retrospective, check the version again while the proposal
is active, sync the three capabilities and archive the change.
