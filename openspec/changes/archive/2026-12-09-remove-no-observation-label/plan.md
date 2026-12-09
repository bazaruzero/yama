# Dynamic legend implementation plan

**Goal** Shorten dynamic legend entries when the latest snapshot lacks a category.

**Spec** See `design.md` and `specs/web-dashboard/spec.md`.

## 1. Server

- [x] In the shared fixture use a missing latest value for IO and Lock while preserving CPU at `0`. Verify each legend entry and the selected range ending on an empty snapshot. Run `go test ./internal/web/chart` and observe the old placeholder in the failures.
- [x] In `stackedLegend`, write the current value element when `category.latest` is nonempty. Rerun the chart tests.

## 2. Browser and review

- [x] Assert that the local renderer omits absent values and preserves an observed zero and all summaries. Test a browser-local zoom that ends on the empty snapshot.
- [x] In the dynamic browser legend, add the current value element when `latest` is defined. Update the asset URL and rerun the Chromium tests.
- [x] Update the README. Run Go lint and tests and strict OpenSpec validation. Provide a demo that shows an absent category, a real zero, and a positive latest value. Keep the change active for operator review.
