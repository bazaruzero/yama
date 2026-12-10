# Retrospective

**Change** `fix-dense-column-opacity`
**Date** 2026-12-10

## Evidence

The implementation commit is `a099437` on `main`, based on `dff9870`. All four task items completed. The paired screenshot fixture, nine Chromium regression cases and the existing browser and Go suites are recorded in `verify.md`.

## What worked

Pixel assertions detected the actual grid bleed even when Chrome reported a fill opacity of 1. The loopback fixture reproduced it with raw and averaged data and exercised the result through resize, zoom and refresh.

## What needed a second pass

The initial filter applied to the entire plot based on its narrowest bar. Review and two screenshot cases showed that a short bar could affect widely spaced columns elsewhere and that a one-pixel width cutoff missed some unresolved gutters. Grouping consecutive dense columns handled both cases while retaining the original plot geometry.

## Workflow

The operator chose direct work on local `main`. The temporary branch and worktree were removed before source edits. Test-driven development ran in the main chat, followed by an independent read-only review and recheck. The planning, verification and archive used the repository's OpenSpec workflow.

For future SVG paint changes, test screenshots at multiple device pixel ratios and include a panel that contains both sparse and dense regions.
