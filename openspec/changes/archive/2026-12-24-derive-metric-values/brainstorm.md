# Derived values from original samples

## Decision

Give operators a small typed vocabulary for interval percentages, signed
gauge changes and decimal byte conversion. A presentation chooses its
precision. The source observations remain reusable and immutable.

## Alternatives and trade-offs

An expression language would introduce unbounded calculation and more
ambiguous unit rules. Repeating each calculation in SQL duplicates work
and loses historical flexibility. Use fixed operations on aligned pairs
with explicit unit declarations. For combined ratios, sum the compatible
numerators and denominators and divide once. Do not average member ratios.

## Boundaries

A zero denominator, a reset, mismatched timestamps or stale baseline
cannot imply a numeric ratio or change. Keep full precision through
calculation and convert bytes once before plotting. Use exact dashboard
requests when local observations do not prove the required coverage.
Leave Database Growth outside the working template.

## Acceptance

Two rollback events in 100 transactions yield 2 percent. Compute cache
hits over hits plus reads from totals. A gauge drop from 10 to 9 GB
over two hours yields -1 GB or -0.5 GB per hour. Verify thresholds in
the chosen display scale, source failures and a new selection.

Start from `600160364ffe76df3625e7ade01dd562018c231f` in the existing main checkout. The
maintainer authorized this change to continue through verification, archive
and one local commit without a separate approval pause. Keep the working
PostgreSQL template separate from tracked files.
