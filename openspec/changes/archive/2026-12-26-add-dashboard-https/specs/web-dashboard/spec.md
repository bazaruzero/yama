## Purpose

Protect direct browser connections and reproduce them in the sandbox.

## ADDED Requirements

### Requirement: Direct dashboard HTTPS

With `https` configured the dashboard SHALL serve only HTTPS with TLS 1.2
or later on `ui.listen`. It SHALL present the configured chain without
requiring a client certificate. Preserve same-origin pages, assets and
data, agent requests, startup with offline agents and graceful shutdown.

#### Scenario: Verified connection
- **WHEN** a client trusts the issuer and opens the dashboard under a name covered by the certificate
- **THEN** it can use the directory, dashboard and embedded assets over the same HTTPS origin even with an unavailable agent

#### Scenario: Reject plaintext
- **WHEN** a client sends HTTP to the HTTPS listener or uses an obsolete TLS version
- **THEN** it receives no dashboard content and the listener remains available for subsequent HTTPS requests

#### Scenario: Lifecycle diagnostics
- **WHEN** the dashboard starts with either transport at INFO or DEBUG
- **THEN** the existing `ready` event includes `scheme=http` or `scheme=https` and the bound address
- **AND** normal shutdown still allows ten seconds to drain requests

#### Scenario: Private errors
- **WHEN** TLS loading or a browser handshake fails
- **THEN** the dashboard uses safe ERROR diagnostics without PEM content, raw TLS errors or private input values and never falls back to HTTP

### Requirement: Sandbox server certificates

The sandbox launcher SHALL provision a private CA and signed server
certificate before stopping or starting services. It SHALL also offer
`--certs-only` without build, process control or database access. The
dashboard SHALL reference the generated server pair and public CA under
the ignored `sandbox/tls/` directory. Private keys MUST be owner-only.
The launcher MUST leave client trust stores alone.

#### Scenario: First launch
- **WHEN** the operator prepares certificates in a clean sandbox
- **THEN** the certificate is valid for server use at localhost, 127.0.0.1 and ::1
- **AND** an optional DNS name or IPv4 address supplied in `YAMA_WEB_HOST` is covered without changing the listener

#### Scenario: Restart or repair
- **WHEN** the operator repeats setup with valid files
- **THEN** the issuer and server pair remain stable
- **AND** missing, mismatched, expiring or incorrectly named server material is replaced using the same valid CA

#### Scenario: Provisioning fails
- **WHEN** the issuer is incomplete, invalid or unusable, the host input is unsafe or certificate preparation fails
- **THEN** setup exits nonzero without silently replacing the issuer, changing trust or stopping or starting services
