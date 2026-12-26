## Purpose

Select the transport for the existing dashboard listener.

## ADDED Requirements

### Requirement: Dashboard HTTPS settings

The frontend SHALL accept an optional top-level `https` mapping. Omission
SHALL preserve HTTP on `ui.listen`. Presence SHALL require `server_cert`
and `server_key` and allow `ca_cert`. All supplied paths MUST be nonblank
YAML strings. The frontend SHALL resolve relative paths from the directory
containing the system YAML and preserve absolute paths. It SHALL protect
all three files from log creation, rotation and maintenance.

#### Scenario: Load a private deployment from another directory
- **WHEN** the dashboard receives a relative chain path and CA path and an absolute key path with a custom config path
- **THEN** it uses the two files relative to the config and the key at its absolute path

#### Scenario: Reject ambiguous configuration
- **WHEN** the mapping is empty, incomplete, null or malformed, contains an unknown or duplicate field, or has an empty, null or non-string path
- **THEN** startup fails with a nonzero status naming the system file and offending setting before serving any requests

#### Scenario: Protect TLS inputs at startup
- **WHEN** the selected active dashboard log or a support file would collide with a TLS input
- **THEN** the dashboard refuses to start and leaves that input intact

#### Scenario: Keep TLS inputs out of archive maintenance
- **WHEN** a TLS input matches the name of an older closed archive or a compression target
- **THEN** maintenance skips that file without modifying it or interrupting service

### Requirement: Validate the server identity before serving

The frontend SHALL require a readable PEM server certificate followed by
any supplied intermediates, a matching unencrypted PEM private key and
a currently valid non-CA leaf whose extended key usage, if present,
permits server authentication. With `https.ca_cert` it SHALL verify the chain for
server use against the supplied PEM trust anchors. Without it the frontend
SHALL allow a matching pair without requiring local issuer trust.

#### Scenario: Serve an externally managed chain
- **WHEN** a valid pair is configured without a CA file
- **THEN** startup succeeds without installing any trust anchor on the server

#### Scenario: Use a private issuer
- **WHEN** a server chain includes an intermediate issued by the configured private CA
- **THEN** startup accepts the chain

#### Scenario: Protect the signing identity
- **WHEN** the configured pair belongs to a CA or a certificate restricted to client authentication
- **THEN** startup rejects it even if no CA verification file is provided

#### Scenario: Invalid TLS material
- **WHEN** an input is unreadable or malformed, the key does not match, the leaf is outside its validity period or the configured CA cannot verify it
- **THEN** the process exits nonzero before binding or reporting readiness with a safe diagnostic identifying the system file and relevant fields
