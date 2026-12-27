BINARY := bin/yama
WEB_BINARY := bin/yama-web
REPORT_DIR := internal/web/server/reader

.PHONY: build report test check-version lint css clean

build: report
	CGO_ENABLED=0 go build -o $(BINARY) ./cmd/yama
	CGO_ENABLED=0 go build -o $(WEB_BINARY) ./cmd/yama-web

# Keep the JavaScript support file and module on the same Go toolchain.
# The reader build excludes the entire directory of generated assets.
report:
	GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o bin/yama-report.wasm ./cmd/yama-report
	gzip -n -c bin/yama-report.wasm > $(REPORT_DIR)/yama-report.wasm.gz
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" THIRD_PARTY_NOTICES.md LICENSE $(REPORT_DIR)/

test: check-version report
	go test ./...

check-version:
	go test -count=1 -run '^TestVersionPolicy' ./tests

lint:
	go vet ./...
	@test -z "$$(gofmt -l .)" || { echo "gofmt: files need formatting"; gofmt -l .; exit 1; }

# Optional theme workflow: recompiles the committed app.css with the
# Tailwind standalone CLI (https://tailwindcss.com/blog/standalone-cli)
# when both the CLI and a source stylesheet are available. No-op otherwise.
css:
	@if command -v tailwindcss >/dev/null 2>&1 && [ -f internal/web/server/assets/tailwind.src.css ]; then \
		tailwindcss -i internal/web/server/assets/tailwind.src.css -o internal/web/server/assets/app.css --minify; \
	else \
		echo "css: skipped (requires the tailwindcss standalone CLI and internal/web/server/assets/tailwind.src.css); using committed app.css"; \
	fi

clean:
	rm -rf bin/
	rm -f $(REPORT_DIR)/yama-report.wasm.gz $(REPORT_DIR)/wasm_exec.js $(REPORT_DIR)/THIRD_PARTY_NOTICES.md $(REPORT_DIR)/LICENSE
