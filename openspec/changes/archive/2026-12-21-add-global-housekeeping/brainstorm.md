# Housekeeping for the whole agent

Starting commit `41feac6be92c1370af8d4f694eb1c925c141c1cc` on main, version 0.14.0.
Keep the change active and uncommitted after implementation for DBA testing.

## What the DBA needs

A monitoring agent shares a host with PostgreSQL. An operator should be
able to give several agents one parent directory, set a disk budget per
agent and keep recent evidence without periodically deleting a whole day
of samples or making the monitored workload compete with large sweeps.

The current self sampler deletes batches of keys. PostgreSQL history grows
indefinitely. The Linux disk chart already measures allocated blocks.
The separate logical counters are useful for comparing sources, but a
fall in their sum says little about when the filesystem gets space back.

## Choices made in discussion

- The DBA accepts a brief 5–10% overshoot to keep collection running.
  Aim for that under the expected load. File growth, in-flight reads and
  Badger flushes prevent an absolute byte guarantee.
- Use B1, independent Badger segments. A single store would make reads
  easier but delayed reclamation could provoke repeated destructive
  sweeps. A custom immutable archive would add a second storage format.
  Retiring a closed segment gives predictable work and small increments.
- Typical installations use 1–2 GB, with installations around 10 GB
  plausible. Keep the number of open historical stores bounded.
- Use top-level `housekeeping.enabled: true`, `retention: 30d`,
  `retention_max_size: 1GB` and `check_interval: 5m` by default.
  The switch is independent of self-monitoring. Keep log rotation separate.
- Resolve `storage.data_dir/yama-{agent.name}` for each agent.
  Choose upgrade A. Start fresh and leave the old flat store alone.
  No import, migration command or deletion of previous data.
- Include sequential history reads and removal of duplicate full arrays
  in this change. The subsequent discussion of agent-side averaging,
  rollups, new chart options and a plot endpoint ended in deferral.
  Preserve raw readings and the current dashboard calculations.

## Implementation choices for review

Use short-lived read references and a small shared read-only cache.
Rotate actual history by size or time even with deletion disabled.
Hide expired history at the read boundary and retire complete segments
only. Keep original timestamps for sparse state so an unchanged role
can still be shown. Protect source identities and crash recovery data.
Use existing disk and logical charts and safe operational logs.
During review the DBA requested four built-in Housekeeping panels, two
Badger Disk Usage guides and live cleanup status. Collect observations
from the worker, without new database probes. Keep PostgreSQL graphs and
the raw history path unchanged.

A late result can belong to an earlier cycle. Plan for rotation boundaries,
mixed source history, a crash during deletion and a long reader that pins
the oldest segment. Measure the effect on collection and full-range reads
before handing the work to the DBA.
