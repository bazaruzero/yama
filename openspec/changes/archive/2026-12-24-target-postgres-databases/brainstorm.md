# Database-local metrics under a single PostgreSQL connection budget

## Decision

Address PG-07 with an optional top-level database name on a metric or
group. Default to postgres.database. An explicit target changes only
the database of the session. The existing configured host, port,
authentication, application name, session settings, shared timeouts and
read-only monitoring policy apply. Preserve one root source descriptor
and require distinct output names. Durably bind targeted series to their
database under that source so reusing a name on another database cannot
silently join histories.

## Alternatives

A pool per database can exceed the connection ceiling even when only
one worker runs. Proxy SQL or dblink needs extra permissions and
connections. Use the same bounded pool, carry an exact database in the
acquisition context and retire a mismatched idle session before making
a replacement. Keep roles and version decisions authoritative and
separate target-specific outages from anchor supervision. Consider a
small durable name registry for target isolation instead of renaming
the API or merging two series under the same name.

## Acceptance

Configure independent jobs using the same SQL file for two databases
and a default job. Check exact routing, one and multiple connection
slots, limited roles, timeouts, cancellation, session settings, group
atomicity, protected histories across restarts, and recovery from a
database refusing connections. Other jobs continue normally. Never log
database names supplied as target options, authentication data or SQL.
Document the limits and safe migration without changing legacy settings.

Start from `5289ba19a56f329dc7e5116600214125dfb68ae0` in the existing main checkout. The
maintainer authorized this change to continue through verification, archive
and one local commit without a separate approval pause. Keep the working
PostgreSQL template separate from tracked files.
