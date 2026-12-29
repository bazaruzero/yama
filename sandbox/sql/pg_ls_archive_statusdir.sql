-- Skip the scan when the server is not configured to archive in its current role.
WITH archiver AS (
    SELECT CASE pg_catalog.current_setting('archive_mode')
               WHEN 'always' THEN true
               WHEN 'on' THEN NOT pg_catalog.pg_is_in_recovery()
               ELSE false
           END AS enabled
)
SELECT CASE WHEN enabled THEN jsonb_build_object(
                'Pending', (SELECT count(*) FROM pg_catalog.pg_ls_archive_statusdir()
                            WHERE name LIKE '%.ready')
            )
            ELSE '{}'::jsonb
       END AS wal_archive_queue,
       CASE WHEN enabled THEN 'ok' ELSE 'unavailable' END AS wal_archive_queue_status
FROM archiver;
