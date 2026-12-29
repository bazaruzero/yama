-- Share one pg_locks snapshot across the session and lock counts.
WITH locks AS MATERIALIZED (
    SELECT pid, granted, fastpath, mode, locktype, database, relation, page, tuple,
           virtualxid, transactionid, classid, objid, objsubid
    FROM pg_catalog.pg_locks
    -- Also excludes prepared transactions, which have no backend PID.
    WHERE pid <> pg_catalog.pg_backend_pid()
),
lock_counts AS (
    -- Count lock entries, including predicate locks. Keep virtualxid waits in the session counts.
    SELECT mode || ':' || granted || ':' || fastpath AS label, count(*) AS entries
    FROM locks
    WHERE locktype <> 'virtualxid'
    GROUP BY mode, granted, fastpath
),
waits AS MATERIALIZED (
    -- One backend can wait for at most one heavyweight lock at a time.
    SELECT locktype, mode,
           ROW(database, relation, page, tuple, virtualxid, transactionid::text,
               classid, objid, objsubid) AS target,
           count(*) AS waiters, min(pid) AS sole_waiter_pid
    FROM locks
    WHERE NOT granted AND mode <> 'SIReadLock'
    GROUP BY 1, 2, 3
),
-- PostgreSQL's standard lock conflict matrix (Table 13.2).
conflicts(requested, held) AS (
    VALUES
        ('AccessShareLock', ARRAY['AccessExclusiveLock']),
        ('RowShareLock', ARRAY['ExclusiveLock', 'AccessExclusiveLock']),
        ('RowExclusiveLock', ARRAY['ShareLock', 'ShareRowExclusiveLock',
                                   'ExclusiveLock', 'AccessExclusiveLock']),
        ('ShareUpdateExclusiveLock', ARRAY['ShareUpdateExclusiveLock', 'ShareLock',
                                           'ShareRowExclusiveLock', 'ExclusiveLock',
                                           'AccessExclusiveLock']),
        ('ShareLock', ARRAY['RowExclusiveLock', 'ShareUpdateExclusiveLock',
                            'ShareRowExclusiveLock', 'ExclusiveLock', 'AccessExclusiveLock']),
        ('ShareRowExclusiveLock', ARRAY['RowExclusiveLock', 'ShareUpdateExclusiveLock',
                                        'ShareLock', 'ShareRowExclusiveLock',
                                        'ExclusiveLock', 'AccessExclusiveLock']),
        ('ExclusiveLock', ARRAY['RowShareLock', 'RowExclusiveLock', 'ShareUpdateExclusiveLock',
                                'ShareLock', 'ShareRowExclusiveLock', 'ExclusiveLock',
                                'AccessExclusiveLock']),
        ('AccessExclusiveLock', ARRAY['AccessShareLock', 'RowShareLock', 'RowExclusiveLock',
                                      'ShareUpdateExclusiveLock', 'ShareLock',
                                      'ShareRowExclusiveLock', 'ExclusiveLock', 'AccessExclusiveLock'])
),
requests AS MATERIALIZED (
    -- Expand conflicting modes once per requested mode and target.
    SELECT w.*, unnest(c.held) AS held_mode
    FROM waits AS w
    JOIN conflicts AS c ON c.requested = w.mode
),
blockers AS (
    SELECT DISTINCT h.pid
    FROM requests AS r
    JOIN locks AS h ON h.granted AND h.locktype = r.locktype AND h.mode = r.held_mode
        AND ROW(h.database, h.relation, h.page, h.tuple, h.virtualxid, h.transactionid::text,
                h.classid, h.objid, h.objsubid)::record = r.target
    -- Ignore a backend's own lock when it is the only waiter upgrading its lock.
    WHERE r.waiters > 1 OR h.pid <> r.sole_waiter_pid
)
SELECT count(*) AS blocking_sessions,
       (SELECT coalesce(sum(waiters), 0)::bigint FROM waits) AS blocked_sessions,
       (SELECT jsonb_build_object('Total', coalesce(sum(entries), 0))
               || coalesce(jsonb_object_agg(label, entries), '{}'::jsonb)
        FROM lock_counts) AS heavyweight_locks
FROM blockers;
