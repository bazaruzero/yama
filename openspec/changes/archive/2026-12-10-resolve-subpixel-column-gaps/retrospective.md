# Retrospective

**Change** `resolve-subpixel-column-gaps`

**Date** 2026-12-10

## Evidence

`2ff1e66..02c569d` contains the follow-up implementation and screenshot regressions. The operator supplied a fixed-range chart that made the rendered gap measurable. All three tasks completed.

## What worked

Measuring the painted edges exposed the exact threshold missed in the earlier cycle. The new tests drag into the range instead of loading a ready-made URL. Both the reused and fetched paths rendered the same solid Lock band.

## What needed additional testing

Independent review identified two mixed-spacing cases where alpha saturation could erase a discernible gap or where clipping could erase the dense paint inside a short run. Tests varied the two spacings, the display pixel ratio and the screenshot pixel alignment. The final crop preserves a display pixel in visible gaps without excluding the crowded interiors.

A parallel run timed out on a source navigation test. Running the source suite separately produced a passing result.

## Workflow

Development and commits took place on local `main` at the operator's direction. OpenSpec captured the requirements, and the regression cases ran against the previous build before the changes. The live chart comparison used an isolated browser session.
