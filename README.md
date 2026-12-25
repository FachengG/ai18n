<p align="center">
  <a href="README.md"><img alt="English" src="https://img.shields.io/badge/English-1f6feb?style=for-the-badge"></a>
  <a href="README.zh-CN.md"><img alt="简体中文" src="https://img.shields.io/badge/%E7%AE%80%E4%BD%93%E4%B8%AD%E6%96%87-d73a4a?style=for-the-badge"></a>
  <a href="README.ja.md"><img alt="日本語" src="https://img.shields.io/badge/%E6%97%A5%E6%9C%AC%E8%AA%9E-bc4c00?style=for-the-badge"></a>
  <a href="README.ko.md"><img alt="한국어" src="https://img.shields.io/badge/%ED%95%9C%EA%B5%AD%EC%96%B4-0e8a16?style=for-the-badge"></a>
  <a href="README.es.md"><img alt="Español" src="https://img.shields.io/badge/Espa%C3%B1ol-6f42c1?style=for-the-badge"></a>
</p>

<h1 align="center">ai18n</h1>

<p align="center"><strong>i18n for the AI era — Centralized · Traceable · Verifiable</strong></p>

<p align="center">
  <a href="https://github.com/FachengG/ai18n/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/FachengG/ai18n/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/FachengG/ai18n/actions/workflows/release.yml"><img alt="Release" src="https://github.com/FachengG/ai18n/actions/workflows/release.yml/badge.svg"></a>
  <a href="https://pkg.go.dev/github.com/FachengG/ai18n"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/FachengG/ai18n.svg"></a>
  <a href="https://github.com/FachengG/ai18n/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/FachengG/ai18n"></a>
  <a href="https://www.npmjs.com/package/ai18n"><img alt="npm" src="https://img.shields.io/npm/v/ai18n?label=npm&color=cb3837"></a>
  <a href="https://github.com/FachengG/ai18n/blob/main/go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/FachengG/ai18n"></a>
  <a href="https://go.dev/dl/"><img alt="Go 1.27+" src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white"></a>
  <a href="https://golangci-lint.run/"><img alt="linted with golangci-lint" src="https://img.shields.io/badge/linted%20with-golangci--lint-2ba6cb.svg"></a>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
</p>

> **Human-reviewable by design.**
> AI agents can generate and update messages quickly, but humans still need to
> understand, review, and approve what ships. `ai18n` keeps the canonical source
> text, translations, stable identifiers, code references, and generated
> interfaces connected through one auditable manifest. Reviewers can trace a
> message across locales and code without hunting through scattered files.
> Changes remain identifiable, references remain stable, and automated
> validation catches inconsistencies before they reach production.
>
> **AI generates. Humans review. ai18n keeps everything connected.**

`ai18n` is a standalone Go CLI and library that keeps every user-facing message
in one auditable catalog and links it to translations, code, and validation —
built for projects where AI coding agents write code and people still read,
review, and translate the text that ships. It is language-neutral: choose a
**primary locale** with `ai18n init --source-locale <locale>` (any BCP-47 style
tag works: `en-US`, `zh-CN`, `ja-JP`, `fr-FR`, `ko-KR`, `ar`, ...) and every
additional language is treated the same way.

```text
config -> manifest.json -> locales/<locale>.json -> generated Go/React/Vue/... + CSV/TSV tables -> ai18n check
                              |
                              +-> SQLite variable-location index (ai18n locations)
```

## Pain points

When AI coding agents write code fast, hardcoded UI text and error strings
scatter across the codebase:

