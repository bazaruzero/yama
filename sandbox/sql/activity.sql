WITH activity AS MATERIALIZED (
    SELECT pid, state, backend_type, wait_event_type, wait_event,
           COALESCE(usename::text, '-') AS user_key
    FROM pg_catalog.pg_stat_activity
),
sessions AS (
    SELECT *
    FROM activity
    WHERE pid <> pg_backend_pid()
),
user_counts AS (
    SELECT user_key, count(*) AS n
    FROM sessions
    GROUP BY user_key
),
waits AS (
    SELECT CASE WHEN wait_event IS NULL THEN 'CPU'
                ELSE wait_event_type END AS kind,
           wait_event
    FROM sessions
    WHERE state <> 'idle'
),
event_counts AS (
    SELECT CASE WHEN wait_event IS NULL THEN 'CPU'
                ELSE kind || ':' || wait_event END AS event_key,
           count(*) AS n
    FROM waits
    GROUP BY 1
)
SELECT
    (SELECT round(count(*) * 100.0 / current_setting('max_connections')::int, 2)
     FROM activity) AS connection_utilization,

    (SELECT jsonb_build_object(
         'starting',                    count(*) FILTER (WHERE state = 'starting'),
         'active',                      count(*) FILTER (WHERE state = 'active'),
         'idle',                        count(*) FILTER (WHERE state = 'idle'),
         'idle_in_transaction',         count(*) FILTER (WHERE state = 'idle in transaction'),
         'idle_in_transaction_aborted', count(*) FILTER (WHERE state = 'idle in transaction (aborted)'),
         'fastpath_function_call',      count(*) FILTER (WHERE state = 'fastpath function call'),
         'disabled',                    count(*) FILTER (WHERE state = 'disabled')
     ) FROM sessions) AS sessions_by_state,

    (SELECT COALESCE(jsonb_object_agg(user_key, n), '{}'::jsonb)
     FROM user_counts) AS sessions_by_user,

    (SELECT jsonb_build_object(
         'CPU',       count(*) FILTER (WHERE kind = 'CPU'),
         'IO',        count(*) FILTER (WHERE kind = 'IO'),
         'Lock',      count(*) FILTER (WHERE kind = 'Lock'),
         'LWLock',    count(*) FILTER (WHERE kind = 'LWLock'),
         'BufferPin', count(*) FILTER (WHERE kind = 'BufferPin'),
         'Activity',  count(*) FILTER (WHERE kind = 'Activity'),
         'Extension', count(*) FILTER (WHERE kind = 'Extension'),
         'Client',    count(*) FILTER (WHERE kind = 'Client'),
         'IPC',       count(*) FILTER (WHERE kind = 'IPC'),
         'Timeout',   count(*) FILTER (WHERE kind = 'Timeout')
     ) FROM waits) AS wait_event_types,

    (SELECT COALESCE(jsonb_object_agg(event_key, n), '{}'::jsonb)
     FROM event_counts) AS wait_events,

    (SELECT jsonb_build_object(
         'max',     current_setting('autovacuum_max_workers')::int,
         'current', count(*) FILTER (WHERE backend_type = 'autovacuum worker')
     ) FROM activity) AS autovacuum_workers;
