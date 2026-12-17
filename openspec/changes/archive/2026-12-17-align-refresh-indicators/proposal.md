## Why

Operators cannot tell when a manual dashboard refresh or a custom period
is still loading. On Agents, the arrows are always visible and rotate
even during background checks. The controls give inconsistent feedback.

## What Changes

- Show only the label at rest. During a manual load, replace the label of
  the initiating Refresh or Custom period Apply with centered rotating
  arrows, preserving dimensions and accessible names.
- Restore the label after the last associated request ends, including
  errors and cancellations. Keep automatic work visually quiet.
- Cover Agents, the dashboard and standalone charts with browser tests
  and update the operator guides.

## Non-Goals

Keep the existing check schedule, request selection, concurrency, error
messages, keyboard behavior and auto-refresh interval editor.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` adds a requirement for progress feedback on manual
  actions, refining the directory check, refresh and period controls.

## Impact

Version impact: patch

This fixes inconsistent feedback on existing controls. The shared product
version moves from 0.5.0 to 0.5.1. HTTP routes and JSON, YAML configuration,
CLI flags, on-disk storage and metric semantics are unchanged. No newer
agent capability or migration is required.

The change affects embedded templates and assets in `internal/web/server`,
their tests and the dashboard guides. No new dependencies, probes or
diagnostics are needed. Logging in both `yama` and `yama-web` is unchanged.
