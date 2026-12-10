# Opaque Column Spacing After Zoom

**Spec** `openspec/changes/resolve-subpixel-column-gaps/specs/web-dashboard/spec.md`

- [x] Before changing the renderer, drag into a 24-minute window of two-second readings on the wide standalone chart. Assert a bar width above one device pixel and a gap below one device pixel. Check screenshot pixels inside the Lock band on and beside the grid. Exercise a reused raw selection and a fetched selection.
- [x] Use measured outer edges instead of center spacing in `internal/web/server/assets/column-paint.js`. Reuse the existing scale and filter. Version that script in the dashboard template.
- [x] Assert solid paint while the gap is subpixel and visible spacing after a further zoom or resize with gaps above a device pixel. Test an irregular cadence with a discernible gap between dense pairs. Preserve the original coverage on edges facing that gap. Run the repository's lint, test and build targets, the Chromium suite and strict OpenSpec validation.
