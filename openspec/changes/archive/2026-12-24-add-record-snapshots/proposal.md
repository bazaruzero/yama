## Why

A vacuum, replication slot or subscription has several related fields.
Plotting each field separately can join different operations and leave
completed work in the current view. A DBA needs one typed snapshot and
access to earlier states.

## What Changes

- Accept a typed JSONB array as a records output of a PostgreSQL group.
- Validate, order and store one self-describing observation, including
  explicit empty snapshots, through existing scalar text history.
- Add a records table with a historical cutoff and paged inspection to
  the dashboard and standalone view. Provide a PostgreSQL progress example.

## Non-Goals

No per-field series, new storage engine, inferred completion on error,
new polling schedule, arbitrary HTML, query text or automatic privilege grants.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` — declare record fields and the row key in a group.
- `metric-collection` — validate complete arrays before publication.
- `metric-storage` — preserve canonical snapshots and filter changes atomically.
- `metric-api` — define the versioned payload on existing source-verified reads.
- `ui-config` — validate records panels with one input.
- `web-dashboard` — render whole typed snapshots and their history.
- `project-documentation` — document limits and a runnable progress example.

## Impact

Version impact: minor

New YAML types and a versioned inner payload are opt-in. Existing routes,
outer JSON, CLI, scalar type tags and Badger encoding remain unchanged.
Use a new metric name for each records stream. No rewrite of old data
is needed. Upgrade both programs before enabling the feature. The shared version advances from 0.27.0 to 0.28.0.
No new third-party dependency is needed.
