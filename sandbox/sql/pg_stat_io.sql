WITH relation_io AS MATERIALIZED (
    -- One row conversion covers both layouts: op_bytes in 16-17 and byte counters in 18+.
    -- WAL (including segment initialization) and local temporary relations are out of scope.
    SELECT CASE backend_type
               WHEN 'client backend' THEN 'Client Backend'
               WHEN 'autovacuum worker' THEN 'Autovacuum Worker'
               WHEN 'background writer' THEN 'Background Writer'
               WHEN 'checkpointer' THEN 'Checkpointer'
               WHEN 'background worker' THEN 'Background Worker'
               WHEN 'parallel worker' THEN 'Parallel Worker'
               ELSE 'Other'
           END AS backend,
           CASE context
               WHEN 'bulkread' THEN 'Bulk Read'
               WHEN 'bulkwrite' THEN 'Bulk Write'
               ELSE initcap(context)
           END AS io_context,
           reads, writes, extends, evictions, reuses, fsyncs, stats_reset,
           to_jsonb(i) AS counters
    FROM pg_catalog.pg_stat_io AS i
    WHERE object = 'relation' AND context <> 'init'
),
totals AS MATERIALIZED (
    -- Preserve NULL for an operation the backend or context cannot perform.
    SELECT backend, io_context,
           sum(coalesce((counters->>'read_bytes')::numeric,
                        reads * (counters->>'op_bytes')::numeric)) AS bytes_read,
           sum(coalesce((counters->>'write_bytes')::numeric,
                        writes * (counters->>'op_bytes')::numeric)) AS bytes_written,
           sum(coalesce((counters->>'extend_bytes')::numeric,
                        extends * (counters->>'op_bytes')::numeric)) AS bytes_extended,
           sum(evictions) AS evictions, sum(reuses) AS reuses, sum(fsyncs) AS fsyncs,
           max(stats_reset) AS stats_reset
    FROM relation_io
    GROUP BY GROUPING SETS ((backend), (io_context))
),
writers AS (
    -- Keep the same three writer groups as the pre-16 pg_stat_bgwriter counters.
    SELECT CASE WHEN backend IN ('Checkpointer', 'Background Writer') THEN backend
                ELSE 'Backends' END AS writer,
           sum(bytes_written) AS bytes
    FROM totals
    WHERE backend IS NOT NULL
    GROUP BY 1
),
shares AS (
    SELECT writer, bytes, sum(bytes) OVER () AS total_bytes
    FROM writers
)
SELECT jsonb_object_agg(backend, bytes_read)
           FILTER (WHERE backend IS NOT NULL AND bytes_read IS NOT NULL) AS read_bytes_by_backend,
       'ok'::text AS backend_reads_status,
       jsonb_object_agg(backend, bytes_written)
           FILTER (WHERE backend IS NOT NULL AND bytes_written IS NOT NULL) AS write_bytes_by_backend,
       jsonb_object_agg(io_context, bytes_read)
           FILTER (WHERE io_context IS NOT NULL AND bytes_read IS NOT NULL) AS read_bytes_by_context,
       'ok'::text AS context_reads_status,
       jsonb_object_agg(io_context, bytes_written)
           FILTER (WHERE io_context IS NOT NULL AND bytes_written IS NOT NULL) AS write_bytes_by_context,
       'ok'::text AS context_writes_status,
       jsonb_object_agg(io_context, evictions)
           FILTER (WHERE io_context IS NOT NULL AND evictions IS NOT NULL) AS evictions_by_context,
       'ok'::text AS evictions_status,
       jsonb_object_agg(io_context, reuses)
           FILTER (WHERE io_context IS NOT NULL AND reuses IS NOT NULL) AS reuses_by_context,
       'ok'::text AS reuses_status,
       jsonb_object_agg(backend, fsyncs)
           FILTER (WHERE backend IS NOT NULL AND fsyncs IS NOT NULL) AS fsyncs_by_backend,
       jsonb_object_agg(backend, bytes_extended)
           FILTER (WHERE backend IS NOT NULL AND bytes_extended IS NOT NULL) AS extend_bytes_by_backend,
       'ok'::text AS extensions_status,
       (SELECT jsonb_object_agg(writer, bytes) FROM shares) AS buffer_write_bytes,
       (SELECT jsonb_object_agg(writer, total_bytes) FROM shares) AS buffer_write_total_bytes,
       jsonb_strip_nulls(
           jsonb_object_agg(coalesce(backend, io_context), extract(epoch FROM stats_reset))
           || jsonb_build_object('Backends', extract(epoch FROM max(stats_reset)))
       ) AS io_stats_reset
FROM totals;
