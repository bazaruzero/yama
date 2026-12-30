-- PostgreSQL 17+ keeps separate reset times for the two processes.
-- Count each reason across both roles, including periods that span promotion.
SELECT jsonb_build_object('Timed', c.num_timed + c.restartpoints_timed,
                          'Requested', c.num_requested + c.restartpoints_req) AS checkpoint_activity,
       jsonb_build_object('Write', c.write_time) AS checkpointer_write_ms,
       jsonb_build_object('Sync', c.sync_time) AS checkpointer_sync_ms,
       jsonb_build_object('Allocated', b.buffers_alloc) AS buffer_allocations,
       jsonb_build_object('Limit Hits', b.maxwritten_clean) AS bgwriter_limit_hits,
       jsonb_strip_nulls(jsonb_build_object(
           'Write', extract(epoch FROM c.stats_reset),
           'Sync', extract(epoch FROM c.stats_reset),
           'Allocated', extract(epoch FROM b.stats_reset),
           'Limit Hits', extract(epoch FROM b.stats_reset)
       )) AS writer_stats_reset
FROM pg_catalog.pg_stat_checkpointer AS c
CROSS JOIN pg_catalog.pg_stat_bgwriter AS b;
