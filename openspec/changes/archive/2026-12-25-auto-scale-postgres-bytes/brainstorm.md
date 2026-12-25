# Readable byte measurements on PostgreSQL lines

Starting commit `d2e9d5f388dceb787a2fb851f0202bb03dfe0858` on main.

A DBA comparing databases sees fixed MB even when the visible data spans
several orders of magnitude. The operator should be able to isolate a small
database in the legend or zoom past a large spike and immediately read the
new scale. A throughput panel needs the same behavior for its computed rates.

## Approaches and agreement

1. Extend the explicit `convert` mapping on typed lines. This keeps the input
   unit unambiguous, reuses verified history and leaves other charts alone.
2. A separate scaling switch would need precedence rules with `convert` and
   arbitrary axis captions. Support for additional chart types can wait.
3. Unit metadata in collection and the API could automate more checks, but
   requires a broader contract and cannot label existing history retroactively.

The maintainer chose both scales and requested the first change in the
agreed sequence. Use `auto_iec` (1024) for the supplied graphs and offer
`auto_si` (1000). Use unscaled numeric bytes at collection. One shared unit
follows the largest absolute visible result in the selected time window
before averaging. Preserve rate and change periods, ranking, reset gaps,
precision, thresholds and inspection. Fixed MB and GB remain decimal.

## Rollout

Update both configs/ examples and the working template/ SQL, definitions
and graphs. Publish the template in the same eventual commit, keeping
private connection settings local and providing a portable example.
Use new byte output names for former MB histories. No history rewrite.
Existing byte counters are reusable. Duration scaling, multiple named
lines and stacked or column plots belong to separate changes.

Stop after apply for maintainer testing. Verification, retrospective,
archive and one local commit require subsequent explicit approval.
