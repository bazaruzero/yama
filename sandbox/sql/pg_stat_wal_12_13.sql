-- Estimate generation from the primary's insert position before pg_stat_wal.
-- The distance includes WAL page headers, alignment and skipped segment space.
SELECT jsonb_build_object('Generated', pg_catalog.pg_wal_lsn_diff(
           pg_catalog.pg_current_wal_insert_lsn(), '0/0'::pg_catalog.pg_lsn
       )) AS wal_generation_bytes,
       'ok'::text AS wal_generation_status,
       '{}'::jsonb AS wal_records_and_fpi,
       'unavailable'::text AS wal_records_status,
       '{}'::jsonb AS wal_buffers_full,
       'unavailable'::text AS wal_buffers_full_status,
       '{}'::jsonb AS wal_stats_reset;
