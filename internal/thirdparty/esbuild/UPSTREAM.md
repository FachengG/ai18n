# Vendored esbuild parser

This directory contains a vendored subset of the official
[esbuild](https://github.com/evanw/esbuild) Go source tree, restricted to the
JavaScript/TypeScript/JSX/TSX parser package closure.

It is vendored so the project can ship a pure-Go, CGO-free single binary
(including `GOOS=js GOARCH=wasm`) without adding esbuild to `go.mod`.

## Provenance

- Upstream repository: https://github.com/evanw/esbuild
- Upstream version: `v0.28.2`
- Upstream tag commit: `609683d892977362a0f99026cb74b96263d728a9`
- Go module path: `github.com/evanw/esbuild`
- Module Sum (`go mod download -json`): `h1:A2uETn4jrQTcXaT/shwTDTYBxDjl7fV7nXmUrJxfA2w=`
- GoMod Sum (`go mod download -json`): `h1:D2vIQZqV/vIf/VRHtViaUtViZmG7o+kKmlBfVQuRi48=`
- License: MIT (see `LICENSE.md`, copied verbatim from upstream)

## Vendored packages

Located under `internal/thirdparty/esbuild/`:

- `ast`
- `compat`
- `config`
- `css_ast`
- `css_lexer`
- `fs`
- `helpers`
- `js_ast`
- `js_lexer`
- `js_parser`
- `logger`
- `renamer`
- `runtime`
- `sourcemap`

All non-test `.go` files from these packages are copied. The only source
transformation applied is rewriting upstream imports of the form
`github.com/evanw/esbuild/internal/<pkg>` to
`github.com/FachengG/ai18n/internal/thirdparty/esbuild/<pkg>`, followed by
`gofmt -w`. Upstream code is otherwise unmodified.

## Excluded

- All test files (`*_test.go`).
- Packages outside the parser closure: `bundler`, `bundler_tests`,
  `cache`, `cli_helpers`, `css_parser`, `css_printer`, `graph`,
  `js_printer`, `linker`, `resolver`, `test`, `xxhash`, `api_helpers`,
  `pkg/*`, `cmd/*`, and the rest of the upstream repository (docs, npm,
  scripts, etc.).
- The `test` package is not needed: no non-test file in the closure imports
  it.

## External dependencies

The vendored packages import `golang.org/x/sys/unix` in a few
platform-specific files (`fs/modkey_unix.go` on darwin/freebsd/linux, and
`logger/logger_darwin.go` / `logger/logger_linux.go`). That module is a
direct dependency in this repository's `go.mod`/`go.sum` (it was already
present indirectly via `github.com/mattn/go-isatty` and was promoted by
`go mod tidy` because vendored code imports it); it is not vendored here.
On other platforms (windows, js/wasm, etc.) those files are excluded by build
tags and the stdlib is used instead.

## Regeneration

Regenerate from the official module source:

```sh
scripts/update_esbuild_parser.sh            # default version v0.28.2
scripts/update_esbuild_parser.sh v0.28.2   # explicit version
```

Verify the working tree matches a fresh regeneration without modifying it:

```sh
scripts/update_esbuild_parser.sh --verify
```

The script fetches `github.com/evanw/esbuild@<version>` with
`go mod download -json` inside a temporary module directory, so it never
modifies this repository's `go.mod` or `go.sum`.
