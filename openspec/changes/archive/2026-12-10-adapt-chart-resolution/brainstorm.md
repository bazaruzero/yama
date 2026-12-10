# Choosing the detail of a chart

A DBA selected three hours of Wait Event Types and lost the plot when the stack reducer could no longer retain every zero transition. Other panels run into the same display problem by different routes. Named lines and adjacent columns currently select extrema within time buckets. Named and dynamic stacks can replace a valid chart with a shorter-range notice.

The operator wants to keep using the same charts. Each line, bar or layer should show individual readings at a useful zoom and arithmetic means farther out. The amount of visible data decides which applies. The operator explicitly chose the web UI as the place to calculate the means and asked to triple the two drawing limits.

## Choices discussed

- Raising the limits alone makes a three-hour, ten-second wait stack fit, but the next sufficiently dense range can still lose the plot.
- A distinct agent summary route and an opt-in chart mode would add deployment and configuration work for behavior wanted on every graph. The operator also dropped the proposed point-in-time extrema display.
- The selected approach uses the existing history and chart types. The UI draws all source readings through 3,000 time positions and 48,000 observed values per panel. Crossing either limit selects one shared interval grid and one observed mean per visible series or category in each occupied interval.

## Reading a wide graph

With three readings per tick at five-second collection, six hours yield 4,320 time positions and 12,960 values. Ten-second intervals draw 2,160 positions. A fifteen-minute selection fits the raw budget. The original three-hour example has only about 1,080 positions at its ten-second cadence and fits without averaging. This also explains why a duration preset cannot decide the resolution.

Each series contributes all of its own observed values within a bucket. Missing peers do not discard a good sample. A real zero contributes to the count and an empty interval creates a break. Counters keep their displayed units. For layers sampled at different instants, each layer describes its own interval mean.

## Design choices to carry into Apply

Use the same rules on the initial page, refreshed panels, visibility changes, zoom and the standalone chart. The existing legend describes source measurements across the selected range. Show the interval and its mean in the existing inspection UI. A local zoom needs complete raw coverage. A fetched zoom asks for the exact selected bounds.

Ordinary metric responses already supply raw values to the web renderer. Dynamic history has a second limit in the agent, including 32 MiB per response. A verified size refusal can be handled within the web layer by reading smaller time windows under the same request deadline. Measure web payload, memory and render cost at the higher drawing limits during Apply.
