# Build from source

Use the source channel when your CPU/OS is not covered by the published
binaries, when you need custom build flags, or when you want to run the test
suite locally. A Go 1.27+ toolchain is required.

## Clone and build

```bash
git clone https://github.com/FachengG/ai18n.git
cd ai18n
make build
./bin/ain version
```

`make build` runs:

```bash
CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X main.Version=$(git describe --tags --always)" \
  -o bin/ain ./cmd/ain
```

Install into `GOBIN`/`GOPATH/bin` directly from the checkout:

```bash
make install
```

`make install` installs only the primary `ain` binary. To install the
deprecated `ai18n` transition wrapper from the checkout, run
`make install-legacy` (see
[`go-install.md`](go-install.md#upgrading-from-the-old-ai18n-command)).

To upgrade a source checkout, pull the newer revision, rebuild/install with
`make build` or `make install`, and run `ain update` in each project to refresh
generated outputs and the location index.

## Quick CLI usage

```bash
./bin/ain init --source-locale en-US
./bin/ain add "Hello World" --key common.hello_world --translation zh-CN="你好世界"
./bin/ain update
./bin/ain check
```

Every subcommand except `completion` supports `--json`; run `./bin/ain help --json`
for command metadata.

## Cross-compile for another platform

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags "-s -w -X main.Version=$(git describe --tags --always)" \
  -o ain-linux-amd64 ./cmd/ain
```

`make dist` builds the full release matrix (21 `GOOS`/`GOARCH` targets) into
`dist/`:

- `linux/amd64`, `linux/arm64`, `linux/arm` (`GOARM=7`),
  `linux/386`, `linux/loong64`, `linux/ppc64le`, `linux/riscv64`,
  `linux/s390x`
- `darwin/amd64`, `darwin/arm64`
- `windows/amd64`, `windows/arm64`, `windows/386`
- `freebsd/amd64`, `freebsd/arm64`, `freebsd/arm` (`GOARM=7`),
  `freebsd/386`
- `illumos/amd64`, `netbsd/amd64`, `openbsd/amd64`, `openbsd/arm64`

Raw binaries are named `ain-<goos>-<goarch>` (Windows raw binaries add `.exe`,
for example `ain-windows-amd64.exe`), except `linux/arm` which keeps the
historical name `ain-linux-armv7`; `freebsd/arm` is named `ain-freebsd-arm`.
Archives use the same base name with `.tar.gz` (`.zip` for Windows) and
contain the binary plus `LICENSE`, `THIRD_PARTY_NOTICES.md`, and `README.md`
(the GitHub Releases channel guide from `docs/install/github-releases.md`);
`checksums.txt` covers every raw binary and archive.

Pure-Go SQLite (`modernc.org/sqlite`) means `CGO_ENABLED=0` works for all 21
release targets. Targets rejected by `modernc.org/sqlite` (including `aix`,
`dragonfly`, `mips*`, `ppc64`, `plan9`, `solaris`, `netbsd/386`,
`netbsd/arm`, `netbsd/arm64`, `openbsd/386`, `openbsd/arm`, `openbsd/ppc64`,
and `openbsd/riscv64`) are not in the release matrix.

## Build the JavaScript/TypeScript package locally

```bash
make wasm        # compile GOOS=js GOARCH=wasm ./cmd/ai18n-wasm into npm/wasm/
make npm-test    # node --test npm/test/*.test.mjs
make npm-pack   # stage + pack into dist/npm/
```

## Requirements and notes

- Go 1.27+ (the `go.mod` version).
- Dependencies: `github.com/FachengG/handyid v1.0.9`,
  `github.com/mozillazg/go-unidecode v0.2.0`, `golang.org/x/sys v0.51.0`
  (required only by the vendored esbuild parser files), `gopkg.in/yaml.v3 v3.0.1`, and
  `modernc.org/sqlite v1.64.0`. The official esbuild v0.28.2 parser (MIT) is
  vendored under `internal/thirdparty/esbuild` (not a `go.mod` dependency;
  regeneration/verification script: `scripts/update_esbuild_parser.sh`, which
  requires `perl`).
- Windows builds compile, but Windows runtime behavior (including `watch`) is
  **not yet tested**; see
  [`../configuration.md#watch-platform-behavior`](../configuration.md#watch-platform-behavior).
- For the full development/test workflow (gofmt, vet, `golangci-lint`, race
  tests, examples), see [`CONTRIBUTING.md`](../CONTRIBUTING.md).

[Back to installation channels](README.md) · [Main README](../../README.md)
