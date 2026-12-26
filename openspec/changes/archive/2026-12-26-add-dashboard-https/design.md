## Context

`yama-web` validates system settings, reserves input paths before log
maintenance, loads graphs, binds one socket and reports readiness. Its
handlers use same-origin requests. The sandbox runs from `sandbox/`
with YAML under `configs/` and a single `agent-example` backend.

## Goals / Non-Goals

Serve the entire dashboard directly over HTTPS, preserve existing HTTP
deployments and reproduce the setup with a local issuer. Leave browser
trust, user authentication and production certificate issuance to the
operator. Preserve the agent HTTP API and all existing routes.

## Decisions

1. Keep one address. Omit `https` to preserve defaults and proxy setups.
   When present, require nonblank string paths `https.server_cert` and
   `https.server_key`. Allow `https.ca_cert` for an explicit issuer check.
   Reject nulls, unknowns and duplicates like other system settings.
   Resolve paths beside the original system YAML, preserving absolute
   paths. Include all TLS inputs in the existing log collision checks.
2. Parse settings first. Load the PEM pair once before bind and readiness.
   Require a matching key, parseable chain and a currently valid server leaf.
   When a CA file is supplied, verify server use with its roots and the
   presented intermediates. Without it, leave trust to clients so private
   chains work without modifying host trust. Clients check the URL hostname.
   Never send the CA key or configure mutual TLS. Use standard Go TLS with
   a TLS 1.2 floor, a ten-second HTTPS handshake/header timeout, existing
   handlers, log failure path and ten-second graceful shutdown.
3. Use existing ERROR `startup_failed` with component `config` and safe
   system file and field context on TLS input failure. Keep the existing
   `logging_failed` path for log collisions. Add `scheme` to the INFO
   `ready` dashboard event. Route handshake errors through sanitized
   HTTP diagnostics. Startup failures exit once. No new access logs,
   repeated notices, recovery events, probes or agent diagnostics.
4. Generate a dedicated private CA and server leaf using OpenSSL in
   ignored `sandbox/tls/`. Use an owner-only directory and private keys.
   Reuse valid files, replace a missing, mismatched, expiring or unsuitable
   leaf and stop on damaged CA state. Cover local addresses and an optional
   operator-supplied DNS name or IPv4 address. A certificate-only mode
   allows preparation before launch without process control or database
   access. Run all preparation before the existing shared process stop.

## Risks / Trade-offs

- Browser warnings persist without matching names and client trust.
  Document a verified request and distribution of only the public CA.
- A long-lived sandbox issuer can sign other names. Protect the key,
  restrict trust to test clients and require explicit CA replacement.
- The upstream sandbox layout changed in `e7fb333`. Retarget the six
  stale tests to the current Workload configuration. Preserve applicable
  graph, SQL, storage, logging, session and template checks. Keep the
  shared launcher out of automated process tests.

## Migration Plan

Deploy 0.36.0, supply a PEM leaf followed by intermediates and the
matching unencrypted key, configure the mapping, restart and verify the
HTTPS URL. Restart after replacing inputs. To downgrade, remove the
mapping, restore the previous transport and update links and probes.
Keep plain HTTP restricted to trusted networks or a TLS proxy.

## Open Questions

None. The maintainer will review the applied change before archival.
