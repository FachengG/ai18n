# Install with go install

`go install` is the **Go module proxy channel**: Go downloads the module source,
compiles the `ai18n` CLI on your machine, and installs it into your Go binary
directory. Use this channel if you already have a Go toolchain.

## Requirements

- Go 1.27 or newer (`go.mod` targets Go 1.27.0).
- Network access to your Go module proxy (or a module cache containing
  `github.com/FachengG/ai18n`).

## Install

```bash
# Install the current release
go install github.com/FachengG/ai18n/cmd/ai18n@v1.0.1

# Or install the latest version
go install github.com/FachengG/ai18n/cmd/ai18n@latest
```

Ensure `$(go env GOPATH)/bin` is on your `PATH`, then verify:

```bash
ai18n version
# ai18n v1.0.1
```

When installed with `@version`, the CLI version is read from the Go build info
embedded by the Go toolchain, so `ai18n version` reports the module version
even without `-ldflags`. For local builds, inject it explicitly:

```bash
go install -ldflags "-s -w -X main.Version=v1.0.1" ./cmd/ai18n
```

## Use as a Go library

```bash
go get github.com/FachengG/ai18n@v1.0.1
```

```go
import ai18n "github.com/FachengG/ai18n"
```

See [`../configuration.md`](../configuration.md) and
[`../technical.md`](../technical.md) for the library and configuration API.

## CI / pinning

Pin `@v1.0.1` in build scripts and CI so module cache resolution is
reproducible. Inside a `golang:1.27` build stage you can also run the CLI
without installing it globally:

```dockerfile
RUN go run github.com/FachengG/ai18n/cmd/ai18n@v1.0.1 check
```

## Upgrade and uninstall

```bash
# Upgrade
go install github.com/FachengG/ai18n/cmd/ai18n@v1.0.1

# Uninstall (or delete $(go env GOPATH)/bin/ai18n)
go clean -i github.com/FachengG/ai18n/cmd/ai18n
```

## Platform notes

`go install` builds for the host platform with the local Go toolchain. Windows
binaries can be built this way, but Windows runtime behavior (including
`watch`) is **not yet tested**; see
[`../configuration.md#watch-platform-behavior`](../configuration.md#watch-platform-behavior).

Prefer a precompiled binary? Use [GitHub Releases](github-releases.md). Want
the JavaScript/TypeScript package? See [`npm.md`](npm.md). For Homebrew, see
[`homebrew.md`](homebrew.md).

[Back to installation channels](README.md) · [Main README](../../README.md)
