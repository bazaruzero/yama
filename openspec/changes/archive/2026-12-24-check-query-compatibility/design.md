## Context

Queries already select a major version and recovery role and can reuse
a source-named SQL file on different schedules and databases. Extension
installation varies by database and can change during a connection.

## Goals and non-goals

Guard a parent query with exact installed extension names and distinguish
confirmed absence from missing permissions and invalid SQL. No installation,
version ordering, search path changes, server settings discovery or per-panel
work. Installation does not guarantee that preload or privileges suffice.

## Decisions

Use top-level extensions on any standalone job or group. Omit it to
retain today's path. Before connecting, validate one through 32 distinct
nonblank UTF-8 strings through 63 bytes each without NUL, preserving
exact case and spelling. Report the file and field safely. All variants
and group outputs inherit the same requirements and declarations.

Let ordinary version, role and database selection finish first. For an
eligible guarded execution, issue one parameterized catalog query against
pg_catalog.pg_extension for all required names. Check on the physical
session that will run the SQL. Reuse restricted leases. For unrestricted
jobs hold one lease through row consumption. Preserve one job deadline
including slot wait, check and metric SQL. Release on every return and
stop promptly on cancellation. Leave unguarded work unchanged. Keep the
check reusable by validation callers.

A confirmed missing prerequisite is an unsuccessful scheduled poll.
Use the existing parent incident, report a fixed cause without values,
and write only the opt-in missing_extension status. Never accept that
code as evidence from a SQL row. An actual check failure retains its
cause and SQLSTATE and follows existing status and supervision policies.
A complete valid result recovers the incident. Keep the current role and
version exclusion rules. Match all existing group aliases and types before
publishing and give each due group at most one execution of its SQL.

Add a fixed English label to the verified family status display, with
the usual timestamp, source and cutoff checks. Reuse existing server
diagnostics and request behavior. No new dashboard queries or events.

## Risks and trade-offs

A guarded poll costs one extra catalog round trip. Never cache the
result between polls. An extension can change after the check. Apply
the usual query failure rules in that race. An unavailable catalog
must never be interpreted as proof that an extension is absent.

## Migration

Use 0.30.0 for the optional setting and status label. Leave existing
templates unchanged or opt in when the required extension names are
known. Remove the setting before reverting to the previous release.
Previously recorded markers remain ordinary text history.
