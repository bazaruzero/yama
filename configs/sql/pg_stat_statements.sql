-- Adjust the schema if the extension is installed outside public.
WITH buckets AS (
    SELECT CASE WHEN calls = 0 THEN 'No calls'
                WHEN calls = 1 THEN 'One call'
                ELSE 'Repeated calls'
           END AS frequency,
           count(*) AS entries
    FROM public.pg_stat_statements
    WHERE dbid = (SELECT oid FROM pg_catalog.pg_database
                  WHERE datname = pg_catalog.current_database())
    GROUP BY 1
)
SELECT COALESCE(sum(entries), 0) AS statement_entries,
       COALESCE(jsonb_object_agg(frequency, entries), '{}'::jsonb) AS statement_frequency,
       CASE WHEN count(*) = 0 THEN 'empty' ELSE 'ok' END AS statement_status
FROM buckets
