## Context

YAMA reads strict YAML once. A supervised pgx pool serializes new
logins from BeforeConnect through TraceConnectEnd. The initial pool
constructor pings inside pgconn.AfterConnect. The API can serve history
while the source is unavailable. The scheduler can trigger additional
connections long after the first one.

## Goals / Non-Goals

Configure physical sessions once, independently of metric queries.
Keep source identity, deadlines, login serialization, shutdown and
the connection ceiling. Exclude settings requiring server startup,
automatic extension loading, per-job resets and a local inventory of GUCs.

## Decisions

1. Decode only session_params as an ordered YAML node after connection
   timing validation and before opening storage. Distinguish omission from
   null, reject unsafe names and duplicates case-insensitively, preserve
   scalar text, and keep the original spelling for diagnostics. Keep
   strict decoding for outer fields. Return a migration error for the old
   key. Resolve the name once from YAML, PGAPPNAME or the existing default.
   Keep the startup name separate from an ordered slice of other settings.
2. Keep application_name in RuntimeParams. Bind other settings as data
   with pgconn.ExecParams and pg_catalog.set_config at session scope in
   YAML order. Use pg_catalog.pg_settings to establish that a dotted name
   is registered before setting it. An unknown extension placeholder
   would otherwise silently succeed. Let PostgreSQL enforce parameter
   availability, privileges and values. No input becomes SQL or a DSN.
3. Extend the existing low-level AfterConnect for **every** constructor
   under the same login lock and connect_timeout, retaining one initial
   ping per pool. A pool-level hook would run after the login guard.
   Close the session on any failure. Propagate context cancellation and
   temporary transport or server loss through the existing supervisor.
   Treat SQLSTATE 57014 during setup as an interrupted attempt because
   cancellation alone gives no evidence of an invalid parameter.
   Do not bill setup to a metric or create a test connection.
4. Classify confirmed setup rejections separately from login failures
   and query errors. Keep a typed safe field and file, SQLSTATE if
   present and a fixed cause. A permission error during setup is a
   configuration failure (78), during authentication an access failure
   (77), and in a metric a failed job. Preserve terminal decisions even
   after caller timeout. Log once with startup_failed or connection_failed
   in text or JSON at ERROR. Never log parameter values, SQL, raw errors
   or credentials. Temporary repeats and recovery retain their existing
   policy. yama-web logging and requests are unchanged.

## Risks / Trade-offs

Extra round trips count against the connection budget. Run setup only on
physical creation. An unavailable server delays semantic validation until
login succeeds. Dotted parameters must already be visible in that backend.
DBAs control transaction and query defaults, which can cause queries to
fail even when setup succeeds. Read-only defaults supplement role grants.

## Migration Plan

Move the application name into session_params and remove the old field.
Use the example values only when wanted. Restart and verify sessions,
a replacement connection and an intentional typo using an isolated
configuration. Restore the former name and remove the mapping to roll back.

## Open Questions

None blocking Apply. The maintainer will test before finalization.
