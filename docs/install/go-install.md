# Install with go install

`go install` is the **Go module proxy channel**: Go downloads the module source,
compiles the `ain` CLI on your machine, and installs it into your Go binary
directory. Use this channel if you already have a Go toolchain.

## Requirements

- Go 1.27 or newer (`go.mod` targets Go 1.27.0).
- Network access to your Go module proxy (or a module cache containing
  `github.com/FachengG/ai18n`).

## Install

```bash
# Install the latest version
go install github.com/FachengG/ai18n/cmd/ain@latest
```

Ensure `$(go env GOPATH)/bin` is on your `PATH`, then verify:

```bash
ain version
# ai18n v<version>
```

When installed with `@latest`, the CLI version is read from the Go build info
embedded by the Go toolchain, so `ain version` reports the module version
even without `-ldflags`. For local builds, inject it explicitly:

```bash
go install -ldflags "-s -w -X main.Version=$(git describe --tags --always)" ./cmd/ain
```

## Quick CLI usage

```bash
ain init --source-locale en-US
ain add "Hello World" --key common.hello_world --translation zh-CN="你好世界"
ain update
ain check
ain export translations.csv
```

Every subcommand except `completion` supports `--json`; run `ain help --json`
for machine-readable command metadata.

## Use as a Go library

```bash
go get github.com/FachengG/ai18n@latest
```

```go
import ai18n "github.com/FachengG/ai18n"
```

See [`../configuration.md`](../configuration.md) and
[`../technical.md`](../technical.md) for the library and configuration API.

## Upgrading from the old `ai18n` command

The primary CLI command is `ain` (source `cmd/ain`, release assets
`ain-<os>-<arch>`); `ain` is used simply because it is shorter and easier to
type than `ai18n` (no digits), with no other project/API/config changes. The
CLI self-identifies as `ai18n` in help, usage, version (`ai18n <version>`),
error, and JSON metadata output; only the executable name is `ain`. Existing
scripts for the old command name can replace `ai18n ...` with `ain ...`. For a
temporary Go-install transition window, the old package path
`github.com/FachengG/ai18n/cmd/ai18n@latest` still builds a deprecated
`ai18n` compatibility wrapper that shares the same CLI and produces identical
`ai18n`-branded help/version/error output; only the executable filename is
legacy. `make install-legacy` installs it from a checkout. The wrapper is not
part of release archives (those contain only `ain`), and the npm package keeps
an `ai18n` bin alias. Update CI/scripts to `ain` rather than relying on the
wrapper.

## CI

Always install `@latest` in build scripts and CI. Inside a `golang:1.27` build
stage you can also run the CLI without installing it globally:

```dockerfile
RUN go run github.com/FachengG/ai18n/cmd/ain@latest check
```

## Upgrade and uninstall

```bash
# Upgrade
go install github.com/FachengG/ai18n/cmd/ain@latest

# Uninstall (or delete $(go env GOPATH)/bin/ain)
go clean -i github.com/FachengG/ai18n/cmd/ain
```

After upgrading, run `ain update` in each project to refresh generated outputs
and the location index.

## Platform notes

`go install` builds for the host platform with the local Go toolchain. Windows
binaries can be built this way, but Windows runtime behavior (including
`watch`) is **not yet tested**; see
[`../configuration.md#watch-platform-behavior`](../configuration.md#watch-platform-behavior).

Prefer a precompiled binary? Use [GitHub Releases](github-releases.md). Want
the JavaScript/TypeScript package? See [`npm.md`](npm.md).

[Back to installation channels](README.md) · [Main README](../../README.md)
