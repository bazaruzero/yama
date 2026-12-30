-- Both series share a baseline. A reset on any subscription invalidates
-- the interval for the combined counters.
WITH totals AS (
    SELECT sum(apply_error_count) AS apply_errors, sum(sync_error_count) AS sync_errors,
           extract(epoch FROM max(stats_reset)) AS reset_at
    FROM pg_catalog.pg_stat_subscription_stats
)
SELECT CASE WHEN apply_errors IS NULL THEN '{}'::jsonb
            ELSE jsonb_build_object('Apply Errors', apply_errors, 'Sync Errors', sync_errors)
       END AS subscription_errors,
       CASE WHEN apply_errors IS NULL THEN 'empty' ELSE 'ok' END AS subscription_errors_status,
       CASE WHEN reset_at IS NULL THEN '{}'::jsonb
            ELSE jsonb_build_object('Apply Errors', reset_at, 'Sync Errors', reset_at)
       END AS subscription_errors_reset
FROM totals;
