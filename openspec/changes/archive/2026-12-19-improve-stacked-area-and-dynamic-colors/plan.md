# Stacked areas and dynamic colors Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make stacked composition stable, legible and inspectable across refreshes and zooms.

**Architecture:** Resolve modes at startup. Share the existing stack pipelines between named areas and columns and draw ordered sparse area runs in Go and JavaScript. Resolve dynamic colors on the server and send assignments with private coverage.

**Tech Stack:** Go, YAML, embedded JavaScript, SVG, Node and Chromium fixtures.

**References:** [Decisions](design.md), [configuration](specs/ui-config/spec.md), [dashboard](specs/web-dashboard/spec.md), [checklist](tasks.md).

**Global constraints:** Work on main in the existing checkout. Keep all repository text in English. Use real failing tests before product edits, then targeted and regression checks. Preserve cancellation, isolation, diagnostics, public APIs, raw observations, limits of 3000 time positions and 48000 visible values, and the dependency set. Task checkpoints are reviews of working tree snapshots. The maintainer requires one deferred commit after their approval and archive. Never stage or commit during apply. The controller tracks completion in tasks.md.

**Review focus:** Effective YAML precedence, timestamps and empty versus zero, sparse linear geometry, parity between fetched and local rendering, bounded color identity and safe handling of arbitrary keys.

---

### Task 1: Area configuration

**Files:** VERSION, internal/web/config/config.go and internal/web/config/config_test.go. Implements 1.1 and 1.2.

- [ ] **Step 1:** Add loading tests for scalar and mixed metric areas including `rate: true`, and valid priority sequences including exact keys, empty lists and a family bar overridden to an area. Replace the obsolete invalid named area case with another unsupported mode.
- [ ] **Step 2:** Exercise conflicts with either explicit Boolean, tables, lines, effective bars, duplicates, null, malformed sequences and blank keys. Assert file, graph and field. Run `go test ./internal/web/config` and record the expected failures on valid areas and unrecognized priorities.
- [ ] **Step 3:** Set VERSION once to 0.10.0 per the minor impact. Run `make check-version`. Decode `stack_order` strictly via the existing YAML node validation. Expose the named area mode and exact family priorities on Graph, for example `StackedArea bool` and `StackOrder []string`. Resolve the family override before validating applicability.
- [ ] **Step 4:** Run `go test ./internal/web/config` including template tests, check formatting and diagnostics, and report the interface for independent review.

### Task 2: Server rendering

**Files:** internal/web/chart/{chart,metric_stack,stacked,stacked_svg,zoom,rate}.go as needed, internal/web/server/{server,dynamic_panel}.go and associated Go tests including stacked_test.go, adaptive_render_test.go and metric_stack_test.go. Implements 2.1 and 2.2.

- [ ] **Step 1:** Exercise named ordering and color, asynchronous union, per-series rates and reset breaks, stack validation, family ordering and priority, changing membership, zero, empty, filtered and single frames, explicit and default opacity, thresholds and dense buckets. Include HTTP routing. Change legacy midpoint expectations only where superseded.
- [ ] **Step 2:** Run `go test ./internal/web/chart ./internal/web/server` and record incorrect geometry and routing before implementation.
- [ ] **Step 3:** Pass the configuration through chart.Options. Route named areas to RenderMetricStack using `opts.Columns = !opts.StackedArea` for named stacks. Reuse per-series transforms, preserve real observations and all existing column or line rules. Keep family area ordering independent of rank.
- [ ] **Step 4:** Merge positive layers of neighboring frames by stable order, using `top = base + value` with zero thickness at an absent endpoint. Join runs into closed linear paths. Emit empty time inspection separately, preserve the all-empty state and avoid manufactured measurements. Use interval centers and clipped ends with real missing intervals kept separate. Honor opacity and interaction priorities.
- [ ] **Step 5:** Run `go test ./internal/web/...` and inspect representative SVG and sparse bounds. Record changed interfaces and evidence for review.

### Task 3: Browser rendering

**Files:** internal/web/server/assets/{stacked,zoom,app}.js, internal/web/chart/{zoom,stacked,metric_stack}.go and related Go tests as needed, internal/web/server/testdata/{stacked_vectors,dynamic_history,graph_transparency,reuse_samples_on_zoom,graph_rate}.cjs and adjacent browser fixtures. Implements 3.1 and 3.2.