- **Scattered copy nobody can audit.** Strings live in Go handlers, React components, Vue admin pages, and scripts. Hardcoded literals slip through review because they look like ordinary code.
- **Fixed here, forgot there.** Updating one place misses a duplicate in another file, frontend, or locale, and the product shows two versions of a sentence.
- **Locales drift.** Each frontend and backend keeps its own wording; translations fall behind the primary text until users see broken or outdated sentences.
- **Generated files and translations go stale silently.** A placeholder is added on one side, a locale misses a tag, or a generated interface no longer matches the catalog — and without a fail-closed check, the defect ships.
- **Opaque keys and raw literals make AI edits unreviewable.** `error.msg.42` tells a reviewer nothing, and raw string edits are easy to miss and hard to verify across languages.
- **Hardcoded strings bypass i18n entirely.** Without a scanner, an AI agent can still write `<button>Submit</button>` or `errors.New("Payment failed")` directly in code.
- **Partial AI edits create compliance and real-world risk.** An AI agent may update only the English copy while other locales keep old wording. Customers then see inconsistent, confusing, or outright wrong instructions — a compliance problem and real loss that lands on the programmers, not the AI.

## Requirements

- **One centrally managed catalog** for every message and error string across a Go backend, React/Vue (and JS/TS) frontends, and other common stacks.
- **Readable identifiers** such as `M_EN_repay_shareholder_loan__DrFj`, not opaque numeric keys.
- **Every language treated equally.** The primary language is chosen at init; additional languages are symmetric. Nothing is hardcoded and there is no default target language.
- **Machine-checkable consistency.** Missing translations, unknown tags, stale files, format-verb and `{placeholder}` drift, and raw literal calls fail validation, not warn.
- **Traceable reviews.** Every message maps to its variable, source, translations, and exact `file:line` references so humans and agents can jump between code and copy.
- **Exportable translation tables** that humans or other AI agents can edit and re-import, with atomic validation on the way back.
- **A distributable single binary** available through GitHub Releases, `go install`, npm (CLI + JS/TS/WASM API), and Homebrew, with a config-first workflow and no runtime services.

## Why ai18n

### Centralized · Traceable · Verifiable

- **Centralized — 所有文案集中管理.** The manifest is the single source of truth. Each message is recorded once with a stable tag, canonical primary-language source, and reference locations; locale files, generated interfaces, and validation derive from it, and neither frontend nor backend keeps a private copy.
- **Traceable — 文案、翻译和代码相互关联.** Stable tags decouple code from text, readable variables self-document call sites (`i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj)`), and the SQLite location index (`ai18n locations`) plus manifest references point from every message to its locale files and exact code lines. Human reviewers can follow a string from Go backend error to React/Vue UI and back without grepping scattered files.
- **Verifiable — 通过自动化检查确保一致性.** `ai18n check` is fail-closed: missing/unknown tags, empty translations, `%` verb and `{name}` placeholder count/order mismatches, stale generated files, seed drift, unresolved references, and raw `i18n.M("literal")` calls fail the build. `ai18n scan` adds a best-effort detector for hardcoded frontend/backend copy before it bypasses the catalog.

### Additional design choices

- **Human-reviewable review surface.** Frontend copy and backend errors live in the same catalog and locale directory, linked by tags and generated references; reviewers can open one pull request and see source, translations, generated interfaces, and all usage lines together. The `README.md`, `docs/`, and agent templates keep the workflow explicit.
- **Deterministic, seeded tags need no database.** Tags are short, handwriting-friendly, collision-free by construction, and reversible to their slot, with no runtime randomness or retry loop. The seed is stored in the manifest; changing or losing it resets all tags, so it is chosen once at init.
- **Generated source + tables fit human and AI-agent workflows.** `generate` emits native source; `export` emits a CSV/TSV table; `import` applies edits atomically; `check` verifies everything. Agents edit what they are good at editing while the tool owns generation and validation.
- **Config-first and single-binary.** One `ai18n init` records paths and the source locale (preserving existing targets) in JSON or YAML; later commands auto-discover it. The CLI is a static binary, so adoption in any repository or CI pipeline needs no runtime.

Technical highlights: deterministic tags via `github.com/FachengG/handyid v1.0.3` (shuffled 20-character alphabet, four-round Feistel permutation, widths 4–12, 4,311,578,947,360,000 slots), Unicode-preserving identifiers with an automatic Unidecode romanization fallback, strict YAML/JSON config parsing, SQLite location index, and Go AST scanning. Details: [`docs/technical.md`](docs/technical.md) · [runtime FAQ](docs/faq.md).

