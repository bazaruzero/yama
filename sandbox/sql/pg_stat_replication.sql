WITH senders AS MATERIALIZED (
    -- A physical stream can run without a slot. Exclude base backups and
    -- database-bound logical senders, including those still starting up.
    SELECT r.pid, r.backend_start, r.state, r.sync_state, s.slot_name,
           coalesce(nullif(btrim(r.application_name), ''), s.slot_name,
                    host(r.client_addr), 'WAL sender') AS replica,
           r.sent_lsn, r.write_lsn, r.flush_lsn, r.replay_lsn,
           extract(epoch FROM r.write_lag) AS write_seconds,
           extract(epoch FROM r.flush_lag) AS flush_seconds,
           extract(epoch FROM r.replay_lag) AS replay_seconds
    FROM pg_catalog.pg_stat_replication AS r
    LEFT JOIN pg_catalog.pg_replication_slots AS s ON s.active_pid = r.pid
    LEFT JOIN pg_catalog.pg_stat_activity AS a ON a.pid = r.pid
    WHERE r.state <> 'backup'
      AND (s.slot_type = 'physical' OR (s.slot_type IS NULL AND a.datid IS NULL))
),
source AS MATERIALIZED (
    -- A cascading sender can forward flushed WAL ahead of its own replay.
    -- The two recovery positions approximate the sendable end on the same timeline.
    SELECT CASE WHEN pg_catalog.pg_is_in_recovery()
                THEN greatest(pg_catalog.pg_last_wal_receive_lsn(), pg_catalog.pg_last_wal_replay_lsn())
                ELSE pg_catalog.pg_current_wal_flush_lsn()
           END AS end_lsn
),
streams AS (
    SELECT s.*, source.end_lsn,
           count(*) OVER (PARTITION BY replica) > 1 AS duplicate_name,
           CASE WHEN source.end_lsn >= replay_lsn
                THEN pg_catalog.pg_wal_lsn_diff(source.end_lsn, replay_lsn)
           END AS lag_bytes
    FROM senders AS s CROSS JOIN source
),
identified AS (
    -- Prefer the stable slot identity. Encode slotless names so colons cannot
    -- change the identity fields. Use a PID only for ambiguous slotless names.
    SELECT streams.*,
           'v1:' || CASE WHEN slot_name IS NOT NULL THEN 'slot-' || slot_name
                         WHEN duplicate_name THEN 'pid-' || pid::text
                         ELSE 'app-' || encode(convert_to(replica, 'UTF8'), 'hex')
                    END || '::' || replica ||
           CASE WHEN duplicate_name THEN ' [' || coalesce(slot_name, 'pid ' || pid::text) || ']'
                ELSE '' END AS member_key
    FROM streams
),
ranked AS MATERIALIZED (
    -- Rank once so both stage charts always refer to the same stream.
    SELECT identified.*,
           row_number() OVER (ORDER BY lag_bytes DESC NULLS LAST, member_key COLLATE "C") AS member_rank
    FROM identified
),
worst AS (
    SELECT * FROM ranked WHERE member_rank = 1 AND lag_bytes IS NOT NULL
)
SELECT jsonb_build_object(
           'Total', count(*),
           'startup', count(*) FILTER (WHERE state = 'startup'),
           'catchup', count(*) FILTER (WHERE state = 'catchup'),
           'streaming', count(*) FILTER (WHERE state = 'streaming'),
           'stopping', count(*) FILTER (WHERE state = 'stopping')
       ) AS replication_connections_by_state,
       jsonb_build_object(
           'Total', count(*),
           'async', count(*) FILTER (WHERE sync_state = 'async'),
           'potential', count(*) FILTER (WHERE sync_state = 'potential'),
           'sync', count(*) FILTER (WHERE sync_state = 'sync'),
           'quorum', count(*) FILTER (WHERE sync_state = 'quorum')
       ) AS replication_connections_by_sync_state,
       coalesce(jsonb_object_agg(member_key, lag_bytes)
                FILTER (WHERE member_rank <= 256 AND lag_bytes IS NOT NULL), '{}'::jsonb)
           AS replication_lag_bytes,
       count(*) FILTER (WHERE member_rank > 256 AND lag_bytes IS NOT NULL) AS replication_lag_omitted,
       coalesce(jsonb_object_agg(member_key, replay_seconds)
                FILTER (WHERE member_rank <= 256 AND replay_seconds IS NOT NULL), '{}'::jsonb)
           AS replay_lag_seconds,
       -- Skip incomplete or inconsistent positions instead of painting a partial stack.
       coalesce((SELECT jsonb_build_object(
                     'Pending', pg_catalog.pg_wal_lsn_diff(end_lsn, sent_lsn),
                     'Write', pg_catalog.pg_wal_lsn_diff(sent_lsn, write_lsn),
                     'Flush', pg_catalog.pg_wal_lsn_diff(write_lsn, flush_lsn),
                     'Replay', pg_catalog.pg_wal_lsn_diff(flush_lsn, replay_lsn)
                 ) FROM worst
                 WHERE end_lsn >= sent_lsn AND sent_lsn >= write_lsn
                   AND write_lsn >= flush_lsn AND flush_lsn >= replay_lsn), '{}'::jsonb)
           AS replication_lag_by_stage,
       coalesce((SELECT jsonb_strip_nulls(jsonb_build_object(
                     'Write Lag', write_seconds, 'Flush Lag', flush_seconds, 'Replay Lag', replay_seconds
                 )) FROM worst), '{}'::jsonb) AS replication_latency_by_stage,
       coalesce(jsonb_object_agg(member_key, pg_catalog.pg_wal_lsn_diff(sent_lsn, '0/0'))
                FILTER (WHERE member_rank <= 256 AND sent_lsn IS NOT NULL), '{}'::jsonb)
           AS wal_sent_bytes_by_replica,
       coalesce(jsonb_object_agg(member_key, pg_catalog.pg_wal_lsn_diff(replay_lsn, '0/0'))
                FILTER (WHERE member_rank <= 256 AND replay_lsn IS NOT NULL), '{}'::jsonb)
           AS wal_replayed_bytes_by_replica,
       -- A sender can reconnect between samples with the same name or slot.
       coalesce(jsonb_object_agg(member_key, extract(epoch FROM backend_start))
                FILTER (WHERE member_rank <= 256 AND backend_start IS NOT NULL), '{}'::jsonb)
           AS replication_sender_start
FROM ranked;
