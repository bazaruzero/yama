# Verification report for YAMA default ports

Codex verified `adopt-yama-default-ports` on 2026-12-18 at 14:57 UTC+03:00
after the maintainer tested the change and authorized one local commit.

## 1. Structural validation

- [x] `openspec validate --all --json` returned `valid: true` for the change
  and all nine specifications. All ten passed strict validation.
- [x] `openspec schema validate superpowers-bridge` passed.

## 2. Task completion

- [x] All seven tasks and all nine plan steps are complete. The apply state
  is `all_done`. The task and full reviews have no unresolved findings.

## 3. Delta spec sync state

The following differences from the base specifications require archive sync.

| Capability | State before archive | Requirements |
| --- | --- | --- |
| agent-config | Needs sync | Add Agent API listen default |
| ui-config | Needs sync | Update Frontend system configuration file, Configured agent endpoint for display and Named agent registry |
| project-documentation | Needs sync | Add Network ports and migration |

## 4. Design and specification checks

| Decision | Evidence |
| --- | --- |
| Resolve API and UI listeners once | Loader tests cover omitted and empty settings, 19260 and 19269, and explicit loopback addresses on 8080 and 8081. PostgreSQL still defaults to 5432. |
| Keep clients and listeners aligned | Tests cover legacy, omitted and mixed named destinations. `TestDashboardExamples` loads both templates and all three sandbox files and checks each ID against its API port. |
| Keep failure behavior | With occupied sockets both programs exited 1 and identified the failed setting. Neither tried another port. |
| Preserve diagnostics | Events, levels and recovery are unchanged. The unnamed UI instance, file and marker reflect 19269. The logging guide explains retention under the previous identity. |
| Support upgrades | Quick Start, the port table and the guides agree on explicit overrides, mixed versions, independent agents and rollback. |

No design drift found. The implementation affects defaults only. The
recommended block imposes no new validation restrictions.

## 5. Implementation evidence

- [x] The disposable local copy was clean with one temporary commit.
- [x] The merge base matched `7ec84e9699428d388fee5b4b6ef787a7b8414446`.

The isolated commit procedure in `docs/development.md` produced the local
range `7ec84e9..53be393`. The bridge prechecks returned one commit and
seven checked tasks. The diff contained 29 files, 613 additions and 93
deletions. The paths and all 29 SHA-256 digests matched the approved
checkout. A full tree comparison found no differences. The temporary
copy was removed. The working repository retained its original HEAD for
the single final local commit with the reports, archive and synced specs.

After approval, `make check-version` passed with the active breaking
proposal and the change from 0.7.0 to 0.8.0. Both binaries built and
`make lint` and `GOFLAGS=-count=1 make test` passed.

During apply, all four web packages passed the race detector. All 327
checks in the 16 documented browser suites passed. Both real agent
processes served source discovery on loopback using a PostgreSQL
protocol fixture and temporary storage. The dashboard reported both
distinct sources UP on 19260 and 19261. With both agent sections omitted
it selected `localhost:19260`. The fixture processes shut down cleanly.

## 6. Design artifact locations

- [x] No Markdown files were found in `docs/superpowers/specs/`.
  The brainstorm and design live in the change directory.

## 7. Deferred manual checks

No deferred steps or uncovered manual checks. The maintainer confirmed
the deployment worked before requesting finalization.

## Overall Decision

- [x] ✅ PASS — ready for retrospective, synchronization and archive.
