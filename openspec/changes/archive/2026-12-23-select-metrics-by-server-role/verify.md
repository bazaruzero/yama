# Verification report for select-metrics-by-server-role

Codex verified the approved change on 2026-12-23 at 11:22 UTC.

## 1. Structural validation

- [x] `openspec schema validate superpowers-bridge` passed.
- [x] `openspec validate --all --json` returned `valid: true` for all nine
  specifications and the active change. Strict validation passed 10 of 10.

## 2. Task completion

- [x] All 20 [tasks](tasks.md) and 27 [plan steps](plan.md) are complete.
  OpenSpec reported `all_done`, including the graph feedback.
- [x] After maintainer approval, `make build`, `make check-version`,
  `make lint` and `make test` passed in Debian under WSL with the proposal
  active. The shared minor version moves from 0.17.1 to 0.18.0. Both
  programs reported 0.18.0-dev with API v1. Module files are unchanged.

## 3. Delta spec sync state

Before archival, the five modified requirements had existing headings
with different bodies. All nine added headings were absent from their
respective main specifications.

| Capability | Added | Modified | Scenarios in delta | Status before archive |
| --- | ---: | ---: | ---: | --- |
| agent-config | 2 | 2 | 29 | Needs sync |
| agent-logging | 2 | 1 | 5 | Needs sync |
| metric-collection | 3 | 2 | 25 | Needs sync |
| project-documentation | 1 | 0 | 3 | Needs sync |
| web-dashboard | 1 | 0 | 1 | Needs sync |

## 4. Design and specification coherence

The [design](design.md) matches the following requirements. Paths start at
the repository root.

| Decision | Requirement and evidence |
| --- | --- |
| Validate once per parent | The agent configuration delta puts role and version selection on the parent. `TestInvalidMetricRole`, `TestVersionVariants`, `TestInvalidVersionVariant` and `TestVersionVariantFiles` cover inclusive bounds, gaps, invalid placement and enabled file variants. |
| Select by version before scheduling | `TestVersionFromStartup` and `TestVersionChangeRequiresNewPeriod` cover connection metadata. `TestVersionBeforeRoleAndFreshSelection` and `TestVersionAllExcludedDetectsRestart` cover reselection and recovery from zero compatible jobs. |
| Check live roles and invalidate stale work | `TestRoleWire`, `TestRoleCheckSessionHandoff`, `TestRoleWaitingAcrossWakes` and `TestRoleConcurrentRecheck` cover pool limits, physical session reuse, shared checks and SQLSTATE 55000. |
| Preserve health and log safety | `TestRoleHealthAndIncidents`, `TestVersionWorkerLimitAcrossUpgrades`, `TestRoleLogging`, `TestVersionDiagnostics` and `TestSelectorSQLAliasesStayPrivate` cover suspension, worker counts, safe events, reminders and recovery. |
| Explain missing data and render the examples | `TestMetricHealthExplainsSuspension`, `TestGroupedTemplates` and `TestGroupedSandbox` check help, template defaults and dashboard mappings. The dashboard uses existing table and chart requests. Its diagnostics are unchanged. |

Independent task and whole-change reviews found no outstanding issues
after the fixes and the separate review of the requested panels. No
design drift remains.

## 5. Implementation evidence

- [x] A disposable local clone had merge base
  `bf50b6d3de953430d137ee4ddd80fbba42d24156` with its `origin/main`.
  The bridge counted one commit in `bf50b6d..4bc6f05` and 20 checked tasks.
  Its index and working tree were clean.
- [x] All 57 file contents and the full binary diff matched the approved
  checkout byte for byte. The snapshot contained 4,182 insertions and
  225 deletions. Its full-index diff had SHA-256
  `b7946982b1af872a11950b16573acbd61a97e059a9cf10ed34d060fc3c6fe661`.

The temporary clone was removed after verification. The original branch
remained at the recorded base with an empty index so the single local
commit can also include both reports, the archive and the synced specs.

## 6. Design artifact routing

- [x] No Markdown files were found under `docs/superpowers/specs/`.
  The [brainstorm](brainstorm.md) and design are in this change.

## 7. Deferred manual checks and automated coverage

The plan has no deferred manual checks. During Apply, isolated PostgreSQL
15.18 and 17.12 servers tested endpoint replacement with the agent running,
including an initially empty selection. The 16/17 boundary also has loader
coverage. PostgreSQL 17 tests promoted a standby with an open session and
then replaced it with a fresh standby. SQL logs showed no excluded statements
at connection limits one and two. Revoking the role check produced a single
shared incident while unrestricted collection continued. Statements already
in flight during a role change can still fail.

The affected agent and dashboard packages passed uncached race tests.
Role and version tests passed 40 repetitions. Chrome exercised the main
sandbox and expanded template with sample data, including missing readings,
the prior master LSN, replica flags and checkpoint rates. Self Monitoring
passed two browser checks and chart units and rates passed 13 checks.

## Overall Decision

- [x] ✅ PASS
- [ ] ⚠️ PASS WITH WARNINGS
- [ ] ❌ FAIL

Proceed to the retrospective and synchronize all five capabilities during archive.
