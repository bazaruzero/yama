## ADDED Requirements

### Requirement: Selected range omission notice

A graph bound to an omission gauge SHALL report the maximum confirmed number excluded per snapshot over its visible range, including the opening state. Distinguish known zero, missing opening evidence, absent or invalid evidence and access limitations. Share the sampled gauge and panel budgets. Keep the count out of plots, ranks and sums. A source conflict SHALL invalidate the panel. A failed optional read SHALL leave measurements visible with unknown coverage. Use the same verified range semantics on both views, zoom, Reset and refresh.

#### Scenario: Later recovery
- **WHEN** an opening omission of one changes to zero inside the range
- **THEN** the maximum remains one
- **AND** zooming wholly into the later period reports zero

#### Scenario: Incomplete evidence
- **WHEN** the first known gauge appears after the range starts
- **THEN** the panel identifies the missing opening evidence and avoids claiming full coverage
