# Duration readings on PostgreSQL charts

Base `09dee752ec6d4f4a83628e03fa7c2fa567be77f9` on main.

A DBA should be able to inspect a sub-millisecond wait and a long checkpoint
in their natural units without changing SQL or mixing units in history.
The maintainer requested the two remaining changes in sequence with a full
cycle and one local commit for each. Duration support goes first.

## Choices

1. Extend the existing typed conversion. Let the operator declare the
   numeric input explicitly and use the verified results already in memory.
   This is the selected approach.
2. Rewrite every collector to return nanoseconds. This forces history
   migrations and can enlarge values unnecessarily.
3. Guess the input from the name or axis label. A custom name is ambiguous
   and guessing would silently change existing panels.

Use `convert: {from: milliseconds, to: auto_duration}` and allow the other
common subsecond sources as well as seconds. Extend the proposed ns through
s ladder to min, h and d for long observations. Keep time bases such as
per second explicit. Use the checkpoint counter already documented in
configs/ as an example. Avoid new default polling.

## Boundaries

Retain the current single named line and family line scope. The next
change handles multiple named series, columns and stacks. Preserve
automatic and fixed bytes, the raw data path, precision, visibility,
threshold semantics, missing observations and existing diagnostics.
