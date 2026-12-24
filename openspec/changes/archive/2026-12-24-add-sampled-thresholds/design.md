## Context

Database XID age is a family. A freeze limit is one setting shared by
every database on the source. Some PostgreSQL versions do not expose
the failsafe. The agent already has sparse scalar history with boundary
state, typed values and a source identifier.

## Goals / Non-Goals

Project a setting only during the period for which there is evidence.
Preserve the existing literal and query behavior. Avoid a new API, an
extra latest request, or a database query when opening a chart.

## Decisions

- Require exactly one threshold input. Reuse labels, styling and units.
- Read the scalar history endpoint with the requested source and range.
  Use its opening state and subsequent gauge writes. Validate complete
  paging, cursor progress, boundary consistency, type and order. Bound
  work across references, reuse duplicate reads and respect cancellation.
  Omit unavailable references individually. Source conflicts invalidate
  the combined view. Preserve existing history incident grouping and safe
  fields in yama-web. Collection diagnostics in yama are unchanged.
- Render effective horizontal spans and step transitions separately from
  the series. Constrain hit tests in time and value. Keep the static path
  intact. Use an exact source-bound request on range changes where the
  browser lacks verified step history, even if sample coverage is present.

## Risks / Trade-offs

Frequent unchanged readings are costly to page. Recommend changes_only
and explain the limit and unavailable status. Never render a truncated
prefix as a complete reference. Retention can remove old settings.
Different sources cannot share boundary state.

## Migration Plan

Move the freeze setting into a gauge in the existing age group and
reference a separately version-gated PostgreSQL 14+ failsafe gauge at
the same cadence. Keep 2147483647 as a literal. Older family history
may contain legacy labels, so use a distinct clean family for database
ages where continuity would otherwise mix definitions. Do not delete
history. Revert graph and query configurations together to roll back.
