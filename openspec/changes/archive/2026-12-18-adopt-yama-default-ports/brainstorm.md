# Choose predictable ports for YAMA

CFG-02 starts on main at `7ec84e9699428d388fee5b4b6ef787a7b8414446`.

A DBA may run several PostgreSQL clusters and monitoring agents on a
single machine. The old defaults use 8080 for the API and 8081 for the
dashboard. The sandbox already needs 8081 for its second API and moves
the dashboard to 8089. Keeping the dashboard at the end of a block
leaves room to number agents consecutively.

## Which ports?

The maintainer chose TCP 19260–19269. Use 19260 for the first API,
19261–19268 for additional agents and 19269 for the dashboard. An
operator sets each additional port explicitly. The sandbox will use
19260, 19261 and 19269. PostgreSQL keeps its own connection settings.

The [IANA registry](https://www.iana.org/assignments/service-names-port-numbers?search=192)
lists 19221–19282 as unassigned at the time of selection. The block
sits below the usual dynamic ranges on [Linux](https://docs.kernel.org/networking/ip-sysctl.html#ip-local-port-range-2-integers)
and [Windows](https://learn.microsoft.com/en-us/troubleshoot/windows-server/networking/default-dynamic-port-range-tcpip-chang)
and the default [NodePort range](https://kubernetes.io/docs/concepts/services-networking/service/#type-nodeport).
We found no overlap among the common database and monitoring defaults
checked, including [PostgreSQL](https://www.postgresql.org/docs/current/runtime-config-connection.html),
[PgBouncer](https://www.pgbouncer.org/config.html), [Zabbix](https://www.zabbix.com/documentation/current/en/manual/installation/requirements),
[Prometheus exporters](https://github.com/prometheus/prometheus/wiki/Default-port-allocations)
and [PMM](https://docs.percona.com/percona-monitoring-and-management/3/install-pmm/plan-pmm-installation/network_and_firewall.html).
[Okmeter](https://okmeter.ru/misc/docs) documents StatsD on UDP 8125.
This is a convention. Other software can use these ports.

## How should upgrades work?

Changing examples alone would leave users who omit fields on different
ports from users who copy the examples. The maintainer chose matching
defaults in both programs, both dashboard configuration formats, examples
and guides. Explicit settings keep working, including 8080 and 8081.
A busy port must still fail at startup. Picking another port automatically
would break configured clients and make firewall rules unpredictable.

Document the upgrade and rollback, including how to pin previous ports.
The dashboard derives its default log identity from the listen port.
Cover that in the examples and checks. Use one breaking change for 0.8.0
and hold the applied work for maintainer review.
