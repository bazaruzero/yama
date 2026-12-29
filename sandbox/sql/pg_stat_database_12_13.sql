WITH members AS (
    -- The database OID is stable across renames. No creation generation is available.
    SELECT 'v1:' || s.datid::text || '::' || pg_catalog.quote_ident(s.datname) AS member_key,
           row_number() OVER (ORDER BY s.datid) AS member_rank,
           s.datid, s.datname, s.tup_inserted, s.tup_updated, s.tup_deleted,
           s.xact_commit, s.xact_rollback, s.stats_reset
    FROM pg_catalog.pg_stat_database AS s
    JOIN pg_catalog.pg_database AS d ON d.oid = s.datid
    WHERE d.datallowconn
),
tuple_modifications AS (
    -- Keep each database's three counters together under the 256-member limit.
    SELECT 'v1:' || m.datid::text || '-' || t.operation || '::' ||
           pg_catalog.quote_ident(m.datname) || ' / ' || t.operation AS member_key,
           t.tuples, m.stats_reset
    FROM members AS m
    CROSS JOIN LATERAL (VALUES
        ('INSERT', m.tup_inserted),
        ('UPDATE', m.tup_updated),
        ('DELETE', m.tup_deleted)
    ) AS t(operation, tuples)
    WHERE m.member_rank <= 85
)
SELECT jsonb_build_object(
           'commits',   coalesce(sum(xact_commit), 0),
           'rollbacks', coalesce(sum(xact_rollback), 0),
           'Total',     coalesce(sum(xact_commit) + sum(xact_rollback), 0)
       ) AS transactions,
       -- Rank only family members. All eligible rows still contribute to totals.
       count(*) FILTER (WHERE member_rank > 256) AS stats_omitted,
       coalesce(jsonb_object_agg(member_key, xact_commit + xact_rollback)
                FILTER (WHERE member_rank <= 256),
                '{}'::jsonb) AS transactions_by_database,
       -- PostgreSQL 12 and 13 have no session start counter.
       '{}'::jsonb AS sessions_by_database,
       0::bigint AS sessions_omitted,
       'unavailable'::text AS sessions_status,
       '{}'::jsonb AS session_database_reset,
       '{}'::jsonb AS sessions_by_status,
       'unavailable'::text AS session_status_availability,
       '{}'::jsonb AS session_status_reset,
       coalesce(jsonb_object_agg(member_key, extract(epoch FROM stats_reset))
                FILTER (WHERE member_rank <= 256 AND stats_reset IS NOT NULL),
                '{}'::jsonb) AS database_stats_reset,
       (SELECT coalesce(jsonb_object_agg(member_key, tuples), '{}'::jsonb)
        FROM tuple_modifications) AS tuple_modifications_by_database,
       3 * count(*) FILTER (WHERE member_rank > 85) AS tuple_modifications_omitted,
       (SELECT coalesce(jsonb_object_agg(member_key, extract(epoch FROM stats_reset)), '{}'::jsonb)
        FROM tuple_modifications WHERE stats_reset IS NOT NULL) AS tuple_modifications_reset
FROM members;