- [ ] **Step 1:** Add failing browser checks for both area forms and sparse and dense parity. Exercise priorities, order under crossings, tapers, empty inspection, true zero, filtering, rates and resets, invalid values, limits and malformed private metadata. Replace obsolete step or marker assertions.
- [ ] **Step 2:** Build the fixture binary with `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o bin/yama-web-area.exe ./cmd/yama-web`. With the documented browser environment, run `node --test --test-concurrency=1 internal/web/server/testdata/stacked_vectors.cjs internal/web/server/testdata/dynamic_history.cjs` and affected fixtures, confirming the divergence.
- [ ] **Step 3:** Carry the mode and effective order in validated private coverage. Mirror Go geometry and opacity for local selection and zoom using exact identifiers and UTF-8 order. Use `new Map()` for arbitrary keys. Keep empty inspection distinct from an observed zero and preserve selection, labels, timestamps and thresholds.
- [ ] **Step 4:** Run `go test ./internal/web/...`, rebuild and rerun affected browser fixtures, comparing equivalent server and local samples. Report for review.

### Task 4: Dynamic colors and documentation

**Files:** internal/web/chart/{stacked,stacked_svg,dynamic_lines,zoom}.go, internal/web/server/{server,dynamic_panel}.go, adjacent palette helpers and tests, internal/web/server/assets/{stacked,app}.js, internal/web/server/testdata/{stacked_vectors,dynamic_history}.cjs, README.md, docs/graphs.md, docs/charts.md, configs/graphs.yaml.example. Implements 4.1 to 4.3.

- [ ] **Step 1:** Add failing Go and browser tests for IO:WALSync beside Lock:extend, changing neighbors, palette retention and bounds, concurrency, isolation, hostile keys, legend and hover identity, local coverage and separators only at conflicting stacked contacts. Test transparency including zero. Run `go test ./internal/web/...` and the affected browser checks before editing behavior.
- [ ] **Step 2:** Allocate contrasting unused colors against actual neighbors. Keep existing assignments and recently absent keys in a bounded synchronized palette scoped by configured agent, source and graph. Keep the whole active set and avoid quadratic work. Carry exact key and color pairs into local rendering, validating metadata safely. Preserve named colors.
- [ ] **Step 3:** Paint only shared low-contrast stacked edges with a fine neutral stroke using `pointer-events="none"` and the data opacity. Leave lines, outer edges, thresholds and inspection unaffected. Verify Go, browser and `go test -race ./internal/web/...` results.
- [ ] **Step 4:** Document effective modes, named counter examples, exact priority rules, empty and sparse semantics, opacity, palette retention and migration. Check references and load the example with `go test -count=1 ./internal/web/config`. Report for review.

### Task 5: Area settings and sandbox feedback

**Files:** internal/web/config/{config,config_test}.go, internal/web/server/templates/dashboard.tmpl and associated server tests, sandbox/graphs.yaml. Implements 6.1 and 6.2 using design D5.

- [ ] **Step 1:** Test omitted, explicit 0, 7 and 11 on scalar, list, default family and overridden area. Reject null, strings, negatives, Booleans, decimals, sequences, maps, lines, tables and effective columns even at zero. Check file, graph and field without private content. Test both dashboard and standalone panel metadata, e.g. `data-smoothing-px="11"`.
- [ ] **Step 2:** Run `go test ./internal/web/config ./internal/web/server` and record RED. Add strict node validation after effective mode selection. Keep a distinction between omitted and zero. Expose only an effective area setting on the lasting panel so local redraws need no extra request.
- [ ] **Step 3:** Set `smoothing_px: 11` explicitly in the two existing sandbox wait panels. Preserve all current user edits, colors, priority, commented options and opacity. Leave unrelated graphs and the UAT copy alone. Verify the loaded sandbox values without launching services. Run the affected Go suites and `make check-version`. Report the interface and review before continuing.

### Task 6: Centered smoothing calculation

**Files:** internal/web/server/assets/area-smoothing.js and internal/web/server/testdata/area_smoothing.cjs. Implements 7.1 and 7.2. This task owns computation only. Task 7 embeds the module and connects layout and paint.

