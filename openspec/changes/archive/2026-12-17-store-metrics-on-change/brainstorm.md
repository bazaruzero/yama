# Keep a history of changes for infrequent readings

DATA-06 starts from `2a679ac95a116b8354f6c0d8000528e27bcfeb2a` on `main`.
The baseline suite and Superpowers bridge validation passed.

## What the DBA needs

A node can report the same role or server version for months. The DBA
wants to poll on schedule, retain the first value and every transition,
and keep the original collection time when a value repeats. A future
table needs that last saved sample even when the chart window is empty.

The maintainer approved one change covering optional `changes_only`,
scalar `text` readings and a source-aware `/latest` read for numbers and
strings. The table will follow separately. An absent or false flag keeps
every successful sample, including repeated text. SQL files and inline
queries have the same semantics.

## Approaches

A longer interval reduces polling but can miss role transitions. Updating
one current record loses history. The selected approach keeps the polling
schedule and appends only changes when requested. For `multi`, saving
the entire row on any change would move the timestamp of stable columns.
The maintainer chose independent comparisons for each child. Dynamic
results already form complete snapshots. Compare membership and values
as a unit, ignoring row order. Preserve changes to and from empty results.

Numeric encodings can represent a small role list but cannot carry an
arbitrary version string. A dedicated text scalar keeps the original
string, including spaces, case and empty strings. NULL fails the job.
A dedicated latest read preserves the numeric chart contract and avoids
searching arbitrary time ranges.

## Engineering decisions

Use the latest durable sample for the exact source and name, including
after restart. A bounded reverse lookup avoids scanning history or
maintaining a second mutable copy. A cache would need recovery after a
failed write and invalidation on source changes. Count an unchanged
reading as a successful job. Preserve existing redaction and diagnostics.
No table, chart interpolation, retention change or new dependency belongs
in this change. Leave it open for maintainer review after apply.

## Historical periods requested during review

A version upgrade must not change what a DBA sees for an earlier period.
A range can contain no samples even when the version is known. Resolve
the last saved state at or before the selected end, with its original
timestamp. For a period spanning an upgrade this gives the closing
version. To show the opening state and each transition, resolve the
start the same way and read the stored text samples inside the period.
Keep the ordinary numeric response compatible with existing chart clients.
The table and its presentation choices remain separate work.
