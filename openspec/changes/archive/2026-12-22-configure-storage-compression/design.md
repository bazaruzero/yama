## Context

YAMA opens one writable Badger database and a bounded pool of read-only
historical databases. Each database can contain multiple sorted tables
(SSTs). Badger v4.9.6 records compression per table in its manifest.
The existing store inherits Snappy and puts values of at least 32 KiB in
the value log. The DBA wants to trade resources against retained history.

## Goals / Non-Goals

Keep Snappy for existing configurations and make the six approved modes
observable, testable and reversible. Keep the current record formats,
threshold, caches, accounting, retention policy and shutdown sequence.
Exclude whole-directory compression, live changes, forced compaction,
new dependencies and any PostgreSQL or dashboard configuration.

## Decisions

### D1. Select once at startup

Validate the optional string during strict storage mapping validation,
after housekeeping and before resolving the storage path. Distinguish
omission from null. Accept exactly `none`, `snappy`, `zstd-1`, `zstd-3`,
`zstd-6` and `zstd-10`. Report the file, full field and accepted values for
invalid selections without echoing input. Preserve duplicate and unknown
key diagnostics. Use the existing configuration startup failure and exit 78
before opening storage or connecting to PostgreSQL.

### D2. Keep the method on the segmented store

Pass the validated choice into the segmented opener. Keep the existing
two-argument opener as the Snappy path for default callers. Apply native
Badger options in the common segment options builder for new segments,
reopening the active segment (including failed rotation recovery) and
read-only handles. Use None, Snappy or ZSTD with level 1, 3, 6 or 10.
Old tables supply their own codec. Keep the existing positive block
caches even with compression disabled. Preserve error handling for
opening, writing, reading, rotating and closing. No new worker or timeout
is needed.

### D3. Confirm the effective setting

Extend the existing once-per-start INFO `storage_opened` event on
component `storage` with the canonical `compression_method`. Keep
`data_dir`, normal level filtering, startup error redaction, recovery and
independent statistics. No new repeat policy or probes. The agent HTTP
contract and all yama-web diagnostics stay unchanged.

## Risks / Trade-offs

- CPU and memory can increase during table creation, especially while
  rotation waits for a flush. Measure wall time, CPU, peak RSS, write
  latency, rotation, reads and restart alongside allocated disk space.
- The pinned Badger encoder initializes the Zstd level once per process.
  Use a fresh process per preset. One running agent owns one setting.
- Allocated space includes the value log, memtable WAL and metadata. Measure
  these separately and compare equal retained data with deletion disabled.
  Larger individual values would require a separate format change to compress.

## Migration Plan

Upgrade the agent, optionally edit the field and restart. Confirm the
INFO event and query history across a rotation. To revert to Snappy,
remove the field and restart. Remove the key before downgrading to 0.16.0.
Keep the same segmented directory. Existing closed tables age out through
normal housekeeping.

## Open Questions

None.
