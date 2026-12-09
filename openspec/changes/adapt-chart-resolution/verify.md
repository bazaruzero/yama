# Verification report

**Change** `adapt-chart-resolution`
**Verified** 2026-12-09
**Implementation** `e6e142c` on local `main`
**Base** `b0d2722`

## 1. Structural validation

`openspec validate --all --strict --json` passed all seven items. The active change and all six capabilities returned zero errors.

## 2. Task completion

OpenSpec Apply reports `all_done` with 10 of 10 tasks complete. The implementation plan checkboxes are complete.

## 3. Delta spec sync state

| Capability | State |
| --- | --- |
| `web-dashboard` | The requirements are in the active change delta. Canonical sync belongs to Archive. |

## 4. Requirements and evidence

| Behavior | Evidence |
| --- | --- |
| Both inclusive limits apply across visible data | `TestPlotResolutionLimits`, `TestNamedPanelUsesTotalVisibleValueBudget` and `TestZoomSnapshotBoundsTheWholeNamedPanel` |
| All six chart forms render interval means and preserve gaps and zeros | `TestDenseChartDrawsIntervalMeans`, `TestAveragedDynamicStackCoversIntervalWithManyCategories` and the stack geometry cases |
| Wait Event Types draws 1,080 original timestamps in a three-hour, ten-second fixture | `TestAlternatingWaitStackDrawsThreeHoursRaw` |
| A size-limited dynamic history assembles a full-window grid with verified, disjoint chunks | `TestDynamicPanelSplitIntervalGrid`, the error and source-transition tests, and `TestDynamicPlotCancelsDuringLegend` |
| Wide to narrow zoom, standalone inspection, Reset and precise raw reuse work in Chromium | `reuse_samples_on_zoom.cjs`, `chart_tab.cjs` and `dynamic_history.cjs` |
| Chart geometry and inspection retain exact interval bounds, including nanosecond edges and local daylight-saving offsets | `TestLineCentersNanosecondIntervals`, `TestAveragedStackDrawsNarrowFinalInterval` and the interval accessibility browser test |
| The display mean and raw legend arithmetic agree across Go and local redraw | The signed cancellation Go test, halfway mean browser regression and raw Go/JavaScript parity cases |

## 5. Implementation and test signal

| Command or check | Result |
| --- | --- |
| Debian WSL, Go 1.27.1 | `make lint`, `make test` and `make build` passed |
| Windows Chrome 158 with Playwright and Node 24 | All 190 repository browser cases passed |
| Chromium renderer vectors | All 3 cases passed |
| `git diff --check` and committed scope | Clean. One implementation commit contained 37 changed files. |

A failed run caught a browser test reading navigation state before the same-document URL update. The final suite waits for that event and checks the actual bounds and readings.

### Rendering and transport measurements

Go measured chart rendering and optional raw zoom encoding over three iterations on an i7-8650U in Debian WSL. The browser fixture used localhost and generated readings. Browser load is elapsed time from navigation to a visible chart in one Windows Chrome run. Allocated bytes per operation describe Go allocations during the run.

| Named stack fixture | Plot hits | Uncompressed SVG bytes | Raw zoom bytes | Agent JSON bytes | Go render and encode | Go allocated bytes/op | Browser load |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 3,000 times and 48,000 values | 48,000 | 22,134,140 | 2,257,676 | 2,256,035 | 191 ms | 163,692,272 | 2.81 s |
| One additional value at an existing time | 24,001 | 13,041,472 | 0 | 2,256,081 | 118 ms | 89,515,405 | 1.38 s |
| Seven days at five seconds and three series | 3,630 | 2,099,634 | 0 | 17,055,408 | 66 ms | 37,588,368 | 0.69 s |

The upper-limit raw plot contained 99,015 SVG elements. Chromium inspected and zoomed all three fixtures. The raw zoom reused coverage and the two averaged plots fetched their selections. The seven-day upstream read continued to transfer the original values.

## 6. Design artifact location

The design and plan live in this active OpenSpec change.

## 7. Interaction coverage

Chromium exercised actual chart markup, renderers, drag gestures, interval and raw inspection, refresh, Reset, and copied range state. Network fixtures supplied deterministic source-bound history.

## Overall decision

- [x] PASS
