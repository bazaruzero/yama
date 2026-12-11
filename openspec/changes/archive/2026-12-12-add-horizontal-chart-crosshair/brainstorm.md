# Horizontal guide during chart inspection

The operator asked for a horizontal dashed guide alongside the current vertical one. Together the guides let a DBA relate the pointer height to the Y axis and locate the inspected sample in time.

The current vertical guide snaps to a sample timestamp or an interval midpoint. The proposed horizontal guide follows the pointer height. The operator approved an interactive example that separates those two coordinates. At 12:30 UTC the pointer sits at 13, between the CPU reading of 17 and the IO reading of 7. Moving the pointer vertically moves the horizontal guide. The tooltip continues to show the observations at 12:30.

The plot is the natural boundary for the two guides. They disappear on plot exit, in an empty interval, and while a drag selects a time range. The approved example uses the current vertical guide's stroke and dash pattern. The behavior applies to dashboard panels and standalone charts.

Server-rendered charts and browser redraws share the browser's inspection path. Adding the horizontal overlay there gives both renderers the same interaction.
