## Context

A group already validates one complete row and publishes text values
and dynamic snapshots atomically. A successful empty snapshot breaks
member continuity. An absent poll extends the interval instead. The
agent knows the selected version and role before SQL, and the dashboard
can read source-pinned scalar state through a cutoff.

## Goals / Non-Goals

Show why data is missing when there is evidence, preserving actual zeros
and accessible members. Keep strict required publication. Do not infer an
outage from a gap, add a poll, accept free-form reasons or make the display
depend on self monitoring.

## Decisions

- A dynamic output may bind `status_metric` to a unique mandatory text
  sibling. Both columns must be present and typed. Represent unavailable
  data by an empty JSONB object with a specific state. Use `empty` for
  an actual successful empty result, `ok` for a populated result,
  `partial_privileges` for a readable subset and `checksums_disabled`,
  `insufficient_privileges` or `unavailable` for justified absences.
  Require consistent payloads. Preserve atomic validation and storage
  including a later recovery. Keep SQL NULL and JSON null invalid.
- Record a separate timestamped indication for a confirmed version or
  role exclusion, unknown version or role, a failed poll, or explicit
  permission failure. Keep the reason in the bound text history only.
  No extra SQL, failed-job observations, synthetic success or metric
  incidents for selection decisions. Use the verified source, order
  transitions and keep storage work bounded outside scheduler locks.
- A family graph opts in with the companion name. Use the latest state
  through the selected end. Show its actual timestamp separately from
  the inspection time. Never copy arbitrary response text into the UI.
  A missing or failed optional read leaves data intact, but a source
  conflict invalidates the view. Use verified refetch for range changes.
  Keep the history-independent legends and ages of existing observations.

## Risks / Trade-offs

New entries use ordinary retained source history. A last-known reason
is not proof of the state at every earlier point. Lost or interrupted
status writes can leave only older evidence, so display the timestamp.
Keep logging, role selection and failure repetition independent from
the data value. Do not expose SQL, private row values or connection data.

## Migration Plan

Add status text siblings and graph bindings together. The checksum query
reads the actual checksum setting. The size group evaluates privileges
before reading sizes and retains readable databases at the same five-minute
cadence. Use the existing size family and remove bindings before reverting
the queries. The former agent and dashboard can read the retained data.
