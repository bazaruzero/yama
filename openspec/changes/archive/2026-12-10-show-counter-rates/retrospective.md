# Retrospective

**Change** `show-counter-rates`

**Date** 2026-12-10

## 0. Evidence

- Implementation range `71aadf8..c909298` on local `main` contains one commit.
- The implementation commit adds 997 lines and removes 81 lines across 30 files, including the deltas and tests. OpenSpec tracks five completed tasks.
- The Go suite and all 213 dashboard checks pass, including four focused Chromium scenarios for rate mode. Strict OpenSpec validation recognizes all seven items. The calculation uses the existing dependencies.

## 1. Wins

The frontend uses the same stored series for two graph modes, and the Chromium tests compare local zoom with the fetched result. The source change case proves that a different PostgreSQL source establishes a fresh baseline.

## 2. Misses

The initial dense reset test put the reset on an interval boundary. It passed while a reset before an interval center could still join the line across the reset. Review found the counterexample and the updated test verifies the corrected endpoints. The visible tooltip and legend show units. Individual SVG hit descriptions for assistive technology contain the numeric reading and time.

## 3. Plan deviations

Development used the existing `main` checkout per the DBA's instruction. The design, tasks, and verification use the configured OpenSpec schema.

## 4. Skill and workflow compliance

Brainstorming and plan writing produced the OpenSpec artifacts. The implementation used red-to-green tests and independent review of the Go and browser paths. A single implementer handled the dependent changes on `main`.

## 5. Surprises

Converting an exact one-nanosecond interval to floating-point seconds before division gave a small display error. The final arithmetic uses the nanosecond count for fractional durations and divides directly for whole-second durations.

## 6. Carry forward

For a derived series, verify discontinuities within a display interval with observations on both sides. Include a case where only one side contributes to the interval before the break.
