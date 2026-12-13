## Context

The agent loads strict YAML once, derives the source from host, port and database, then opens a pgx pool. pgx can inherit `PGAPPNAME`. A DBA needs a stable name even when that variable is unset.

## Goals / Non-Goals

Identify every agent connection from its first startup message. Preserve the existing source ID, limits, timeouts and shutdown path. Leave queries, storage, APIs and the web process alone.

## Decisions

1. Resolve `PostgresConfig.ApplicationName` in `LoadAgent` alongside the other PostgreSQL defaults, after required fields and the connection limit are checked. Test for blanks with `strings.TrimSpace` and retain the original nonblank value. Try YAML, then `PGAPPNAME`, then `yama monitoring`. Applying an unconditional default before reading the environment would hide existing deployment names.
2. Reject a NUL byte before opening storage. The startup error must identify the file and `postgres.application_name` because a NUL cannot be sent in a startup parameter. Leave PostgreSQL's name length and display rules to the server.
3. Set `ConnConfig.RuntimeParams["application_name"]` after parsing and before `pgxpool.NewWithConfig`. The pool copies these parameters to each new connection. This avoids quoting the name in a connection string and issuing per-session SQL. The existing ping still uses the global query timeout and connection failures keep their current handling.

## Risks / Trade-offs

- Server-side truncation or escaping can make filters surprising. Recommend at most 63 printable ASCII characters on standard PostgreSQL builds.
- An active name in the sample file would take precedence over the environment. Show the optional key as a comment.

## Migration Plan

Upgrade and restart `yama`. Existing files work unchanged. Verify names in `pg_stat_activity`. Remove the new key before downgrading to a version that rejects it.

## Open Questions

None.
