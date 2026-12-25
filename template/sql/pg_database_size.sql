WITH eligible AS (
    SELECT pg_catalog.quote_ident(d.datname) AS database_name,
           d.oid,
           (pg_catalog.has_database_privilege(d.oid, 'CONNECT')
            OR pg_catalog.pg_has_role('pg_read_all_stats', 'USAGE')) AS readable
    FROM pg_catalog.pg_database AS d
    WHERE NOT d.datistemplate
      AND d.datconnlimit <> -2
), ranked AS (
    SELECT eligible.*, row_number() OVER (PARTITION BY readable ORDER BY oid) AS size_rank
    FROM eligible
), sizes AS MATERIALIZED (
    SELECT database_name, readable, size_rank,
           CASE WHEN readable AND size_rank <= 256
                THEN pg_catalog.pg_database_size(oid) END AS bytes
    FROM ranked
)
SELECT coalesce(jsonb_object_agg(database_name, bytes)
                FILTER (WHERE bytes IS NOT NULL), '{}'::jsonb) AS database_size_bytes,
       count(*) FILTER (WHERE readable AND size_rank > 256) AS size_omitted,
       CASE WHEN count(*) = 0 THEN 'empty'
            WHEN NOT bool_or(readable) THEN 'insufficient_privileges'
            WHEN count(bytes) = 0 THEN 'unavailable'
            WHEN NOT bool_and(readable) THEN 'partial_privileges'
            ELSE 'ok'
       END AS database_size_status
FROM sizes;
