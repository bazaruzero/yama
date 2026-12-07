## Why

A dashboard can combine measurements from two PostgreSQL sources when an agent changes targets and reuses its data directory. The operator sees one timeline and may attribute older activity to the wrong system. DATA-01 gives each observation durable source identity and shows the deployment context where the operator reads the chart.

## What Changes

- Derive the source from the effective PostgreSQL host, port, and database. Scope collection and time-range reads to that identity in Badger.
- Preserve source-less history separately. Returning to a known source restores its attributed history.
- Add read-only source discovery and source-bound metric requests. Keep the point array format and make requests without a source use the current source.
- Show **Web UI**, **Agent**, and **Metrics source** in the dashboard and standalone chart headers.
- Bind panel loads, reusable zoom samples, and chart links to a verified source. A live view can follow a detected switch with a visible notice. A saved link for a different source requires an explicit switch.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` defines which effective connection fields determine identity.
- `metric-collection` binds scalar and multi-series observations to the collecting source.
- `metric-storage` persists source descriptors, scopes history queries, and preserves legacy records.
- `metric-api` exposes the current source and enforces source-bound reads.
- `ui-config` defines the effective agent endpoint used as dashboard display context.
- `web-dashboard` displays the three roles and keeps panels, links, refresh, and zoom scoped to their source.

## Impact

Both binaries require an upgrade for verified chart provenance. The agent creates additional Badger keys alongside existing records. Current-source charts can start without older points because historical source-less rows remain unassigned. Existing YAML syntax, CLI flags, and the timestamp/value JSON array continue to work. Mixed-version handling and deployment are described in the design.

## Non-goals

Archived-source browsing belongs to DATA-03. Dynamic metric families and counter rates build on this identity in later changes. This scope excludes physical cluster discovery, source merging, concurrent collection from several targets, and runtime configuration reload.
