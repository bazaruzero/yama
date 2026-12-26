## Why

DBAs opening a remote dashboard currently need another service to protect
browser traffic. They need direct HTTPS with their own certificate and a
repeatable local setup that can exercise the same path.

## What Changes

- Add optional HTTPS on `ui.listen` with a strict `https` mapping, a server
  certificate chain and key, and optional CA verification at startup.
- Enable HTTPS for the sandbox. Generate a reusable private CA and a
  matching server certificate before launch. Provide a certificate-only
  command and keep generated material outside version control.
- Explain server deployment, client trust, certificate replacement and
  rollback. Align sandbox checks with the current single-agent layout.

## Non-goals

No agent transport or PostgreSQL changes, client certificates, access
control, automatic trust installation, second listener, redirects,
certificate hot reload or production CA management.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` adds strict HTTPS settings and protected file inputs.
- `web-dashboard` adds direct HTTPS, safe startup and transport diagnostics.
- `project-documentation` adds HTTPS deployment and certificate provisioning
  guidance and updates the sandbox listener example.

## Impact

Version impact: minor

The optional mapping preserves existing YAML and HTTP behavior when
omitted. Both binaries advance from 0.35.0 to 0.36.0. Existing routes,
API JSON, CLI flags, storage and metric semantics are unchanged. No agent
upgrade is required. The sandbox URL switches to HTTPS on port 19269.
The dashboard uses the Go standard library. Only the sandbox launcher
needs an installed OpenSSL command. No modules or assets are added.
