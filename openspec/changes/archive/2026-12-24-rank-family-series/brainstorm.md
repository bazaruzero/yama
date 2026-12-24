# Rank a stable set of series over the inspected period

## Decision

Offer a PostgreSQL family graph with an explicit top count and a choice
of maximum or arithmetic mean. Optionally filter by a literal part of the
latest readable label. Keep the existing interactive key selection.
Choose identities from all valid observations in the selected window
after pair calculations, before resolution reduction or smoothing. Hide
or inspect a winner without promoting a replacement. Recompute on a new
range or refreshed observations. Preserve stable color, exact keys and
the member's own gaps.

## Alternatives

A SQL LIMIT per poll can erase the baseline for a future winner. Ranking
each timestamp changes the identities behind the lines and corrupts
changes. Ranking an averaged plot can hide spikes. Requerying history
for each winner adds work and risks inconsistent observations. Use one
bounded pass through verified input and a local selection before plotting.

## Boundaries

Retain the existing budgets with an explicit shorter-range notice if
the ranked input is too large. Require a fresh verified request when
changing ranges. Do not rank settings or selected totals. Keep the
existing PostgreSQL template unchanged. Add a reusable example with
stable PostgreSQL identifiers, human-friendly labels and no query text
in keys. Cover ties, resets, missing history, dense data, hover, legend
interaction, source changes and both chart views.

Start from `d99e72cf9582d99c59aa0017fc416f15d2a21f50` in the existing main checkout. The
maintainer authorized this change to continue through verification, archive
and one local commit without a separate approval pause. Keep the working
PostgreSQL template separate from tracked files.
