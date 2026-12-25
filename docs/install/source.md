# Build from source

Use the source channel when your CPU/OS is not covered by the published
binaries, when you need custom build flags, or when you want to run the test
suite locally. A Go 1.27+ toolchain is required.

## Clone and build

```bash
git clone https://github.com/FachengG/ai18n.git
cd ai18n
make build
./bin/ai18n version
```

`make build` runs:

```bash
CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X main.Version=v1.0.1" \
  -o bin/ai18n ./cmd/ai18n
```

Install into `GOBIN`/`GOPATH/bin` directly from the checkout:

```bash
make install VERSION=v1.0.1
```

## Cross-compile for another platform

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags "-s -w -X main.Version=v1.0.1" \
  -o ai18n-linux-amd64 ./cmd/ai18n
```

`make dist VERSION=v1.0.1` builds the full release matrix into `dist/`:

- `linux/amd64`, `linux/arm64`, `linux/arm` (`GOARM=7` → `ai18n-linux-armv7`),
  `linux/386`, `darwin/amd64`, `darwin/arm64`, `windows/amd64.exe`,
  `windows/arm64.exe`, `freebsd/amd64`
- `.tar.gz` archives (`.zip` for Windows) containing the binary, `LICENSE`, and
  `README.md`, plus `checksums.txt`

Pure-Go SQLite (`modernc.org/sqlite`) means `CGO_ENABLED=0` works for all
targets.

## Build the JavaScript/TypeScript package locally

```bash
make wasm        # compile GOOS=js GOARCH=wasm ./wasm into npm/wasm/
make npm-test    # node --test npm/test/*.test.mjs
make npm-pack VERSION=1.0.1   # stage + pack into dist/npm/
```

## Requirements and notes

- Go 1.27+ (the `go.mod` version).
- Dependencies: `github.com/FachengG/handyid v1.0.3`,
  `github.com/mozillazg/go-unidecode v0.2.0`, `gopkg.in/yaml.v3 v3.0.1`, and
  `modernc.org/sqlite v1.64.0`.
- Windows builds compile, but Windows runtime behavior (including `watch`) is
  **not yet tested**; see
  [`../configuration.md#watch-platform-behavior`](../configuration.md#watch-platform-behavior).
- For the full development/test workflow (gofmt, vet, `golangci-lint`, race
  tests, examples), see [`../../CONTRIBUTING.md`](../../CONTRIBUTING.md).

[Back to installation channels](README.md) · [Main README](../../README.md)
