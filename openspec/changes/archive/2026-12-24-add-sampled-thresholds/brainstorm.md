# Historical setting references

## Decision

Allow a static value or a named gauge in a threshold entry on a PostgreSQL
chart. Include the last value effective at the start of the window, then
draw each observed change at its timestamp. A reference with no evidence
must leave the measured series intact. Preserve independent static levels.

## Alternatives

A setting presented as a database series consumes a member slot and
contributes to counts. A literal level cannot reproduce an old selection.
Using the latest current setting for the whole plot would rewrite history.
Read retained, typed gauge history within the existing source and budget.

## Boundaries

Keep thresholds out of data statistics and smoothing. Do not expand
storage, collection or API contracts. Keep the optional PostgreSQL 14+
failsafe separate where the existing required-output contract demands it.
Display the theoretical XID boundary as a separate configured constant.

## Acceptance

Check a change from 200 million to 400 million halfway through a range,
a sparse selection without a new observation and a first setting that
arrives after the first database sample. Verify both named and family
views on the dashboard and the standalone chart, including zoom and Reset.

Start from `6999a1e3cfaa2f07cf9035af73227fdc9a2c726a` in the existing main checkout. The
maintainer authorized this change to continue through verification, archive
and one local commit without a separate approval pause. Keep the working
PostgreSQL template separate from tracked files.
