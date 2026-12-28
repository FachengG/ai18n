# Installation channels

`ai18n` is distributed through several channels with different installation
steps and runtime requirements. Pick the channel that matches your environment;
every channel has a dedicated page and, where applicable, a channel README.

| Channel | What is installed | Requirements | Channel README | Installation guide |
| --- | --- | --- | --- | --- |
| [GitHub Releases](github-releases.md) | Precompiled static `ain` binary (raw asset or archive) | None at runtime; no Go required | [`github-releases.md`](github-releases.md) (bundled as archive `README.md`) | [`github-releases.md`](github-releases.md) |
| [go install](go-install.md) | `ain` CLI built from the Go module proxy | Go 1.27+ | [`go-install.md`](go-install.md) | [`go-install.md`](go-install.md) |
| [npm](npm.md) | JavaScript/TypeScript package: a Node.js CLI launcher that downloads the precompiled Go binary, plus a WebAssembly JS/TS API | Node.js 18+ (for the CLI on an unsupported platform, set `AI18N_BINARY` or build from source) | [`npm/README.md`](../../npm/README.md) | [`npm.md`](npm.md) |
| [Source build](source.md) | `ain` CLI compiled locally | Go 1.27+ | [`source.md`](source.md) | [`source.md`](source.md) |

> **Migrating from `ai18n`:** the CLI command is now `ain`, chosen only
> because it is shorter and easier to type than `ai18n` (no digits); nothing
> else about the project, API, or config filenames changed. Use the Go package
> `github.com/FachengG/ai18n/cmd/ain@latest` (assets `ain-<os>-<arch>`). The
> npm package also provides a legacy `ai18n` bin alias, and Go users can
> temporarily install the deprecated `cmd/ai18n` wrapper (both aliases share
> the `ain` CLI and print `ai18n`-branded help/version/errors; only the invoked
> command name is legacy); updating script invocations to `ain` is recommended. See
> [`go-install.md`](go-install.md#upgrading-from-the-old-ai18n-command).

## Which channel should I use?

- **Just want the binary, especially on macOS?** Use
  [GitHub Releases](github-releases.md) with `curl` directly — no package
  manager is required. On macOS use `ain-darwin-arm64` for Apple Silicon or
  `ain-darwin-amd64` for Intel.
- **Go developer / CI pipelines?** Use
  [`go install github.com/FachengG/ai18n/cmd/ain@latest`](go-install.md).
- **JavaScript/TypeScript project or npm-based tooling?** Use the
  [npm package](npm.md): `npm install -g @good4everyone/ai18n@latest` installs the
  Node.js launcher (and command `ain`); the same package also exposes the
  WebAssembly API. The npm package is **not** the Go module itself — its
  installation and API differ from `go install`/GitHub Releases.
- **Uncovered CPU/OS or custom build flags?** Use the
  [source build guide](source.md).

Platform note: Linux and macOS are verified. Windows binaries/launchers are
built and published, but Windows runtime behavior (including `watch`) is not
yet tested; see the individual channel guides and
[`../configuration.md#watch-platform-behavior`](../configuration.md#watch-platform-behavior).
