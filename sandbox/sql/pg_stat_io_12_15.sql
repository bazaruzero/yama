-- Before pg_stat_io, only the writer breakdown and backend fsyncs are available.
WITH writers AS (
    SELECT w.name, w.buffers * pg_catalog.current_setting('block_size')::numeric AS bytes,
           b.buffers_backend_fsync, b.stats_reset
    FROM pg_catalog.pg_stat_bgwriter AS b
    CROSS JOIN LATERAL (VALUES
        ('Checkpointer', b.buffers_checkpoint),
        ('Background Writer', b.buffers_clean),
        ('Backends', b.buffers_backend)
    ) AS w(name, buffers)
),
shares AS (
    SELECT *, sum(bytes) OVER () AS total_bytes
    FROM writers
)
SELECT '{}'::jsonb AS read_bytes_by_backend,
       'unavailable'::text AS backend_reads_status,
       jsonb_object_agg(name, bytes) AS write_bytes_by_backend,
       '{}'::jsonb AS read_bytes_by_context,
       'unavailable'::text AS context_reads_status,
       '{}'::jsonb AS write_bytes_by_context,
       'unavailable'::text AS context_writes_status,
       '{}'::jsonb AS evictions_by_context,
       'unavailable'::text AS evictions_status,
       '{}'::jsonb AS reuses_by_context,
       'unavailable'::text AS reuses_status,
       jsonb_build_object('Backends', max(buffers_backend_fsync)) AS fsyncs_by_backend,
       '{}'::jsonb AS extend_bytes_by_backend,
       'unavailable'::text AS extensions_status,
       jsonb_object_agg(name, bytes) AS buffer_write_bytes,
       jsonb_object_agg(name, total_bytes) AS buffer_write_total_bytes,
       jsonb_strip_nulls(jsonb_object_agg(name, extract(epoch FROM stats_reset))) AS io_stats_reset
FROM shares;
