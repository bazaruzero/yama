## Why

Operators need to identify the agent or dashboard installed on a host
without starting a service. Contributors also need one repeatable way
to assign and check that identity throughout an OpenSpec review.

## What Changes

- Give both builds a shared root `VERSION`, starting at `0.1.0`. Record
  the source revision, local edits and independent HTTP API generation.
- Print this information on `--version` and log it at normal startup.
- Require one version decision per change. Check the resulting number
  against the starting point before handoff and again before archival.
- Explain deployment compatibility, version increments and approvals
  in the operator and contributor guides and OpenSpec instructions.

## Capabilities

### New Capabilities

- `product-versioning` covers the common build identity, offline CLI,
  startup record and automated version check. These span both programs
  and are outside the separate YAML and HTTP capabilities.

### Modified Capabilities

- `project-documentation` adds version discovery and maintenance guidance.

## Non-Goals

No remote discovery endpoint, agent directory column, compatibility
negotiation, automated tags, publication or changes to the schema bundle
version.

## Impact

Version impact: initial

The first numbered builds introduce `0.1.0`. The two entry points gain
an optional flag and an INFO record. Existing flags, HTTP v1 requests
and JSON, YAML, data formats, assets and dependencies stay compatible.
