# Retrospective for graph transparency

## 0. Evidence

The change started from `eaa4873` and closed with one local commit after operator approval on 2026-12-09. All six tasks completed. The implementation, tests and user documentation changed nine files with 342 added lines and 17 removed lines. Six agents contributed implementation or review. Runtime dependencies are the existing Go packages and embedded assets.

Strict OpenSpec validation passed. The parser and browser acceptance cases reproduced the missing behavior before implementation. Fresh Go checks and four focused Chromium tests passed for closeout. The broad browser evidence and retried cases are recorded in [verify.md](verify.md).

## 1. Wins

- The persistent panel section supplies one opacity setting to the server SVG and browser redraws. The browser tests exercise both views and verify the resulting paint through selection, zoom and refresh.
- The config tests distinguish omitted opacity from explicit zero and verify strict parsing. The example config demonstrates the scale with named and dynamic panels.

## 2. Misses

The first combined browser run encountered an existing dynamic zoom-bounds assertion and three Chromium launch failures. The dynamic case passed in the serial run and the detached renderer cases passed outside the shell sandbox.

## 3. Plan deviations

Review added computed-paint assertions for a 50% dynamic area and a selected line after local drag zoom. Those assertions ran with the existing four focused cases.

## 4. Skill and workflow compliance

Brainstorming captured the operator's choice of a light line gradient. Writing Plans and OpenSpec recorded the design and verification steps. Workspace detection retained the existing `ui-enhancements-p3` checkout selected by the operator. Subagent-driven development used failing tests first, scoped reviews and a whole-change review. Finishing a Development Branch repeated the Go suite and applied the operator's approved local closeout.

## 5. Surprises

The SVG vector suite launches Chromium directly and encountered a different startup result from the Playwright tests in the shell sandbox. Running that unchanged suite outside the sandbox verified its three cases.

## 6. Follow-up

- [ ] Keep the omission and explicit zero scenarios paired in future plot styling checks.
  - **Promote to** the chart regression checklist when new plot mark types are added.
  - **Why** A future mark can inherit the chart defaults and escape the explicit zero setting.
  - **How to apply** Inspect the new mark at zero and confirm its original reading remains available in the tooltip.
