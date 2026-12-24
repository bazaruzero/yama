# Make collection coverage explicit for large families

## Decision

Provide a reusable SQL selection pattern with explicit omission counts
for dynamic outputs of a group. Rank candidates under a stable order
before aggregating JSON. Enforce the configured bound and declared
omission gauge at collection. Surface coverage separately on a family
graph and distinguish it from privileges and missing evidence.

## Alternatives

Raising the 256 member cap breaks the existing storage and display
budgets. Silently taking the first rows hides data loss. A collector-side
sort of an unbounded response would still transport the entire result
and cannot cheaply coordinate sparse reset histories across outputs.
An explicit query-side selection keeps all aggregate inputs available
and bounds the transported families. Standalone queries can move into
a group to supply the count in the same statement.

## Acceptance

Show 256 retained members and one omission with 257 candidates. Preserve
full totals, consistent reset membership and required atomic validation.
Use a second time range with no omissions. Preserve known privilege
states and distinguish absent coverage. Test the example and the local
template using a temporary least-privilege fixture with synthetic input.
Keep read limits, connection and configuration rules unchanged.

Start from `a3361aa454f727367af5d4dedd1c654669e8db7a` in the existing main checkout. The
maintainer authorized this change to continue through verification, archive
and one local commit without a separate approval pause. Keep the working
PostgreSQL template separate from tracked files.
