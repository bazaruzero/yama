-- Include every logical decoding plugin, inactive slots and table sync slots.
WITH source AS MATERIALIZED (
    SELECT CASE WHEN pg_catalog.pg_is_in_recovery()
                THEN greatest(pg_catalog.pg_last_wal_receive_lsn(), pg_catalog.pg_last_wal_replay_lsn())
                ELSE pg_catalog.pg_current_wal_lsn()
           END AS end_lsn,
           pg_catalog.current_setting('server_version_num')::integer >= 130000 AS has_wal_status
),
slots AS MATERIALIZED (
    -- PostgreSQL 12 lacks wal_status and safe_wal_size.
    SELECT s.slot_name, s.active, s.restart_lsn, s.confirmed_flush_lsn,
           to_jsonb(s)->>'wal_status' AS wal_status,
           CASE WHEN s.restart_lsn IS NOT NULL
                THEN (to_jsonb(s)->>'safe_wal_size')::bigint
           END AS safe_bytes,
           extract(epoch FROM r.replay_lag) AS replay_seconds
    FROM pg_catalog.pg_replication_slots AS s
    LEFT JOIN pg_catalog.pg_stat_replication AS r ON r.pid = s.active_pid
    WHERE s.slot_type = 'logical'
),
measurements AS (
    -- All three distances use one WAL position and the same slot snapshot.
    SELECT slot_name, replay_seconds, safe_bytes,
           CASE WHEN end_lsn >= confirmed_flush_lsn
                THEN pg_catalog.pg_wal_lsn_diff(end_lsn, confirmed_flush_lsn)
           END AS unconfirmed,
           CASE WHEN end_lsn >= restart_lsn
                THEN pg_catalog.pg_wal_lsn_diff(end_lsn, restart_lsn)
           END AS retained,
           CASE WHEN confirmed_flush_lsn >= restart_lsn
                THEN pg_catalog.pg_wal_lsn_diff(confirmed_flush_lsn, restart_lsn)
           END AS restart_gap
    FROM slots CROSS JOIN source
    WHERE wal_status IS DISTINCT FROM 'lost'
),
ranked AS (
    -- Each family has its own eligibility and limit. Keep the most at-risk slots.
    SELECT *,
           row_number() OVER (ORDER BY replay_seconds DESC NULLS LAST, slot_name) AS replay_rank,
           row_number() OVER (ORDER BY unconfirmed DESC NULLS LAST, slot_name) AS flush_rank,
           row_number() OVER (ORDER BY retained DESC NULLS LAST, slot_name) AS retained_rank,
           row_number() OVER (ORDER BY restart_gap DESC NULLS LAST, slot_name) AS gap_rank,
           row_number() OVER (ORDER BY safe_bytes, slot_name) AS safe_rank
    FROM measurements
),
counts AS (
    SELECT jsonb_build_object(
               'Total', count(*),
               'Active', count(*) FILTER (WHERE active),
               'Inactive', count(*) FILTER (WHERE NOT active)
           ) AS logical_replication_slots,
           CASE WHEN (SELECT has_wal_status FROM source) THEN jsonb_build_object(
                    'reserved', count(*) FILTER (WHERE wal_status = 'reserved'),
                    'extended', count(*) FILTER (WHERE wal_status = 'extended'),
                    'unreserved', count(*) FILTER (WHERE wal_status = 'unreserved'),
                    'lost', count(*) FILTER (WHERE wal_status = 'lost'),
                    'Unknown', count(*) FILTER (WHERE wal_status IS NULL)
                ) ELSE '{}'::jsonb
           END AS logical_slots_by_wal_status,
           CASE WHEN (SELECT has_wal_status FROM source) THEN 'ok' ELSE 'unavailable' END
               AS logical_slot_status_availability
    FROM slots
)
SELECT counts.*, families.*
FROM counts CROSS JOIN (
    SELECT coalesce(jsonb_object_agg(slot_name, replay_seconds)
                    FILTER (WHERE replay_rank <= 256 AND replay_seconds IS NOT NULL), '{}'::jsonb)
               AS logical_replay_lag_seconds,
           count(replay_seconds) FILTER (WHERE replay_rank > 256) AS logical_replay_omitted,
           coalesce(jsonb_object_agg(slot_name, unconfirmed)
                    FILTER (WHERE flush_rank <= 256 AND unconfirmed IS NOT NULL), '{}'::jsonb)
               AS logical_confirmed_flush_lag_bytes,
           count(unconfirmed) FILTER (WHERE flush_rank > 256) AS logical_flush_omitted,
           coalesce(jsonb_object_agg(slot_name, retained)
                    FILTER (WHERE retained_rank <= 256 AND retained IS NOT NULL), '{}'::jsonb)
               AS logical_slot_retained_bytes,
           count(retained) FILTER (WHERE retained_rank > 256) AS logical_retained_omitted,
           coalesce(jsonb_object_agg(slot_name, restart_gap)
                    FILTER (WHERE gap_rank <= 256 AND restart_gap IS NOT NULL), '{}'::jsonb)
               AS logical_restart_gap_bytes,
           count(restart_gap) FILTER (WHERE gap_rank > 256) AS logical_gap_omitted,
           coalesce(jsonb_object_agg(slot_name, safe_bytes)
                    FILTER (WHERE safe_rank <= 256 AND safe_bytes IS NOT NULL), '{}'::jsonb)
               AS logical_slot_safe_bytes,
           count(safe_bytes) FILTER (WHERE safe_rank > 256) AS logical_safe_omitted,
           CASE WHEN count(safe_bytes) > 0 THEN 'ok'
                WHEN NOT (SELECT has_wal_status FROM source)
                  OR pg_catalog.current_setting('max_slot_wal_keep_size', true) = '-1'
                  OR EXISTS (SELECT FROM slots) THEN 'unavailable'
                ELSE 'empty'
           END AS logical_slot_safe_status
    FROM ranked
) AS families;
