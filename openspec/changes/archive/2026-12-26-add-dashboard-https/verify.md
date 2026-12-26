# Verification report

**Change** `add-dashboard-https`

**Verified at** 2026-12-26 08:09 UTC

**Verifier** Codex, following the bridge checks after maintainer approval
of the `https` section name and local completion on `main`.

## 1. Structural validation

- [x] `openspec validate --all --json` returned `valid: true` for the
  active change and all nine published specifications.
- [x] Strict validation passed for all ten items. The
  `superpowers-bridge` schema passed its own check.
- [x] `make check-version` confirmed the compatible minor version change
  from 0.35.0 to 0.36.0.

## 2. Task completion

- [x] OpenSpec reported `all_done` for 9 of 9 [tasks](tasks.md).
  All 14 [plan steps](plan.md) are complete.
- [x] `make build`, `make lint`, `GOFLAGS=-count=1 make test` and
  `go test -race -count=1 -p 1 ./internal/web/... ./cmd/yama-web` passed
  with the final configuration name.
- [x] Independent reviews covered each task and the complete change.
  Review fixes covered skipped certificate blocks, trailing data after a
  private key, log archive protection and inherited `CDPATH`.
  The final review of all 32 files found no outstanding issues.
- [x] Git whitespace checks covered tracked changes, the index and all
  13 new files. The additions are in English and contain no private keys.

## 3. Delta specification sync state

The following differences from the published requirements need synchronization
during archive.

| Capability | State | Changes |
| --- | --- | --- |
| [ui-config](specs/ui-config/spec.md) | Needs sync | Two new requirements for HTTPS settings and identity validation |
| [web-dashboard](specs/web-dashboard/spec.md) | Needs sync | Two new requirements for serving HTTPS and provisioning sandbox certificates |
| [project-documentation](specs/project-documentation/spec.md) | Needs sync | One new deployment requirement and two updates to logging and port guidance |

## 4. Design and specification checks

- `TestHTTPSSettings` verifies the optional `https` mapping, rejects the
  old draft spelling `http` as unknown and checks paths relative to the
  system YAML. `TestHTTPSLogConflicts` and `TestHTTPSArchiveProtection`
  cover active outputs and maintenance of closed files.
- `TestHTTPSStartup` rejects unreadable or malformed inputs, mismatched
  keys, unsuitable identities and incorrect issuers before readiness.
  It checks field names and redaction in text and JSON at three log levels.
  The built dashboard also accepted RSA and EC keys in PKCS#8 and their
  traditional formats, including CRLF files.
- `TestHTTPSLifecycle` verifies the intermediate chain, the HTTP default,
  the TLS 1.2 minimum, rejection of plaintext, later valid requests and
  shutdown. With a copied sandbox and a temporary agent fixture, curl
  verified TLS 1.2 and 1.3, localhost, a DNS name, the loopback IP, the
  Workload dashboard and 12 assets. An untrusted CA, a wrong hostname and
  plaintext all failed. SIGTERM completed cleanly.
- `TestCertificates`, `TestRepairServer`, `TestRejectBrokenIssuer`,
  `TestRejectUnsafeHost` and `TestIgnoreCDPATH` exercise isolated
  provisioning. The launcher reused the CA when replacing a certificate
  with one day left. No client trust store was changed.
- The dashboard reports the scheme in `ready` and uses existing sanitized
  startup and HTTP error events. Agent diagnostics, API transport and
  incident grouping are unchanged.
- Chrome passed 520 of 520 browser checks before the naming feedback.
  On the renamed build, the directory, graph categories, metric table
  and source history suites passed 127 of 127 checks. These browser
  fixtures exercise HTTP. The TLS checks used Go and curl.

The implementation matches the [design](design.md). No unresolved drift
remains.

## 5. Implementation evidence

The [isolated commit procedure](../../../../docs/development.md#isolated-commit-evidence)
preserved the approved single-commit history. In a disposable local clone,
the merge base with `origin/main` matched the recorded starting commit.
The bridge counted one commit and nine checked tasks. The clone was clean.
All 32 changed paths, file modes and blob contents matched the approved
checkout. The diff contained 1,739 insertions and 252 deletions.
The temporary clone was removed.

- Disposable range `e7fb3332a95cedf71cf5e89f66440d14a4d48a47..eb10c61653aa2fc62081ee83a567eec72f83c8ad`
- Reviewed tree `955cc7c1ad2397e3615dcb5468c0afcc950f1c68`

The working repository retained the original HEAD and empty index during
verification. The local commit includes the reports and archived requirements.
Publishing was outside the request.

## 6. Artifact locations

The [brainstorm](brainstorm.md), design and plan are in this change.
No Markdown files were found under `docs/superpowers/specs/`.

## 7. Deferred manual checks

No plan steps are marked deferred. The tests used temporary ports and
copies of the launcher in certificate-only mode. They did not run the
shared process stop, access a live PostgreSQL database or install client
trust. The [sandbox guide](../../../../docs/development.md#sandbox-https)
documents those operating boundaries.

## Overall Decision

- [x] ✅ PASS

Proceed to the retrospective, archive and single local commit.
