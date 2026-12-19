# A unit for each chart

The starting point on main was `d93aa2c27dc75716a1a93a9c79e2d3ed5358b41b`
(0.11.1). The baseline Go suite passed. The maintainer requested this
as a separate change after testing and closing the drag zoom fix.

## What does the viewer need to see?

A DBA comparing two charts should know whether a value represents a
percentage, a rate or a count. In the two reference charts a short
`%` or a longer `calls/second` reads from bottom to top, centered beside
the plot to the left of the Y tick numbers.

The maintainer wants to type the label once in the graph definition.
A metric might appear as a cumulative total in one panel and as a rate
in another. Inferring a unit from a metric name or appending a rate
suffix could give the wrong label. Adding the unit to every tick would
repeat it and compete with the numbers on narrow panels.

## Decision

Use the proposed optional `unit` string on named and family charts.
Display it as one plain text caption beside the value axis. Leave
the existing layout alone when the string is absent or blank. Use
the same caption with ordinary and compact ticks. Keep the numeric
scale, tooltips, legend and rate formatting independent of this text.

The compact view requirement currently prohibits captions and a
configuration test treats `unit` as an unknown field. Narrow that rule
to the compact control itself. Keep strict validation for other unknown
keys, table panels and fields inside a metric or threshold entry.

The maintainer chose examples in the configuration guide and two charts
in `sandbox/graphs.yaml`. During review the maintainer asked to remove
the percent sign from the Connection Utilization title and keep it on
the axis, then shorten the Transaction Rate unit to `tx/sec`. Leave
the other panels and the UAT file unchanged.
