[English](README.md) | [Chinese](docs/readme/README.zh-CN.md) | [Japanese](docs/readme/README.ja.md) | [Korean](docs/readme/README.ko.md) | [Spanish](docs/readme/README.es.md)

<h1 align="center">ai18n</h1>

<p align="center"><strong>i18n for the AI era — Centralized · Traceable · Verifiable</strong></p>

<p align="center">
  <a href="https://github.com/FachengG/ai18n/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/FachengG/ai18n/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/FachengG/ai18n/actions/workflows/release.yml"><img alt="Release" src="https://github.com/FachengG/ai18n/actions/workflows/release.yml/badge.svg"></a>
  <a href="https://pkg.go.dev/github.com/FachengG/ai18n"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/FachengG/ai18n.svg"></a>
  <a href="https://github.com/FachengG/ai18n/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/FachengG/ai18n"></a>
  <a href="https://www.npmjs.com/package/@good4everyone/ai18n"><img alt="npm" src="https://img.shields.io/npm/v/@good4everyone/ai18n?label=npm&color=cb3837"></a>
  <a href="https://github.com/FachengG/ai18n/blob/main/go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/FachengG/ai18n"></a>
  <a href="https://go.dev/dl/"><img alt="Go 1.27+" src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white"></a>
  <a href="https://golangci-lint.run/"><img alt="linted with golangci-lint" src="https://img.shields.io/badge/linted%20with%20golangci--lint-2ba6cb.svg"></a>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
</p>

> **Human-reviewable by design.** AI generates. Humans review. ai18n keeps everything connected.

`ai18n` keeps every user-facing message and error string in one auditable catalog linked to translations, code, and validation. It is language-neutral: choose any primary locale at init and treat every other locale equally.

## Why ai18n?

- **Scattered copy nobody can audit.** Hardcoded strings in Go handlers, React/Vue/Angular components, and scripts look like ordinary code and slip through review.
- **Fixed here, forgot there.** Update one place, miss a duplicate or another locale, and users see stale or contradictory text.
- **Partial AI edits cause compliance problems and real losses.** An agent updates only English while other locales keep old or wrong instructions — the damage lands on programmers, not the AI.
- **Opaque keys are unreviewable.** error.msg.42 tells a reviewer nothing.
- **Without a gate, drift ships.** Missing tags, broken placeholders, and stale generated files are discovered in production.

## Key features

- **Centralized** — one manifest + per-locale JSON files; neither frontend nor backend keeps a private copy.
- **Traceable** — stable deterministic tags (DrFj), readable variables (EN_DrFj_hello_world), and exact file:line + byte-offset locations.
- **Verifiable** — fail-closed ain check; ain scan finds remaining hardcoded copy.
- **Human-reviewable by design** — source, translations, generated interfaces, and usage lines visible together in one review.
- **Any language, equally** — any BCP-47 locale, no default target language; readable Unicode/pinyin identifiers with locale_codes overrides.
- **14 language targets + 9 runtime/resource targets** — Go, Python, JavaScript, TypeScript, React, Vue, Angular, Rust, PHP, Java, C#, Ruby, Kotlin, Swift — plus `apple_strings`, `go_runtime`, `vue_runtime`, `namespace_manifest`, `key_map`, `locale_json`/`locale_json_keyed`, `markdown`/`template` outputs, CSV/TSV tables, and agent templates.
- **Fits real workflows** — YAML/JSON config, incremental SQLite location index, portable metadata-polling watch, gitignore-like ignores, single static CLI.

Design and technical details: [`docs/design.md`](docs/design.md) ([English](docs/design.md) · [简体中文](docs/design.zh-CN.md) · [日本語](docs/design.ja.md) · [한국어](docs/design.ko.md) · [Español](docs/design.es.md)) · [`docs/technical.md`](docs/technical.md).

## Installation

Each channel has a full page under [`docs/install/`](docs/install/README.md) and a channel README where applicable:

- **GitHub Releases (recommended for macOS & Linux)** — [guide](docs/install/github-releases.md): precompiled static binaries and archives; on macOS download directly with curl using ain-darwin-arm64 (Apple Silicon) or ain-darwin-amd64 (Intel).
- **go install** — [guide](docs/install/go-install.md): `go install github.com/FachengG/ai18n/cmd/ain@latest` (Go 1.27+).
- **npm (JavaScript/TypeScript package)** — [guide](docs/install/npm.md) · [`npm/README.md`](npm/README.md): `npm install -g @good4everyone/ai18n@latest` (Node.js CLI launcher + WebAssembly API; the installed command is ain — shorter/easier to type than ai18n (no digits), with no other semantic changes).
- **Source** — [guide](docs/install/source.md): Go 1.27+, `make build`.

Linux and macOS are verified; Windows binaries are published but Windows runtime behavior (including watch) is not yet tested.

