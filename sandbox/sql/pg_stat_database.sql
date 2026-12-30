WITH members AS (
    -- The database OID is stable across renames. No creation generation is available.
    SELECT 'v1:' || s.datid::text || '::' || pg_catalog.quote_ident(s.datname) AS member_key,
           row_number() OVER (ORDER BY s.datid) AS member_rank,
           s.datid, s.datname, s.tup_inserted, s.tup_updated, s.tup_deleted,
           s.tup_returned, s.tup_fetched, s.deadlocks, s.conflicts, s.temp_files, s.temp_bytes,
           s.blks_hit, s.blks_read, s.blk_read_time, s.blk_write_time,
           s.xact_commit, s.xact_rollback, s.stats_reset, s.active_time,
           s.sessions, s.sessions_abandoned, s.sessions_fatal, s.sessions_killed
    FROM pg_catalog.pg_stat_database AS s
    JOIN pg_catalog.pg_database AS d ON d.oid = s.datid
    WHERE d.datallowconn
),
io_members AS MATERIALIZED (
    -- Reserve one series for Total. Include all connectable databases in the sum.
    SELECT member_key, blks_hit, blks_read, blk_read_time, blk_write_time, stats_reset
    FROM members
    WHERE member_rank <= 255
    UNION ALL
    SELECT 'v1:total::Total', sum(blks_hit), sum(blks_read),
           sum(blk_read_time), sum(blk_write_time), max(stats_reset)
    FROM members
    HAVING count(*) > 0
),
timed_io AS (
    SELECT member_key, blk_read_time, blk_write_time
    FROM io_members
    WHERE pg_catalog.current_setting('track_io_timing') = 'on'
),
tuple_extracts AS (
    -- Keep both scan counters for each selected database, even at the series limit.
    SELECT 'v1:' || m.datid::text || '-' || t.operation || '::' ||
           pg_catalog.quote_ident(m.datname) || ' / ' || t.operation AS member_key,
           t.tuples, m.stats_reset
    FROM members AS m
    CROSS JOIN LATERAL (VALUES
        ('Returned', m.tup_returned),
        ('Fetched', m.tup_fetched)
    ) AS t(operation, tuples)
    WHERE m.member_rank <= 128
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
       coalesce(jsonb_object_agg(member_key, deadlocks)
                FILTER (WHERE member_rank <= 256),
                '{}'::jsonb) AS deadlocks_by_database,
       coalesce(jsonb_object_agg(member_key, conflicts)
                FILTER (WHERE member_rank <= 256),
                '{}'::jsonb) AS conflicts_by_database,
       coalesce(jsonb_object_agg(member_key, temp_files)
                FILTER (WHERE member_rank <= 256),
                '{}'::jsonb) AS temp_files_by_database,
       coalesce(jsonb_object_agg(member_key, temp_bytes)
                FILTER (WHERE member_rank <= 256),
                '{}'::jsonb) AS temp_bytes_by_database,
       -- Only database keys participate in the hit ratio. The read counter also serves the rate chart.
       coalesce(jsonb_object_agg(member_key, blks_hit) FILTER (WHERE member_rank <= 255),
                '{}'::jsonb) AS cache_hits_by_database,
       count(*) FILTER (WHERE member_rank > 255) AS cache_omitted,
       (SELECT coalesce(jsonb_object_agg(member_key, blks_hit), '{}'::jsonb)
        FROM io_members) AS buffer_hits_by_database,
       (SELECT coalesce(jsonb_object_agg(member_key, blks_read), '{}'::jsonb)
        FROM io_members) AS block_reads_by_database,
       (SELECT coalesce(jsonb_object_agg(member_key, blks_read * pg_catalog.current_setting('block_size')::integer),
                        '{}'::jsonb)
        FROM io_members) AS block_read_bytes_by_database,
       count(*) FILTER (WHERE member_rank > 255) AS io_omitted,
       (SELECT coalesce(jsonb_object_agg(member_key, blk_read_time), '{}'::jsonb)
        FROM timed_io) AS block_read_ms_by_database,
       (SELECT coalesce(jsonb_object_agg(member_key, blk_write_time), '{}'::jsonb)
        FROM timed_io) AS block_write_ms_by_database,
       count(*) FILTER (WHERE member_rank > 255 AND pg_catalog.current_setting('track_io_timing') = 'on')
           AS io_time_omitted,
       CASE WHEN pg_catalog.current_setting('track_io_timing') = 'off' THEN 'unavailable'
            WHEN count(*) = 0 THEN 'empty' ELSE 'ok' END AS block_read_time_status,
       CASE WHEN pg_catalog.current_setting('track_io_timing') = 'off' THEN 'unavailable'
            WHEN count(*) = 0 THEN 'empty' ELSE 'ok' END AS block_write_time_status,
       (SELECT coalesce(jsonb_object_agg(member_key, extract(epoch FROM stats_reset)), '{}'::jsonb)
        FROM io_members WHERE stats_reset IS NOT NULL) AS io_database_reset,
       -- Convert cumulative milliseconds to seconds before the dashboard computes the rate.
       coalesce(jsonb_object_agg(member_key, active_time / 1000.0)
                FILTER (WHERE member_rank <= 256),
                '{}'::jsonb) AS active_time_seconds_by_database,
       count(*) FILTER (WHERE member_rank > 256) AS active_time_omitted,
       CASE WHEN count(*) = 0 THEN 'empty' ELSE 'ok' END AS active_time_status,
       -- Reserve one slot for Total and include every connectable database in it.
       CASE WHEN count(*) = 0 THEN '{}'::jsonb
            ELSE jsonb_build_object('v1:total::Total', sum(sessions))
                 || jsonb_object_agg(member_key, sessions) FILTER (WHERE member_rank <= 255)
       END AS sessions_by_database,
       count(*) FILTER (WHERE member_rank > 255) AS sessions_omitted,
       CASE WHEN count(*) = 0 THEN 'empty' ELSE 'ok' END AS sessions_status,
       -- Session rates need a Total reset marker. Transactions retain all 256 database slots.
       coalesce(jsonb_object_agg(member_key, extract(epoch FROM stats_reset))
                FILTER (WHERE member_rank <= 255 AND stats_reset IS NOT NULL),
                '{}'::jsonb)
       || CASE WHEN max(stats_reset) IS NULL THEN '{}'::jsonb
               ELSE jsonb_build_object('v1:total::Total', extract(epoch FROM max(stats_reset)))
          END AS session_database_reset,
       -- Include all connectable databases. The pgSCV residual also includes open sessions.
       CASE WHEN count(*) = 0 THEN '{}'::jsonb
            ELSE jsonb_build_object(
                'Total',     sum(sessions),
                'abandoned', sum(sessions_abandoned),
                'fatal',     sum(sessions_fatal),
                'killed',    sum(sessions_killed),
                'normal',    sum(sessions - sessions_abandoned - sessions_fatal - sessions_killed)
            )
       END AS sessions_by_status,
       CASE WHEN count(*) = 0 THEN 'empty' ELSE 'ok' END AS session_status_availability,
       -- A reset in any contributing database breaks the interval for every status and Total.
       CASE WHEN max(stats_reset) IS NULL THEN '{}'::jsonb
            ELSE jsonb_build_object(
                'Total',     extract(epoch FROM max(stats_reset)),
                'abandoned', extract(epoch FROM max(stats_reset)),
                'fatal',     extract(epoch FROM max(stats_reset)),
                'killed',    extract(epoch FROM max(stats_reset)),
                'normal',    extract(epoch FROM max(stats_reset))
            )
       END AS session_status_reset,
       coalesce(jsonb_object_agg(member_key, extract(epoch FROM stats_reset))
                FILTER (WHERE member_rank <= 256 AND stats_reset IS NOT NULL),
                '{}'::jsonb) AS database_stats_reset,
       (SELECT coalesce(jsonb_object_agg(member_key, tuples), '{}'::jsonb)
        FROM tuple_extracts) AS tuple_extracts_by_database,
       2 * count(*) FILTER (WHERE member_rank > 128) AS tuple_extracts_omitted,
       (SELECT coalesce(jsonb_object_agg(member_key, extract(epoch FROM stats_reset)), '{}'::jsonb)
        FROM tuple_extracts WHERE stats_reset IS NOT NULL) AS tuple_extracts_reset,
       (SELECT coalesce(jsonb_object_agg(member_key, tuples), '{}'::jsonb)
        FROM tuple_modifications) AS tuple_modifications_by_database,
       3 * count(*) FILTER (WHERE member_rank > 85) AS tuple_modifications_omitted,
       (SELECT coalesce(jsonb_object_agg(member_key, extract(epoch FROM stats_reset)), '{}'::jsonb)
        FROM tuple_modifications WHERE stats_reset IS NOT NULL) AS tuple_modifications_reset
FROM members;
