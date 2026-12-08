# Stack the outputs of one multi query

The operator configured `Wait Event Types` with `we.CPU`, `we.IO`, and `we.Lock` and selected `column_chart: true`. The current dashboard draws adjacent bars. The agreed behavior for one named multi query is one stacked column per recorded timestamp. With the current configuration, stack present readings from bottom to top in YAML order.

The point endpoint returns series names and readings without query metadata. Comparing sample times can group independent queries by mistake. Authoritative type detection would require agent changes. The frontend can recognize the conventional `parent.column` names locally. Use a shared parent before the last dot. This supports dotted parents and keeps differently named groups separate. Document that the naming convention also applies to standalone names that match it.

Reuse the dynamic chart's column geometry, inspection targets, and shared timestamp reduction. Named series supply their existing palette and custom colors, configured order, and named-series statistics. Signed readings and non-finite totals receive a range or series selection message, as they would on a dynamic stack.

The operator saw dots during idle periods and asked to remove them. In column mode a zero has no height, so keep the measurement available for hover and statistics and omit its marker. Apply the same drawing rule to named and dynamic stacked columns.
