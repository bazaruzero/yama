## Context

A report contains an embedded Go WebAssembly reader and bounded original
panel evidence. The live and offline pages share templates, local time
conversion, chart interaction and table history code. The approved
[workflow](brainstorm.md) keeps a one-period file as the default.

## Goals / Non-Goals

Provide one aligned A/B investigation across every graph of one agent.
Keep the same chart types, source guarantees, disclosure controls and offline
operation. Preserve independent counters and historical state. Exclude
live comparisons, new agent behavior, new services and third-party assets.

## Approaches

- Overlaying series saves height but obscures stacked areas and requires
  additional line styles. The maintainer chose side-by-side plots with
  one title and common controls across all chart types.
- Two independent downloads duplicate the reader and lose synchronization.
  A single payload with independent evidence for each period retains the
  existing limits and avoids false continuity between counters.
- A shared elapsed offset maps equal lengths even across timezone changes.
  Sharing absolute timestamps would lose the comparison on disjoint days.

## Decisions

### Export one optional pair

Keep Start and End for A. Add an independent B draft in comparison mode
using the same local occurrence handling, second precision and unchanged
fractional instants. Initialize B immediately before A when representable.
Allow overlap. Durations describe the drafts. Send the optional strict pair
`compare_from` and `compare_to` with the existing POST. Reject partial,
duplicate, malformed and inverted bounds before reading the source.
Normalize on the server using the shorter UTC duration and the two starts.
Use the same exact arithmetic for the suggested local filename, joining
the two effective ranges with `-vs-`. Cap only the agent portion. Keep the
single name and direct UTC response rules.

### Capture and replay

Admit the request once. Discover and pin one PostgreSQL identity and any
OS host for all reads. Capture the two ranges independently per graph with
the existing capture functions, including opening state, optional evidence
and history. Share the original deadline, cancellation, byte budget,
compressed stream and write deadline. Serialize one graph at a time.
Rebuild dynamic filter preferences and assigned colors across the union
of eligible keys only. Include optional `state.compare` with `from` and `to`.
Reject incomplete pairs on load. Keep the single-period reader interface.
For comparisons use the selected A bounds to derive the B selection and
return both escaped panel bodies together. Pass a period identity on table
history calls so even overlapping ranges resolve to the correct evidence.

### Common value scale

During local replay measure both selections and use one display unit,
tick range and plot gutter for the pair. Collect signed extrema, visible
stack heights and active thresholds using the existing chart calculations.
Use a common automatic scale for OS, byte and duration data. Preserve local
threshold spans, diagnostics, ranking and gaps. Respect the shared axis
during browser area smoothing and resize. Keep controls common while
retaining the existing expanded per-period legend statistics.

### Shared interaction

Give each comparison chart the full grid row to keep both plots readable.
Place A on the left and B on the right in equal columns with aligned
plotting areas. Keep a single legend below the two plots. Preserve the
existing table layout. Mark each section with A or B and the local
bounds. Show both saved and viewing ranges. Let the
selection editor edit A and label it accordingly. Translate drags in
either plot back to A by elapsed nanoseconds. Reset and redraw all open
panels and draw newly opened categories from the current selection.
Expand the pair as one. Keep table histories, cutoffs and records separate.

Use the live chart's dashed vertical and horizontal guides. Map the
pointer's elapsed fraction and relative height into the bounds of every
displayed plot. The height follows the pointer even between samples.
It does not encode the same numerical value across different metrics.
Keep stack markers tied to actual readings. Show actual local times
and corresponding A/B readings by stable series identity in a shared
legend. Use existing point hit windows and interval containment. Missing
values or incompatible readings have no difference. Compute A minus B
in common units and retain measured zeros. Show a total for additive
stacks where meaningful. Keep the normal inspection of thresholds.
Keep A, B and the difference in the comparison grid. Preserve each
cell's existing title and leave the statistics control visible during
inspection. Do not repeat point details below the grid. Keep missing
readings explicit and never fall back to a different series.
Clear stale guides and readings on exit and redraw. Index
rendered hit data per chart to keep pointer work bounded. Use text nodes
for external labels. Only trusted escaped panel templates supply markup.

## Risks / Trade-offs

- Two histories can exceed the existing limits sooner. Surface the existing
  shorter-period advice. Discard both periods on any required failure.
- Measuring both views adds offline work. Keep calculation local to the
  selection and reuse prepared results where practical. Cursor movement
  never calls the agent or rerenders Go panels.
- Local times can repeat. Preserve exact instants, offset choices and UTC
  titles. Avoid date arithmetic in local wall time.
- A and B can contain different family members. Keep shared identities
  consistent without manufacturing a reading in the other period.

## Diagnostics and migration

No diagnostic changes in either binary. Reuse safe request observation,
redaction, rate limits and complete-success recovery. No new access log,
probes or startup settings. Cancel outstanding reads on cancellation,
deadline or server shutdown under the existing policy.

Deploy a matching reader and dashboard with `make build`. Existing files
remain self-contained. Roll back by replacing the dashboard binary.
No agent upgrade or data migration is needed for existing working panels.

## Open Questions

None blocking implementation. The preceding-period default, comparison
filename and table presentation are implementation choices for review.
