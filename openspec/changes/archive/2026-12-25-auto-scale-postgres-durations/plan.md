# Automatic PostgreSQL durations implementation plan

> **For agentic workers:** Use superpowers:subagent-driven-development and TDD.

**Goal** Select a readable unit for a PostgreSQL duration line at render time.
**Architecture** Extend the existing typed line pipeline with a shared
request-local scale selected in the declared input unit.
**Tech stack** Go, YAML, PostgreSQL, embedded UI and Playwright.
See [design](design.md), [tasks](tasks.md) and the three deltas in specs/.

## Global Constraints

Use English. Keep the current main checkout. The controller owns VERSION,
OpenSpec and the single local commit following archival. No staging,
commits, new dependencies, private template/config.yaml access, runtime
data, new default queries, unrelated changes or new diagnostics. Respect
existing compatibility, history bounds and TDD evidence requirements.

## Review Focus

Promotion at exact boundaries in every input unit. Shared scaling for
thresholds, tiny readings and summaries. Repeated selections must use
the original inputs. Keep any rate or change basis visible exactly once.

## Task 1: Implement and ship automatic duration lines

**Files** internal/web/config/{derived,derived_test}.go, cmd/yama/check_test.go,
internal/web/chart/{derived_format,chart,stacked}.go and focused tests,
internal/web/server/testdata/derived_metrics.cjs, grouped_examples_test.go,
configs/{graphs,metrics}.yaml.example, template/{graphs,metrics}.yaml,
README.md and docs/{graphs,charts,development}.md. Adjust related files
only as needed for shared functionality or documentation.

- [x] Add failing table tests for duration inputs, conflicts, wrong shapes
  and periods. Try `convert: {from: milliseconds, to: auto_duration}`.
  Run `go test ./internal/web/config ./cmd/yama -run 'Duration|Derived'`
  and confirm unsupported input. Add named and family rendering cases for
  zero, 0.025 ms to 25 µs, exact thresholds, days, negative changes,
  resets, delta, sum, visibility and repeated renders. Run
  `go test ./internal/web/chart -run 'AutoDuration|AutoByte'` for RED.
- [x] Add a browser test for zoom, refresh, Reset and inspection using a
  rate with a literal or sampled threshold. Run
  `node --test internal/web/server/testdata/derived_metrics.cjs` on
  the previous binary and confirm the new case fails.
- [x] Implement strict parsing and request-local selection for numeric
  inputs. Preserve the validated period and precision. Factor the
  automatic path to share visible peak collection and threshold handling.
  Keep bytes and legacy graphs unchanged. Rerun the Go tests and the
  browser suite against a rebuilt Windows test binary.
- [x] Add grouped example tests, verify RED with
  `go test . -run 'Grouped|Template|Duration'`, then update the optional
  checkpoint counter graphs, including a commented matching optional job
  for template/. Reuse existing PostgreSQL 12–16 and 17+ SQL. Run the
  tests again. Keep all default monitoring and existing files portable.
- [x] Document input units, periods, boundaries, precision, thresholds,
  examples, version and rollback. Confirm clean formatting and report
  every RED and GREEN and any remaining issues for independent review.

## Completion

The controller checks both binaries, version, examples, integration tests,
the full diff and strict OpenSpec validation. Record verification and
retrospective, synchronize the specifications and archive. Make the single
authorized commit on main only after these steps.
