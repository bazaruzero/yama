# A short path to the first PostgreSQL sample

A DBA opening the repository wants to know what YAMA does and how to try
it. The current 1,127-line README mixes the first API call with request
limits, graph configuration, chart controls and contributor setup. The
maintainer asked for a short introduction and Quick Start, with the full
English documentation in Markdown under `docs/`.

## Approaches

Moving the whole reference into a single file would preserve search within
one page but keep the long scroll. Splitting strictly by configuration file
would work for field lookups but leave HTTP clients, dashboard users and
contributors without a natural place to start. I chose a small index by
task and topic guides that link to the relevant YAML examples.

## What a first run should show

The example agent runs `SELECT 1`. A point with value 1 proves that the
query ran and the agent stored its result. The directory's UP check alone
cannot prove this. The optional dashboard path should lead through the
closed group and category to that same reading on Connectivity.

## Constraints

Work on main. Preserve the existing behavior and the technical details
behind the examples. Check local links, including the bridge's setup link,
and exercise the commands. Leave the result uncommitted after apply for
the maintainer's review. Archive and make one commit only on authorization.
