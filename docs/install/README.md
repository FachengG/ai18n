# Installation channels

`ai18n` is distributed through several channels with different installation
steps and runtime requirements. Pick the channel that matches your environment;
every channel has a dedicated page and, where applicable, a channel README.

| Channel | What is installed | Requirements | Channel README | Installation guide |
| --- | --- | --- | --- | --- |
| [GitHub Releases](github-releases.md) | Precompiled static `ai18n` binary (raw asset or archive) | None at runtime; no Go required | — | [`github-releases.md`](github-releases.md) |
| [go install](go-install.md) | `ai18n` built from the Go module proxy | Go 1.27+ | — | [`go-install.md`](go-install.md) |
| [npm](npm.md) | JavaScript/TypeScript package: a Node.js CLI launcher that downloads the precompiled Go binary, plus a WebAssembly JS/TS API | Node.js 18+ (for the CLI on an unsupported platform, set `AI18N_BINARY` or build from source) | [`npm/README.md`](../../npm/README.md) | [`npm.md`](npm.md) |
| [Homebrew](homebrew.md) | `ai18n` formula built from tagged source | Homebrew (macOS/Linux); Go 1.27+ is installed as a build dependency | [`Formula/README.md`](../../Formula/README.md) | [`homebrew.md`](homebrew.md) |
| [Source build](source.md) | `ai18n` compiled locally | Go 1.27+ | — | [`source.md`](source.md) |

## Which channel should I use?

- **Just want the binary?** Use [GitHub Releases](github-releases.md) and
  download `ai18n-<os>-<arch>` (or the archive).
- **Go developer / CI pipelines?** Use
  [`go install github.com/FachengG/ai18n/cmd/ai18n@v1.0.1`](go-install.md) or
  pin the module version in your build.
- **JavaScript/TypeScript project or npm-based tooling?** Use the
  [npm package](npm.md): `npm install -g @good4everyone/ai18n` installs the
  Node.js launcher (and command `ai18n`); the same package also exposes the
  WebAssembly API. The npm package is **not** the Go module itself — its
  installation and API differ from `go install`/GitHub Releases.
- **macOS/Linux with Homebrew?** Use the [Homebrew tap](homebrew.md):
  `brew tap FachengG/ai18n https://github.com/FachengG/ai18n`,
  `brew trust --tap FachengG/ai18n` (Homebrew 7+), `brew install ai18n`.
- **Uncovered CPU/OS or custom build flags?** Use the
  [source build guide](source.md).

Platform note: Linux and macOS are verified. Windows binaries/launchers are
built and published, but Windows runtime behavior (including `watch`) is not
yet tested; see the individual channel guides and
[`../configuration.md#watch-platform-behavior`](../configuration.md#watch-platform-behavior).
