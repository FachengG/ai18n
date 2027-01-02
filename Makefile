GO ?= go
BINARY ?= ain
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
BUILD_LDFLAGS ?= -s -w -X main.Version=$(VERSION)
DIST_DIR ?= dist
DIST_JOBS ?= 4

# Cross-compilation targets for standalone release binaries. These are all
# targets for which cmd/ain compiles with CGO_ENABLED=0; platforms rejected by
# modernc.org/sqlite (aix, dragonfly, mips*, ppc64, netbsd/386, netbsd/arm,
# netbsd/arm64, openbsd/386, openbsd/arm, openbsd/ppc64, openbsd/riscv64,
# plan9 and solaris) are intentionally excluded.
# Asset naming: ain-<goos>-<goarch> (raw windows binary gets .exe), except
# linux/arm which keeps the historical ain-linux-armv7 name. Both linux/arm
# and freebsd/arm are built with GOARM=7; freebsd/arm is named
# ain-freebsd-arm (no -armv7 suffix). Adjust npm/bin/ain.cjs when changing this.
PLATFORMS ?= darwin/amd64 darwin/arm64 freebsd/386 freebsd/amd64 freebsd/arm freebsd/arm64 illumos/amd64 linux/386 linux/amd64 linux/arm linux/arm64 linux/loong64 linux/ppc64le linux/riscv64 linux/s390x netbsd/amd64 openbsd/amd64 openbsd/arm64 windows/386 windows/amd64 windows/arm64

.PHONY: build install install-legacy test race vet fmt fmt-check lint release-matrix-check example-check example-matrix example-matrix-full example-matrix-upgrade example-backend-test wasm npm-test npm-pack dist dist-one clean help

help:
	@echo "ai18n targets (CLI binary: ain):"
	@echo "  build      Build bin/$(BINARY) for the host platform"
	@echo "  install    Run go install ./cmd/ain"
	@echo "  install-legacy  Install the deprecated ai18n compatibility wrapper (./cmd/ai18n)"
	@echo "  test       Run tests"
	@echo "  race       Run tests with the race detector and coverage"
	@echo "  vet        Run go vet"
	@echo "  fmt        Format all Go files with gofmt"
	@echo "  fmt-check  Fail if any Go file is not gofmt-formatted"
	@echo "  lint       Run golangci-lint"
	@echo "  release-matrix-check  Verify Makefile/workflow/npm release platform matrix consistency"
	@echo "  example-check  Generate/check all four examples and run backend tests"
	@echo "  example-matrix Fast example matrix (generate/check/scan/README links/backend)"
	@echo "  example-matrix-full Example matrix with npm/pip deps + frontend builds/HTTP tests"
	@echo "  example-matrix-upgrade Example matrix-full plus --upgrade Go module refresh (rollback on failure)"
	@echo "  wasm       Build the WebAssembly core into npm/wasm/"
	@echo "  npm-test   Build wasm and run npm wrapper/WASM tests with Node"
	@echo "  npm-pack   Build wasm and stage/pack the npm package into dist/npm/"
	@echo "  dist       Cross-build raw release binaries into $(DIST_DIR)/ain-<os>-<arch> (all platforms)"
	@echo "  clean      Remove bin/, $(DIST_DIR)/ and npm wasm/tgz build outputs"

build:
	@mkdir -p bin
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(BUILD_LDFLAGS)" -o bin/$(BINARY) ./cmd/ain

install:
	$(GO) install -ldflags "$(BUILD_LDFLAGS)" ./cmd/ain

install-legacy:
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
	golangci-lint run --config .github/golangci.yml ./...

release-matrix-check:
	python3 scripts/ai/check_release_matrix.py

example-check:
	@$(GO) run ./cmd/ain --root examples/readme check
	@for dir in examples/vue examples/react examples/angular examples/readme; do \
		$(GO) run ./cmd/ain --root "$$dir" generate >/dev/null || exit 1; \
		$(GO) run ./cmd/ain --root "$$dir" check || exit 1; \
	done
	$(MAKE) --no-print-directory example-backend-test
	cd examples/vue/backend && $(GO) test ./...

example-matrix:
	scripts/ai/example_matrix.sh

example-matrix-full:
	scripts/ai/example_matrix.sh --with-deps

example-matrix-upgrade:
	scripts/ai/example_matrix.sh --with-deps --upgrade

example-backend-test:
	PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=examples/react/backend python3 -m unittest discover -s examples/react/backend/tests
	node --test examples/angular/backend/server/test.mjs

