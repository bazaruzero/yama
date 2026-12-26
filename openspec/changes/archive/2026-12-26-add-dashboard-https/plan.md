# Dashboard HTTPS Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development
> to implement this plan task-by-task.

**Goal:** Let DBAs serve the dashboard directly over HTTPS and reproduce
a verified connection in the current sandbox.

**Architecture:** Use an optional strict mapping to select the transport
on the existing listener. Resolve and protect file inputs before log
maintenance and load the certificate once before serving. Use an isolated
sandbox issuer with a certificate-only entry point.

**Tech Stack:** Go 1.27.1, net/http, crypto/tls, crypto/x509, existing
yaml.v3 and logging packages, Bash and the OpenSSL 3 CLI for the sandbox.

**Spec:** [Design](design.md) and [configuration](specs/ui-config/spec.md),
[dashboard](specs/web-dashboard/spec.md) and
[documentation](specs/project-documentation/spec.md) deltas.

## Global Constraints

- Use English, the existing main checkout, no new Go dependencies and CGO_ENABLED=0 builds.
- Keep the current listener, handlers, HTTP defaults, server-side agent requests and ten-second graceful shutdown.
- No raw TLS errors, sensitive values or key contents in logs. Never install trust or commit certificates or keys.
- Work test-first with real temporary inputs. Never run the shared launcher or signal existing processes. Use only isolated copies with the certificate-only path and guard any process control in tests.
- The controller sets VERSION once to 0.36.0 before the full suite. Leave work unstaged. One commit follows explicit approval, verification, retrospective and archive.

## Review Focus

- A partial mapping or a bad certificate must fail before readiness.
- Relative paths must work from another directory and be protected from managed logs.
- An issuer mismatch must reject the chain without exposing private input.
- HTTP on the TLS socket must never return dashboard data or disable later connections.
- Renewing a server certificate must preserve the private CA and refuse broken issuer state.

---

## Task 1: Native dashboard HTTPS

**Files:** `internal/web/config/{config,agents}.go`, new
`internal/web/config/https_test.go`, `cmd/yama-web/main.go`,
`cmd/yama-web/https.go`, `cmd/yama-web/https_test.go` and the existing
`cmd/yama-web/logging_test.go` serve call as needed.

**Interfaces:** `SystemConfig.HTTPS *HTTPSConfig` with string fields
`ServerCert`, `ServerKey`, `CACert`. `LoadSystem(path)` parses settings
without requiring generated files. `LogInputs` includes resolved paths.
The command loads a `*tls.Config` or nil before bind. Use the existing
`run` lifecycle and carry the transport into `serve`.

- [x] Add `TestHTTPSSettings` for omission, mixed relative and absolute inputs, overrides of the current directory, unknowns, duplicates, nulls, empty strings, wrong types and incomplete pairs. Exercise `LogInputs`. Observe the unknown mapping failure with `go test ./internal/web/config -run HTTPS`.
- [x] Parse an optional strict `https` map using `systemFields`. Require `server_cert` and `server_key`, allow `ca_cert`. Resolve against the original system file and include in protected paths. Run `go test ./internal/web/config`.
- [x] Add table-driven command tests using temporary Go certificates and a loopback listener. Cover a complete chain including an intermediate, optional CA, unrelated issuer, unreadable or malformed files, key mismatch, invalid dates, collision safety and no readiness on failure. Capture text and JSON diagnostics at error, info and debug. Observe failures with `go test ./cmd/yama-web -run HTTPS`.
- [x] Implement server pair loading, leaf dates, intermediate parsing and optional CA chain verification for server use. Use `startup_failed` with component `config`, safe config file and setting names. Test against invalid files without relying on raw library errors.
- [x] Exercise `run` with HTTPS, trusted client, no client certificate, directory, dashboard and a local asset. Reject plaintext and legacy TLS then verify another HTTPS request and clean shutdown. Verify `ready` scheme for both transports. Observe red before changing serving.
- [x] Serve using preloaded TLS with minimum TLS 1.2 and a 10s HTTPS header and handshake limit. Keep scoped server diagnostics and HTTP behavior. Run `go build ./cmd/yama-web` and `go test ./internal/web/config ./cmd/yama-web`. At this checkpoint the baseline `TestDashboardExamples` still targets removed files. Report the result for independent review.