## Features

- **Config-first YAML or JSON** — `ai18n init --source-locale <locale>` writes `.ai18n.json` by default, or YAML with `--config ai18n.yaml`. Later commands auto-discover `.ai18n.yaml`, `.ai18n.yml`, `ai18n.yaml`, `ai18n.yml`, `.ai18n.json`, or `ai18n.json` (first match wins), or use `--config`; both formats reject unknown fields.
- **Language-neutral** — any BCP-47 style locale works (`zh-CN`, `ja-JP`, `ko-KR`, `fr-FR`, `it-IT`, `de-DE`, `es-ES`, `pt-BR`, `ar`, ...); there is no default target language. The P.S. table lists common formal locales, and `manifest.json` `locale_codes` lets you add/override your own identifier tokens.
- **Stable variable-length tags** — `m_` + a 4–12 character code allocated by slot. Built-in default seed `"ai18n"`; custom seeds only at init with `--seed <seed>` or `--random-seed` (`ai18n-<16 hex>`, for example `ai18n-3f9a1c2b7d4e5f60`) for deliberate separate namespaces; changing or losing a seed resets every tag. A 4-character segment holds 160,000 tags, then codes grow to 5 through 12 characters.
- **Readable, locale-aware variables** — `<M|m>_<PRIMARY>_<meaningful_words>__<tag suffix>`, for example `M_EN_repay_shareholder_loan__DrFj` (Go), `m_EN_repay_shareholder_loan__DrFj` (React/Vue/Python/JS/TS), as `M_EN_REPAY_SHAREHOLDER_LOAN__DrFj` for uppercase-constant targets, and `M_CN_美好的一天__eH3P` for Chinese sources. If a target compiler cannot accept the original characters, identifiers degrade automatically to Unidecode pinyin/romanized ASCII words.
- **Multi-locale JSON files** — one `<locale>.json` per locale mapping tag to text; the primary locale file maps tags to canonical source strings.
- **Frontends and backends** — React (`I18nProvider`/`useI18n`), Vue (`createI18n`/`provideI18n`/`useI18n`), Angular (`@Injectable` `I18nService` with `configure`/`t`), Go (`MessageKey` or constants), Python, JavaScript/TypeScript, Rust, PHP, Java, C#, Ruby, and Kotlin.
- **Human-reviewable artifacts** — `generate` emits source files, `export` emits CSV/TSV tables, `import` applies edits atomically, and `check` verifies all. `docs/faq.md` covers language switching, interpolation, plurals, dates/numbers, SSR/hydration, missing translations, and Go↔React backend errors.
- **Hardcoded-copy scanner** — `ai18n scan` reports **errors** for raw `i18n.M("literal")` calls and **warnings** for suspected hardcoded UI/error text (JSX text/attributes, dialogs, toasts, Go errors/http/gin messages, Python messages), with `ai18n-ignore`, `ai18n-ignore-file`, and `scan_ignore` rules and `--strict` for CI. Designed for the agent loop: scan → add with `ai18n add` → verify with `ai18n check`.
- **Ignore rules (gitignore-like)** — config `ignore` (project-relative paths, prefixes, or globs) and per-directory `.ai18nignore` or `ai18nIgnore` files (one pattern per line, `#` comments) exclude generated, vendor, and similar directories from Go source scanning, manifest locations, the SQLite location index, `watch`, and `scan`. Patterns are relative to their directory; nested files layer root→deeper with later matches winning, and `!` re-includes (subject to the gitignore limitation that files under an ignored parent directory cannot be re-included). Supported syntax: `*`, `**`, `?`, `[...]`, leading `/` anchor, trailing `/` directory, and trailing `/**` subtree; patterns without `/` match any segment. Ignore files themselves are never scanned. `scan_ignore` remains scanner-only and built-in skip dirs are unchanged.
- **SQLite variable-location index + watch** — `ai18n update` maintains `backend/i18n/locations.sqlite` (`locations_db` configurable), storing each message reference's file, 1-based human-friendly `line`, and 0-based `start_byte`..`end_byte` offsets of the exact `i18n.VarName` selector expression for direct AI/editor edits. Updates are incremental: `indexed_files` stores each Go file's SHA-256, size, and `mtime_ns`; an unchanged size+mtime reuses stored rows without reading content, a metadata-only change with the same SHA-256 keeps the rows and updates the stored metadata, a content change or new file is re-parsed and replaces its rows, and deleted files are removed (`ai18n check` remains a full independent scan). `ai18n locations [--tag|--variable|--source|--file] [--json]` prints `file:line<TAB>start-end<TAB>tag<TAB>variable<TAB>source` (JSON includes `start_byte`/`end_byte`), and `ai18n watch [--interval <duration>] [--once]` runs an initial update, then polls only file metadata (path, size, nanosecond mtime) through the ignore rules — it does not read every file's content on each interval — and runs Update when metadata changes (`--once` runs one update and exits). The polling interval comes from config `watch_interval` (Go duration string, default `30s`, allowed `100ms..24h`); `--interval` overrides it and `init --watch-interval <duration>` stores it. Invalid or out-of-range values are rejected. Library: `Manager.Watch`, `ValidateWatchInterval`, `DefaultWatchInterval`, `MinWatchInterval`, `MaxWatchInterval`. Metadata polling is used on every platform (no fsnotify/inotify), following air's `poll = true` trade-off so the same path is intended to work on Windows, Docker Desktop, and WSL2; macOS and Linux are verified, while Windows binaries are built and published but Windows runtime behavior (including `watch`) is not yet tested.
- **Fail-closed validation** — manifest/seed/tag integrity, locale completeness, the `en*` CJK rule, format verbs, `{placeholder}` count/order, reference locations, generated files, and raw `i18n.M("...")` calls. `--json` output is available for CI and agents.
- **JS/TS + WebAssembly npm package** — `npm install -g @good4everyone/ai18n` gives the `ai18n` CLI launcher; `import { loadAi18n } from "@good4everyone/ai18n"` gives deterministic tag/var-name/locale-code helpers over a Go-compiled WASM core, with TypeScript types and Node/browser support.
- **Minimal dependencies, single static binary** — `github.com/FachengG/handyid v1.0.3`, `github.com/mozillazg/go-unidecode v0.2.0`, `gopkg.in/yaml.v3 v3.0.1`, `modernc.org/sqlite` (pure Go); CLI installs as one static executable.