## Quick start

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
ain init --source-locale en-US
ain add "Hello World" --key common.hello_world --translation zh-CN="你好世界"
ain check
ain update      # refresh locations, SQLite index, generated files
ain locations   # exact file:line + byte offsets
ain generate    # regenerate configured interfaces
ain scan        # optional: find hardcoded copy to migrate
ain export translations.csv   # optional table round-trip
```

See these guides: [`docs/TUTORIAL.md`](docs/TUTORIAL.md) · [`docs/cli.md`](docs/cli.md) · [`docs/configuration.md`](docs/configuration.md) · [`docs/codegen.md`](docs/codegen.md)

- **Built for scale and legacy migration** — hierarchical dotted semantic keys (strictly enforced by `ain add` for new explicit keys and tag-targeted renames; `--allow-legacy-key`/`strict_keys: false` is for legacy migration; omitted `--key` auto-derives `default.<source_slug>`; legacy keys stay readable and `ain doctor`/`check --json` report `nonconforming_key_count`/`nonconforming_keys`), plus optional context/namespace/scope metadata, atomic batch add (file, inline JSON, or `-` stdin), legacy JSON migrate, doctor diagnostics, and whitespace-exact sources.

- **Production-ready generated runtimes** — go_runtime with embedded catalog and scope-filtered views, self-contained Swift runtime for macOS/AppKit apps (Swift code literals plus a built-in `apple_strings` target for `Localizable.strings`/`InfoPlist.strings`), reactive Vue runtime + I18nT, namespace_manifest, frontend usage scanning, configurable placeholder order, and provenance headers.

## Supported stacks and real-world validation

We only mark a stack as real-world validated after actually running ai18n against it and recording the result. Scratch-copy validation leaves the original project untouched; adoption entries below use ai18n on the project's real catalog and generated outputs.

| Architecture / stack | Supported codegen | Example / CI | Real-world validation |
| --- | --- | --- | --- |
| **Vue 3 + Go** | `vue`, `go` | [`examples/vue/`](examples/vue/README.md) (CI) | **In production use by two Vue 3 + Go projects**: full catalog migration completed efficiently, with Vue + Go runtime/codegen and `ain check`/`scan`/`update` gates running on real catalogs. |
| **React + Python** (Flask / FastAPI / Django adapters) | `react`, `python` | [`examples/react/`](examples/react/README.md) (CI) | Not yet validated on an external project. |
| **Angular + JavaScript/Node.js** | `angular`, `javascript`, `typescript` | [`examples/angular/`](examples/angular/README.md) (CI) | Not yet validated on an external project. |
| **Other supported combinations** (Go backend + React/Vue/Angular; Python/JS/TS/Rust/PHP/Java/C#/Ruby/Kotlin/Swift codegen + any supported frontend) | All 23 targets | Unit/codegen tests | Not yet validated on real projects except a scratch-copy Swift 6 macOS/AppKit validation from a real project: generated `I18n.swift` compiled and locale switching, interpolation, `ain scan`, and `frontend_source_dirs` worked; reports welcome. |

Legacy catalog migration is well suited to AI-agent-assisted workflows: ai18n's deterministic catalog, validation, and fail-closed checks make agent-driven migration fast and reliable. Vue 3 + Go has been migrated end to end with good efficiency (two real projects); other stack combinations still need more real-world data points before being marked validated.

The maintainer uses ai18n across different architectures and expands this table as real projects are tested.

Tested a stack? Ask your AI agent for a structured integration report (architecture, scale, commands, results, gaps, redacted artifacts) and open an [Integration report issue](https://github.com/FachengG/ai18n/issues/new?template=integration-report.md).

Never include proprietary copy, customer data, or secrets; a stack is added to the validated column only after findings are reproduced. See the [issue template](.github/ISSUE_TEMPLATE/integration-report.md) and [`docs/frameworks.md`](docs/frameworks.md).

## Documentation

Start at [`docs/README.md`](docs/README.md). Detailed guides:

- **Installation by channel** — [`docs/install/README.md`](docs/install/README.md): [GitHub Releases](docs/install/github-releases.md) · [go install](docs/install/go-install.md) · [npm](docs/install/npm.md) · [source](docs/install/source.md)
- **Design & technical** — [`docs/design.md`](docs/design.md) (with translations) · [`docs/technical.md`](docs/technical.md) · [`docs/configuration.md`](docs/configuration.md) · [`docs/cli.md`](docs/cli.md) · [`docs/codegen.md`](docs/codegen.md)
- **Integration** — [`docs/integration.md`](docs/integration.md) · [`docs/frameworks.md`](docs/frameworks.md) · [`docs/faq.md`](docs/faq.md) · [`docs/TUTORIAL.md`](docs/TUTORIAL.md)
- **Workflows** — [`docs/translation-tables.md`](docs/translation-tables.md) · [`docs/agents/README.md`](docs/agents/README.md) · [`examples/README.md`](examples/README.md)
- **Channel READMEs** — [`npm/README.md`](npm/README.md)
- **Project** — [`docs/CONTRIBUTING.md`](docs/CONTRIBUTING.md) · [`docs/SECURITY.md`](docs/SECURITY.md) · [`docs/CHANGELOG.md`](docs/CHANGELOG.md)

## Development

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
gofmt -l . && go vet ./... && go test -race ./...
make example-check    # validate examples + run Go/Python/Node tests
make example-matrix   # full example matrix: scan --strict, README links, backend tests
make example-matrix-full  # matrix + npm/pip deps + frontend builds
make npm-test         # build WASM and test the npm package (Node 18+)
```

## Contact

Created and maintained by Facheng Guo.

- LinkedIn: [linkedin.com/in/fachengguo](https://www.linkedin.com/in/fachengguo/)
- Issues and feature requests: [GitHub Issues](https://github.com/FachengG/ai18n/issues)

## License

Released under the MIT License.
