# Show counter rates per second

The DBA wants to see how quickly selected PostgreSQL counters change. A single graph setting should make it possible to compare a cumulative transaction panel with a transactions-per-second panel using already collected history.

We considered adding type metadata to the agent response and having the graph configuration declare counter behavior. The DBA selected the frontend-only approach and named the setting `rate`. Use a Boolean per graph, default off. The DBA selects the counter series. The agent already supplies source-bound original points with exact timestamps.

Compute consecutive differences over elapsed seconds. Start each selected range with a fresh baseline. Use the lower reading after a decrease as the next baseline and leave a gap at the decrease. Preserve measured zeros and average valid rates only after deriving them. Keep hover, legend, thresholds, and zoom in the selected display mode.

The first release covers named series, including children of `multi` queries. Dynamic family rate policy depends on snapshot membership and can be handled in a dedicated change.
