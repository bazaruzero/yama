SELECT CASE WHEN pg_catalog.pg_is_in_recovery() THEN 'Replica' ELSE 'Master' END AS server_role,
       pg_catalog.version() AS server_version,
       CASE pg_catalog.family(addr)
           WHEN 4 THEN pg_catalog.host(addr) || ':' || port::text
           WHEN 6 THEN '[' || pg_catalog.host(addr) || ']:' || port::text
           ELSE 'Unix socket'
       END AS server_address,
       coalesce(nullif(pg_catalog.current_setting('cluster_name'), ''), 'Not set') AS cluster_name,
       pg_catalog.to_char(pg_catalog.pg_postmaster_start_time() AT TIME ZONE 'UTC',
                          'YYYY-MM-DD HH24:MI:SS "UTC"') AS server_started_at,
       pg_catalog.current_setting('wal_level') AS wal_level,
       CASE commit_mode
           WHEN 'on' THEN 'Sync'
           WHEN 'off' THEN 'Async'
           WHEN 'local' THEN 'Local Sync'
           ELSE commit_mode
       END AS synchronous_commit,
       coalesce(nullif(pg_catalog.current_setting('synchronous_standby_names'), ''),
                'Not set') AS synchronous_standby_names,
       pg_catalog.current_setting('archive_mode') AS archive_mode
FROM (
    SELECT pg_catalog.inet_server_addr() AS addr,
           pg_catalog.inet_server_port() AS port,
           pg_catalog.current_setting('synchronous_commit') AS commit_mode
) AS server;
