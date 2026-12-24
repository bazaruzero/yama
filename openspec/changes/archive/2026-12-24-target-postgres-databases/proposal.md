## Why

Many PostgreSQL statistics describe a single database. A DBA needs
to collect several such views without deploying extra agents, breaking
the server's connection budget or joining observations for different
databases when a job changes.

## What Changes

- Add an optional database name to each standalone metric or group.
- Reuse SQL definitions, scheduling and sessions under one connection
  ceiling. Report database-local failures independently.
- Protect each published history against a change of target within
  the same configured source and explain how to roll out the option.

## Non-Goals

No automatic discovery, distributed transactions, per-database credentials,
additional connection pools with separate budgets, cross-server routes,
new polling schedule or new HTTP endpoints.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` — choose one database for a top-level job.
- `metric-collection` — route sessions and contain local refusals.
- `metric-storage` — guard persisted names within each source.
- `agent-logging` — diagnose target failures under the parent job.
- `project-documentation` — show how to share SQL and safely change targets.

## Impact

Version impact: minor

The YAML field is optional. The original source tuple, HTTP routes,
JSON, CLI, metric names, measurements and legacy history remain valid.
Default-only storage retains its current format. First use of another
database opts the agent directory into a newer catalog. Back it up first.
An older agent needs a restored backup or a new directory. Use fresh
names for changed targets. The shared version advances from 0.28.0 to 0.29.0.
No new third-party dependency is needed.
