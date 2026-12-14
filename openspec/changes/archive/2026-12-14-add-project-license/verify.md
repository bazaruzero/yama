# Verification report

**Change** `add-project-license`

**Verified** 2026-12-14 after maintainer approval on `main`.

## 1. Structural validation

The `superpowers-bridge` schema passed validation. In both the working
checkout and a clean verification copy, `openspec validate --all --json`
reported all eight items valid. Strict validation passed for the change
and all seven existing specifications.

## 2. Task completion

OpenSpec reported `all_done` for all nine [tasks](tasks.md). All ten
[plan steps](plan.md) are complete. Both implementation tasks and the
full change passed independent specification and quality review.

`make build`, `make lint`, `GOFLAGS=-count=1 make test` and
`go mod verify` passed. Twelve Go packages passed their tests and two
had no test files. The tracked, staged and new-file whitespace checks
produced no diagnostics.

## 3. Delta specification sync

The [project documentation delta](specs/project-documentation/spec.md)
adds three requirements covering licensing, branch selection and notice
maintenance. All three need synchronization during archive. The six
runtime specifications have no changes.

## 4. Design and implementation

| Decision | Evidence |
| --- | --- |
| Preserve the GNU text | The 661 lines of `LICENSE` matched the GNU download byte for byte. Its SHA-256 was `0d96a4ff68ad6d4b6f1f30f713b18d5184912ba8dd389f86aa7710db079abcb0`. |
| Make the version explicit | The README selects `AGPL-3.0-only`, explains sections 6 and 13, and links both local files. The preceding Quick Start was unchanged. |
| Keep third-party terms available offline | The htmx 2.0.4 and bridge 1.0.0 notices matched their sources. All 15 distinct internal anchors resolved in the rendered notices. |
| Verify the inventory | Go 1.27.1 builds for Linux/amd64 with CGO disabled matched the recorded module versions. The agent used 21 third-party modules and the dashboard used the YAML module. |
| Apply the branch policy | The generated apply instructions followed `AGENTS.md` for new work on `main`, an explicitly requested branch and a resumed change. The schema graph was unchanged. |
| Maintain notices | The handoff links both documents, covers dependency and toolchain changes and gives the command tested against both binaries. |

These checks match the [design](design.md). No blocking findings remain.

## 5. Implementation evidence

The [reviewed scope](tasks.md) was checked in a disposable local clone
based on `8bae8adbdb9d28d73f47bd6af6ca50b47470ba0d`. The bridge found
one temporary commit above that base and nine completed tasks. The
verification range `8bae8ad..d008efe` contained 13 files with 1,902
insertions and 14 deletions. Its path list, change types, modes and
committed bytes matched the approved working files. The clone was clean.

The primary checkout stayed at the approved base so that the reports,
synced specification and archive could join the implementation in one
local commit.

## 6. Artifact locations

The [brainstorm](brainstorm.md), design and plan are in this change.
No design files appeared under `docs/superpowers/specs/`.

## 7. Deferred manual checks

No plan steps were deferred. The change affects documentation and
contributor instructions only.

## Overall Decision

- [x] ✅ PASS
