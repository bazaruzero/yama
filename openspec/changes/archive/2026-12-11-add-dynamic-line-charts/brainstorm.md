# Dynamic family line charts

The operator wants the same choice of ordinary lines and columns that they have on a named `multi` graph. The initial example plots session counts by PostgreSQL user. Categories come from query results, so adding a new user requires no configuration edit.

The existing `chart` field already lists display modes for a family. Add the `line` value. The operator can place two panels for the same family side by side and choose a different display for each. A new Boolean would add a second way to ask for a chart type and would still need a conflict rule. Changing the meaning of `column_chart: false` would change existing panels on upgrade. Keep that Boolean and its precedence for the two existing stacked values. Reject an explicit Boolean combined with `chart: line` so every new configuration makes one unambiguous choice.

Each point uses the value of its own category. Use the ordinary line stroke, interpolation and translucent gradient fill for each uninterrupted run. Snapshots supply the boundaries of those runs. A missing category ends its run, an empty snapshot ends all runs, and a recorded zero belongs to the run at zero. Isolated readings remain visible and inspectable. Keep the existing category palette and history-derived legend.

The shared family history already supports signed finite values. A line can show them on the same axis as positive values. Keep one observed base type per range so a single line cannot join readings with different semantics. Counters use their recorded levels.

Use the shared raw or interval decision and the existing source checks, inspection, zoom, selection and chart links. For dense history each category gets its own observed mean per interval. Fit the scale to displayed values and thresholds. A verifiable raw zoom preserves the original snapshot membership.

The operator authorized development from the intent. The implementation and OpenSpec evidence will remain available for operator review at the Apply checkpoint. A single commit will follow approval and archive.
