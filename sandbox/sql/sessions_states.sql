with ss as (
    select
        state
    from
        pg_stat_activity
    where
        pid <> pg_backend_pid()
)
select
    count(*) filter (where state = 'starting')                      as "starting",
    count(*) filter (where state = 'active')                        as "active",
    count(*) filter (where state = 'idle')                          as "idle",
    count(*) filter (where state = 'idle in transaction')           as "idle_in_transaction",
    count(*) filter (where state = 'idle in transaction (aborted)') as "idle_in_transaction_aborted",
    count(*) filter (where state = 'fastpath function call')        as "fastpath_function_call",
    count(*) filter (where state = 'disabled')                      as "disabled"
from
    ss
;