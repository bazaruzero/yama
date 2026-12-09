# Graph Description Implementation Plan

> Use Superpowers subagent-driven-development with test-driven development and independent review. The operator will review the working feature before the closing commit.

**Goal** Put the configured description behind a circled **i** beside the graph title in both chart views.

**Architecture** The shared HTML header supplies the button and hidden description. A small embedded browser controller positions the popup and manages preview, pinning, and dismissal. Panel body updates keep using their current HTMX path.

**Tech stack** Go templates, local CSS and JavaScript, HTMX, and the repository's Chromium test runner.

**Spec** See [design](design.md), [web-dashboard](specs/web-dashboard/spec.md), and [ui-config](specs/ui-config/spec.md).

## Global constraints

Use existing graph files and render the complete description as plain text. Apply the selected title placement to both views and keep the chart layout and applied state stable. Keep the local work on `ui-enhancements-p3` for operator review.

## Task 1. Shared header and styling

Files are `internal/web/server/server_test.go`, `internal/web/server/server.go`, `internal/web/server/templates/dashboard.tmpl`, and `internal/web/server/assets/app.css`.

- [x] Add a rendering regression for a literal multiline description and graphs with empty and whitespace-only text. Verify the trigger and uniquely associated hidden popup on both the dashboard and a standalone page. Confirm panel fragments omit the header.
- [x] Run the new Go test against the old header and observe the failure.
- [x] Render the trigger immediately after the heading using an ordinary button with a descriptive name, expanded state, and controls reference. Use trimmed text to decide availability and render the original escaped string. The shared contract uses `.panel-description` around `.panel-description-button` and `.panel-description-popup[hidden]`. Place the text in `.panel-description-text`.
- [x] Style the circle and focus outline, wrap the heading on narrow displays, and style the popup as a viewport-constrained overlay. Leave a pointer path from the button to the visible content. Version the stylesheet URL.
- [x] Re-run the scoped Go server tests and review the header diff.

## Task 2. Browser behavior

Files are `internal/web/server/testdata/chart_tab.cjs`, `internal/web/server/assets/panel-description.js`, `internal/web/server/assets.go`, the shared template, and the existing embedded asset test.

- [x] Add browser coverage for moving between button and preview, pinning and leaving the trigger, Escape with focus still present, and the first tap on a narrow viewport. Include a standalone chart with long escaped text and a chart body refresh. Check panel ownership, stable chart bounds, URL, and metric requests. Exercise magnification, offscreen dismissal, and focus restoration when scrolling.
- [x] Build the header-only frontend and reproduce a failing browser interaction.
- [x] Implement one active description per page in the embedded controller. Handle entry, activation, and dismissal through native events. Keep the popup nonmodal and the page keyboard order usable. When the content is taller than the available space, make its scroll container keyboard accessible.
- [x] Set the popup position from the trigger's bounds and viewport dimensions. Clamp it horizontally and favor the space above when the content will fit better there. Reposition when the viewport or the surrounding page moves.
- [x] Serve and load the embedded asset in both views. Run Go server tests and the updated Chromium chart tab cases. Review the interaction and its integration with existing chart behavior.

## Task 3. Docs, verification, and review

- [x] Update `README.md` and `configs/graphs.yaml.example` to describe the title button and reveal behavior.
- [x] Run strict OpenSpec validation, `make lint`, a fresh `make test`, a frontend build, and Chromium tests. Check the integrated diff against the intent.
- [x] Serve a separate loopback demo for both short and long descriptions and provide it for operator testing. Leave the change active in OpenSpec for review.
