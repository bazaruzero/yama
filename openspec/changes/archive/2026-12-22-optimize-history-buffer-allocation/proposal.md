## Why

Refreshing several history panels repeatedly grows temporary value buffers in
the agent. Operators see an increase in resident memory even while collection
volume and live Go heap remain steady.

## What Changes

- Estimate a bounded initial capacity during each nontrivial history scan.
- Reuse that storage across pages of the same stream, including scalar, text,
  snapshot, host and self history. Keep sparse and point reads inexpensive.
- Compare allocation per refresh and resident memory under matched workloads.

## Non-Goals

No YAML option, shared pool, process memory enforcement, new diagnostics,
changes to page boundaries or changes to the web client.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `metric-storage` adds a resource-use requirement for history reads.

## Impact

Version impact: patch

This compatible fix reduces excess memory use during repeated history reads.
Both binaries move from 0.17.0 to 0.17.1. HTTP routes and JSON, YAML settings,
CLI flags, on-disk data, metric semantics, logging and dependencies remain
unchanged.
