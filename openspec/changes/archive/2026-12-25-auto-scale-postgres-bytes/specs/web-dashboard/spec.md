## Purpose

Keep the selected byte scale consistent across chart views.

## MODIFIED Requirements

### Requirement: Derived chart presentation and coverage

The dashboard SHALL calculate over original samples before reduction and presentation rounding. For fixed MB or GB it SHALL convert bytes exactly once in decimal units, including per-second displays, with thresholds in the resulting units. Precision SHALL affect presentation without changing the input or arithmetic. Summaries, displayed levels, inspection and axes SHALL use the same scale. Typed histories SHALL be bounded and source-verified and SHALL discard incomplete reads. Range changes, refresh, Reset and standalone views SHALL use complete verified evidence for their selection or request it again.

For automatic byte lines the dashboard SHALL choose one unit from the greatest absolute visible result in the selected range after valid calculations, member totals, ranking and filtering and before display reduction. Promote at each power of 1024 for B, KiB, MiB, GiB, TiB, PiB, EiB or 1000 for B, kB, MB, GB, TB, PB, EB. Preserve the time basis. Zero-only and sub-byte peaks SHALL keep B. Hidden values, thresholds and out-of-range baselines SHALL NOT select the scale. Scale displayed points, summaries, axis and literal and sampled thresholds once per selection. Missing evidence SHALL remain missing.

An explicit automatic target SHALL override the ordinary recorded-unit and two-decimal rate and mean defaults. Without explicit precision, show scaled readings with up to three decimal places and retain at least three significant digits for small values where available. With configured precision, apply the existing decimal rounding rule. In either case, when rounding would turn a nonzero result into zero, automatic displays SHALL preserve significant digits. This exception applies to readings, legend summaries and threshold captions.

#### Scenario: Throughput
- **WHEN** a graph uses fixed MB conversion and the counter rises by 5000000 bytes over five seconds
- **THEN** the display is 1 MB/s and a threshold of 1 remains 1

#### Scenario: Wrong type or source
- **WHEN** a typed input has an incompatible type or a different source
- **THEN** no derived value is shown from the incompatible data

#### Scenario: Isolate a smaller database
- **WHEN** a binary line family has a 2 TiB peak and a 16 MiB member
- **THEN** the axis uses TiB and the smaller value remains nonzero in inspection
- **AND** isolating the smaller member selects MiB and restoring both selects TiB

#### Scenario: A calculated rate with a moving threshold
- **WHEN** comparable counter increases total 5000000 bytes over five seconds with a decimal automatic target
- **THEN** inspection shows 1 MB/s and a sampled level of 2000000 represents 2 MB/s
- **AND** excluding the peak on zoom rescales the threshold with the valid results

#### Scenario: A small value beside a large one
- **WHEN** a 16 MiB member shares a TiB axis with explicit precision zero
- **THEN** its reported size remains 0.0000153 TiB
- **AND** a measured zero still displays as 0 TiB

#### Scenario: Negative change and gaps
- **WHEN** a gauge drops by 2 GiB per hour and the other valid changes have smaller magnitudes
- **THEN** the binary display uses GiB/h and preserves the sign
- **AND** a missing baseline gives a gap without affecting unit selection

#### Scenario: Stable results on every view
- **WHEN** the same bounds and visible series are selected on refresh, Reset or standalone
- **THEN** the same unrounded evidence selects the same unit without a second conversion
