# Verification report

**Change** `add-agent-guidance`

**Verified** 2026-12-14 at 12:47 MSK by the implementing assistant

## 1. Structural validation

All seven specifications and the change passed `openspec validate --all --json`
and strict validation. The `superpowers-bridge` schema passed validation.
The nine reviewed files had 46 local links, including four fragments.
All destinations resolved.

## 2. Task completion

All six [tasks](tasks.md) and eight [plan steps](plan.md) are complete.
Both binaries built with Go 1.27.1. `make lint` and
`GOFLAGS=-count=1 make test` passed. Twelve packages ran tests and two
had no test files.

## 3. Delta spec sync state

The [project documentation delta](specs/project-documentation/spec.md)
adds one requirement with five scenarios. The base spec contains the two
existing reader requirements. The new requirement needs sync at archive.

## 4. Design and scenario checks

| Scenario | Evidence |
| --- | --- |
| Find a metric and chart | A fresh assistant traced both programs, all four example configurations and the Go and browser tests. |
| Resume work | An assistant followed the documentation index to the root guide without editor integration. Review added discovery across worktrees and checks for staged and new files. |
| Handle missing support | The assistant could inspect the change with the CLI and identified delegation as a prerequisite for bridge apply. |
| Protect running services | The assistant chose isolated settings, data and ports and avoided the shared launcher. |
| Finish one change | The assistant treated completed tasks as pending review and reserved one local commit including the archive for approval. |

The maintainer requested an English requirement for repository content
and commit messages only. An independent check confirmed the revised
guide and change agree. No blocking findings remain.

## 5. Implementation evidence

A disposable clone of local `main` at `c0563ae` provided the bridge
precheck. Its clean working tree had one temporary commit (`dd20273`)
above the base and six completed tasks. The diff covered exactly the
nine approved paths with 346 insertions and one deletion. The committed
contents matched the reviewed files byte for byte. The clone was removed.
The working repository stayed at the base for one final local commit.

## 6. Artifact locations

The [brainstorm](brainstorm.md), [design](design.md) and plan are in
the change directory. No Markdown files appeared in `docs/superpowers/specs/`.

## 7. Deferred manual checks

No manual checks were deferred. The maintainer approved the revised
instructions before verification.

## Overall Decision

- [x] ✅ PASS
