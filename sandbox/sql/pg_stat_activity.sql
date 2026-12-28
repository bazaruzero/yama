WITH activity AS MATERIALIZED (
    -- Idle clients and the sampling connection also occupy connection slots.
    SELECT pid, datid, usesysid, backend_type, state, state_change, xact_start,
           wait_event_type, wait_event
    FROM pg_catalog.pg_stat_activity
),
event_counts AS MATERIALIZED (
    -- Keep native type names for the breakdown and count each session once.
    SELECT CASE WHEN wait_event IS NULL THEN 'CPU'
                ELSE coalesce(wait_event_type, 'Other') END AS kind,
           wait_event,
           count(*) AS sessions
    FROM activity
    WHERE pid <> pg_catalog.pg_backend_pid()
      AND state <> 'idle'
    GROUP BY 1, 2
),
wait_types(kind) AS (
    -- The multi output needs the same keys on every PostgreSQL version.
    VALUES ('CPU'), ('IO'), ('Lock'), ('LWLock'), ('BufferPin'), ('Buffer'),
           ('Activity'), ('Extension'), ('Client'), ('IPC'), ('Timeout'),
           ('InjectionPoint'), ('Other')
),
type_counts AS (
    -- Fold unrecognized types into Other only on the summary chart.
    SELECT coalesce(t.kind, 'Other') AS kind, sum(e.sessions) AS sessions
    FROM event_counts AS e
    LEFT JOIN wait_types AS t USING (kind)
    GROUP BY 1
),
clients AS MATERIALIZED (
    -- Count the sampling connection but exclude its transaction from duration measurements.
    SELECT pid, datid, usesysid, state, state_change,
           CASE WHEN pid <> pg_catalog.pg_backend_pid() AND xact_start IS NOT NULL
                THEN greatest(0, extract(epoch FROM pg_catalog.statement_timestamp() - xact_start))
           END AS xact_duration_seconds
    FROM activity
    WHERE backend_type = 'client backend'
),
connection_states(state) AS (
    VALUES ('active'), ('idle'), ('idle in transaction'),
           ('idle in transaction (aborted)'), ('starting'), ('disabled'), ('Other')
),
state_counts AS MATERIALIZED (
    SELECT coalesce(s.state, 'Other') AS state, count(*) AS sessions
    FROM clients AS c
    LEFT JOIN connection_states AS s USING (state)
    GROUP BY 1
),
state_durations AS (
    -- Keep native state names. The earliest transition gives the longest duration.
    SELECT state,
           greatest(0, extract(epoch FROM pg_catalog.statement_timestamp() - min(state_change)))
               AS max_seconds
    FROM clients
    WHERE state <> 'idle' AND state_change IS NOT NULL
    GROUP BY state
),
xact_durations_by_state AS (
    SELECT coalesce(state, 'Other') AS state, max(xact_duration_seconds) AS max_duration
    FROM clients
    WHERE xact_duration_seconds IS NOT NULL
    GROUP BY 1
),
database_counts AS (
    -- Keep zeroes for connectable databases and clients without a database.
    SELECT d.oid AS datid, d.datname, count(c.pid) AS sessions,
           max(c.xact_duration_seconds) AS max_duration
    FROM pg_catalog.pg_database AS d
    FULL JOIN clients AS c ON c.datid = d.oid
    WHERE d.datallowconn OR c.pid IS NOT NULL
    GROUP BY d.oid, d.datname
),
database_members AS MATERIALIZED (
    SELECT CASE WHEN datid IS NULL THEN 'v1:0::Unassigned'
                ELSE 'v1:' || datid::text || '::' || pg_catalog.quote_ident(datname)
           END AS member_key,
           sessions, max_duration,
           row_number() OVER (ORDER BY sessions DESC, datid) AS member_rank
    FROM database_counts
),
xact_durations_by_database AS MATERIALIZED (
    -- Rank only databases with open transactions, independently of connection counts.
    SELECT member_key, max_duration,
           row_number() OVER (ORDER BY max_duration DESC, member_key COLLATE "C") AS duration_rank
    FROM database_members
    WHERE max_duration IS NOT NULL
),
user_counts AS (
    -- Keep zeroes for login roles and count existing sessions after LOGIN is revoked.
    SELECT r.oid AS usesysid, r.rolname, count(c.pid) AS sessions,
           max(c.xact_duration_seconds) AS max_duration
    FROM pg_catalog.pg_roles AS r
    FULL JOIN clients AS c ON c.usesysid = r.oid
    WHERE r.rolcanlogin OR c.pid IS NOT NULL
    GROUP BY r.oid, r.rolname
),
user_members AS MATERIALIZED (
    SELECT CASE WHEN usesysid IS NULL THEN 'v1:0::Unassigned'
                ELSE 'v1:' || usesysid::text || '::' || pg_catalog.quote_ident(rolname)
           END AS member_key,
           sessions, max_duration,
           row_number() OVER (ORDER BY sessions DESC, usesysid) AS member_rank
    FROM user_counts
),
xact_durations_by_user AS MATERIALIZED (
    SELECT member_key, max_duration,
           row_number() OVER (ORDER BY max_duration DESC, member_key COLLATE "C") AS duration_rank
    FROM user_members
    WHERE max_duration IS NOT NULL
)
SELECT (SELECT jsonb_object_agg(t.kind, coalesce(c.sessions, 0))
        FROM wait_types AS t
        LEFT JOIN type_counts AS c USING (kind)) AS wait_event_types,
       coalesce(jsonb_object_agg(
           CASE WHEN wait_event IS NULL THEN 'CPU'
                ELSE kind || ':' || wait_event END,
           sessions
       ), '{}'::jsonb) AS wait_events,
       (SELECT round(100.0 * coalesce(sum(sessions), 0) /
                     pg_catalog.current_setting('max_connections')::integer, 4)
        FROM state_counts) AS connection_utilization,
       (SELECT jsonb_build_object('Total', coalesce(sum(c.sessions), 0))
               || jsonb_object_agg(s.state, coalesce(c.sessions, 0))
        FROM connection_states AS s
        LEFT JOIN state_counts AS c USING (state)) AS connections_by_state,
       (SELECT coalesce(jsonb_object_agg(state, max_seconds), '{}'::jsonb)
        FROM state_durations) AS connection_state_max_duration,
       -- Reserve one of the 256 entries for Total and sum before limiting the breakdown.
       (SELECT count(*) FROM database_members WHERE member_rank > 255)
           AS connections_by_database_omitted,
       (SELECT jsonb_build_object('v1:total::Total', coalesce(sum(sessions), 0))
               || coalesce(jsonb_object_agg(member_key, sessions)
                           FILTER (WHERE member_rank <= 255), '{}'::jsonb)
        FROM database_members) AS connections_by_database,
       (SELECT count(*) FROM user_members WHERE member_rank > 255)
           AS connections_by_user_omitted,
       (SELECT jsonb_build_object('v1:total::Total', coalesce(sum(sessions), 0))
               || coalesce(jsonb_object_agg(member_key, sessions)
                           FILTER (WHERE member_rank <= 255), '{}'::jsonb)
        FROM user_members) AS connections_by_user,
       (SELECT count(*) FROM xact_durations_by_user WHERE duration_rank > 256)
           AS max_transaction_duration_by_user_omitted,
       (SELECT coalesce(jsonb_object_agg(member_key, max_duration), '{}'::jsonb)
        FROM xact_durations_by_user WHERE duration_rank <= 256) AS max_transaction_duration_by_user,
       (SELECT count(*) FROM xact_durations_by_database WHERE duration_rank > 256)
           AS max_transaction_duration_by_database_omitted,
       (SELECT coalesce(jsonb_object_agg(member_key, max_duration), '{}'::jsonb)
        FROM xact_durations_by_database WHERE duration_rank <= 256) AS max_transaction_duration_by_database,
       (SELECT coalesce(jsonb_object_agg(state, max_duration), '{}'::jsonb)
        FROM xact_durations_by_state) AS max_transaction_duration_by_state
FROM event_counts;
