-- This catalog is database-local. Expand schema and FOR ALL TABLES publications.
WITH inventory AS (
    SELECT p.pubname, jsonb_build_object(
               'Publication', quote_ident(p.pubname),
               'Tables', coalesce(t.n, 0),
               'All Tables', CASE WHEN p.puballtables THEN 'Yes' ELSE 'No' END,
               'INSERT', CASE WHEN p.pubinsert THEN 'Yes' ELSE 'No' END,
               'UPDATE', CASE WHEN p.pubupdate THEN 'Yes' ELSE 'No' END,
               'DELETE', CASE WHEN p.pubdelete THEN 'Yes' ELSE 'No' END,
               'TRUNCATE', CASE WHEN p.pubtruncate THEN 'Yes' ELSE 'No' END
           ) AS item
    FROM pg_catalog.pg_publication AS p
    LEFT JOIN (
        SELECT pubname, count(*) AS n
        FROM pg_catalog.pg_publication_tables
        GROUP BY pubname
    ) AS t USING (pubname)
    ORDER BY p.pubname
    LIMIT 256
)
SELECT coalesce(jsonb_agg(item ORDER BY pubname), '[]'::jsonb) AS publications
FROM inventory;
