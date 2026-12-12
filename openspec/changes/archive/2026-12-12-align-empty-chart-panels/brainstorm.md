# A stable row when a chart has no observations

In the Vacuum example, Autovacuum Workers has readings and Dead Tuples has none. The second card ends above the time labels of its neighbor. A small message box has replaced the entire plot and the single series has lost its legend. The DBA wants to compare graphs without the dashboard jumping as data arrives.

We discussed stretching each row, keeping just the placeholder at the plot height, and drawing an empty plot with the same geometry as a populated one. Stretching alone leaves the internal landmarks misaligned. The selected layout keeps the grid, time axis, message and legend space.

1. The operator chose A for Y. Leave numeric ticks out when there are no observations. An arbitrary scale or the last known scale could suggest an observed range. Keep the grid, period labels and centered status.
2. The operator chose B for expanded legends. Align collapsed cards in a row and allow a table to grow only inside its own card. A tall table affects where the next row starts. It must not create an equally tall empty neighbor.
3. The operator accepted a reserved gap for an empty dynamic family with no known series. A divider needs something to disclose. Named metrics can show their configured identities with dashes for missing statistics.
4. The same size and axes should persist during first loading and errors. Keep the status text distinct, recover without a jump and keep actual zeros visible.
5. Standalone charts should follow the same empty plot rules, keeping their existing legend behavior. Narrow single-column dashboards need no cross-card alignment.

The operator authorized intent and development together. The running agreement is one change on main, an operator review after Apply and a separate decision to archive and commit.