- [ ] **Step 1:** Write deterministic Node tests for the browser module using the existing built-in test runner. For 1800 seconds, 770 CSS pixels and default 11 expect 30 seconds. At 1440 expect 15. At 300 seconds and 770 expect bypass with 5-second cadence. Check the agreed center 12 to 8, partial edges, coarse base intervals and zero disable.
- [ ] **Step 2:** Test isolated categories, timestamp spacing, resets, zero individual contributors versus an all-zero barrier, empty and filtered snapshots, dense gaps, rate data, nonfinite intermediates, maximum normal plot limits, exact identities and repeated application to the same base values. Confirm RED using `node --test internal/web/server/testdata/area_smoothing.cjs`.
- [ ] **Step 3:** Implement a deterministic width-to-duration function and a sparse, bounded weighted moving filter. Use a consistently typed relative time scale, triangular time weights from D5 and renormalization. Return a display copy or a bypass indication. Retain original sample values for inspection. Avoid a category-by-time matrix and unbounded quadratic rescans for large windows. No dependencies or global listeners. Export an explicit interface for the area renderer.
- [ ] **Step 4:** Verify the Node suite with hand-computed and independent reference vectors. Record interfaces for Task 7, performance bounds and test output for review.

### Task 7: Browser layout, inspection and operator guidance

**Files:** internal/web/chart/{stacked_svg,chart,metric_stack}.go as needed, internal/web/server/{assets.go,templates/dashboard.tmpl,assets/stacked.js,assets/app.js,assets/zoom.js,assets/area-smoothing.js}, affected Go tests, internal/web/server/testdata/{dynamic_history,graph_rate,graph_transparency,stacked_vectors,area_smoothing}.cjs and focused browser cases as needed, docs/{graphs,charts,development}.md, configs/graphs.yaml.example and README.md as appropriate. Implements 8.1 to 8.3.

- [ ] **Step 1:** Test true CSS width and effective range, dual raw and filtered inspection, bypass and resize restoration, weighted edges, membership, all-zero and empty barriers, interval and rate views, diagnostic limits, visibility, refresh, focused layout and local versus fetched geometry. Preserve existing tests for unsmoothed paths using explicit zero only where those tests depend on that mode. Exercise real defaults. Obtain RED with Go and browser fixtures before editing behavior.
- [ ] **Step 2:** Embed the calculation module and use a single browser projection for both render paths. Provide compact bounded display metadata only where needed to retain exact pre-filter values, order, interval edges, hidden frames, breaks and axis scale. Preserve fallback SVG. Measure the plot with its effective screen transform, independent of labels, padding and device pixel ratio. Reuse ordered stack painting, recompute shared edges and adjust hit geometry, preserving timestamp and original value inspection. Keep local zoom coverage eligibility unchanged.
- [ ] **Step 3:** Restore from base data on resize, refresh, selection, compact caption changes, zoom and navigation. Append smoothed values in parentheses only during active filtering and keep rates, means and accessible labels correct. No new network requests or retained detached nodes. Preserve normal interactions, boundaries and diagnostics.
- [ ] **Step 4:** Rebuild with `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o bin/yama-web-area.exe ./cmd/yama-web`. Run `go test ./internal/web/...` and affected Node and Chromium checks. Update examples and operator guidance on sizing, defaults, diagnostic semantics and upgrade. Register any new test entry points in docs/development.md. Verify example loading, links, and sandbox parsing before review.

### Task 8: Inheritance configuration and example files

**Files:** internal/web/config/config.go and tests, focused helper files as needed, internal/web/server/templates/dashboard.tmpl, server_test.go, configs/graphs.yaml.example, sandbox/graphs.yaml. Implements 10.1 and 10.2, design D6 and D7.

**Interfaces:** LoadGraphs returns Graph.StackGroups *StackGroups with a separator, inherited category names, original metric indices and optional ColorHex values. Graph.SmoothingMissing string carries break or zero on family areas. Document the final field names for Task 9. Persistent panels expose data-smoothing-missing="zero" for zero mode.

- [ ] **Step 1:** Add tests for forward and backward resolution, fallback positions, missing and invalid references, effective mode, unknown, duplicate, blank, null or non-string fields, default break, explicit zero, strict diagnostics, dashboard and standalone metadata. For wet.CPU and wet.IO expect ordered names CPU, IO and unmodified overrides.
- [ ] **Step 2:** Run `go test ./internal/web/config ./internal/web/server`. Record assertion failures before product edits. Resolve mapping after all graph definitions. Keep validation safe and local.
- [ ] **Step 3:** Preserve the named sandbox graph, colors and other user edits. Replace Wait Events' redundant CPU priority with inheritance from Wait Event Types (wet., colon, contrast), retain the target 11 and enable smoothing_missing zero. Keep Connectivity the only active template. Adapt existing optional Wait Activity to inherit from the commented Wait Event Types (we., wait_activity) with clear English setup notes and the exact priority example retained separately in comments. Include the sandbox key pattern as an explanation without requiring new metrics.
- [ ] **Step 4:** Verify direct sandbox and template loading including uncommented related examples, Go suites and version policy. Write the task report and hand off for independent review.

