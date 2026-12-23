# Local PostgreSQL Password Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Automatically protect Linux passwords and retain unattended startup.
**Architecture:** Parse intent without writes, validate inputs and acquire the agent store lock. Stage a clean YAML replacement, commit and verify the local pair, then remove the password entry before the initial login.
**Tech Stack:** Go 1.27.1, yaml.v3, pgx v5, x/sys, Badger v4, OpenSpec superpowers-bridge.
**Spec:** `openspec/changes/protect-local-postgres-password/design.md` and adjacent `specs/*/spec.md`.

## Global Constraints

- English only. Work in the existing main checkout. No staging, commits, archives, new dependencies or sandbox launches. Use ephemeral private fixtures.
- Linux only for automatic storage. Keep CGO_ENABLED=0 and non-Linux legacy behavior. Fail local errors with 78 before login. No secrets in diagnostics or driver DSNs.
- Nonempty inline input wins, followed on Linux by either private file, then legacy PG_PASSWORD and driver defaults. No local failure can fall through.
- The controller updates VERSION once to 0.19.0 and checks it before implementation review. Every task ends with self-review and independent specification and quality review of the unstaged changes.

## Review Focus

- YAML flow mappings, comments, aliases and concurrent changes must never leak or silently alter other settings.
- Read-only settings and linked or unsafe paths must survive failed migration.
- Interrupted rotation must be retryable with the original YAML.
- Partial or tampered local state must prevent every login, including environment fallback.
- A database change keeps the password and changes the history source. A role change must stop reuse.

---

## Task 1: Agent config and safe replacement

**Files:** `internal/config/config.go`, `internal/config/credentials*.go` and corresponding tests.
**Interfaces:** Add `InlinePassword bool` to `PostgresConfig` (excluded from direct YAML decoding). Expose `func (cfg *AgentConfig) PreparePasswordImport() (*PasswordImport, error)` with `Commit() error` and `Close()` for cleanup. Called only for inline Linux input. Do not change credentials or the original file during parsing or preparation.

- [x] Test absent, empty, inline and environment-only passwords and preserve the source of the selected value.
- [x] Run `go test ./internal/config -run Password` and confirm failure. Use real YAML nodes. Preserve non-Linux inline behavior and the original config digest for import.
- [x] Add failing TestPasswordImport for multiline and flow YAML, rotation, comments, unsafe alias/merge use, a changed input, read-only files, links, abort and cleanup. Check `!strings.Contains(string(data), "sentinel")` and reload the rewritten file.
- [x] Implement safe owner-writable single-link regular file checks, writable directory and sanitized 0600 same-directory temporary output. Use yaml.v3 nodes, guard against extra documents and ambiguous inputs, validate roundtrip, preserve unrelated semantics and comments. Recheck the unchanged original before rename, sync parent, never leave a plaintext copy. Guard permission changes even when tests run as root.
- [x] Run `go test ./internal/config` and inspect the diff. Report RED/GREEN evidence.

## Task 2: Authenticated credential storage and maintenance

**Files:** `internal/store/credentials*.go`, `internal/store/segment_catalog.go`, `internal/store/housekeeping.go`, `internal/selfmon/disk_linux.go` and focused tests.
**Interfaces:** Add `func (db *Segments) ResolvePassword(p config.PostgresConfig) (string, error)` for use at startup under the acquired store lock. Return legacy input unchanged when inactive. Non-Linux has no automatic import. Config exposes the `InlinePassword` flag. Keep errors safe for operator display.

- [x] Add failing TestLocalCredential cases. Verify a 32-byte key, file modes, private directory, empty and environment paths, restart, new random ciphertext, tampering, mismatched identity and explicit recovery. Assert `got == original` after changing only Database. Exercise a different machine via a testable private helper.
- [x] Run `go test ./internal/store -run Credential` and confirm failure. Use crypto/rand, crypto/hkdf with SHA-256 and a versioned purpose plus validated Linux machine ID, AES-256-GCM with random nonce, versioned envelope and unambiguous authenticated host/port/user. Never persist the derived key or machine ID.
- [x] Test unsafe mode, ownership, link, special file, interrupted publication, store re-open, rotation and unknown file behavior. Implement private 0700 root, .pg.k 0400, .pg.e 0600. Safely stage, synchronize, publish and re-read. Verify the saved password, allow deliberate recovery via new inline input, refuse unsafe paths. No auto-regeneration on read. Reject unknown root entries even after adding the reserved names. No raw errors.
- [x] Add a failing disk and housekeeping test with private files. Exclude them from size pressure, preserve normal self reporting and retention. Prove restart and unrelated history remain intact.
- [x] Run `go test ./internal/store ./internal/selfmon` and inspect the diff. Report RED/GREEN evidence.

