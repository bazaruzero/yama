-- PostgreSQL 14+ enforces a failsafe floor of 105% of the freeze limit.
SELECT greatest(
           max(setting::bigint) FILTER (WHERE name = 'vacuum_failsafe_age'),
           max(setting::bigint) FILTER (WHERE name = 'autovacuum_freeze_max_age') * 105 / 100
       ) AS effective_vacuum_failsafe_age
FROM pg_catalog.pg_settings
WHERE name IN ('autovacuum_freeze_max_age', 'vacuum_failsafe_age');
