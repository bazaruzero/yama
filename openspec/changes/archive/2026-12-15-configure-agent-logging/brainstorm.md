# Agent logging discussion

Starting revision on main: d32bed1d1cf31e31f1f03b1240b414da660ccee5.

At 100 successful queries every ten seconds, a cycle record and a record
per query generate about 606 INFO lines a minute. The DBA wants a quiet
agent, enough data to diagnose gaps and slowness, and conventions future
contributors can follow. Scope is yama. The dashboard gets a separate change.

## Decisions from the discussion

1. Keep error, info (default), debug. Move cycles and per-metric successes
   to DEBUG. Keep state changes at INFO. Stats are independently enabled
   by default, once a minute even at error, with their own INFO identity.
2. Count completed collection jobs. One multi or dynamic run counts once.
   A successful run includes storage. Track failures, timeout subset, skips,
   enabled metrics, successful client query average and maximum with the
   slowest name, and successful whole-collection average. Omit undefined timings.
3. Allow inline SQL once per enabled metric only with DEBUG and explicit
   include_sql. File references reveal the filename and size only. Exclude
   credentials, connection strings and row values, including through errors.
4. Support stderr, file and both with one text or JSON format. An omitted
   output keeps stderr. The supplied example selects file output in ./logs.
   Use nested stats and rotation sections with enabled flags.
5. The DBA chose built-in rotation over logrotate. Rotate after 24h or
   100MB, compress closed archives in the background, keep at most seven
   days and 1GB of archives, evict oldest first. Preserve the active
   file's age and size on restart.
6. Use UTC milliseconds, an instance, component and stable event, snake_case
   fields, one physical line. Use optional agent.name with hostname and
   PostgreSQL port fallback. Leave source identity and application_name alone.
7. Group definite connection outages per source. Track other failures by
   metric and reason. Report the first, changes and one-minute repeats even
   with stats disabled. Show recovery and duration. DEBUG shows all occurrences.
8. Prefer a per-query timeout percentage to an absolute slow threshold.
   Default 80, zero disables. Count only successful slow queries. Report
   transitions, repeats and recovery. Keep the scheduler and retry policy.
9. Keep --version offline. Respect error during startup, attach identity to
   startup failures. Apply config only on restart. Drain on normal termination
   and report the final partial interval. Exclude shutdown cancellations.
10. The DBA chose exit status 1 for failure to open, write or rotate the
    active file even in both mode. Emit an emergency stderr diagnostic and
    close resources. Compression or retention failures are nonfatal.
11. Keep synchronous writes. A queue and overflow policy would introduce
    new failure modes without evidence of a bottleneck. Revisit separately
    if real deployments show a problem.
12. During operator review two agents using one log reached ready and
    interleaved records. Reject the second writer immediately. Keep the
    first agent running, support ordinary readers and allow restart after
    a crash without manual cleanup. Keep ownership across file rotation.
13. Keep routine directory listings focused on logs and archives. Give
    all logging support files a leading dot on every platform. Use the
    same convention without a new setting or a legacy naming mode.
14. The DBA chose option A. Give every file a generated name immediately,
    including the active file. Use log.dir and an optional log.file_mask
    defaulting to yama-{agent.name}-{date}-{seq}.log. Use UTC days and
    start at 1 each day. Same-day rotations advance the number. An agent
    can share its entire log section with other agents in the same directory.
    Keep the guard and age marker stable per agent across name changes.
    A reader following a single path must switch to the new file on rotation.

## Delivery

Carry the policy into the specs, AGENTS.md, OpenSpec context, examples,
operator guide and tests. Continue through apply without intermediate
approval, then leave the reviewed work unstaged on main for the maintainer.
Verification, retrospective, archive and one local commit await approval.
