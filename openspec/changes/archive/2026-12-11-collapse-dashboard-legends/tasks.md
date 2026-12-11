## 1. Render and operate variant D

- [x] 1.1 Add browser tests under `internal/web/server/testdata/` for independent dashboard controls, the standalone view and five aligned columns. Verify the new tests fail on the current binary for the missing behavior.
- [x] 1.2 Implement the divider and table in `internal/web/server/assets/app.js` and `internal/web/server/assets/app.css`. Verify initial and redrawn single, multi and dynamic legends against the tests, including dashes, zeros and a narrow viewport.
- [x] 1.3 Exercise polling, focus, filtering, recovery, zoom, Reset and direct chart links. Adapt existing browser interactions in `internal/web/server/testdata/` to open dashboard legends explicitly. Verify the relevant browser suites and `go test ./internal/web/...`.

## 2. Document and check the change

- [x] 2.1 Update `README.md` with disclosure, the standalone table, selection and missing values. Check the instructions against the built WebUI.
- [x] 2.2 Run `make lint`, `make test`, the dashboard browser suites and strict OpenSpec validation. Verify the working tree contains only intended files on `main` and leave the change open for operator review.
