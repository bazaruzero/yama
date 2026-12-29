-- Only archive_mode = always runs the archiver during recovery.
WITH archiver AS (
    SELECT CASE pg_catalog.current_setting('archive_mode')
               WHEN 'always' THEN true
               WHEN 'on' THEN NOT pg_catalog.pg_is_in_recovery()
               ELSE false
           END AS enabled
)
SELECT CASE WHEN enabled THEN jsonb_build_object(
                'Archived', archived_count,
                'Failed',   failed_count
            )
            ELSE '{}'::jsonb
       END AS wal_archiving,
       CASE WHEN enabled THEN 'ok' ELSE 'unavailable' END AS wal_archiving_status,
       CASE WHEN enabled AND stats_reset IS NOT NULL THEN jsonb_build_object(
                'Archived', extract(epoch FROM stats_reset),
                'Failed',   extract(epoch FROM stats_reset)
            )
            ELSE '{}'::jsonb
       END AS wal_archiving_reset
FROM pg_catalog.pg_stat_archiver
CROSS JOIN archiver;
