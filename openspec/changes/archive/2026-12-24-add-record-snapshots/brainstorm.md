# Inspect current and historical operation records

## Decision

A PostgreSQL progress or replication view can have zero or many rows
with text and numeric cells. Add a typed group output accepting a JSONB
array of homogeneous objects. Declare fields and an exact text key per
row. Store a validated, deterministic, versioned snapshot in one existing
source-bound text point. Use the latest snapshot at the requested cutoff
in a full-width records panel and inspect complete snapshots in its paged
history drawer. A successful empty array clears every current row.

## Alternatives

Separate histories for each field can join unrelated operations. A line
per operation has no good home for phases and other strings. A new
storage namespace and endpoints duplicate existing bounded, source-proven
history and increase migration costs. Reuse scalar text transport with
a strict type contract and a dedicated presentation. Never silently
handle a malformed point as an empty set.

## Constraints and checks

Retain one SQL execution per due group, strict aliases, atomic peer
writes and full change filtering. Bound fields, rows and encoded size.
Keep user text inert and out of diagnostics. Test missing, empty,
malformed and mixed data, reordering, completed operations, source
changes, historic cutoffs, history pages, cancellation, unsafe labels
and normal tables. Include a reusable PostgreSQL progress query plus
a temporary synthetic operation with the same columns for verification.

Start from `3ecefa1c431800c794e1754962ff2b4075286554` in the existing main checkout. The
maintainer authorized this change to continue through verification, archive
and one local commit without a separate approval pause. Keep the working
PostgreSQL template separate from tracked files.
