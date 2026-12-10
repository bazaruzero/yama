# Verification report

**Change** `fix-dense-column-opacity`
**Verified** 2026-12-10
**Implementation** `a099437` on local `main`, based on `dff9870`

## OpenSpec status

Strict validation passed for all seven items. OpenSpec Apply reported 4 of 4 tasks complete. The `web-dashboard` delta contains the full **Chart presentation and inspection** requirement and is ready for canonical sync during archive. The planning artifacts are in this change directory.

## Browser evidence

The screenshot test against the baseline failed on both data resolutions. In the three-hour raw view it measured RGB `244, 111, 91` over the grid against the expected `247, 33, 7`. It measured `245, 105, 84` in the six-hour interval view at device pixel ratio 2. Both passed after the paint change. The additional cases for nearly pixel-width columns and mixed spacing failed with the initial whole-plot filter and passed with per-run filtering.

| Behavior | Evidence |
| --- | --- |
| Opaque colors above grid lines in a raw stack and an interval stack | Chromium screenshot comparisons at device pixel ratios 1 and 2 |
| Named single and adjacent columns and dynamic stacks | Palette and configured color checks over the grid |
| Gaps, isolated observations and zero readings | Screenshot and tooltip checks on the named stack, plus the dynamic empty-snapshot check |
| Mixed spacing and short-range readability | Screenshot comparison before and after introducing two close timestamps, resize and local zoom |
| Refresh, selection, fetched zoom and Reset | The standalone interval test verifies color, bounds mode, the crosshair, and original raw observations after zoom |
| Other settings and overlay behavior | Dense screenshots at default, 50 and 0, plus the existing graph opacity and threshold suites |

A separate before-and-after screenshot pair exercised a simulated three-hour Wait Event Types panel with changing heights and quiet periods.

## Verification commands

| Check | Result |
| --- | --- |
| `make lint`, `make test`, `make build` in Debian WSL with Go 1.27.1 | Passed |
| Browser checks in Chromium with Playwright and the Windows build | 199 passed, including nine screenshot regressions |
| Detached render checks in Chromium | 3 passed |
| `git diff --check` and independent review | Passed |

Chromium's direct detached-render launch was blocked inside the Windows shell sandbox. The same three checks passed with an approved external launch. The implementation and OpenSpec work are local to `main`.

## Decision

PASS. Archive can apply the verified `web-dashboard` delta.