## Task 2: Sandbox provisioning and deployment

**Files:** `sandbox/run.sh`, `sandbox/configs/webui.yaml`, `.gitignore`,
new `sandbox/https_test.go`, `grouped_examples_test.go`,
`cmd/yama/check_test.go`, `cmd/yama-web/logging_test.go`,
`internal/config/{self,session}_test.go`, `configs/webui.yaml.example`,
`README.md`, `docs/{README,dashboard,development,logging,metrics}.md`.

**Interfaces:** `bash sandbox/run.sh --certs-only` produces
`sandbox/tls/{ca.crt,ca.key,server.crt,server.key}`. Optional
`YAMA_WEB_HOST` adds one DNS name or IPv4 address. In the sandbox
`https.server_cert`, `https.server_key` and `https.ca_cert` point to
`../tls/server.crt`, `../tls/server.key` and `../tls/ca.crt`.

- [x] Test a temporary sandbox copy with guarded process tools. Never execute the original launcher in tests. Verify the CA signature, server purpose, localhost, 127.0.0.1, ::1 and optional DNS and IPv4 names, private modes, reuse, repair, invalid issuer and unsafe input failures. Verify red with `go test ./sandbox`. Keep Go-only builds portable when Bash or OpenSSL is unavailable.
- [x] Retarget stale checks to the files under `sandbox/configs/` from the sandbox working directory. Consolidate obsolete two-agent and template assertions into the current `agent-example` Workload fixture. Retain applicable SQL, graphs, housekeeping, session, storage, listener and logging assertions. Assert HTTPS paths before enabling the mapping. Verify red with `go test . ./cmd/yama-web -run 'Sandbox|DashboardExamples'`.
- [x] Add provisioning before normal build and process control. Use owner-only generated state, validate and reuse the CA pair, check SANs, server use, key match and expiry before reuse. Renew within seven days or on mismatch. Reject partial CA state, invalid host syntax and provisioning errors. Ignore `/sandbox/tls/`. Configure the existing loopback dashboard and leave agent settings alone.
- [x] Verify `bash -n sandbox/run.sh`, `go test ./sandbox . ./cmd/yama ./cmd/yama-web ./internal/config` and `git check-ignore sandbox/tls/ca.key`. Confirm certificate-only use does not launch services.
- [x] Document 0.36.0+, the commented mapping in the public example, private trust and SANs, full chain, restart, rollback, safe errors, browser and agent boundaries, launcher scope, current paths, certificate-only mode and verified curl checks. Point the Workload setup in docs/metrics.md at the actual HTTPS sandbox and keep credentials out of the examples. Review the scoped diff.

## Task 3: Maintainer feedback on the section name

**Files:** The configuration parser and command tests from Task 1, the
sandbox and public YAML files, example tests, README and dashboard guide
from Task 2.

- [x] Exercise the `https` mapping and reject a misspelled section in `TestHTTPSSettings`. Observe the configuration failure before changing the parser.
- [x] Use `SystemConfig.HTTPS`, `HTTPSConfig` and `https.*` diagnostic paths. Align the examples and guide. Keep the existing HTTP scheme, agent requests and log component.
- [x] Run `go test ./internal/web/config ./cmd/yama-web . ./sandbox`, repeat the HTTPS check and review the change before finalization.

## Acceptance

The controller runs the checks in tasks.md section 3, verifies the built
dashboard with an isolated copy of the sandbox, and requests independent
full-diff review. Stop at maintainer review with the change active.
