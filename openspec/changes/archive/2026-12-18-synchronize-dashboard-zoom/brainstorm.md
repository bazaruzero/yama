# Investigate one interval across a dashboard

Starting revision on main was `370388678046db919022f067cb1792164728efb6` (0.8.0).
The maintainer approved the following design and requested implementation.

A DBA can find a spike in Transaction Rate and want to compare sessions, waits,
vacuum activity and server role over the same seven minutes. Today a drag
changes one panel. Even a dashboard calendar selection leaves overrides in
place, so adjacent charts can tell stories from different hours.

## Decisions

1. Use one interval in this agent dashboard tab. The earlier category-only
   idea would change the meaning of a drag depending on which sections were
   open. Repaint all displayed panels, including ungrouped ones. Load closed
   sections only when opened, even with polling off.
2. Temporarily cover individual periods. A chart set to Last 15m and a chart
   set to Last 24h both show 14:05 to 14:12. Reset restores both choices and
   the dashboard period. Evaluate rolling windows anew.
3. Include metric tables. Show each reading as of 14:12 and use the exact
   seven minutes when history opens. Keep the existing frozen drawer behavior.
4. Provide Reset in the header and on every dashboard chart so a user deep
   in a long page need not scroll. Either resets the whole view in one step.
   A second drag refines the window. Back walks individual selections.
5. Disable Panel range during zoom and show Fixed period. For an independent
   investigation open a standalone tab.
6. Keep Dashboard range usable. A preset or valid calendar submission ends
   zoom and applies ordinary inheritance. A draft or rejected entry cannot
   change the active window.

## Approaches

Rewriting each panel's selection and backup on every drag scales shared
links with the graph count and risks partially restored settings. The
maintainer chose a single temporary dashboard range above both levels of
existing selections. Keep the original choices in place. Removing the
temporary range restores them without reconstructing settings from charts.

Preserve the current cadence, exact times, series and display choices,
source verification and local reuse of complete original samples. Each
selection has one shareable history entry. Keep independent chart tabs,
agent data collection, storage and configuration unchanged.

Use the repository's Superpowers bridge. Stop after implementation and
checks for maintainer review, with the change active and uncommitted.

## Maintainer feedback on Agents

After testing dashboard zoom, the maintainer requested a directory adjustment
in the same change. The status belongs to the agent API. Label the column
**Agent status** and place it between **Agent endpoint** and **Metrics source**
so the database address is the final data column.
