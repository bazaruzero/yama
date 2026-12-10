# Retrospective

**Change** `adapt-chart-resolution`
**Date** 2026-12-09
**Implementation** `e6e142c`

## 0. Evidence

| Signal | Result |
| --- | --- |
| Implementation range | `b0d2722..e6e142c`, one local commit on `main` |
| Scope | 37 files including the active OpenSpec package |
| Apply progress | 10 of 10 tasks |
| Execution and review | Six distinct implementation and review agents contributed to the TDD cycle |
| Tests | Go lint, test and build passed. Chromium passed 190 browser cases and 3 renderer vectors. |
| Validation and measurements | [Verification report](verify.md) |

## 1. Wins

- The same 3,000-position and 48,000-value decision now drives every plot. The original three-hour alternating wait fixture draws all 3,240 readings.
- Browser tests cover a six-hour still-averaged zoom, an exact fifteen-minute raw range, local reuse and Reset in dashboard and standalone views.
- The dynamic transport tests check a verified split across interval and nanosecond boundaries along with cancellation and source transitions.

## 2. Misses

- Some preexisting browser fixtures used 1,001 readings to force a fetched zoom. Those fixtures now supply enough distinct times to trigger the new behavior and assert the resulting interval display.
- Independent review caught a rounding difference between Go and browser-local legends and narrow interval geometry. RED fixtures reproduced both and now pass.
- A raw panel at both limits remains a substantial response. The measured fixture produced 22.1 MB of uncompressed SVG and 99,015 SVG elements.
- The numerical review found that a tiny summand can underflow during scaling when it appears alongside extreme, opposite-signed float64 values. The reportable halfway cases and ordinary signed cancellation have regression coverage.

## 3. Plan deviations

The operator selected `adapt-chart-resolution` during Apply to match the global scope. The existing checkout on `main` served as the implementation workspace. An existing dynamic raw Reset can reuse complete source-bound coverage for a fixed range. The updated delta describes that behavior explicitly.

## 4. Workflow

| Step | Evidence |
| --- | --- |
| Workspace selection | Applied in the checkout selected by the operator |
| Test-driven implementation | Observed regression failures before the budget, rendering, transport and browser fixes |
| Task reviews and final review | Arithmetic precision, exact geometry, transport deadlines, source-bound coverage and local legend parity reviewed |
| OpenSpec verification | [Verification report](verify.md) records the checks and active delta sync state |
| Integration | Implementation committed locally in `main` |

## 5. Observations

A seven-day fixture reduced 362,880 original values to 3,630 plotted means. It still involved about 17.1 MB of agent JSON. Tracking the upstream and browser payloads separately made the change measurable.

## 6. Lesson

For a future plot budget change, test equality and the first excess for both limits, then measure raw and averaged panels independently. Include a local redraw in arithmetic tests so server and browser legends stay consistent.
