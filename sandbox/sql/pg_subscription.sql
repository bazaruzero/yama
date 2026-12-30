-- Select only public metadata. Subscription names are unique within a database.
WITH subscriptions AS (
    SELECT s.subdbid, d.datname, s.subname, s.subenabled, s.subslotname,
           count(*) OVER (PARTITION BY s.subname) AS name_count,
           array_to_string(ARRAY(
               SELECT quote_ident(pub) FROM unnest(s.subpublications) AS names(pub)
           ), ', ') AS publications
    FROM pg_catalog.pg_subscription AS s
    JOIN pg_catalog.pg_database AS d ON d.oid = s.subdbid
    ORDER BY s.subdbid, s.subname
    LIMIT 256
),
inventory AS (
    SELECT subdbid, subname, jsonb_build_object(
               'Subscription', quote_ident(subname) ||
                   CASE WHEN name_count > 1 THEN ' [' || datname || ']' ELSE '' END,
               'Database', datname,
               'Enabled', CASE WHEN subenabled THEN 'Yes' ELSE 'No' END,
               'Slot', coalesce(subslotname::text, ''),
               'Publications', CASE WHEN length(publications) > 1024
                                    THEN left(publications, 1021) || '...'
                                    ELSE publications END
           ) AS item
    FROM subscriptions
),
bounded AS (
    -- Include space for the records envelope within the 64 KiB snapshot limit.
    SELECT item, sum(octet_length(item::text)) OVER (ORDER BY subdbid, subname) AS bytes
    FROM inventory
)
SELECT coalesce(jsonb_agg(item ORDER BY bytes), '[]'::jsonb) AS subscriptions
FROM bounded WHERE bytes <= 61440;
