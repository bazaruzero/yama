## 1. Stacked chart

- [x] 1.1 Cover the configured group rule, stack geometry, colors, zero, missing data, and range limits through Go tests.
- [x] 1.2 Connect named multi panels to the shared stacked column renderer and pass the mode through the zoom payload.

## 2. Browser and handoff

- [x] 2.1 Test and implement matching browser-local stacks, including individual hover readings and server fallback.
- [x] 2.2 Document the naming rule in the README and the graph example. Run strict OpenSpec validation, Go lint and tests, and the browser regressions.
- [x] 2.3 Build the frontend and check the live Wait Event Types panel in Debian WSL.

## 3. Zero-valued columns

- [x] 3.1 Verify that named and dynamic stacked columns omit recorded zero shapes while preserving zero in inspection and summaries. Run Go lint and tests, Chromium checks, and strict OpenSpec validation. Verify the live Wait Event Types panel after updating Debian WSL.