## Installation

### GitHub Releases (precompiled binaries and archives)

Precompiled static binaries (`CGO_ENABLED=0`) are published on
[GitHub Releases](https://github.com/FachengG/ai18n/releases/latest). Every raw
asset is a standalone executable for its platform — download it, make it
executable, and put it on `PATH`.

| Platform | Raw binary asset | Archive |
| --- | --- | --- |
| Linux x86-64 | `ai18n-linux-amd64` | `ai18n-linux-amd64.tar.gz` |
| Linux ARM64 | `ai18n-linux-arm64` | `ai18n-linux-arm64.tar.gz` |
| Linux ARMv7 | `ai18n-linux-armv7` | `ai18n-linux-armv7.tar.gz` |
| Linux x86 (32-bit) | `ai18n-linux-386` | `ai18n-linux-386.tar.gz` |
| macOS Intel | `ai18n-darwin-amd64` | `ai18n-darwin-amd64.tar.gz` |
| macOS Apple Silicon | `ai18n-darwin-arm64` | `ai18n-darwin-arm64.tar.gz` |
| Windows x86-64 | `ai18n-windows-amd64.exe` | `ai18n-windows-amd64.zip` |
| Windows ARM64 | `ai18n-windows-arm64.exe` | `ai18n-windows-arm64.zip` |
| FreeBSD x86-64 | `ai18n-freebsd-amd64` | `ai18n-freebsd-amd64.tar.gz` |
| Checksums (all assets) | `checksums.txt` | |

Each archive contains `ai18n`/`ai18n.exe`, `LICENSE`, and `README.md`;
`checksums.txt` covers both raw binaries and archives.

> **Windows is not yet tested.** Windows binaries are built and published,
> and the cross-platform metadata-polling watch path is designed to work
> natively and under Docker Desktop/WSL2, but the maintainers have not yet
> runtime-tested them on Windows. Linux and macOS are verified; please report
> Windows issues. On WSL2, prefer project files inside native ext4
> (`~/project`) over `/mnt/c`.

```bash
# Linux x86-64
curl -fsSL -o ai18n https://github.com/FachengG/ai18n/releases/latest/download/ai18n-linux-amd64
chmod +x ai18n && sudo mv ai18n /usr/local/bin/ && ai18n version

# macOS Apple Silicon
curl -fsSL -o ai18n https://github.com/FachengG/ai18n/releases/latest/download/ai18n-darwin-arm64
chmod +x ai18n && sudo mv ai18n /usr/local/bin/ && ai18n version

# Windows x86-64 (save as ai18n.exe and add its directory to PATH)
curl.exe -fsSL -o ai18n.exe https://github.com/FachengG/ai18n/releases/latest/download/ai18n-windows-amd64.exe
.\ai18n.exe version
```

Substitute the asset name from the table for Linux ARM64/ARMv7/386, macOS
Intel, Windows ARM64, or FreeBSD. To verify a download, save the asset under its
asset name and run `sha256sum -c checksums.txt --ignore-missing` with
`checksums.txt` from the same release.

### Go install

```bash
go install github.com/FachengG/ai18n/cmd/ai18n@latest
```

Requires Go 1.27+ (the `go.mod` version). `ai18n` is also a Go library:
`import ai18n "github.com/FachengG/ai18n"`.

### npm (CLI launcher + JavaScript/TypeScript WebAssembly API)

```bash
npm install -g @good4everyone/ai18n        # CLI launcher
npx @good4everyone/ai18n@latest --help     # or without installing
```

The npm launcher downloads the matching release binary on first run, verifies
`checksums.txt`, caches it, and executes it. The same package exposes a
JS/TS API over a Go-compiled WebAssembly core with TypeScript types:

```js
import { loadAi18n } from "@good4everyone/ai18n";
const ai18n = await loadAi18n();
ai18n.tagForSlot("ai18n", 1);                         // "m_DrFj"
ai18n.messageVarName("zh-CN", "美好的一天", "m_eH3P"); // "M_CN_美好的一天__eH3P"
ai18n.localeCode("ja-JP");                            // "JP"
```

See [`npm/README.md`](npm/README.md) for the full API, browser notes, and
`AI18N_BINARY` / `AI18N_CACHE_DIR` options. Node.js 18+ is required.

The npm package is scoped as `@good4everyone/ai18n` because npm rejects the
unscoped `ai18n` as too similar to the existing `a-i18n` package; it still
installs the `ai18n` command.

### Homebrew

```bash
brew tap FachengG/ai18n https://github.com/FachengG/ai18n
brew trust --tap FachengG/ai18n   # Homebrew 7+: trust the third-party tap
brew install ai18n
```

The tap builds the CLI from the tagged source with Go 1.27+ and runs
`ai18n version` / `ai18n help` as its test. Homebrew 7+ requires trusting a
third-party tap before loading its formula (`brew trust --tap FachengG/ai18n`;
on older Homebrew versions that lack `brew trust`, skip that line). From a
checkout you can also run `brew install --build-from-source ./Formula/ai18n.rb`.

### Build from source (any CPU/OS)

**Source code is provided.** If your CPU/OS is not covered by the prebuilt
release assets, compile it yourself with Go 1.27+:

```bash
git clone https://github.com/FachengG/ai18n.git && cd ai18n && make build
# cross-compile for any Go-supported OS/arch:
CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go build -trimpath -o ai18n ./cmd/ai18n
# build the full nine-platform release matrix, archives, WASM and checksums locally:
make dist
make wasm
```

## Quick start

Run these from your project root. `ai18n init` requires `--source-locale`;
there is no built-in default primary language. The tags below come from the
built-in stable default seed `ai18n`, so they are reproducible for every
project using the default (a custom `--seed` or `--random-seed` changes them).

```bash
ai18n init --source-locale en-US          # 1. configure + choose primary language
ai18n new-locale zh-CN                    # 2. optional: scaffold locales up front
ai18n new-locale ja-JP
ai18n add "Repay Shareholder Loan" \      # 3. add canonical message + translations
  --translation zh-CN="偿还股东借款" \
  --translation ja-JP="株主ローンを返済する"
ai18n add "Welcome, {name}" \
  --translation zh-CN="欢迎，{name}" \
  --translation ja-JP="ようこそ、{name}さん"
ai18n update                              # 4. refresh locations, SQLite index + generated files
ai18n check                               # 5. fail-closed validation
ai18n scan                                # 6. find remaining hardcoded copy
ai18n locations --source "Welcome"        # 7. jump to file:line references
# ai18n watch --interval 5s               # optional: keep the index fresh while editing (Ctrl-C to stop)
ai18n generate                            # regenerate Go output + configured targets
ai18n export translations.csv             # 8. optional table round-trip
# edit CSV/TSV (keep tag/source), then:
ai18n import translations.csv && ai18n check
```

`ai18n add` prints the tag, variable name, and Go usage:

```text
$ ai18n add "Repay Shareholder Loan" --translation ja-JP="株主ローンを返済する"
ai18n: added message m_DrFj "Repay Shareholder Loan" variable=M_EN_repay_shareholder_loan__DrFj
  Go usage: i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj)
ai18n: set ja-JP translation for m_DrFj
```

`ai18n init` creates the config file, manifest, and primary locale file; the Go
`MessageKey` file and SQLite location index are written by `update`/`add`/
`generate` (disable Go output with `go_output: "none"`):

```text
.ai18n.json                   # project config (or YAML via --config ai18n.yaml)
backend/i18n/
  manifest.json               # seed, primary locale, tags/messages, optional locale_codes
  locales/en-US.json          # primary locale: tag -> canonical source text
  locales/zh-CN.json          # tag -> translation (additional locales)
  messages_gen.go             # Go MessageKey variables (on add/update/generate)
  locations.sqlite            # SQLite variable-location index (updated by ai18n update)
```

Any locale passed to `--translation <locale>=<text>` is created automatically;
`new-locale` is only needed to scaffold locales up front or add a table column.
`ai18n missing` lists untranslated entries; `ai18n set <locale> --source
"<Source>" --text "<translation>"` fills one without touching tags or generated
code. See [`docs/cli.md`](docs/cli.md), [`docs/configuration.md`](docs/configuration.md),
and [`docs/translation-tables.md`](docs/translation-tables.md).

## Supported frontends and backends

- **Frontends:** `react` (constants + `I18nProvider`/`useI18n`), `vue`
  (constants + `createI18n`/`provideI18n`/`useI18n`), `angular` (constants +
  `@Injectable` `I18nService` with `configure`/`t`), plain `javascript` (`js`),
  and `typescript` (`ts`).
- **Backends:** `go` (`MessageKey` mode and generic constants), `python`,
  `javascript` (`js`), `typescript` (`ts`), `rust`, `php`, `java`, `csharp`
  (`cs`, `c#`), `ruby` (`rb`), and `kotlin` (`kt`).

Select targets with `ai18n generate --language <lang> --out <path>` or a
`generate` list in the config. Options: `package` (Go/Java/Kotlin), `namespace`
(PHP/C#), `class` (PHP/Java/C#/Kotlin). Every target except PHP emits a
`Code generated by ai18n ... DO NOT EDIT.` header comment. See
[`docs/codegen.md`](docs/codegen.md) for shapes, aliases, and runtime helpers.

## Documentation

Start at [`docs/README.md`](docs/README.md).

| Doc | What it covers |
| --- | --- |
| [`docs/configuration.md`](docs/configuration.md) | Config discovery, `init` flags, JSON/YAML schema, `table_output`, `locations_db`, `watch_interval`, `scan_dirs`, `scan_ignore`, `ignore`, path rules, seed model |
| [`docs/cli.md`](docs/cli.md) | Complete CLI reference (including `scan`, `locations`, `watch`, `status`, `completion`), ignore behavior, examples, JSON reports, exit codes, troubleshooting |
| [`docs/codegen.md`](docs/codegen.md) | All 13 targets, generated shapes and headers, React/Vue/Angular helpers, one-off and library generation |
| [`docs/integration.md`](docs/integration.md) | Go + Vue, Python + React, JavaScript/Node.js + Angular end to end, runtime glue, Gin/`net/http`, wrapper scripts, CI/Containerfile gates |
| [`docs/translation-tables.md`](docs/translation-tables.md) | CSV/TSV export and import, AI-agent prompt, batching |
| [`docs/technical.md`](docs/technical.md) | Architecture, seed/tag algorithm, naming, validation engine, SQLite index, library API, release packaging |
| [`docs/faq.md`](docs/faq.md) | Runtime Q&A: language switching, interpolation, plurals, dates/numbers, SSR/hydration, missing translations, shared Go↔React errors |
| [`docs/frameworks.md`](docs/frameworks.md) | Gin, net/http, Echo, Fiber, Chi; Flask, FastAPI, Django; Express, Fastify, NestJS; React, Vue, Angular integration |
| [`agents/README.md`](agents/README.md) | Agent templates for Claude Code / Cursor / Codex, scanner triage loop, auto-add and batch-translate workflows |
| [`TUTORIAL.md`](TUTORIAL.md) | Tested walkthrough, including Python, Node.js, Rust, PHP, Java, C#, Ruby, and Kotlin examples |
| [`examples/README.md`](examples/README.md) | Three committed, CI-checked full-stack examples: Vue + Go, React + Python (Flask/FastAPI/Django), Angular + JavaScript/Node.js (`backend/` + `frontend/`, six locales) |
| [`npm/README.md`](npm/README.md) | npm CLI launcher and JS/TS WebAssembly API documentation |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | Development, tests, seed/format freeze, docs parity, no-AI-attribution policy |
| [`SECURITY.md`](SECURITY.md) | Security policy, private reporting, security model and tradeoffs |
| [`CHANGELOG.md`](CHANGELOG.md) | Release history |
| [`README.zh-CN.md`](README.zh-CN.md) · [`README.ja.md`](README.ja.md) · [`README.ko.md`](README.ko.md) · [`README.es.md`](README.es.md) | README translations |

## Contributing and security

Contributions are welcome. See [`CONTRIBUTING.md`](CONTRIBUTING.md) for the
development environment, seed/format freeze rules, tests, code style,
documentation parity, and attribution policy (no AI attribution). For security
issues, follow [`SECURITY.md`](SECURITY.md) and report privately through
GitHub's private vulnerability reporting; do not open a public issue.

## Development

```bash
git clone https://github.com/FachengG/ai18n.git
cd ai18n
gofmt -l . && go vet ./... && go test ./...
make example-check      # validate all three examples + run Go/Python/Node tests
make npm-test           # build wasm + run JS/TS package tests (Node 18+)
make wasm && make npm-pack
go build -o bin/ai18n ./cmd/ai18n
```

`catalog.go` holds the manifest/locale manager, tag codec, Go `MessageKey`
output, validation, and source scanning; `scan.go` holds the hardcoded-copy
scanner; `tools.go` holds config, table import/export, and codegen;
`locations_db.go` maintains the SQLite index; `internal/localeid` maps language
subtags to identifier tokens; `cmd/ai18n/main.go` is the CLI; `wasm/` is the
Go-compiled WebAssembly bridge; `npm/` is the npm package. Releases are
cross-built with `make dist` (static, `CGO_ENABLED=0`).

## Contact

Created and maintained by **Facheng Guo**.

- LinkedIn: [Facheng Guo](https://www.linkedin.com/in/fachengguo/)
- Issues and feature requests: [GitHub Issues](https://github.com/FachengG/ai18n/issues)

## P.S. Common locale identifier codes (reference)

`ai18n` accepts any valid BCP-47-style locale tag; this table is a reference of
common language subtags and the identifier `Code` they produce for generated
variable names. It is a convenience, not a closed list.

| Language subtag | Code | Language subtag | Code |
| --- | --- | --- | --- |
| `af` | `AF` | `am` | `AM` |
| `ar` | `AR` | `az` | `AZ` |
| `bg` | `BG` | `bn` | `BD` |
| `bs` | `BA` | `ca` | `CA` |
| `cs` | `CZ` | `cy` | `CY` |
| `da` | `DK` | `de` | `DE` |
| `el` | `GR` | `en` | `EN` |
| `es` | `ES` | `et` | `EE` |
| `eu` | `EU` | `fa` | `IR` |
| `fi` | `FI` | `fr` | `FR` |
| `ga` | `GA` | `gd` | `GD` |
| `gl` | `GL` | `gu` | `GU` |
| `ha` | `HA` | `he` | `HE` |
| `hi` | `HI` | `hr` | `HR` |
| `hu` | `HU` | `hy` | `HY` |
| `id` | `ID` | `ig` | `IG` |
| `is` | `IS` | `it` | `IT` |
| `ja` | `JP` | `jv` | `JV` |
| `ka` | `GE` | `kk` | `KZ` |
| `km` | `KH` | `kn` | `KN` |
| `ko` | `KR` | `ku` | `KU` |
| `ky` | `KG` | `lo` | `LA` |
| `lt` | `LT` | `lv` | `LV` |
| `mk` | `MK` | `ml` | `ML` |
| `mn` | `MN` | `mr` | `MR` |
| `ms` | `MY` | `my` | `MM` |
| `ne` | `NP` | `nl` | `NL` |
| `no` | `NO` | `or` | `OR` |
| `pa` | `PA` | `pl` | `PL` |
| `ps` | `PS` | `pt` | `PT` |
| `ro` | `RO` | `ru` | `RU` |
| `rw` | `RW` | `si` | `LK` |
| `sk` | `SK` | `sl` | `SI` |
| `sn` | `ZW` | `so` | `SO` |
| `sq` | `AL` | `sr` | `RS` |
| `sv` | `SV` | `sw` | `KE` |
| `ta` | `IN` | `te` | `TE` |
| `tg` | `TJ` | `th` | `TH` |
| `tl` | `PH` | `tr` | `TR` |
| `uk` | `UA` | `ur` | `PK` |
| `uz` | `UZ` | `vi` | `VI` |
| `wuu` | `WU` | `xh` | `ZA` |
| `yo` | `YO` | `yue` | `HK` |
| `zh` | `CN` | `zu` | `ZA` |

Common formal locale tags use language + region, for example `en-US`, `zh-CN`,
`ja-JP`, `ko-KR`, `fr-FR`, `de-DE`, `es-ES`, `pt-BR`, `hi-IN`, `ar-SA`, `bn-BD`,
`ru-RU`, `ur-PK`, `id-ID`, `sw-KE`, `ta-IN`, `te-IN`, `mr-IN`, `pa-IN`, `jv-ID`.
You can use official `ll-CC`/`ll-Script-CC` tags or your own project
conventions; language-only tags such as `en`, `zh`, `ja` work too. The
identifier `Code` column is derived only from the **language subtag**, so
variants sharing a language share a code (`zh-CN`/`zh-TW` → `CN`,
`pt-BR`/`pt-PT` → `PT`, `en-US`/`en-GB` → `EN`). Less common languages not
listed above still work — an unlisted language subtag is uppercased as-is (for
example `is-IS` → `IS`), and an empty subtag falls back to `XX`.

**Need a custom code?** Add `locale_codes` to `manifest.json` to map a language
subtag or full locale to your own identifier token (1–16 ASCII letters/digits,
starting with a letter), for example:

```json
{ "locale_codes": { "tlh": "KLI", "sr": "SRB" } }
```

`ai18n check` validates these entries, and variable names/codegen use the
custom token consistently.
