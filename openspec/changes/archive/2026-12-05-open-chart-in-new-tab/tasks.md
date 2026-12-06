## 1. Focused chart page and links

- [x] 1.1 Add table-driven tests in `internal/web/server/chart_view_test.go` for self-contained links, effective request bounds, selected-series-only page/fragment queries, encoded names and invalid identifiers; verify missing-route/link failures before implementation.
- [x] 1.2 Add `internal/web/server/chart_view.go` and integrate the focused handler, shared page assembly, native panel link and full-width CSS through `server.go`, `templates/dashboard.tmpl` and `assets/app.css`; verify the Go cases and existing root behavior, updating the stylesheet revision expectation in `server_test.go`.
- [x] 1.3 Add `internal/web/server/testdata/chart_tab.cjs` and implement live link updates in `assets/app.js`; verify actual new-tab opening, copyable addresses after local state changes, reload/fixed refresh and original-tab independence through RED/GREEN browser tests.
- [x] 1.4 Apply the operator's presentation feedback with TDD: an icon-only new-tab link after Reset, viewport-height layout, stable axis text/strokes and plot-aware hover/zoom through resize, fetched refresh and local redraw; verify normal desktop fit, narrow/expanded controls, dense charts and no resize requests or URL mutations.

## 2. Documentation and apply verification

- [x] 2.1 Update `README.md` for the final presentation; verify applicable Go checks/builds, Windows build, chart-tab checks, existing calendar/zoom suites, OpenSpec validation and whitespace including new files. Reuse unchanged passing checks when source coverage remains valid. No config example changes are needed.
- [x] 2.2 Complete independent task and whole-change reviews, resolve material findings and record `verify.md`; stop for operator review without main-spec sync, retrospective, archive or commit.
