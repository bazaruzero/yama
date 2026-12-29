-- Keep the directory scan independent of access to pg_wal/archive_status.
SELECT jsonb_build_object(
           'WAL Size', coalesce(sum(size), 0),
           'Min WAL Size', pg_catalog.pg_size_bytes(pg_catalog.current_setting('min_wal_size')),
           'Max WAL Size', pg_catalog.pg_size_bytes(pg_catalog.current_setting('max_wal_size'))
       ) AS wal_directory_size,
       'ok'::text AS wal_directory_status
FROM pg_catalog.pg_ls_waldir();
