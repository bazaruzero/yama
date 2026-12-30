-- Logical decoding spill counters were added in PostgreSQL 14.
SELECT '{}'::jsonb AS logical_spill_bytes,
       0::bigint AS logical_spill_omitted,
       'unavailable'::text AS logical_spill_status,
       '{}'::jsonb AS logical_spill_reset;
