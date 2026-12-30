-- Subscription error statistics were added in PostgreSQL 15.
SELECT '{}'::jsonb AS subscription_errors,
       'unavailable'::text AS subscription_errors_status,
       '{}'::jsonb AS subscription_errors_reset;
