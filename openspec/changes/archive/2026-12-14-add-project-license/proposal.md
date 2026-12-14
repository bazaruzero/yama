## Why

DBAs and vendors need explicit terms for using, modifying and sharing
YAMA. The repository has no project license, and the bundled OpenSpec
schema lacks its upstream MIT notice. A user of a hosted fork should also
be able to find the source obligations for that service.

## What Changes

- Include the official GNU AGPL v3 text in the root `LICENSE`.
- Identify the grant as `AGPL-3.0-only` in `README.md` and link to both
  the license and `THIRD_PARTY_NOTICES.md`.
- Document the terms of bundled third-party files and the dependencies
  of the two standard Go builds, including upstream notices.
- Explain license maintenance and the default branch for new work in
  `AGENTS.md`. Align the bridge workspace instructions with this guidance.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `project-documentation` adds discoverable licensing, third-party
  attribution and guidance for agents maintaining the project.

## Non-Goals

No commercial exceptions, custom license restrictions, source headers
across the tree, runtime features or release automation.

## Impact

Only repository documentation and OpenSpec artifacts change. There are
no changes to the agent API or JSON, YAML fields, CLI flags, storage,
build dependencies or dashboard behavior.
