with wet as (
    select
        case
            when wait_event is null then 'CPU'
            else wait_event_type
        end as wet_type
    from
        pg_stat_activity
    where
        state <> 'idle'
        and pid <> pg_backend_pid()
)
select
    count(*) filter (where wet_type = 'CPU')        as "CPU",
    count(*) filter (where wet_type = 'Activity')   as "Activity",
    count(*) filter (where wet_type = 'BufferPin')  as "BufferPin",
    count(*) filter (where wet_type = 'Client')     as "Client",
    count(*) filter (where wet_type = 'Extension')  as "Extension",
    count(*) filter (where wet_type = 'IO')         as "IO",
    count(*) filter (where wet_type = 'IPC')        as "IPC",
    count(*) filter (where wet_type = 'Lock')       as "Lock",
    count(*) filter (where wet_type = 'LWLock')     as "LWLock",
    count(*) filter (where wet_type = 'Timeout')    as "Timeout"
from
    wet
;