# PostgreSQL session parameter verification

**Change** `configure-postgres-session-params`

**Verified** 2026-12-17 08:42 UTC by Codex after maintainer testing and approval

**Baseline** `c0fd8a6e09c5b27f59e7423bcc0cfc4ea43fbeaa` on `main`

## 1. Structural validation

- [x] `openspec validate --all --json` returned `valid: true` for the
  nine published specifications and the active change. The change
  contained no validation issues.
- [x] `openspec schema validate superpowers-bridge` passed.
  `openspec validate --all --strict` passed all 10 items.

## 2. Task completion

All 12 [tasks](tasks.md) and 14 [plan steps](plan.md) are complete.
The maintainer tested the implementation, reported success and approved
finalization with one local commit. No tasks block archival.

## 3. Delta spec sync state

The pre-archive comparison found four new requirements and one
replacement. The replacement retains all 13 existing scenarios and
moves the application name under the new mapping.

| Capability | State | Change |
| --- | --- | --- |
| agent-config | Needs sync | Update the agent configuration file requirement and add validation, inheritance and migration rules. |
| agent-logging | Needs sync | Add safe diagnostics for a rejected session setting. |
| metric-collection | Needs sync | Require session setup before collection, including on recovery and pool expansion. |
| project-documentation | Needs sync | Add examples and upgrade and rollback guidance. |

## 4. Design and implementation checks

| [Design](design.md) decision | Requirement and evidence |
| --- | --- |
| 1. Parse ordered settings and preserve the name fallback | The agent configuration scenarios match `TestLoadAgentApplicationName`, `TestPostgresSessionParamsPreserveOrderAndText` and `TestPostgresSessionParamsRejectInvalidSettings`. The loader tests reject the legacy key, nulls, duplicates and unsafe names. |
| 2. Send the name at login and bind other settings | `TestSessionSetupOncePerPhysicalConnection` checks ordered arguments and reuse. `TestSessionSetupFailure` covers missing dotted names, invalid values, immutable settings and denied access. |
| 3. Share the login guard and deadline | `TestSessionSetupUsesRemainingConnectBudget`, `TestSessionLateRejectionStopsWaitingLogins` and `TestSessionSetupRecovery` cover setup, cancellation, delayed refusal and recovery before collection resumes. |
| 4. Separate setup from login and metric failures | `TestSessionSetupRejectionLog` and `TestSessionUnregisteredParameterLog` check the error context, exit status and redaction. `TestPostgresSessionParamsRedactUnterminatedValue` checks malformed YAML. |
| Shipped settings and migration | `TestShippedPostgresSessionParams` loads the template and both sandboxes. The agent guide documents all three active and five optional examples, inheritance, upgrade and rollback. |

No design drift or unresolved review findings remain. The agent reports
one terminal setup failure with the affected field. Dashboard diagnostics,
the HTTP v1 API, CLI flags, source identity and storage format are unchanged.

## 5. Implementation evidence

The [isolated evidence procedure](../../../../docs/development.md#isolated-commit-evidence)
used a disposable local clone. Its `origin/main` and merge base matched
the baseline. The bridge prechecks returned one commit and 12 completed
tasks. The clean range `c0fd8a6..8eae980` contained 31 paths with
1,403 insertions and 73 deletions. Its tree was
`f38ae8ef241ddde5a4904344b68f617a945bbc0e`.

The complete binary diff, paths, modes, blob IDs and SHA-256 hashes
matched the approved files, including additions. The review snapshot
matched the reviewed follow-up patch and the final task mark. Both
sandbox configurations matched their reviewed blobs. An unrelated
local launcher edit was excluded. The temporary clone was removed.
The working repository stayed at the baseline for a single commit
including the reports, archived change and synchronized specifications.

After approval, `make build`, `make check-version` with the proposal
active, `make lint`, `make test` and `go test -race -count=1 ./...`
passed in Debian. The breaking YAML migration raises the shared version
from 0.4.0 to 0.5.0. Both executables reported `0.5.0-dev` during review.

## 6. Design artifact locations

The [brainstorm](brainstorm.md) and [design](design.md) are in the
change directory. No files matched `docs/superpowers/specs/*.md`.

## 7. Deferred manual checks

No manual checks were deferred. During Apply, an isolated PostgreSQL
17.12 instance confirmed inheritance from the role, two simultaneous
sessions and two replacement sessions after restart. History remained
readable during the outage. The shipped template collected a sample.

A typo returned SQLSTATE `42704` and exit 78. Invalid values, immutable
settings, denied SET, denied catalog access and unregistered dotted
names also stopped the agent. The role lost a parameter privilege
between connections in a separate test. Recovery logged one terminal
failure and exited 78. No shared sandbox process was started or stopped.

## Overall Decision

- [x] ✅ PASS

Proceed with the retrospective, synchronize the four specifications
during archival and create one local commit.
