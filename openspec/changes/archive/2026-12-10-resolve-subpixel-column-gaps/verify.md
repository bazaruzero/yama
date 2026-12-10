# Verification

**Change** `resolve-subpixel-column-gaps`

**Implementation** `02c569d` on local `main`, based on `2ff1e66`

**Verified** 2026-12-10

## Reproduction on the supplied chart

The fixed-range chart showed 713 raw stacks. At device pixel ratio 1, the median Lock column width was 1.985 pixels, the center spacing was 2.363 pixels and the gap between painted edges was 0.378 pixels. The computed fill opacity was 1. The completed selection had no drag overlay.

An isolated Chromium session compared the original page with the updated local script using the same live response. It probed 488 horizontal positions within the shared Lock interior. On the grid and beside it, zero positions matched the configured color within six channel levels on the original page. All 488 matched on each row after the correction.

## Automated checks

- Both 24-minute drag-zoom cases failed on the baseline with a grid-region pixel of RGB `245, 82, 60` against the expected `247, 33, 7`. Both passed on the final Windows build, for original readings reused locally and readings fetched from an averaged view.
- The irregular-spacing cases failed before each corresponding edge correction. The final build passed white-space and solid-color checks for wide and thin groups, with device pixel ratios 1 and 2.
- The complete opacity file passed all 14 cases on the final build. The broader browser suite passed 191 cases on the run-splitting build, and its 11 source history cases passed in a separate serial run. In an earlier combined parallel run, **source conflict invalidates held refresh and zoom synchronously before live navigation** timed out.
- The three detached SVG renderer cases passed. The final Debian WSL build passed `make lint`, `make test` and `make build`.
- Strict OpenSpec validation passed all seven items before archive. OpenSpec Apply listed all three tasks complete. The delta modifies **Chart presentation and inspection** in `web-dashboard`.

## Decision

PASS. The archive applies the verified dashboard delta.