### Task 9: Group order and contrasting shades

**Files:** internal/web/chart/{chart,stacked,dynamic_palette}.go, internal/web/server/{server,dynamic_panel}.go, assets/stacked.js and templates as needed, associated Go and browser tests. Implements 11.1 and 11.2 using D6.

**Interfaces:** Use Task 8's config.Graph.StackGroups from task-8-report.md. Carry it in chart.Options. Keep public APIs unchanged. Use existing private stackOrder and categoryColors for ordered coverage. Keep their exact keys, including hidden identities.

- [ ] **Step 1:** Obtain Go and Chromium RED for groups ordered CPU, IO, Lock, LWLock, unmatched groups above, IOOther separate, full UTF-8 keys, forwards and fallback colors. Test stable and genuinely contrasting same-hue shades of #264CC7 for IO:DataFileRead, IO:DataFileWrite and IO:WALSync. Check the matching parent color for a single member. Test filtering, refresh, dense plots, local and fetched zoom, legend and tooltip ordering, visibility identity and isolation.
- [ ] **Step 2:** Implement one deterministic order for grouped areas. Resolve parent colors by the actual named palette position. Anchor the first assignment, spread siblings across light and dark shades, retain bounded source and graph isolation and the unknown-group palette. Preserve dividers on insufficient contrast. No time-by-category or quadratic category map. Pass the resolved order to the local renderer without changing original coverage.
- [ ] **Step 3:** Verify `go test ./internal/web/...` and affected browser suites with the rebuilt executable. Check concurrency and cancellation. Report ordering, colors and interfaces to Task 10 and request review.

### Task 10: Zero mode, inspection and operator guidance

**Files:** internal/web/server/assets/{area-smoothing,stacked,app}.js, related Go assets, templates and tests if needed, internal/web/server/testdata/{area_smoothing,area_smoothing_browser,dynamic_history}.cjs and focused tests, docs/{graphs,charts,development}.md, README.md as applicable. Implements 12.1 to 12.3, design D7.

**Interfaces:** Read the persistent panel policy from Task 8. Extend window.YamaAreaSmoothing.project with an optional missing policy. Use Task 9's exact ordered category references. Preserve the base view, data-value and existing original hits. Temporary display-only targets have no recorded value.

- [ ] **Step 1:** Record failing Node and Chromium assertions first. With continuous CPU 5, a single Lock 5 in nine frames at five-second cadence and 30s window gives Lock 1.4 in the center and 1 at the following frame. Inspect as — (1) where missing. Verify real zeros, empty and all-hidden frames, dense holes, edge renormalization, legend, keyboard/accessible text, grouped colors, zoom parity, resize, refresh, bypass restoration, high-cardinality fallback and an independent numeric oracle.
- [ ] **Step 2:** Implement bounded sparse support for positive estimates, using the same denominator over eligible neighbors. Preserve the original calculation for break and all other modes. Never generate a category-by-timestamp matrix. Bypass cleanly before crossing 48,000 output values. Recompute display-only hits in projection order, with correct time, interval bounds, axis, thresholds, key and color. Remove all temporary data and targets when returning to base.
- [ ] **Step 3:** Explain both options, inheritance rules, missing versus measured zero, fallback limits, examples and rollback in English. Register any new browser suite in docs/development.md. Rebuild yama-web and run `go test ./internal/web/...`, numerical and affected browser checks. Verify examples and links and report for independent review.

### Controller handoff

- [ ] Resolve independent task and full working tree review findings. Run `make build`, `make check-version`, `make lint`, `make test`, `go test -race ./internal/web/...` and documented dashboard browser fixtures on the final code.
- [ ] Run `openspec schema validate superpowers-bridge`, `openspec validate --all --strict`, `git diff --check`, `git diff --cached --check` and check new files. Complete section 5 for initial apply and sections 9 and 13 for the feedback passes in tasks.md. Stop for maintainer inspection before verify, archive and the single commit.
