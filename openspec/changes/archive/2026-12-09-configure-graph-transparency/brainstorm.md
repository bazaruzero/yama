# Graph transparency decisions

The operator wants a per-panel setting to tune the visibility of plotted colors. The requested scale uses `0` for fully transparent and `100` for the strongest existing series color. Omitting the setting keeps the current chart-specific appearance.

The same setting covers named series and dynamic families. Named series may already have explicit colors, and a dynamic family assigns its category colors at runtime. Both supply the base color for the graph's opacity.

We considered setting the peak of the line gradient directly from the percentage or scaling the existing light gradient. At full opacity a direct peak could obscure other lines where their fills overlap. The operator chose the light gradient. With one visible series its peak is 18% at `100`. With several it is 9%. The stroke uses the full configured percentage in both cases.

The setting describes the plot paint. The legend and tooltip remain readable even at `0`, and an inspected column respects the configured percentage. Each graph accepts an optional integer, with explicit zero distinct from an omitted value.
