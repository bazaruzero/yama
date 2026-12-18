# Investigate PostgreSQL state at the end of a selected period

UI-09 continues DATA-06 on main at `6979d6ebdb04c3399eee5b0323fadd99185b6162`.
The DBA needs to answer two questions during an incident. Which role and
version did this node report at that time? What did the agent save along
the way?

## Decisions made with the maintainer

The previous change added text metrics, optional change filtering and a
source-bound lookup through an inclusive cutoff. A simple latest-value
list would miss a promotion followed by demotion. The maintainer chose
an end-of-period table with a history drawer fetched only on demand.
The last reading can predate the entire window. Show its original time
even if a version has been stable for months. A later reading cannot
explain an earlier incident.

The table accepts text, gauges, counters and named multi children.
A dedicated text-only panel would need a second solution for numbers.
Dynamic families have a variable row set and remain chart-only. Keep
raw stored readings, including repetitions when change filtering is off.
A second comparison during reads could require scanning a long run of
unchanged values and would hide observations.

Use `format: table` per graph. Omission retains chart behavior. Place
optional `display_name` next to the metric's original `name` in a list.
The DBA can label `server_role` as Role in this panel. Use that label
in the drawer too, keep the full identifier available in a hint and
fall back to it when the label is omitted. Chart aliases are separate
future work. Values use black text throughout, without role-specific
colors or markers.

## Approaches

The DBA compared inline expansion, a two-column table with history
alongside it and a slide-out drawer. Inline history shifts lower panels.
The side-by-side design keeps the table visible but reduces the width
available to long values. Combine the full width of the second design
with the right drawer from the third. A table always starts a new row,
takes both columns where available and keeps the YAML order. After
reviewing Server State, the maintainer asked to fit short tables to
their rows. Keep the previous height of a chart with a closed legend
as the dashboard limit. Scroll excess rows under
fixed column headings. Make shortened text available in full. Preserve
existing category, panel range, separate tab and refresh behavior.

A hard newest-50 cap would hide old readings. Browser pagination would
transfer all samples, potentially millions. Use server pages of 25 from
newest to oldest, with internal scrolling, Older and Newer, and no total
count. Show the opening state separately and include changes through the
exact end. A sample at the start belongs to the opening state once.
Freeze the panel's effective bounds on opening, including for rolling
windows. Background refresh can continue behind the drawer. Reopening
uses the then-current panel. Changing source invalidates the drawer.

## Engineering scope

Use the existing latest API for the overview. Add a separate, bounded
history read over the existing scalar records. Reuse source checking,
timeouts, redaction and the server-side agent client. Include a safe
unavailable state for older agents. Preserve empty strings, zeros and
unknown states distinctly. No change to collection, disk format,
existing routes, chart series labels or dependencies. Keep all work
unstaged for the maintainer after apply. The maintainer approved the
design and requested the project development cycle on 2026-12-18.

## Review feedback on dashboard placement

The maintainer requested `category: false` for panels that a DBA should
see immediately above Default and every named section. Omitted and
blank categories still use Default. This applies to charts and tables.

An initially expanded section could be collapsed and would add an
unwanted heading. A separate visible grid preserves the existing
panel controls and leaves Show All and Hide All scoped to real
sections. Reserving the string `no` would change an existing label.
The maintainer proposed Boolean `false` instead. This keeps every
string category available, including `"false"` and `no`. Boolean
`true` provides no name and remains invalid.
