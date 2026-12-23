# Verification Report

**Change** `protect-local-postgres-password`

**Verified at** 2026-12-23 13:43 UTC

**Verifier** Codex, following the Superpowers bridge checks after maintainer approval

## 1. Structural validation

- [x] `openspec validate --all --json` returned `valid: true` for all ten
  items, including this change and the nine published capabilities.
- [x] The `superpowers-bridge` schema and strict validation passed.
- [x] With the proposal active, `make check-version` confirmed the approved
  breaking change from 0.18.0 to 0.19.0. Both binaries reported 0.19.0-dev
  against the working tree based on `d154f66`.

## 2. Task completion

- [x] All 12 tasks and all 20 plan steps are checked. No open items remain.
- [x] The maintainer approved the short file names and removal of the
  password without a replacement field after independent review.
- [x] The final pre-archive run of `make build`, `make lint` and
  `make test` passed. Targeted race tests passed for config, storage,
  self-monitoring, PostgreSQL and the agent. Both Windows targets built.
  Windows configuration, driver and startup tests passed.

## 3. Delta spec sync state

Comparison against the published specifications before archival identified
five pending updates. Archive will apply these deltas.

| Capability | State | Scope |
| --- | --- | --- |
| agent-config | Needs sync | Revise agent settings and add password import, file detection and recovery |
| agent-logging | Needs sync | Add private import and failure diagnostics |
| metric-collection | Needs sync | Add startup and reconnect password selection and revise allocated disk usage |
| metric-storage | Needs sync | Add private files, authenticated binding, limits and interruption handling |
| project-documentation | Needs sync | Add operator procedures for migration, rotation and rollback |

## 4. Design and specification checks

| Decision | Evidence |
| --- | --- |
| Remove only the password after verification | `TestPasswordImportExample`, `TestPasswordImportPreservesBlockBytes` and `TestPasswordImport` verify ordinary YAML, CRLF, flow mappings, multiline values and comments. The agent adds no replacement setting. |
| Validate inputs before import or rotation | `TestCredentialInvalidConnectionSettings` checks that a bad SSL mode preserves the YAML and any existing pair, with zero login attempts. The binary smoke also covered invalid metrics and missing SQL inputs. |
| Keep private files in the agent root | `TestLocalCredential` and the binary fixture verified 0700 for the directory, 0400 for `.pg.k` and 0600 for `.pg.e`. Recovery tests cover interrupted writes, unsafe objects and damaged or oversized data. |
| Bind to the installation, host, port and user | `TestLocalCredentialMachine` checks a changed machine identity. A database change preserved login. Changed host, port or role stopped reuse. |
| Detect local state from files alone | A partial pair stopped login with 78. Removing both files and leaving no stages restored environment and driver defaults. Re-entry required only the password. |
| Preserve authentication and diagnostics | `TestCredentialLifecycle`, `TestCredentialPoolSelection` and `TestCredentialDiagnostics` cover pool replacement, driver selection, DSN exclusion and text and JSON logs. The binary test confirmed one rejected login with exit 77 and no disclosure. |
| Preserve history and disk reporting | `TestLocalCredentialHousekeeping` and `TestSegmentDiskUsage` check exclusion from size pressure, rotation and retention of readings. |
| Support operators | The guides cover permissions, startup order, loss of both files, rotation, backup limitations and rollback. All 300 local link checks passed. |

The full review and follow-up checks found no remaining design drift.
The dashboard, HTTP contract and query selection remain unchanged.

## 5. Implementation evidence

The maintainer requested a single local commit on `main` containing the
archive. The [isolated commit procedure](../../../../docs/development.md#isolated-commit-evidence)
ran in a disposable local clone. Its merge base with `origin/main` matched
the recorded starting revision. The bridge prechecks counted one commit
and 12 completed tasks. The copy had a clean working tree.

- Disposable range `d154f66b14b0541a37d773d8b12766c8543d459d..d3e9624b63614620e2a2cfd26f916aa225cc6e64`
- Verified tree `4dc721351a7a5e455e979dbc74cfca7191083625`
- Matching binary patch SHA-256 `19fbd09a5dc25dc8e50600bee87e3c6205485aeb725be7316c464cc99a59b0b5`

The complete diff and all 39 file contents matched the approved working
copy, including new files. The patch contained 2,503 insertions and 37
deletions. The temporary repository was removed. No push was requested.

## 6. Artifact locations

The brainstorm, proposal, design, plan and tasks are in the change directory.
No design files appeared under `docs/superpowers/specs/`.

## 7. Deferred manual checks

No plan steps were deferred. The 31 isolated smoke checks used a loopback
PostgreSQL protocol fixture with temporary settings and storage. Two starts
served fresh gauge values through HTTP. A live database was outside this
check. The unprivileged account could not change file ownership. A separate
test exercised foreign ownership by changing the UID in a stat snapshot.

## Overall decision

**PASS.** Proceed to the retrospective and archive. Include the synchronized
specifications and archived change in the single approved local commit.
