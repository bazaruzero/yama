WITH members AS (
    -- The database OID is stable across renames. No creation generation is available.
    SELECT 'v1:' || s.datid::text || '::' || pg_catalog.quote_ident(s.datname) AS member_key,
           row_number() OVER (ORDER BY s.datid) AS member_rank,
           s.xact_commit, s.xact_rollback,
           s.tup_inserted, s.tup_updated, s.tup_deleted,
           s.tup_returned, s.tup_fetched, s.temp_files, s.temp_bytes,
           s.deadlocks, s.stats_reset
    FROM pg_catalog.pg_stat_database AS s
    JOIN pg_catalog.pg_database AS d ON d.oid = s.datid
    WHERE d.datallowconn
)
SELECT jsonb_build_object(
           'commits',   sum(xact_commit),
           'rollbacks', sum(xact_rollback),
           'total',     sum(xact_commit) + sum(xact_rollback)
       ) AS transactions,
       -- Rank only family members. All eligible rows still contribute to totals.
       count(*) FILTER (WHERE member_rank > 256) AS stats_omitted,
       jsonb_object_agg(member_key, xact_commit + xact_rollback)
           FILTER (WHERE member_rank <= 256) AS transactions_by_database,
       jsonb_build_object(
           'inserted', sum(tup_inserted),
           'updated',  sum(tup_updated),
           'deleted',  sum(tup_deleted)
       ) AS tuple_modifications,
       jsonb_build_object(
           'returned', sum(tup_returned),
           'fetched',  sum(tup_fetched)
       ) AS tuple_reads,
       sum(temp_files) AS temp_files,
       jsonb_object_agg(member_key, temp_bytes)
           FILTER (WHERE member_rank <= 256) AS temp_bytes_by_database,
       sum(temp_bytes) AS temp_bytes,
       sum(deadlocks) AS deadlocks,
       jsonb_object_agg(member_key, deadlocks)
           FILTER (WHERE member_rank <= 256) AS deadlocks_by_database,
       coalesce(jsonb_object_agg(member_key, extract(epoch FROM stats_reset))
                FILTER (WHERE member_rank <= 256 AND stats_reset IS NOT NULL),
                '{}'::jsonb) AS database_stats_reset
FROM members;
