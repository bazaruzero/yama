# Retrospective

**Change** `add-metric-sql-files`

**Date** 2026-12-10

## 0. Evidence

- Apply changed 21 files by +1573 / −15 lines before the closure artifacts and main spec sync. All eight OpenSpec tasks passed verification.
- The reviewed implementation is based on `9d28737`. A single local commit on `main` carries the implementation and archive after the DBA's review.
- Seven subagents handled implementation and independent review, with targeted follow-ups for two findings. Engineering time was not measured.
- Strict OpenSpec validation passed all seven items before sync. The Go suite, lint and compilation passed in Debian WSL. No new external dependencies were added.
- The DBA reported a successful live check on `main`.

## 1. Wins

- The file loader feeds the existing SQL string interface. `TestLoadSQLFilesForAllMetricTypes` covers the four supported metric types and `TestRunRejectsMissingSQLFileBeforeStorage` protects startup ordering.
- The structure of disabled metrics remains validated. The optional file behavior lets the operator restore other collection by disabling an affected metric.

## 2. Misses

- 🔴 The first resolver cleaned the configured path before filesystem lookup. A parent step after a symbolic link could choose the wrong directory. `TestSQLDirParentComponents` reproduced the failure. The corrected lookup preserves the path that the operating system resolves.
- 🟡 The loader's DEBUG tests used an injected handler. The default agent had no way for the DBA to get those messages. `TestRunSQLFileDebugLogging` verified the fix through `YAMA_LOG_LEVEL=debug`.

## 3. Plan deviations

The initial Apply ran in a separate worktree. At the DBA's request, all 21 reviewed files were transferred into the existing `main` checkout and verified byte for byte. The DBA performed the live check and requested the final local commit after archive.

## 4. Skill and workflow compliance

| Skill | Evidence |
| --- | --- |
| Superpowers brainstorming and writing plans | Agreed intent, design, and plan artifacts |
| Superpowers using git worktrees | Isolated Apply, then verified transfer to local `main` on request |
| Superpowers subagent-driven development, TDD, and code review | RED and GREEN tests for each implementation task, targeted follow-up, and independent final review |
| Superpowers finishing a development branch | Full suite verified on the user's selected local `main` checkout |
| OpenSpec Verify | Numbered checks performed directly from the schema fallback because the separate Verify skill was unavailable |

## 5. Surprises

A path can appear to stay within the SQL directory after lexical normalization while referring to a different path during filesystem traversal. Resolving each step under the pinned directory preserves the intended boundary.

## 6. Promote candidates

- [ ] 🟡 Verify that operators can enable each newly documented log level through the normal command entry point → **Promote to** a future project test checklist.
  > **Why** The loader could emit DEBUG through an injected logger before the agent exposed an opt-in.
  >
  > **How to apply** Add a command-level logging assertion alongside package tests when introducing diagnostic levels.
