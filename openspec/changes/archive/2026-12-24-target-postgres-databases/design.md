## Context

PostgreSQL exposes many statistics only inside the current database.
A second agent per database splits the dashboard and bypasses the single
operator-selected budget. PG-07 requires explicit selection and isolation.

## Goals and non-goals

Allow a standalone metric or a whole group to choose one database on
the configured endpoint. Keep the default, existing source and API,
schedule, user and statement contracts. No fan-out, database discovery,
additional credentials, server redirection or per-graph collection.

## Decisions

Validate database as a literal UTF-8 string from one to 63 bytes with
nonblank content and no NUL. Reject malformed selectors including null,
nested fields and disabled definitions before connecting. Use safe file
and field errors. Preserve names exactly. Missing and explicit default
both mean the configured anchor. Share one definition across all versions.

Carry the target through the deadline-bound job context, before acquiring
a restricted lease. Use one supervised pool. Its constructor gets context
values and a private connection configuration. Change only Database.
Match the physical connection on every lease. Retire mismatches before
opening replacements, with cancellation and bounded cleanup. Keep role
checks for the cycle on the anchor and verify restricted SQL on its
actual session. Honor configured application name, serialized login and
session parameters on replacements. Preserve version mismatch handling
and stop acquisition promptly on shutdown.

Treat 3D000, 42501 on alternate CONNECT, disallowed connections and
termination of the alternate session as failures of that job. Never fall
back to another database. Do not turn those failures, even late login
outcomes, into source incidents or shared role changes. A failed target
lease must still yield normal failed-poll accounting and any configured
status. Preserve shared class 28, TLS, session configuration and anchor
fail-fast behavior and recovery on a source outage. Keep diagnostics on
the parent with existing safe SQLSTATE, throttling and recovery. No new
dashboard events, HTTP fields or probes.

Keep distinct public output names. Under the source descriptor, persist
non-default bindings by published name, including flattened children,
snapshots and status siblings. Register all enabled outputs together
before serving or scheduling, ahead of version and role filtering. Check
all kinds of existing observations and retained change state before
assigning an unbound name to another database. Reject conflicting
assignments with a safe startup error. Preserve bindings across rotation,
retention and restart. Use the sealed catalog and its atomic publication.
A catalog version guard for targeted data prevents older writers from
discarding the ownership check.

## Risks and trade-offs

Switching databases can cost a fresh login, especially with one slot.
Group related work and place like targets together where practical.
Database names identify configured targets. Recreating the same named
database or changing a proxy backend requires operator-managed new names
or separate storage. Role and version checks still apply. A target with
no CONNECT grants must not obstruct unrelated jobs.

## Migration

Agent 0.29.0 accepts old settings and default-only directories unchanged.
Back up the agent directory before opting in. Use distinct series names
per target and keep existing histories for inspection. Remove jobs to
stop targeting. Roll back the binary only with a pre-feature backup or
a fresh directory. No dashboard update is required for this option.
