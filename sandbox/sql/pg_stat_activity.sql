WITH event_counts AS MATERIALIZED (
    -- Keep native type names for the breakdown and count each session once.
    SELECT CASE WHEN wait_event IS NULL THEN 'CPU'
                ELSE coalesce(wait_event_type, 'Other') END AS kind,
           wait_event,
           count(*) AS sessions
    FROM pg_catalog.pg_stat_activity
    WHERE pid <> pg_catalog.pg_backend_pid()
      AND state <> 'idle'
    GROUP BY 1, 2
),
wait_types(kind) AS (
    -- The multi output needs the same keys on every PostgreSQL version.
    VALUES ('CPU'), ('IO'), ('Lock'), ('LWLock'), ('BufferPin'), ('Buffer'),
           ('Activity'), ('Extension'), ('Client'), ('IPC'), ('Timeout'),
           ('InjectionPoint'), ('Other')
),
type_counts AS (
    -- Fold unrecognized types into Other only on the summary chart.
    SELECT coalesce(t.kind, 'Other') AS kind, sum(e.sessions) AS sessions
    FROM event_counts AS e
    LEFT JOIN wait_types AS t USING (kind)
    GROUP BY 1
)
SELECT (SELECT jsonb_object_agg(t.kind, coalesce(c.sessions, 0))
        FROM wait_types AS t
        LEFT JOIN type_counts AS c USING (kind)) AS wait_event_types,
       coalesce(jsonb_object_agg(
           CASE WHEN wait_event IS NULL THEN 'CPU'
                ELSE kind || ':' || wait_event END,
           sessions
       ), '{}'::jsonb) AS wait_events
FROM event_counts;
