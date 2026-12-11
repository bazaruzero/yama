# Verification Report

**Change** `stabilize-dense-column-grid-checks`

**Verified on** 2026-12-12

## Structure and tasks

OpenSpec Apply reported `all_done` with three of three tasks complete. Strict validation passed the active change and all six main specifications. The `skip_specs: true` marker satisfied the specs artifact. **Chart presentation and inspection** in `web-dashboard` supplies the contract.

## Evidence

| Check | Result |
| --- | --- |
| Default opacity | The original case reproduced `Default shows the grid`. The paired sampling passed for omitted, half, zero and full opacity at DPR 1 and 2, including a 0.25 CSS-pixel vertical shift. |
| Exposed grid | The new control failed on the old helper because it accepted a chart with all grid strokes hidden. The corrected helper detected the hidden grid and passed the restored-grid case. |
| Zoomed column coverage | The old assertion passed a controlled SVG overdraw at all 77 sampled bar positions. The final same-X assertion rejected it, and the normal zoom case passed. |
| Full browser suites | All 223 checks in the ten README suites passed on a fresh Windows dashboard. The final affected runs passed 18 dense-column and 5 transparency checks. |
| Repository checks | `make lint`, uncached `make test`, `make build`, `node --check` and `git diff --check` passed. |

## Implementation signal

The only executable file in the reviewed diff against `359aa77` is `internal/web/server/testdata/dense_column_opacity.cjs`. Its hash matched the final browser run. The task re-review and complete change review passed. The brainstorm, design and plan reside in the change directory. The operator authorized the archive and one local `main` commit in the same turn.

## Overall Decision

- [x] PASS.
