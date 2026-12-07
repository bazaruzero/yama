# DATA-01 design discussion

The operator described a misleading chart after an agent moved from server1 to server2 while reusing its data directory. The shared metric name and time range made the measurements look like one history. They asked to bind observations to the PostgreSQL host, port, and database, discover that source through the agent API, and show the three deployment roles in the web header. The workspace file `intent-data-01.md` records these decisions and the acceptance scenarios.

The checkout is `feature/source-aware-metric-history` at `0f984a5` with the four dashboard enhancements present. The storage key currently contains the metric name and timestamp. The agent API returns only timestamp and value. The frontend concurrently fetches series and retains some raw samples for local zoom. Source ownership therefore has to survive writes, reads, full page assembly, fragment replacement, and local redraw.

The main alternatives were a data directory per source and an additive source namespace within the existing Badger database. A separate directory would isolate reads but force operators to manage directory selection, and would complicate later archived history browsing. A namespace in the current directory lets the agent return to a known source and resume its history. Keep legacy records in their original keys because their source cannot be established.

A descriptor endpoint alone leaves metric reads ambiguous during a restart. A new API version could place source identity in each response body. A source selector plus response metadata on the existing endpoint gives new clients a verifiable contract and lets existing clients continue decoding a point array. The proposal uses the latter and requires discovery and binding on the new dashboard.

The operator specified the three identities and asked for natural English labels. The proposed header uses **Web UI**, **Agent**, and **Metrics source** in a single compact row that wraps. The process hostname identifies the frontend, the effective agent address comes from its config, and the verified descriptor identifies the chart data.

The intent left the response to a source change open. Two choices are to follow the current source automatically with a notice, or to pause for an explicit switch. The proposed behavior distinguishes a live view opened without a source from a saved source-bound URL. A live view follows the agent on the next network interaction and replaces the entire view. A source-bound entry requires an explicit switch when the source differs. Polling Off continues to mean no polling. A local zoom can use verified samples for the source the document already displays.

These API, transition, and layout choices are proposed for review. DATA-01 stays focused on attribution for existing metrics. DATA-03 covers archived-source navigation and DATA-05 can reuse the source namespace for families and snapshots.
