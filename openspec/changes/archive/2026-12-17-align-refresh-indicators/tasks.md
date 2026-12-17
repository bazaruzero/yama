## 1. Shared indicator and directory checks

- [x] 1.1 Set `VERSION` once from the committed 0.5.0 to 0.5.1 early in apply. Verify with `make check-version`.
- [x] 1.2 Extend `internal/web/server/testdata/agent_directory.cjs` to distinguish initial, automatic, manual and interrupted checks and verify a failing run on the old build.
- [x] 1.3 Update `internal/web/server/templates/agents.tmpl`, shared indicator markup and `internal/web/server/assets/{app.css,agents.css,agents.js}`. Verify the rebuilt directory in Chrome, Go tests and independent reviews.

## 2. Dashboard and standalone charts

- [x] 2.1 Add tests in `internal/web/server/testdata/graph_categories.cjs` and the relevant Go template tests. Verify failures for manual Refresh and Custom period Apply on the previous build.
- [x] 2.2 Update `internal/web/server/templates/dashboard.tmpl` and `internal/web/server/assets/app.js`. Verify scoped progress, completion, failures, cancellations, quiet automatic loads and unchanged controls in both chart views. Run package tests and independent reviews.

## 3. Operator guidance and review

- [x] 3.1 Align `README.md`, `docs/dashboard.md` and `docs/charts.md` with the tested behavior. Verify that `configs/*.example` needs no change.
- [x] 3.2 Run `make build`, `make check-version`, `make lint`, `make test` and the browser checks in `docs/development.md`. Verify geometry against the starting build.
- [x] 3.3 Run `openspec schema validate superpowers-bridge`, `openspec validate --all --strict`, whitespace checks and independent full-diff reviews. Resolve findings and leave the change active for the maintainer.

After explicit approval, repeat `make check-version` before archival and
follow `AGENTS.md` for verification, retrospective, archive and one commit.
