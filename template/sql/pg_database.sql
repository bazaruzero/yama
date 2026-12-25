WITH candidates AS (
    SELECT d.datname, d.datfrozenxid, d.datminmxid,
           row_number() OVER (ORDER BY d.oid) AS member_rank
    FROM pg_catalog.pg_database AS d
    WHERE d.datconnlimit <> -2
)
SELECT jsonb_object_agg(pg_catalog.quote_ident(datname), pg_catalog.age(datfrozenxid))
           FILTER (WHERE member_rank <= 256) AS xid_age_by_database,
       jsonb_object_agg(pg_catalog.quote_ident(datname), pg_catalog.mxid_age(datminmxid))
           FILTER (WHERE member_rank <= 256) AS database_mxid_age,
       count(*) FILTER (WHERE member_rank > 256) AS age_omitted,
       pg_catalog.current_setting('autovacuum_freeze_max_age')::bigint
           AS autovacuum_freeze_max_age
FROM candidates;
