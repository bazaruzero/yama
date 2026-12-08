## Decisions

1. Derive the mode from the full configured list. The panel needs `column_chart: true` and at least two named series with nonempty parts on both sides of their last dot and the same parent before that dot. This is the local configuration convention. The frontend can apply it while the agent is unavailable. Independent scalar metrics should use names without a shared dotted parent when they need adjacent columns.
2. Form one frame for each exact observation timestamp from the visible series, in configured order. A series absent at a timestamp contributes no segment. A recorded zero has an inspection target and contributes to summaries. Skip its shape in the shared stacked column routines. If an endpoint sends two readings for a series at the same instant, use the last one for the segment and keep all reported readings in the existing series statistics.
3. Reuse the stack renderer and its shared time reduction. Retain the original values and display precision for named tooltips. Compute axis bounds from visible totals before reducing frames. An invalid total or negative sample results in a panel message. Dynamic stacks keep their own sort order, colors, and summaries.
4. Mark named stack coverage in the existing source-bound zoom payload. The browser uses the shared stack geometry with the same series order and colors while the complete local frame and observation budgets allow it. Otherwise it fetches the selected range.

## Review and rollout

Upgrade `yama-web` to apply the new chart mode. The updated binary can use an existing agent and existing graph file. Test the change in the working copy before committing or archiving. The UI test instance can reload its graph configuration by restarting the dashboard process.
