-- pg_stat_subscription exposes subid even when pg_subscription.oid is
-- restricted (PostgreSQL 12 and 13). A stopped subscription has no live PID.
WITH workers AS MATERIALIZED (
    SELECT st.subid, st.subname, st.pid,
           CASE WHEN st.received_lsn IS NOT NULL AND st.received_lsn <> '0/0'::pg_lsn
                THEN st.last_msg_receipt_time END AS received_at,
           CASE WHEN st.pid IS NULL THEN NULL
                WHEN st.relid IS NOT NULL THEN 'sync'
                WHEN to_jsonb(st)->>'leader_pid' IS NOT NULL THEN 'parallel'
                ELSE 'apply' END AS kind
    FROM pg_catalog.pg_stat_subscription AS st
),
subscriptions AS MATERIALIZED (
    SELECT subid, 'v1:' || subid::text || '::' || quote_ident(subname) AS member_key,
           count(*) OVER (PARTITION BY subname) > 1 AS duplicate_name,
           max(pid) FILTER (WHERE kind = 'apply') AS apply_pid,
           max(received_at) FILTER (WHERE kind = 'apply') AS received_at
    FROM workers
    GROUP BY subid, subname
),
messages AS (
    -- Only look up the worker's database when two subscriptions share a name.
    SELECT member_key || CASE WHEN duplicate_name THEN ' [' || coalesce(
               (SELECT datname FROM pg_catalog.pg_stat_activity WHERE pid = apply_pid),
               subid::text) || ']' ELSE '' END AS member_key,
           greatest(0, extract(epoch FROM
               pg_catalog.statement_timestamp() - received_at)) AS seconds,
           row_number() OVER (ORDER BY received_at, subid) AS member_rank
    FROM subscriptions
    WHERE pg_catalog.isfinite(received_at)
),
worker_counts AS (
    SELECT count(kind) AS total,
           count(*) FILTER (WHERE kind = 'apply') AS running,
           count(*) FILTER (WHERE kind = 'sync') AS syncing,
           count(*) FILTER (WHERE kind = 'parallel') AS parallel_apply
    FROM workers
),
settings AS (
    SELECT count(*) AS total, count(*) FILTER (WHERE subenabled) AS enabled
    FROM pg_catalog.pg_subscription
),
-- Only this database has the catalog rows needed for table readiness.
tables AS MATERIALIZED (
    SELECT srsubid, count(*) AS total,
           count(*) FILTER (WHERE srsubstate = 'i') AS initializing,
           count(*) FILTER (WHERE srsubstate = 'd') AS copying,
           count(*) FILTER (WHERE srsubstate = 'f') AS finished,
           count(*) FILTER (WHERE srsubstate = 's') AS synchronized,
           count(*) FILTER (WHERE srsubstate = 'r') AS ready
    FROM pg_catalog.pg_subscription_rel
    GROUP BY srsubid
),
progress AS (
    SELECT member_key || CASE WHEN duplicate_name THEN ' [' || current_database() || ']'
                              ELSE '' END AS member_key,
           100.0 * ready / total AS percent,
           row_number() OVER (ORDER BY ready::numeric / total, subid) AS member_rank
    FROM tables JOIN subscriptions ON subid = srsubid
)
SELECT jsonb_build_object(
           'Total', s.total,
           'Running', w.running,
           'Disabled', s.total - s.enabled,
           'Enabled Without Worker', greatest(s.enabled - w.running, 0)
       ) AS subscriptions_by_state,
       jsonb_build_object(
           'Total', w.total,
           'Apply', w.running,
           'Table Synchronization', w.syncing
       ) || CASE WHEN pg_catalog.current_setting('server_version_num')::integer >= 160000
                 THEN jsonb_build_object('Parallel Apply', w.parallel_apply)
                 ELSE '{}'::jsonb END AS logical_replication_workers,
       pg_catalog.current_setting('max_logical_replication_workers')::integer
           AS logical_replication_worker_limit,
       (SELECT coalesce(jsonb_object_agg(member_key, seconds)
                        FILTER (WHERE member_rank <= 256), '{}'::jsonb)
        FROM messages) AS subscription_message_seconds,
       (SELECT count(*) FROM messages WHERE member_rank > 256) AS subscription_messages_omitted,
       (SELECT coalesce(jsonb_object_agg(member_key, percent)
                        FILTER (WHERE member_rank <= 256), '{}'::jsonb)
        FROM progress) AS subscription_sync_percent,
       (SELECT count(*) FROM progress WHERE member_rank > 256) AS subscription_progress_omitted,
       (SELECT CASE WHEN count(*) = 0 THEN '{}'::jsonb ELSE
            jsonb_build_object(
                'Initializing', sum(initializing),
                'Copying', sum(copying),
                'Synchronized', sum(synchronized),
                'Ready', sum(ready)
            ) || CASE WHEN pg_catalog.current_setting('server_version_num')::integer >= 140000
                      THEN jsonb_build_object('Copy Finished', sum(finished))
                      ELSE '{}'::jsonb END
        END FROM tables) AS subscription_tables_by_sync_state
FROM worker_counts AS w CROSS JOIN settings AS s;
