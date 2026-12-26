# Compare two periods in an offline report

Start on main at `795c16c7b8f962463d4b0431ca9f7b17b58896c5` (0.37.0).
The initial `make test` and bridge schema validation passed.

## DBA workflow

The maintainer wants to diagnose changes in PostgreSQL load across two
runs using a single file. Preserve the existing one-period export. The
agent, source, categories, hidden series, tables and offline capabilities
are the same as for the existing complete report.

## Decisions from the mockups

- The maintainer approved Single period and Compare periods in the Export
  HTML dialog. Open in single mode with the current dashboard selection.
  In comparison mode show A and B with Start, End and Duration. Keep the
  browser timezone. Omit scissors, trim notices, extra footer text and
  line-style keys. Export and Cancel retain their current meaning.
- Keep both starts. Take the shorter elapsed duration and drop only the
  excess tail from whichever period is longer. A one-hour A and a B from
  09:00 to 10:30 therefore save B from 09:00 to 10:00. Keeping the ends
  would shift the start of a workload. A separate alignment control would
  add a choice the maintainer does not need.
- The first sketch overlaid a solid and a dashed line per metric. It
  obscured stacked areas and doubled the lines on busy charts. The
  maintainer chose a separate plot for each period for **every** chart.
  After reviewing the first export, the maintainer requested A on the left
  and B on the right. Keep a shared Y scale and colors, local timestamps
  on each X axis and one legend with A, B and A minus B.
- Inspection moves the cursor across **all** report charts, including
  unrelated metrics. At +35 minutes in the example, read 11:35 and
  09:35 together. Synchronize zoom in the same coordinate system.
  Keep series controls common to the two views of the same graph.
- After testing the side-by-side report, the maintainer requested the
  live chart's dashed crosshair in both directions. Keep both guides
  linked across the report. After comparing the paired details with
  the A/B grid, the maintainer chose to remove the duplicate line
  below the grid and keep the statistics control visible.

## Implementation choices

Use one report with two independent sets of readings. Two downloads
would force the DBA to align several tabs. Combining histories into a
single timeline could establish a false rate across separate runs.
Use the same source and OS host for both. Keep all file and time limits
per export and never publish an incomplete attachment.

Use the immediately preceding equal-length period for the initial B draft.
Allow any valid edited B, including an overlapping period. Show both saved
and selected periods offline. Use A for explicit range edits and translate
by elapsed time. Show tables in A/B order with separate histories. Keep
missing evidence distinct from zero. Use the existing plot hit regions,
label the actual sample or interval and avoid totals for non-additive data.

The maintainer approved implementation of the revised mockups and global
cursor. Stop after apply and local checks for review. Keep one approved
commit for the entire change after verification, retrospective and archive.