## Task 3: Startup, pool and operations

**Files:** `cmd/yama/main.go`, `internal/postgres/postgres.go`, tests in both packages. Controller covers `README.md`, `docs/agent.md`, `docs/logging.md`, `docs/postgres-connections.md` and `configs/config.yaml.example`.
**Interfaces:** Call `cfg.PreparePasswordImport()` for inline Linux only and defer Close. After acquiring the store call `db.ResolvePassword(cfg.Postgres)`, then Commit for imports. Assign the selected value to `cfg.Postgres.Password` before source registration, opening and supervised reconnect.

- [x] Add failing tests for first start, wrong/server unavailable, restart, rotation, environment collision, lost files, binding failure with zero logins, and text/JSON redaction at error, info and debug. Prove the fake server receives the resolved value, including a replacement login. Verify legacy behavior.
- [x] Run `go test ./cmd/yama -run Credential` to observe failure. Implement startup flow, reporting a safe cause with file and field via one `startup_failed` at ERROR for config. Report `credential_imported` at INFO once after a successful rewrite. Preserve shutdown and login rejection counts.
- [x] Add a failing pool test asserting `!strings.Contains(poolCfg.ConnConfig.ConnString(), sentinel)` and correct password selection. Implement pgx field assignment while retaining driver defaults when no password is supplied. Avoid reading a driver passfile when an explicit password is selected.
- [x] Run `go test ./cmd/yama ./internal/postgres ./internal/collect`. Verify independent review and preserve all existing tests.
- [x] Controller updates operator material and checks an isolated start, restart, rotation, read-only rejection and recovery. Run `make build`, `make check-version`, `make lint`, `make test`, targeted race tests, Windows cross-build, git whitespace checks and `openspec validate --all --strict`. Resolve full review findings. Leave verification, retrospective, archive and the single commit for explicit approval.

## Task 4: Short private names and YAML with no replacement field

**Files:** `internal/config`, `internal/store`, `internal/selfmon`, `cmd/yama`, and their tests. Controller owns docs, examples, OpenSpec, version, smoke and final checks.
**Interfaces:** Preserve the import and resolution APIs. Remove the explicit password source setting, related parser, state and special diagnostics. No extra file or flag. Use `postgres.password` for credential errors. Keep alias redaction, strict decoding and safe stage/verify/commit behavior.

- [x] First update the tests to require `.pg.k` for the 0400 key, `.pg.e` for 0600 ciphertext, and only their exact `.tmp` stage names. Verify startup, rotation, interrupted retry, size exclusion and unknown object rejection. No prior review format support.
- [x] Require the sanitized file to contain neither the password nor any credential reference. Test exact removal of a single password line in ordinary block YAML (include CRLF, indentation, blank lines, quoted scalars with punctuation, comments), safe handling of flow and multiline input and no leftover secret. Preserve unrelated settings and comments. A trailing inline comment on the deleted password line can disappear. Ensure re-entry by adding only the password, restart, before-login behavior and unsafe failures.
- [x] Verify the red cases, then implement narrowly. Prefer retaining original bytes outside a simple block entry, with YAML node validation of the result. For complex forms use safe removal with validated YAML roundtrip. Preserve protection against aliases, merges, changes on disk and partial writes.
- [x] Select local credentials from files alone. Fail closed with 78 for one missing file, incomplete stages without a usable pair and any unsafe/corrupt state. With no files, preserve legacy PG_PASSWORD, pgx defaults and passwordless behavior, including after removal of both files. Test the distinction with the login fixture.
- [x] Run `go test ./internal/config ./internal/store ./internal/selfmon ./cmd/yama`, review and report. Controller will run the full release checks and independent review.
