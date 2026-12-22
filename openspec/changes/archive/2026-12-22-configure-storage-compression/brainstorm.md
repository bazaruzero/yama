# Storage compression decisions

Starting commit `a484155cf1ea9a22c845750e2adbee7a6739f490` on `main` (YAMA 0.16.0).

The DBA wants control over the trade-off between disk use and the CPU and
memory available to PostgreSQL. The agent already uses Badger's Snappy
default. The useful comparison is with today's compressed history.

## Approaches discussed

- A single Zstd preset would keep the choice simple but would prevent
  testing higher compression on a particular host.
- The maintainer chose a fixed set of native presets. The four Zstd
  choices cover the four encoder modes in the pinned Go implementation.
  Exposing every numeric level would give several names to the same mode.
- Compressing individual large values would cover the value log too.
  That requires a new record format, decoding and recovery rules and
  changes to logical accounting. Keep it outside this change.

## Agreed behavior

1. Accept only `none`, `snappy`, `zstd-1`, `zstd-3`, `zstd-6` and
   `zstd-10` under `storage.compression_method`. Omission selects
   `snappy`. Reject even an explicit null, blank, mixed case or bare
   `zstd` and list the allowed choices on a configuration error.
2. Restart the agent to change how it builds SSTs. Read existing data
   across switches without migration or a forced rewrite. Keep the
   32 KiB value threshold, logical sizes and housekeeping rules.
3. Report the effective setting in the existing INFO `storage_opened`
   event. Leave log archives, HTTP and dashboard behavior alone.
4. Compare all six methods on representative YAMA data and publish
   the measurements with their limitations. The earlier table builder
   experiment used repeated values and cannot predict agent disk use.
5. Stop after apply for maintainer testing. Keep all changes unstaged
   until approval for finalization and one local commit.
