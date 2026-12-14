## Why

A DBA trying YAMA has to navigate a long reference to connect the first
sample to a working chart. Operators returning to look up one setting
need a direct link they can share.

## What Changes

- Keep a product description, a runnable Quick Start and a link to the
  documentation in the root README.
- Publish a task index and detailed Markdown guides in `docs/`. Keep
  examples, defaults, limits, failure handling and contributor procedures
  discoverable. Correct stale guidance against the current implementation.
- Update the contributor setup link in the OpenSpec bridge guide.

## Capabilities

### New Capabilities

- `project-documentation` covers the first run and navigation to detailed
  guides. These reader workflows span both programs and sit outside the
  six existing runtime capabilities.

### Modified Capabilities

None. The requirements for `agent-config`, `metric-collection`,
`metric-storage`, `metric-api`, `ui-config` and `web-dashboard` stay intact.

## Impact

Markdown readers and bookmarks to former README sections are affected.
The agent API and JSON, CLI flags, YAML formats, on-disk storage, runtime
dependencies and build process stay unchanged.

## Non-Goals

No product changes, new configuration examples outside the guides, hosted
documentation site, changes to the bridge workflow or edits to past records.
