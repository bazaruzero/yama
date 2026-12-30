-- Run only during recovery. The receiver view is empty after disconnection.
WITH recovery AS MATERIALIZED (
    SELECT pg_catalog.pg_last_wal_receive_lsn() AS received,
           pg_catalog.pg_last_wal_replay_lsn() AS replayed
)
SELECT CASE WHEN r.pid IS NULL THEN 0 ELSE 1 END AS wal_receiver_status,
       CASE WHEN r.last_msg_receipt_time IS NULL THEN '{}'::jsonb
            ELSE jsonb_build_object('Last Message', greatest(0, extract(epoch FROM
                pg_catalog.statement_timestamp() - r.last_msg_receipt_time)))
       END AS wal_receiver_message_seconds,
       CASE WHEN received >= replayed THEN
                jsonb_build_object('Backlog', pg_catalog.pg_wal_lsn_diff(received, replayed))
            ELSE '{}'::jsonb
       END AS wal_replay_backlog_bytes,
       CASE WHEN pg_catalog.pg_is_wal_replay_paused() THEN 1 ELSE 0 END AS wal_replay_pause_requested
FROM recovery LEFT JOIN pg_catalog.pg_stat_wal_receiver AS r ON true;
