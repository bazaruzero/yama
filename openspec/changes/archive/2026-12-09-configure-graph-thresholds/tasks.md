## 1. Graph configuration

- [x] 1.1 Exercise valid, minimal, omitted and malformed threshold definitions in `internal/web/config` before implementing strict startup validation.
- [x] 1.2 Load the optional graph-scoped list and verify the config package.

## 2. Plot geometry and redraws

- [x] 2.1 Add tests for axis fitting and line geometry with signed thresholds, zero readings, and an ordinary graph.
- [x] 2.2 Pass validated thresholds through server and browser renderers. Verify named and dynamic plots on the dashboard, a local redraw, a fetched fragment and the standalone view.

## 3. Threshold inspection

- [x] 3.1 In Chromium, verify hover at a dashed gap and a sample crossing, number-only hover, dismissal, keyboard and touch access, and drag zoom.
- [x] 3.2 Integrate threshold details into the chart tooltip and verify positioning and access across redraws and in narrow views.

## 4. Documentation and operator review

- [x] 4.1 Document the field, defaults and display rules in `README.md` and add runnable examples in `configs/graphs.yaml.example`.
- [x] 4.2 Run `make lint`, `make test`, the dashboard browser checks and OpenSpec validation. Provide a review build and a local preview of the chart with synthetic readings.
