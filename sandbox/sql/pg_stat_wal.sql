-- All four counters share the cluster-wide WAL statistics reset time.
SELECT jsonb_build_object('Generated', wal_bytes) AS wal_generation_bytes,
       'ok'::text AS wal_generation_status,
       jsonb_build_object('WAL Records', wal_records,
                          'Full Page Images', wal_fpi) AS wal_records_and_fpi,
       'ok'::text AS wal_records_status,
       jsonb_build_object('Buffers Full', wal_buffers_full) AS wal_buffers_full,
       'ok'::text AS wal_buffers_full_status,
       CASE WHEN stats_reset IS NULL THEN '{}'::jsonb
            ELSE jsonb_build_object(
                'Generated',        extract(epoch FROM stats_reset),
                'WAL Records',      extract(epoch FROM stats_reset),
                'Full Page Images', extract(epoch FROM stats_reset),
                'Buffers Full',     extract(epoch FROM stats_reset)
            )
       END AS wal_stats_reset
FROM pg_catalog.pg_stat_wal;
