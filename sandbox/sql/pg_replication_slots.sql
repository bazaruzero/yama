WITH source AS MATERIALIZED (
    SELECT CASE WHEN pg_catalog.pg_is_in_recovery()
                THEN greatest(pg_catalog.pg_last_wal_receive_lsn(), pg_catalog.pg_last_wal_replay_lsn())
                ELSE pg_catalog.pg_current_wal_lsn()
           END AS end_lsn,
           pg_catalog.current_setting('server_version_num')::integer >= 130000 AS has_wal_status
),
slots AS MATERIALIZED (
    -- PostgreSQL 12 has neither wal_status nor safe_wal_size.
    SELECT s.slot_name, s.active, s.restart_lsn,
           to_jsonb(s)->>'wal_status' AS wal_status,
           -- Some versions report a number before the slot has reserved any WAL.
           CASE WHEN s.restart_lsn IS NOT NULL
                THEN (to_jsonb(s)->>'safe_wal_size')::bigint
           END AS safe_bytes
    FROM pg_catalog.pg_replication_slots AS s
    WHERE s.slot_type = 'physical'
),
retained AS (
    -- Overlapping LSN ranges must not be added across slots.
    SELECT slot_name, pg_catalog.pg_wal_lsn_diff(end_lsn, restart_lsn) AS bytes,
           row_number() OVER (ORDER BY restart_lsn, slot_name) AS member_rank
    FROM slots CROSS JOIN source
    WHERE restart_lsn <= end_lsn AND wal_status IS DISTINCT FROM 'lost'
),
headroom AS (
    SELECT slot_name, safe_bytes,
           row_number() OVER (ORDER BY safe_bytes, slot_name) AS member_rank
    FROM slots
    WHERE safe_bytes IS NOT NULL
)
SELECT jsonb_build_object(
           'Total', count(*),
           'Active', count(*) FILTER (WHERE active),
           'Inactive', count(*) FILTER (WHERE NOT active)
       ) AS physical_replication_slots,
       (SELECT coalesce(jsonb_object_agg(slot_name, bytes)
                        FILTER (WHERE member_rank <= 256), '{}'::jsonb)
        FROM retained) AS physical_slot_retained_bytes,
       (SELECT count(*) FROM retained WHERE member_rank > 256) AS retained_slots_omitted,
       CASE WHEN (SELECT has_wal_status FROM source) THEN jsonb_build_object(
                'reserved', count(*) FILTER (WHERE wal_status = 'reserved'),
                'extended', count(*) FILTER (WHERE wal_status = 'extended'),
                'unreserved', count(*) FILTER (WHERE wal_status = 'unreserved'),
                'lost', count(*) FILTER (WHERE wal_status = 'lost'),
                'Unknown', count(*) FILTER (WHERE wal_status IS NULL)
            ) ELSE '{}'::jsonb
       END AS physical_slots_by_wal_status,
       CASE WHEN (SELECT has_wal_status FROM source) THEN 'ok' ELSE 'unavailable' END
           AS physical_slot_status_availability,
       (SELECT coalesce(jsonb_object_agg(slot_name, safe_bytes)
                        FILTER (WHERE member_rank <= 256), '{}'::jsonb)
        FROM headroom) AS physical_slot_safe_bytes,
       (SELECT count(*) FROM headroom WHERE member_rank > 256) AS safe_slots_omitted,
       CASE WHEN count(safe_bytes) > 0 THEN 'ok'
            WHEN NOT (SELECT has_wal_status FROM source)
              OR pg_catalog.current_setting('max_slot_wal_keep_size', true) = '-1'
              OR count(*) > 0 THEN 'unavailable'
            ELSE 'empty'
       END AS physical_slot_safe_status
FROM slots;
