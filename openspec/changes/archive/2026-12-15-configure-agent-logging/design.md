## Context

The agent currently uses the default slog handler before loading the agent
configuration. The scheduler logs every successful job and times the entire
operation. One process targets one PostgreSQL source. A job may produce
multiple points or one empty dynamic snapshot. See brainstorm.md for decisions.

## Goals / Non-Goals

Provide bounded local logs and actionable diagnostics on main. Preserve query
contracts, scheduler semantics, read-only API, source identity, storage and
offline version inspection. Keep the web process, SQL scheduling, retries,
reload and publication out of scope.

## Decisions

1. Parse agent settings before creating the logger. Identify enabled SQL
   inputs before writing to a file. If sql_dir is set and metric definitions
   cannot be loaded, an incomplete list cannot establish a safe log path.
   Report the configuration failure on stderr before file setup. Use the
   selected output for subsequent SQL diagnostics. Keep strict nested YAML,
   explicit false and zero distinct from omission. Validate the YAML level
   and apply a nonempty YAMA_LOG_LEVEL last. Use positive seconds or Go
   durations, whole days for retention, decimal byte units and checked
   arithmetic. Do not expand unrelated duration syntax.
2. Build process-local synchronous slog loggers sharing one serialized
   destination. Use a filtered logger for events and a dedicated INFO
   path for stats. Format UTC timestamps with exactly three fractional
   digits. Filter sensitive diagnostics at their origin, retain safe codes,
   schema details and causes. Use a single instance label from agent.name
   or hostname and PostgreSQL port. Keep build identity on startup failures
   even before a destination is usable. --version bypasses the entire path.
3. Before creating log directories, check the existing SQL directory and
   guard against writing to either input YAML or an enabled SQL file.
   Resolve the actual parent consistently for append, rotation and
   maintenance. Publish only a complete age marker so interruption during
   initialization cannot prevent restart. Rotate on the first write that
   exceeds the size, reaches the interval or crosses a UTC day. Keep a
   single oversized record intact. Each agent owns its own sequence of
   generated files. A single worker handles gzip and retention
   on closed archives, including backlog on restart. Close the input and
   publish complete compressed output before removing its source. Match
   only owned archive names and regular files. Expire by age, then oldest first by total
   on-disk archive bytes. Include originals from failed compression in
   the same eviction order. Keep the active file outside that budget.
4. Report the first fatal file failure to main outside slog so a discarded
   handler return cannot hide it. Print directly to stderr, cancel and
   drain with a nonzero result. Keep maintenance errors nonfatal and
   avoid recursive logs. Do not retry or silently switch destinations.
5. Time client query calls separately from complete jobs. Observe one
   outcome after persistence. Protect shared counters and incident state,
   use monotonic durations and an injectable clock, snapshot/reset without
   holding state locks during I/O. Schedule reports and one-minute
   reminders independently of collection and each other. Bound state by
   configured metrics. Group only verified connectivity errors, never
   classify timeouts or arbitrary SQL text as an outage. Retain distinct
   metric incidents across an outage. Report recovery on confirmed success.
6. Cancel workers on signal, API failure or log failure. Respect the API
   shutdown deadline (10s), stop periodic work, finish outstanding jobs,
   emit a final partial window on normal shutdown, close pool and Badger,
   then close logging. Reserve part of the bounded maintenance shutdown
   for cancellation and temporary file cleanup. Retain recoverable
   archives if interrupted. Synchronous filesystem calls can block in the
   kernel. Do not add a delivery queue or a new connection to measure logs.
7. Acquire a nonblocking OS lock on a persistent sibling named
   `.yama-<agent>.yama-lock` before selecting a sequence and protect the
   active file by identity as well. Keep the sibling open across all file
   changes, including when rotation is disabled. Lock each
   replacement before writing. Release handles on setup failure and at
   shutdown. File existence alone never implies ownership. Removing a
   lock file on release could split contenders across two different files.
   An occupied destination is a startup logging failure. Reuse the
   existing stderr event and status 1, including for both output.
8. Keep support files hidden on all platforms by using a leading dot.
   Derive both permanent companions from the stable agent identity.
   Use `.yama-<agent>.yama-start` for the active basename and its first
   write time. A stale marker from a different file must not transfer
   its age. Keep the temporary file convention and crash-safe publication.
9. Option A replaces the unreleased log.file with required log.dir for
   file/both output and optional log.file_mask. Compile the template once.
   Expand each of {agent.name}, {date}, {seq} once, with default
   `yama-{agent.name}-{date}-{seq}.log`. Use literal-safe matching and
   canonical positive decimal numbers without leading zeros. Reject path
   components, unknown variables, ambiguous sequences and reserved .gz.
   Use a portable filename identity. Keep the original instance field.
   A blank name maps to hostname-port after applying the default port.
10. Discover the greatest matching sequence, including .gz, under the
    agent lock. Resume only the latest plain log of the current UTC day.
    When rotation is off, resume the latest plain log across days and keep
    appending. Use the highest occupied number plus one for a new file
    on that date. Never reopen an older gap or truncate a collision.
    Apply the existing input and ownership checks to generated paths.
    Protect against links and non-regular targets. Keep the directory
    private and reserve the configured filename namespace for the agent.
11. Close each file under its existing name. A gzip archive adds .gz.
    The worker must not race active file changes. Use an immutable
    selection of closed files or a synchronized cutoff that excludes new
    writes. Apply retention using the file's last write time, preserved
    on compression, with deterministic oldest-first eviction by UTC date
    and numeric sequence. Exclude active files from the byte limit.
    No policy change to record levels, redaction, incidents or statistics.

## Approaches and trade-offs

Per-cycle INFO still scales with scheduling frequency. Prefer state changes
and windows. Relative thresholds accommodate different per-query budgets.
External rotation needs OS setup and reopen coordination. Built-in rotation
costs maintenance code but runs standalone. Synchronous output can delay
collectors. Keep heavy maintenance off the write path and revisit buffering
only on operational evidence. A fatal disk failure interrupts monitoring by
explicit operator choice. Keep stderr available for the emergency message.
Opting into inline SQL can disclose literals. Keep it off in examples.

On Unix use advisory file locks and leave ordinary readers alone. On
Linux a brief read lease on an existing regular file can also detect an
already open writer on supported filesystems. Release it immediately.
It cannot prevent a later writer that ignores advisory locks. On Windows
use native sharing or locking primitives that keep the data readable.
Use the existing golang.org/x/sys version if needed. Avoid process scans,
PID files and stale-lock deletion. Require working local OS locks for
file output. Use stderr for destinations managed by another service.

## Migration Plan

Keep old files for stderr. Review the example before switching to file,
select distinct agent names in a shared directory and adapt filters to
event names. Stop older development builds before replacing log.file
with log.dir and optional log.file_mask. Old names stay untouched.
Restart to apply settings. Remove agent and log sections before downgrade.
No data migration. Keep the shared VERSION in the single reviewed commit.

## Open Questions

None blocking. The project uses the existing main checkout and stops after
apply for operator review. Final verification and archive remain pending.
