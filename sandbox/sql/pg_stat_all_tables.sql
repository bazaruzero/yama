-- Include user, system and TOAST tables in the connected database.
SELECT jsonb_build_object(pg_catalog.current_database(), coalesce(sum(n_dead_tup), 0))
           AS dead_tuples
FROM pg_catalog.pg_stat_all_tables;
