GO ?= go
BINARY ?= ai18n
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
BUILD_LDFLAGS ?= -s -w -X main.Version=$(VERSION)
DIST_DIR ?= dist

# Cross-compilation targets for standalone release binaries.
PLATFORMS ?= linux/amd64 linux/arm64 linux/arm linux/386 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64 freebsd/amd64

.PHONY: build install test race vet fmt fmt-check lint example-check wasm npm-test npm-pack dist clean help

help:
	@echo "ai18n targets:"
	@echo "  build      Build bin/$(BINARY) for the host platform"
	@echo "  install    Run go install ./cmd/ai18n"
	@echo "  test       Run tests"
	@echo "  race       Run tests with the race detector and coverage"
	@echo "  vet        Run go vet"
	@echo "  fmt        Format all Go files with gofmt"
	@echo "  fmt-check  Fail if any Go file is not gofmt-formatted"
	@echo "  lint       Run golangci-lint"
	@echo "  example-check  Validate examples/vue, examples/react, examples/angular and run their tests"
	@echo "  wasm       Build the WebAssembly core into npm/wasm/"
	@echo "  npm-test   Build wasm and run npm wrapper/WASM tests with Node"
	@echo "  npm-pack   Build wasm and stage/pack the npm package into dist/npm/"
	@echo "  dist       Cross-build raw release binaries into $(DIST_DIR)/ai18n-<os>-<arch> (all platforms)"
	@echo "  clean      Remove bin/ and $(DIST_DIR)/"

build:
	@mkdir -p bin
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(BUILD_LDFLAGS)" -o bin/$(BINARY) ./cmd/ai18n

install:
	$(GO) install -ldflags "$(BUILD_LDFLAGS)" ./cmd/ai18n

test:
	$(GO) test ./...

race:
	$(GO) test -race -cover ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w .

fmt-check:
	@files="$$(gofmt -l .)"; \
	if [ -n "$$files" ]; then \
		echo "The following files are not gofmt-formatted:"; \
		echo "$$files"; \
		exit 1; \
	fi

lint:
	golangci-lint run ./...

example-check:
	@for dir in examples/vue examples/react examples/angular; do \
		$(GO) run ./cmd/ai18n --root "$$dir" check || exit 1; \
	done
	$(GO) test ./examples/vue/...
	PYTHONPATH=examples/react/backend python3 -m unittest discover -s examples/react/backend/tests
	node --test examples/angular/backend/server/test.mjs

# Build the WebAssembly core and copy Go's wasm_exec.js next to it for the npm package.
wasm:
	@mkdir -p npm/wasm
	CGO_ENABLED=0 GOOS=js GOARCH=wasm $(GO) build -trimpath -ldflags "$(BUILD_LDFLAGS)" -o npm/wasm/ai18n.wasm ./wasm
	@exec_path="$$($(GO) env GOROOT)/lib/wasm/wasm_exec.js"; 	if [ ! -f "$$exec_path" ]; then exec_path="$$($(GO) env GOROOT)/misc/wasm/wasm_exec.js"; fi; 	cp "$$exec_path" npm/wasm/wasm_exec.js
	@echo "built npm/wasm/ai18n.wasm + npm/wasm/wasm_exec.js"

npm-test: wasm
	node --check npm/bin/ai18n.cjs
	node --test npm/test/*.test.mjs

npm-pack: wasm
	VERSION="$(VERSION)" ./scripts/package-js.sh

# Build standalone static binaries for direct download, ready to run on the
# target machine (CGO_ENABLED=0):
#   dist/ai18n-linux-amd64, dist/ai18n-linux-arm64, dist/ai18n-linux-armv7,
#   dist/ai18n-linux-386, dist/ai18n-darwin-amd64, dist/ai18n-darwin-arm64,
#   dist/ai18n-windows-amd64.exe, dist/ai18n-windows-arm64.exe,
#   dist/ai18n-freebsd-amd64, plus checksums.txt.
dist:
	@rm -rf "$(DIST_DIR)" && mkdir -p "$(DIST_DIR)"
	@set -eu; \
	for platform in $(PLATFORMS); do \
		os="$${platform%/*}"; \
		arch="$${platform#*/}"; \
		base="$(BINARY)-$${os}-$${arch}"; \
		goarm=""; \
		if [ "$$os/$$arch" = "linux/arm" ]; then base="$(BINARY)-linux-armv7"; goarm="7"; fi; \
		out="$${base}"; \
		bin="$(BINARY)"; \
		if [ "$$os" = "windows" ]; then out="$${out}.exe"; bin="$(BINARY).exe"; fi; \
		CGO_ENABLED=0 GOOS="$$os" GOARCH="$${arch}" GOARM="$$goarm" \
			$(GO) build -trimpath -ldflags "$(BUILD_LDFLAGS)" \
			-o "$(DIST_DIR)/$${out}" ./cmd/ai18n; \
		pkg="$(DIST_DIR)/.pkg-$${base}"; \
		rm -rf "$$pkg" && mkdir -p "$$pkg"; \
		cp "$(DIST_DIR)/$${out}" "$$pkg/$${bin}"; \
		cp LICENSE README.md "$$pkg/"; \
		if [ "$$os" = "windows" ]; then \
			python3 -c 'import shutil,sys; shutil.make_archive(sys.argv[1], "zip", sys.argv[2])' "$(DIST_DIR)/$${base}" "$$pkg"; \
			echo "  $${base}.zip"; \
		else \
			tar -czf "$(DIST_DIR)/$${base}.tar.gz" -C "$$pkg" .; \
			echo "  $${base}.tar.gz"; \
		fi; \
		rm -rf "$$pkg"; \
		echo "  $$out"; \
	done; \
	cd "$(DIST_DIR)"; \
	if command -v sha256sum >/dev/null 2>&1; then \
		sha256sum $(BINARY)-* > checksums.txt; \
	else \
		shasum -a 256 $(BINARY)-* > checksums.txt; \
	fi
	@echo "Built distributions for $(VERSION) in $(DIST_DIR)/"

clean:
	rm -rf bin "$(DIST_DIR)" npm/wasm/ai18n.wasm npm/wasm/wasm_exec.js npm/*.tgz
