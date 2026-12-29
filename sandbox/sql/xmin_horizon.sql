-- Measure visible XID ages across the instance. VACUUM computes a cutoff per relation.
WITH backends AS (
    -- A WAL sender reports the same xmin in both views. Attribute it to feedback once.
    SELECT max(pg_catalog.age(a.backend_xmin)) FILTER (
               WHERE r.pid IS NULL AND a.backend_type IS DISTINCT FROM 'autovacuum worker'
           ) AS backend_xmin,
           max(pg_catalog.age(a.backend_xmin)) FILTER (
               WHERE a.backend_type = 'autovacuum worker'
           ) AS autovacuum_xmin,
           max(pg_catalog.age(a.backend_xid)) AS backend_xid,
           max(pg_catalog.age(r.backend_xmin)) AS standby_feedback
    FROM pg_catalog.pg_stat_activity AS a
    LEFT JOIN pg_catalog.pg_stat_replication AS r ON r.pid = a.pid
    WHERE a.pid <> pg_catalog.pg_backend_pid()
),
slots AS (
    SELECT max(pg_catalog.age(xmin)) AS slot_xmin,
           max(pg_catalog.age(catalog_xmin)) AS slot_catalog_xmin
    FROM pg_catalog.pg_replication_slots
),
prepared AS (
    SELECT max(pg_catalog.age(transaction)) AS prepared_xid
    FROM pg_catalog.pg_prepared_xacts
)
-- Keep every source at each poll, including zero for sources with no visible XID.
SELECT max(greatest(0, xids)) AS xmin_horizon_age,
       jsonb_object_agg(source, greatest(0, xids)) AS xmin_horizon_age_by_source
FROM backends AS b
CROSS JOIN slots AS s
CROSS JOIN prepared AS p
CROSS JOIN LATERAL (VALUES
    ('Backend Xmin', b.backend_xmin),
    ('Autovacuum Xmin', b.autovacuum_xmin),
    ('Backend XID', b.backend_xid),
    ('Replication Slot Xmin', s.slot_xmin),
    ('Replication Slot Catalog Xmin', s.slot_catalog_xmin),
    ('Standby Feedback', b.standby_feedback),
    ('Prepared Transactions', p.prepared_xid)
) AS ages(source, xids);
