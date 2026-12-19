# Verification report for stacked areas and dynamic colors

Codex verified `improve-stacked-area-and-dynamic-colors` on 2026-12-19 08:01 UTC.
The maintainer inspected the sandbox graphs and approved the version
that keeps a thin divider where adjacent colors have low contrast.

## 1. Structural validation

- [x] `openspec validate --all --json` reported `valid: true` for the
  change and all nine specifications. All 79 notices were informational.
- [x] `openspec validate --all --strict` passed all 10 items and
  `openspec schema validate superpowers-bridge` passed.

## 2. Task completion

- [x] All 29 items in [tasks.md](tasks.md) are checked. OpenSpec reported
  `all_done` with zero remaining. The ten [plan](plan.md) tasks received
  independent reviews. All reported findings were resolved and checked.

## 3. Delta spec sync state

| Capability | Before archive | Changes to synchronize |
| --- | --- | --- |
| [ui-config](specs/ui-config/spec.md) | Needs sync | Update graph and table rules. Add three requirements for priorities, window width and family options. |
| [web-dashboard](specs/web-dashboard/spec.md) | Needs sync | Update eight chart requirements. Add five for continuous areas, colors, adaptive smoothing, inherited groups and missing readings. |

All modified requirement names exist in the main specifications. Their
deltas retain the existing scenario names. All eight new requirements
have distinct names. Sync should produce 15 and 51 requirements respectively.

## 4. Design and specification checks

| [Decision](design.md) | Contract and evidence |
| --- | --- |
| D1. Configuration | `TestLoadDynamicGraphs`, `TestLoadNamedAreas` and `TestLoadStackOrderRejections` cover mode precedence, named series and exact priorities. |
| D2. Stack boundaries | `TestMetricAreaUsesConfiguredOrderAcrossExactTimes`, `TestMetricAreaRatesBreakAcrossReset`, `TestStackedAreaTransientLayer` and `TestStackedAreaEmptySnapshots` cover order, rate cuts and tapers. |
| D3. Redraw | `stacked_vectors.cjs` and `dynamic_history.cjs` check geometry, exact keys, verified coverage and local versus fetched zoom. |
| D4. Color stability | `TestDynamicPaletteConcurrentFirstUse`, `TestDynamicPaletteRetainsWindowAndEvictsOldest` and `TestGroupedWaitNeighborsAndDividers` check bounded assignments and separators on light and dark contacts. |
| D5. Width and time | `area_smoothing.cjs` checks the 30-second weighted mean and cadence bypass. `area_smoothing_browser.cjs` checks actual plot width, axis headroom, resize and restoration. |
| D6. Group inheritance | `TestLoadStackGroups`, `TestGroupedWaitShades` and `dynamic_history.cjs` check source positions, palette fallback, ordered event names and visibility across zoom. |
| D7. Missing readings | The numerical and browser suites check common weights, empty and all-zero barriers, interval gaps, measured zero versus an em dash, and restoration after the 48,000-value limit. |

On a reconstructed 360-position fixture, the named and dynamic wait
panels matched at 30- and 45-second windows. All 192 idle positions stayed
at zero. The shared window preserved the current reading and statistics
from observations. The sandbox uses `wet.` with family `we`. The optional
examples use `we.` with `wait_activity` and leave only Connectivity enabled
by default.

No design drift remains. The public API, stored data, collection, logging
and dependencies of both binaries are unchanged. Configuration errors use
the existing startup diagnostics.

## 5. Implementation evidence

- [x] The isolated copy procedure in `docs/development.md`
  used `1aa4618cc1ac9f5752de9427411ba243475dea80` as both the recorded
  starting commit and the merge base with the copy's `origin/main`.
- [x] The bridge prechecks returned one temporary commit and 29 completed
  tasks. The isolated working tree and index were clean.

The isolated range `1aa4618..2642762` contained 58 files, 6,107 insertions
and 452 deletions. The 43 tracked changes matched the full binary diff.
The comparison also checked all 15 additions, every path and mode, and
the contents of all 851 files against the committed blobs. The temporary
copy was removed. The main checkout stayed at the starting commit for
one local commit containing the reviewed work, both reports, the synced
specifications and the archive.

Both binaries built. `make check-version` confirmed the minor change from
0.9.0 to 0.10.0. `make lint` and `make test` passed. The 86,400-point
zoom fixture hit its HTTP deadline during a parallel race run. Two isolated
runs passed in 2.59 and 2.45 seconds. The full
`go test -race -count=1 -p=1 ./internal/web/...` run passed all four
packages with unchanged timeouts.

The rebuilt dashboard passed 396 Node and Chromium checks and six
standalone SVG checks. All 402 ran without skips. During implementation,
the native Windows configuration tests also passed after the diagnostic
assertions began checking the quoted path.

## 6. Front-door routing

- [x] No Markdown files were found under `docs/superpowers/specs/`.
  [Brainstorm](brainstorm.md) and [design](design.md) are in the change.

## 7. Deferred manual checks

No plan items carry a deferred marker. Automated checks used loopback
fixtures. The maintainer also inspected the wait graphs on their system.

## Overall Decision

- [x] ✅ PASS — proceed to the retrospective, spec sync and archive.
