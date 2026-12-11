# Retrospective

**Change** `stabilize-dense-column-grid-checks`

**Date** 2026-12-12

## 0. Evidence

- The test diff against `359aa77` added 129 lines and removed 36 in one file. Three of three tasks completed. Strict OpenSpec validation passed before archival.
- The original opacity test and hidden-grid control reproduced the two failures in the old sampler. The ten browser suites in the README passed 223 checks with the corrected test.

## 1. Wins

Paired screenshots measured the same stroke at both device pixel ratios and both vertical offsets. The hidden-grid and SVG overdraw probes verified that the assertions detect two distinct paint regressions.

## 2. Misses

The first strip-based version let the zoom check accept an exact-color pixel in an unpainted row. Task review identified the gap. The overdraw probe reproduced it, and requiring exact color at one X across every stroke row closed it.

## 3. Plan deviations

The zoom probe ran as a temporary Node preload outside the checkout. The permanent test contains the corrected assertion with the existing zoom geometry and gap checks.

## 4. Skill and workflow compliance

The approved intent supplied the design. Superpowers planning, TDD, task review, scoped re-review and final review covered the working diff. The operator chose `main` and authorized verification, archival and one commit. The change used the existing browser dependencies.

## 5. Surprises

The SVG column group includes full-height hit targets. Measuring the rendered bar bounds identifies the genuine headroom above the data.

## 6. Promote candidates

- [ ] 📌 Verify screenshot assertion sensitivity when widening its sample area. → **Promote to** future chart raster test plans.
  > **Why** Extra pixels can give a passing color sample when the target stroke is misrendered.
  > **How to apply** Temporarily introduce the intended paint regression and confirm the updated assertion rejects it.
