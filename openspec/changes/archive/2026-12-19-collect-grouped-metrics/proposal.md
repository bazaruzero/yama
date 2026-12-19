## Why

A DBA can see a lock on a totals chart without its matching detail. The sandbox currently samples activity six times per cycle. One result should supply related observations even when other jobs run concurrently.

## What Changes

- Add opt-in `type: group` jobs with one schedule and a list of typed outputs.
- Accept one SQL row containing native scalar values and JSONB objects. Validate and publish the whole observation atomically under existing series names.
- Use one materialized activity query in the sandbox, expand abbreviated names, align both dashboards, and document configuration, failure handling and history.

## Non-goals

No automatic SQL rewriting, cross-session snapshots, history rewriting, additional probes or chart aggregation changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` modifies metric configuration and adds strict grouped outputs.
- `metric-collection` adds one-row group execution, validation and scheduling.
- `metric-storage` adds atomic source-bound publication.
- `agent-logging` adds group attribution under existing incident and statistics rules.
- `project-documentation` adds working examples and migration guidance.

## Impact

Version impact: minor

The opt-in YAML capability advances both binaries from 0.10.0 to 0.11.0. Existing definitions, metric semantics, CLI flags, HTTP routes, JSON and Badger encodings remain compatible. Only an upgraded agent can read grouped definitions. The dashboard consumes existing API formats. The example rename starts new histories for renamed metrics. Retain old output names, SQL aliases and graph references for continuity. No new dependencies.

Baseline commit `2bc8531cc4d8526266a33ab132214f58a56fc9bc` passed `make test` before this decision.
