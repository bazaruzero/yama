-- PostgreSQL 12-16 reports checkpoints and restartpoints in the same counters.
SELECT jsonb_build_object('Timed', checkpoints_timed,
                          'Requested', checkpoints_req) AS checkpoint_activity,
       jsonb_build_object('Write', checkpoint_write_time) AS checkpointer_write_ms,
       jsonb_build_object('Sync', checkpoint_sync_time) AS checkpointer_sync_ms,
       jsonb_build_object('Allocated', buffers_alloc) AS buffer_allocations,
       jsonb_build_object('Limit Hits', maxwritten_clean) AS bgwriter_limit_hits,
       CASE WHEN stats_reset IS NULL THEN '{}'::jsonb
            ELSE jsonb_build_object(
                'Write', extract(epoch FROM stats_reset),
                'Sync', extract(epoch FROM stats_reset),
                'Allocated', extract(epoch FROM stats_reset),
                'Limit Hits', extract(epoch FROM stats_reset)
            )
       END AS writer_stats_reset
FROM pg_catalog.pg_stat_bgwriter;
