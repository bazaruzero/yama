# Range ranking for PostgreSQL families Implementation Plan

**Goal** Inspect a stable set of high-value tables, indexes or query identities through the whole range.

**Architecture** A single dashboard integration task binds a validated option to bounded selection in the existing family renderer, reusing its calculated readings, source verification and investigation controls.

**Tech stack** Go, PostgreSQL, YAML, embedded dashboard assets and Node browser tests.

## Global Constraints

Use English throughout. Follow AGENTS.md on the current main checkout.
Preserve existing settings, source isolation, bounded queries and history,
read-only HTTP, on-demand loading, diagnostic redaction and cancellation.
No new dependencies. Keep unrelated local template files outside the commit.
The controller owns VERSION, integration and the single local commit after
the two reviews and archival. Use test-driven development throughout.
See [design](design.md), [tasks](tasks.md) and the capability deltas in specs/.

## Review Focus

Rank all eligible observations before reduction. Do not give the next winner another member's history. Protect existing controls, limit behavior and selection. Avoid raw SQL keys. No additional database reads.

## Task 1: Range ranking for PostgreSQL families

**Files** internal/web/{config,chart,server}, relevant assets, templates, grouped_examples_test.go and testdata, README.md, docs/graphs.md, docs/charts.md, docs/metrics.md and applicable development guidance and the corresponding examples and tests.

**Interfaces** Use rank with limit, by and optional contains as specified. Use the latest unescaped label before markup encoding. Keep layer order stable. Test both max and mean.

- [x] Write failing tests for ranks, shapes, wrong references, invalid numbers, labels and disabled modes. Validate and propagate settings with no remote access.
- [x] Drive stable scores before reduction. Include identity renames and generations, equal scores, zero, absent pairs, empty frames, resets, timing, signed values, smoothing, visibility and mixed types. Reuse the existing accumulator after selection. Bound work across splits with cancellation.
- [x] Test safe rank display, palette assignment, per-key continuity and interaction. Cover selected input limits, source changes, settings and both zoom paths. Verify no new probes or diagnostics.
- [x] Run RED and GREEN Chrome checks on both views for inspection, isolation, zoom, Reset, refresh and standalone. Update reusable PostgreSQL examples and guides including rollback. Check them with targeted tests.

## Acceptance and handoff

The controller runs the integrated checks in tasks.md, confirms review
coverage and records verification and retrospective results. Run
make check-version while the proposal is active. Archive the change,
inspect the synchronized requirements and make one scoped local commit
under the maintainer's authorization. Do not publish.
