# Verification

**Change** `add-metric-sql-files`

**Verified** 2026-12-10 on local `main`, based on `9d28737`

## 1. Structural validation

`openspec validate --all --strict --json` returned seven valid items, covering the active change and all six main specifications. The validator issued informational notes on long requirement descriptions.

## 2. Task completion

OpenSpec Apply reached `all_done` with eight of eight tasks checked. The worktree transfer preserved the reviewed content. All 21 files matched the implementation worktree by SHA-256.

## 3. Delta specification sync

`agent-config` is the only affected capability. The sync updated **Agent configuration file** and **Metrics configuration file** and added **External SQL query files at startup**. The replacement blocks retain all 19 existing scenarios in the two requirements. The four unrelated requirements retain their content and order. The sync matches the delta, and `openspec validate --specs --strict --json` passed all six main specifications.

## 4. Design and implementation

| Behavior | Verification |
| --- | --- |
| Inline SQL and explicit `query.file` | YAML tests cover scalar and multiline strings, aliases, strict mapping fields, and disabled metric definitions. |
| Directory validation and confined reads | Linux tests with an unprivileged account cover search and read permissions, correct parent-component resolution, in-directory links, escape rejection, and non-regular files. |
| UTF-8 and file length | File tests cover LF and CRLF, optional BOM, blank or invalid data, 1,048,576 bytes accepted and 1,048,577 rejected. |
| Agent startup and collection | Config and in-process command tests cover all four metric types, enabled-only file dependencies, shared query text, edits across reload, and errors before storage or connection. The scheduler and stored metric identity follow their existing paths. |
| Startup logs | Tests verify INFO counts and DEBUG file metadata through the opt-in environment setting, with SQL contents excluded. |

TDD recorded failures before implementation. Independent review confirmed the configured-path and DEBUG corrections after regression tests. The final review reported no blocking findings.

## 5. Implementation checks

- `make lint test` passed in Debian WSL on `main`.
- `CGO_ENABLED=0 go build ./...` passed on `main`. The Apply stage also passed `make build` and cross-compilation for Windows on the matching content.
- The DBA confirmed the implementation works in a live check on `main`.
- The requested release sequence keeps the implementation in the reviewed working tree through verification. The local commit includes the implementation and archived change together.

## 6. Artifact routing

Design and planning files are in this change's OpenSpec directory. No design output was found under `docs/superpowers/specs/`.

## 7. Manual checks

The plan contains no deferred task markers. Live PostgreSQL acceptance is recorded from the DBA's confirmation.

## Decision

PASS. Apply is verified and `agent-config` is synchronized. The change is ready to archive.
