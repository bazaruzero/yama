# Reliable counter identity and totals

## Decision

Base continuity on a source, object identifier and optional generation.
Use the last observed label for the selection. Sum valid changes for the
same pair of snapshots and make missing contributions visible. Keep
the previous reset timestamp input for busy database resets. Preserve
an explicit warning for graphs backed only by stored totals.

## Alternatives and limits

A label alone aliases a newly created database to an old one. Another
catalog poll can race a rename and consumes a connection. Carry an opt-in
structured key in the existing family instead, with plain names kept in
a disjoint legacy namespace. A generation is meaningful only where the
query can supply it. PostgreSQL database OIDs have no universal creation
timestamp, so document the remaining risk of unobserved OID reuse.

## Acceptance

A rename keeps its baseline. Reusing a name under a new identity starts
fresh. A reported reset rejects even a rising value. A valid peer still
contributes to a partial total. Zero remains observable and an entirely
unknown interval stays empty. Cover original, dense and zoomed views.
Keep the existing total, commit and rollback lines independent and keep
all three template queries on their current schedules.

Start from `1260ca4c63f1f4739bbce6eb1e2f5f590fcfde19` in the existing main checkout. The
maintainer authorized this change to continue through verification, archive
and one local commit without a separate approval pause. Keep the working
PostgreSQL template separate from tracked files.
