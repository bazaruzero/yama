## Context

The named and family chart paths already consume verified snapshots. The
agent stores cumulative counters. A delta belongs to a pair, not to the
configured polling cadence. A time divisor would change events into rates.

## Goals / Non-Goals

Provide counts for all PostgreSQL counter chart forms and preserve measured
zero. Keep named counters declarative as for rates. Do not add aggregation
across databases, named reset sources or extra database collection here.

## Decisions

- Validate `delta` with the strict graph Boolean decoder. Default to false.
  Allow one enabled transformation, reject tables and enabled OS deltas,
  and allow the same optional family reset gauge as for family rates.
  Invalid settings name the file, graph and field before startup.
- Clip to the source and range first. For named and multi series use the
  original adjacent points. For dynamic series use only adjacent successful
  frames with the same exact key. A rejected pair creates a gap. A new
  baseline is usable for the next pair. Keep observed bounds for inspection.
- Keep the original pair values for summaries. In a dense plot use the
  existing bounded sum reduction and retain partial coverage information
  through merges. A bucket with a reset, a missing or returning member
  or an empty frame can still contain valid counts. Distinguish incomplete
  sums from fully observed sums. Do not treat the initial selection baseline
  or a longer elapsed time alone as a reset. An entirely unobserved value
  stays absent.
- Preserve bounded source-checked local zoom. Recompute named differences
  inside the selection and clip aligned family results, dropping the first
  incoming pair. Keep existing fetch fallback and the same cancellation,
  deadline, splitting and family incident handling. The agent and logging
  contract do not change. Do not log samples, keys, SQL or credentials.

## Risks / Trade-offs

An aggregate can hide a reset that does not lower its value. A future
member-aware calculation can improve that signal. The initial Deadlocks
example uses the already recorded named counter and documents this limit.

## Migration Plan

Install yama-web 0.21.0 before using delta with existing agent histories.
Remove the new setting and restore cumulative units before downgrade.
No migration of raw observations is needed.

## Open Questions

None for the observed-pair contract.
