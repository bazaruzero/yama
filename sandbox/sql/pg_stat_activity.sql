WITH activity AS MATERIALIZED (
    -- Idle clients and the sampling connection also occupy connection slots.
    SELECT pid, datid, usesysid, backend_type, state, state_change, xact_start,
           query_start, wait_event_type, wait_event,
           -- Keep only the command type. VACUUM ANALYZE also matches the VACUUM prefix.
           CASE WHEN backend_type IS DISTINCT FROM 'autovacuum worker' THEN NULL
                WHEN query LIKE 'autovacuum: VACUUM ANALYZE %' THEN 'VACUUM ANALYZE'
                WHEN query LIKE 'autovacuum: VACUUM %' THEN 'VACUUM'
                WHEN query LIKE 'autovacuum: ANALYZE %' THEN 'ANALYZE'
                ELSE 'Other'
           END AS autovacuum_operation
    FROM pg_catalog.pg_stat_activity
),
lock_waits AS (
    -- Use one clock reading for all current waiters. The state may predate the lock wait.
    SELECT datid, greatest(0, extract(epoch FROM sample.at_time - state_change)) AS seconds
    FROM activity
    CROSS JOIN (SELECT pg_catalog.clock_timestamp() AS at_time) AS sample
    WHERE wait_event_type = 'Lock' AND state_change IS NOT NULL
      AND pid <> pg_catalog.pg_backend_pid()
),
lock_wait_databases AS MATERIALIZED (
    -- Keep idle databases at zero and rank by the sum of current state durations.
    SELECT CASE WHEN d.oid IS NULL THEN 'v1:0::Unassigned'
                ELSE 'v1:' || d.oid::text || '::' || pg_catalog.quote_ident(d.datname)
           END AS member_key,
           coalesce(sum(w.seconds), 0) AS seconds,
           row_number() OVER (ORDER BY sum(w.seconds) DESC NULLS LAST, d.oid) AS member_rank
    FROM pg_catalog.pg_database AS d
    FULL JOIN lock_waits AS w ON w.datid = d.oid
    WHERE d.datallowconn OR w.seconds IS NOT NULL
    GROUP BY d.oid, d.datname
),
autovacuum_workers AS MATERIALIZED (
    SELECT datid, autovacuum_operation AS operation,
           CASE WHEN wait_event IS NULL THEN 'CPU'
                WHEN wait_event = 'VacuumDelay' THEN 'VacuumDelay'
                WHEN wait_event_type IN ('IO', 'Lock', 'LWLock', 'BufferPin') THEN wait_event_type
                ELSE 'Other'
           END AS wait_class
    FROM activity
    WHERE autovacuum_operation IS NOT NULL
),
worker_databases AS (
    -- Keep idle databases at zero and count workers even before database assignment.
    SELECT CASE WHEN d.oid IS NULL THEN 'v1:0::Unassigned'
                ELSE 'v1:' || d.oid::text || '::' || pg_catalog.quote_ident(d.datname)
           END AS member_key,
           count(w.operation) AS workers,
           row_number() OVER (ORDER BY count(w.operation) DESC, d.oid) AS member_rank
    FROM pg_catalog.pg_database AS d
    FULL JOIN autovacuum_workers AS w ON w.datid = d.oid
    WHERE d.datallowconn OR w.operation IS NOT NULL
    GROUP BY d.oid, d.datname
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
    -- Count the sampling connection but exclude its own transaction and query durations.
    SELECT pid, datid, usesysid, state, state_change,
           CASE WHEN pid <> pg_catalog.pg_backend_pid() AND xact_start IS NOT NULL
                THEN greatest(0, extract(epoch FROM pg_catalog.statement_timestamp() - xact_start))
           END AS xact_duration_seconds,
           CASE WHEN state = 'active' AND pid <> pg_catalog.pg_backend_pid() AND query_start IS NOT NULL
                THEN greatest(0, extract(epoch FROM pg_catalog.statement_timestamp() - query_start))
           END AS query_duration_seconds
    FROM activity
    WHERE backend_type = 'client backend'
),
active_query_stats AS (
    -- Both percentiles share one sort of the queries running at sample time.
    SELECT avg(query_duration_seconds) AS mean_seconds,
           percentile_cont(ARRAY[0.50, 0.95]) WITHIN GROUP (ORDER BY query_duration_seconds) AS percentiles,
           max(query_duration_seconds) AS max_seconds
    FROM clients
    WHERE query_duration_seconds IS NOT NULL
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
           max(c.xact_duration_seconds) AS max_duration,
           sum(c.query_duration_seconds) AS query_seconds
    FROM pg_catalog.pg_database AS d
    FULL JOIN clients AS c ON c.datid = d.oid
    WHERE d.datallowconn OR c.pid IS NOT NULL
    GROUP BY d.oid, d.datname
),
database_members AS MATERIALIZED (
    SELECT CASE WHEN datid IS NULL THEN 'v1:0::Unassigned'
                ELSE 'v1:' || datid::text || '::' || pg_catalog.quote_ident(datname)
           END AS member_key,
           sessions, max_duration, query_seconds,
           row_number() OVER (ORDER BY sessions DESC, datid) AS member_rank,
           row_number() OVER (ORDER BY query_seconds DESC NULLS LAST, datid) AS query_rank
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
       (SELECT jsonb_build_object('v1:total::Total', coalesce(sum(seconds), 0))
               || coalesce(jsonb_object_agg(member_key, seconds)
                           FILTER (WHERE member_rank <= 255), '{}'::jsonb)
        FROM lock_wait_databases) AS total_lock_wait_duration_by_database,
       (SELECT count(*) FROM lock_wait_databases WHERE member_rank > 255) AS lock_wait_omitted,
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
        FROM xact_durations_by_state) AS max_transaction_duration_by_state,
       (SELECT CASE WHEN max_seconds IS NULL THEN '{}'::jsonb
                    ELSE jsonb_build_object('Avg', mean_seconds, 'P50', percentiles[1],
                                            'P95', percentiles[2], 'Max', max_seconds)
               END
        FROM active_query_stats) AS active_query_duration,
       (SELECT jsonb_build_object('v1:total::Total', coalesce(sum(query_seconds), 0))
               || coalesce(jsonb_object_agg(member_key, coalesce(query_seconds, 0))
                           FILTER (WHERE query_rank <= 255), '{}'::jsonb)
        FROM database_members) AS total_active_query_duration_by_database,
       (SELECT count(*) FROM database_members WHERE query_rank > 255) AS active_query_duration_omitted,
       (SELECT jsonb_build_object('Active', count(*))
        FROM autovacuum_workers) AS autovacuum_workers,
       -- Before PostgreSQL 18 the slot setting is absent and LEAST ignores its NULL.
       least(pg_catalog.current_setting('autovacuum_max_workers')::integer,
             pg_catalog.current_setting('autovacuum_worker_slots', true)::integer)
           AS autovacuum_worker_limit,
       (SELECT jsonb_build_object(
           'VACUUM', count(*) FILTER (WHERE operation = 'VACUUM'),
           'ANALYZE', count(*) FILTER (WHERE operation = 'ANALYZE'),
           'VACUUM ANALYZE', count(*) FILTER (WHERE operation = 'VACUUM ANALYZE'),
           'Other', count(*) FILTER (WHERE operation = 'Other')
       ) FROM autovacuum_workers) AS autovacuum_workers_by_operation,
       -- Preserve the stack height when more than 255 databases are present.
       (SELECT coalesce(jsonb_object_agg(member_key, workers)
                        FILTER (WHERE member_rank <= 255), '{}'::jsonb)
               || CASE WHEN count(*) > 255 THEN
                      jsonb_build_object('v1:other::Other', sum(workers) FILTER (WHERE member_rank > 255))
                  ELSE '{}'::jsonb END
        FROM worker_databases) AS autovacuum_workers_by_database,
       (SELECT jsonb_build_object(
           'CPU', count(*) FILTER (WHERE wait_class = 'CPU'),
           'IO', count(*) FILTER (WHERE wait_class = 'IO'),
           'Lock', count(*) FILTER (WHERE wait_class = 'Lock'),
           'LWLock', count(*) FILTER (WHERE wait_class = 'LWLock'),
           'BufferPin', count(*) FILTER (WHERE wait_class = 'BufferPin'),
           'VacuumDelay', count(*) FILTER (WHERE wait_class = 'VacuumDelay'),
           'Other', count(*) FILTER (WHERE wait_class = 'Other')
       ) FROM autovacuum_workers) AS autovacuum_workers_by_wait_event
FROM event_counts;
