# Graph threshold decisions

A DBA wants to judge how close a metric is to an operational limit. The example uses an amber dashed Warning line at 80 and a red solid Critical line at 95 on a connection utilization chart.

Graph-level `thresholds` is a list of reference lines in Y-axis units. It supports one or more levels, including fractional values for metrics that report ratios. Each entry requires a value. A label, a hex color and the line style are optional. Use a neutral dashed line as the default.

The first mockup put captions at the right edge. The operator chose full-width lines with the captions revealed near the pointer. The revised mockup also demonstrates keyboard and touch inspection. A tooltip shows the configured label and number, or the number alone.

We considered fitting the scale to observations alone or always including configured levels. The operator accepted the latter so a quiet interval still shows the distance to the limit. The scale includes each threshold whenever the panel has a plot. Lines retain their own colors at any plotted data opacity.
