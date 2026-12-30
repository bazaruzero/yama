-- This view reports logical slots only, regardless of the decoding plugin.
WITH members AS (
    SELECT slot_name, spill_bytes, stats_reset,
           row_number() OVER (ORDER BY slot_name) AS member_rank
    FROM pg_catalog.pg_stat_replication_slots
)
SELECT coalesce(jsonb_object_agg(slot_name, spill_bytes)
                FILTER (WHERE member_rank <= 256), '{}'::jsonb) AS logical_spill_bytes,
       count(*) FILTER (WHERE member_rank > 256) AS logical_spill_omitted,
       CASE WHEN count(*) > 0 THEN 'ok' ELSE 'empty' END AS logical_spill_status,
       coalesce(jsonb_object_agg(slot_name, extract(epoch FROM stats_reset))
                FILTER (WHERE member_rank <= 256 AND stats_reset IS NOT NULL), '{}'::jsonb)
           AS logical_spill_reset
FROM members;