# Build the WebAssembly core and copy Go's wasm_exec.js next to it for the npm package.
wasm:
	@mkdir -p npm/wasm
	CGO_ENABLED=0 GOOS=js GOARCH=wasm $(GO) build -trimpath -ldflags "$(BUILD_LDFLAGS)" -o npm/wasm/ai18n.wasm ./cmd/ai18n-wasm
	@exec_path="$$($(GO) env GOROOT)/lib/wasm/wasm_exec.js"; 	if [ ! -f "$$exec_path" ]; then exec_path="$$($(GO) env GOROOT)/misc/wasm/wasm_exec.js"; fi; 	cp "$$exec_path" npm/wasm/wasm_exec.js
	@echo "built npm/wasm/ai18n.wasm + npm/wasm/wasm_exec.js"

npm-test: wasm
	node --check npm/bin/ain.cjs
	node --test npm/test/*.test.mjs

npm-pack: wasm
	VERSION="$(VERSION)" ./npm/scripts/package-js.sh

# Build standalone static binaries for direct download, ready to run on the
# target machine (CGO_ENABLED=0). For each target in PLATFORMS this produces:
#   dist/ain-<goos>-<goarch>[.exe]        raw binary (used by the npm launcher)
#   dist/ain-<goos>-<goarch>.tar.gz       archive (or .zip for windows)
# The linux/arm pair is named ain-linux-armv7{.tar.gz} for compatibility;
# freebsd/arm keeps ain-freebsd-arm* and both arm builds use GOARM=7.
# Every ain-* artifact is hashed into dist/checksums.txt.
dist:
	@rm -rf "$(DIST_DIR)" && mkdir -p "$(DIST_DIR)"
	@set -eu; printf '%s\n' $(PLATFORMS) | xargs -P $(DIST_JOBS) -I{} $(MAKE) --no-print-directory dist-one PLATFORM={}
	@set -eu; cd "$(DIST_DIR)"; \
	if command -v sha256sum >/dev/null 2>&1; then \
		sha256sum $(BINARY)-* > checksums.txt; \
	else \
		shasum -a 256 $(BINARY)-* > checksums.txt; \
	fi
	@echo "Built distributions for $(VERSION) in $(DIST_DIR)/"

dist-one:
	@set -eu; test -n "$(PLATFORM)"; \
	platform="$(PLATFORM)"; \
		os="$${platform%/*}"; \
		arch="$${platform#*/}"; \
		base="$(BINARY)-$${os}-$${arch}"; \
		if [ "$$os/$$arch" = "linux/arm" ]; then base="$(BINARY)-linux-armv7"; fi; \
		out="$${base}"; \
		bin="$(BINARY)"; \
		if [ "$$os" = "windows" ]; then out="$${out}.exe"; bin="$(BINARY).exe"; fi; \
		if [ "$$arch" = "arm" ]; then \
			CGO_ENABLED=0 GOOS="$$os" GOARCH="$$arch" GOARM=7 \
				$(GO) build -trimpath -ldflags "$(BUILD_LDFLAGS)" \
				-o "$(DIST_DIR)/$${out}" ./cmd/ain; \
		else \
			CGO_ENABLED=0 GOOS="$$os" GOARCH="$${arch}" \
				$(GO) build -trimpath -ldflags "$(BUILD_LDFLAGS)" \
				-o "$(DIST_DIR)/$${out}" ./cmd/ain; \
		fi; \
		pkg="$(DIST_DIR)/.pkg-$${base}"; \
		rm -rf "$$pkg" && mkdir -p "$$pkg"; \
		cp "$(DIST_DIR)/$${out}" "$$pkg/$${bin}"; \
		cp LICENSE THIRD_PARTY_NOTICES.md "$$pkg/"; \
		cp docs/install/github-releases.md "$$pkg/README.md"; \
		if [ "$$os" = "windows" ]; then \
			python3 -c 'import shutil,sys; shutil.make_archive(sys.argv[1], "zip", sys.argv[2])' "$(DIST_DIR)/$${base}" "$$pkg"; \
			echo "  $${base}.zip"; \
		else \
			tar -czf "$(DIST_DIR)/$${base}.tar.gz" -C "$$pkg" .; \
			echo "  $${base}.tar.gz"; \
		fi; \
		rm -rf "$$pkg"; \
		echo "  $$out"

clean:
	rm -rf bin "$(DIST_DIR)" npm/wasm/ai18n.wasm npm/wasm/wasm_exec.js npm/*.tgz
