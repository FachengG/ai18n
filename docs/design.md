**English** | [简体中文](design.zh-CN.md) | [日本語](design.ja.md) | [한국어](design.ko.md) | [Español](design.es.md)

# ai18n design

`ai18n` is a catalog tool for the AI era. AI coding agents write and modify code
quickly, including user-facing text and error messages; humans still have to
review, translate, and approve what ships. This document explains the design
decisions behind `ai18n`. For exact API signatures, file formats, and CLI
outputs see [`technical.md`](technical.md), [`configuration.md`](configuration.md),
and [`cli.md`](cli.md).

## Goals and non-goals

**Goals**

- **Centralized:** every user-facing message and error string lives in one
  manifest with canonical primary-language text and per-locale JSON files.
- **Traceable:** each message has a stable tag, a readable generated variable,
  generated interfaces for frontend/backend stacks, and exact source references
  (`file:line` plus byte offsets).
- **Verifiable:** `ain check` fails closed on missing translations, stale
  generated outputs, malformed placeholders/format verbs, seed/tag drift, and
  raw `i18n.M("literal")` calls. `ain scan` finds hardcoded copy that bypasses
  the catalog.
- **Human-reviewable by design:** a reviewer can open one repository and see
  canonical source, translations, generated interfaces, and every usage line.
  "AI generates. Humans review. ai18n keeps everything connected."

**Non-goals:** `ai18n` is not a runtime translation service, a plural/date
formatting engine, or a secret store. Tags and seeds are deterministic
identifiers, not authentication tokens. Runtime i18n behavior (language
switching, plural rules, date/number formatting, SSR/hydration, fallback) is
covered in [`faq.md`](faq.md).

## Why the problem needs this shape

- **Scattered copy cannot be audited.** Strings hardcoded in Go handlers,
  React/Vue/Angular components, and scripts escape review because they look
  like ordinary code.
- **Fixing one place misses another.** Updating an English string without the
  corresponding translations lets locales drift silently.
- **Partial AI edits create compliance and real-world risks.** An agent may
  update only the English copy; customers then see old or contradictory
  instructions in other languages. The loss falls on the programmers, not the
  AI. Centralization plus fail-closed checks makes partial edits visible before
  release.
- **Opaque keys are unreviewable.** `error.msg.42` means nothing to a reviewer;
  `EN_DrFj_hello_world` explains itself in code and diffs.

## Architecture

```text
config (.ai18n.json / YAML) → backend/i18n/manifest.json + locales/ (JSON or .i18n source)
                                   │
        ┌──────────────────────────┼───────────────────────────┐
        ▼                          ▼                           ▼
 generated interfaces      SQLite location index        validation & scan
 (Go/Python/JS/TS/React/   (line + start_byte/end_byte)  (ain check / scan)
  Vue/Angular/Rust/PHP/
  Java/C#/Ruby/Kotlin/Swift)
```

- **`internal/catalog/catalog.go`**: manifest/locale manager, deterministic tag codec, variable
  naming, validation, Go AST usage scanning.
- **`internal/catalog/tools.go`**: CSV/TSV table round-trip and 23-target code generation
  (14 language targets plus Apple strings and runtime/template targets).
- **`internal/catalog/scan.go`**: hardcoded-copy scanner orchestration (errors vs warnings).
- **`internal/scan/`**: parser-backed JS/TS/JSX/TSX/Vue engine: vendored esbuild parser
  (`internal/thirdparty/esbuild/`, via `jsparse` adapter), Vue SFC splitter, rule registry
  (`rules.go`), fixture corpora, and deterministic rule metadata.
- **`internal/codegen/`**: codegen target registry and embedded runtime templates (`templates/*.tmpl`);
  target metadata and templates live here while rendering stays in `internal/catalog`.
- **`internal/naming/`**: lightweight tag codec, locale identifier and generated-variable naming
  helpers shared with the WASM bridge.
- **`internal/config/`**: strict project configuration model, validation and JSON/YAML load/save.
- **`internal/index/`**: location-index types, SQLite query helpers and watch interval validation.
- **`internal/doctor/`**: doctor report type and pure seed/version/target diagnostics helpers.
- **`internal/catalog/frontend.go`**: frontend usage/unknown-reference scanner for `frontend_source_dirs`.
- **`internal/catalog/backfill.go`**: deterministic automatic semantic-key backfill.
- **`internal/catalog/comments.go`**: all-locale `Translations:` generated-comment formatting.
- **`internal/catalog/order.go`**: deterministic SHA-256 shuffled output ordering.
- **`internal/catalog/retag_hint.go`**: stale generated-variable retag candidate hints.
- **`internal/catalog/doctor.go`**: read-only `ain doctor` diagnostics.
- **`internal/catalog/ignore.go`**: shared gitignore-like ignore matcher.
- **`internal/catalog/locations.go` / `internal/catalog/locations_db.go`**: incremental SQLite location index.
- **`internal/catalog/watch.go`**: metadata-polling watcher.
- **`cmd/ain`**: CLI; **`cmd/ai18n-wasm/` + `npm/`**: WebAssembly bridge and npm
  channel.
- **`internal/localeid`**: built-in language-subtag → identifier-code table.

## Catalog and identifiers

- **Config-first:** `ain init --source-locale <locale>` writes config,
  `manifest.json`, and the primary locale file. Configs are strict JSON/YAML
  (unknown fields rejected). Any BCP-47 style locale works; there is no default
  target language. Default layout is `backend/i18n/` and `go_source_dirs`
  defaults to `backend` and `cmd`, all configurable.
- **Stable tags:** bare 4–12 characters (handyid Basic mode; no prefix) from a 20-character
  handwriting-friendly alphabet generated by `github.com/FachengG/handyid
  v1.0.9` (shuffled alphabet + four-round Feistel permutation, 4.3e15 slots).
  The seed is stored in `manifest.json`. The built-in default seed is `ai18n`;
  custom plain string seeds (`--seed` or a random plain `--random-seed` value)
  are chosen only at init and namespace all tags. Handyid structured seed values,
  Enhanced/checksum profiles, cryptographic mode, and signatures are not used.
  Changing or losing a seed resets every tag; the CLI warns and `check` fails
  closed on drift.
- **Readable variables:** `<PRIMARY>_<UNID>_<slug>`
  (e.g. `EN_DrFj_hello_world`, `JP_5yjP_こんにちは`,
  `CN_eH3P_美好的一天`). Target compilers keep original Unicode where
  accepted; otherwise names degrade to Unidecode romanization/pinyin. The
  built-in `localeid` table covers 88 common language subtags (see the P.S.
  reference below); unknown subtags uppercase as-is, and
  `manifest.json` `locale_codes` overrides/extends tokens.
- **Validation:** `ain check` verifies manifest/seed/tag integrity, locale
  completeness, English-locale CJK rules, Go `%` format verbs, `{name}`
  placeholder count/order, reference locations, generated-file freshness, and
  Go `i18n.EN_*` usage (raw `i18n.M("literal")` fails).

## Incremental location index and watch

- **SQLite index:** `locations.sqlite` next to the manifest (e.g.
  `backend/i18n/locations.sqlite`) stores
  `indexed_files(file, sha256, size, mtime_ns, scanned_at)` and
  `message_locations(tag, variable, source, file, line, start_byte, end_byte)`.
  `line` is 1-based for humans; `start_byte..end_byte` are 0-based offsets of
  the exact `i18n.VarName` selector or semantic-key string literal for
  AI/editor edits. `variable` is the generated variable name or
  `key:<semantic-key>` for a literal key; `index_meta.semantic_keys` caches a
  key/tag/source/extraction fingerprint so changed manifest keys force a full
  reparse.
- **Incremental update:** `ain update` compares `size` and `mtime_ns` first
  (unchanged → reuse rows without reading the file); on metadata change it
  hashes SHA-256 to keep rows for metadata-only changes, re-parses changed/new
  files, and removes deleted files. `ain check` remains a full independent
  scan. Only Go source references are indexed; frontend usage scans source files directly.
- **Ignore rules:** config `ignore` plus directory `.ai18nignore` /
  `ai18nIgnore` files support gitignore-like patterns (`*`, `**`, `?`,
  `[...]`, leading `/`, trailing `/`, trailing `/**`, `!` negation) across Go
  scanning, the index, `watch`, and `scan`. `scan_ignore` is scanner-only.
- **Watch (air-style polling):** `ain watch` always uses portable metadata
  polling (path, size, nanosecond mtime) instead of fsnotify/inotify events —
  the same trade-off as air's `poll = true` / `poll_interval` fallback. Native
  event propagation is unreliable across Docker Desktop, WSL2, and `/mnt/c`
  (9P) boundaries. Interval defaults to 30s and is configurable from 100ms to
  24h (`watch_interval`, `--interval`). Trade-off: same-size + same-ns-mtime
  edits are missed until metadata changes. macOS and Linux are verified;
  Windows binaries are built but Windows watch is **not yet tested** (see
  [`configuration.md#watch-platform-behavior`](configuration.md#watch-platform-behavior)).

## Scanner and code generation

- **Scanner:** `ain scan` reports raw `i18n.M("literal")` as an error and
  rule-based hardcoded UI/error strings as warnings (parser-backed AST rules for
  JS/TS/JSX/TSX/Vue; heuristic regex/lexer rules for Go/Python/Swift); supports `ai18n-ignore` /
  `ai18n-ignore-file`, shared ignore rules, and `--strict`. HTML/JSX inner text
  of `<code>`/`<pre>` is masked, Go files with the standard
  `// Code generated ... DO NOT EDIT.` header before the package clause are
  skipped, and date/time placeholder tokens in JSX/Vue text or string
  attributes are not reported.
- **Codegen:** 14 language targets (`go`, `python`, `javascript`/`js`,
  `typescript`/`ts`, `react`, `vue`, `angular`, `rust`, `php`, `java`, `csharp`,
  `ruby`, `kotlin`, `swift`) plus runtime/resource targets (`apple_strings`,
  `go_runtime`, `namespace_manifest`, `key_map`, `locale_json`,
  `locale_json_keyed`, `vue_runtime`, `markdown`/`template`) generate native
  constants and
  runtime helpers (`MessageKey` for Go, `I18nProvider`/`useI18n` for React,
  `createI18n`/`createReactiveI18n`/`provideI18n`/`useI18n` for Vue,
  `@Injectable` `I18nService` for Angular, etc.). `message_namespace`/
  `message_scope`/`message_keys`/`message_keys_file` filter targets;
  configured targets refresh on `add`/`set`/`update`/`generate` and are
  checked for staleness. Generated message comments include all-locale
  `Translations:` lists, `.i18n` metadata comments default to compact (one
  line for every entry carrying metadata; `duplicates` is a legacy alias for
  `compact`), and catalog-derived outputs use deterministic SHA-256 shuffled
  order shared across locales and targets.
- **Translation tables:** `export`/`import` CSV/TSV with atomic validation for
  spreadsheet or AI-agent workflows, preserving tags and placeholders.

## Semantic metadata, batch migration, and diagnostics

- **Optional metadata:** messages accept `key` (unique semantic identifier),
  `context` (disambiguates identical source text), `description`, `namespace`,
  and `scope` (`frontend`, `backend`, `shared`). Write paths automatically
  backfill deterministic semantic keys for unkeyed messages (existing keys are
  preserved), so key maps and metadata comments are always available; messages
  without other metadata otherwise remain unchanged.
  Like gettext `msgctxt` and Fluent IDs, identical English copy can carry
  different context-specific translations without editing the source text.
- **Identifiers and key maps:** keyed messages derive identifier slugs from the
  key (`sync.readiness.title` → `EN_DrFj_sync_readiness_title`). Keyed
  catalogs emit semantic key maps (`MessageKeys` in Go, `messageKeys` in
  JS/TS/React/Vue/Angular, `MESSAGE_KEYS` in Python); generated frontend
  runtimes resolve either a tag or a semantic key.
- **Whitespace-exact sources:** `Add` / `AddMessage` / `SetTranslation` preserve
  source and translation whitespace; file/stdin CLI input drops only one final
  editor line ending unless `--exact` is passed.
- **Batch and migration:** `ain add --batch-file` (JSON array or NDJSON) and
  `ain migrate` (nested legacy JSON) validate every entry atomically and write
  manifest/locales/generated files once (linear in catalog size), with
  `--dry-run`, `--no-generate`, and `--json` reports. Existing key+source
  messages are reused, making reruns idempotent.
- **Diagnostics:** `ain doctor [--json]` performs read-only health checks and
  gives actionable hints; `locations_db: none` disables the optional SQLite
  index while Go source scanning still refreshes manifest locations. Stale
  `EN_<old-tag>_<slug>` references append sorted `(did you mean EN_...? ...)`
  candidate hints when a manifest message shares the locale-code prefix and
  slug.
- **Research input:** these additions borrow from gettext (`msgctxt` /
  `msgmerge`), Fluent (IDs separate from values), vue-i18n/i18next (keys,
  namespaces, runtime helpers), Lingui (explicit IDs and catalogs), goi18n
  (merge workflows), and frontend extractors. Earlier plan items (generated Go
  runtime, reactive Vue runtime, lazy namespace chunks, frontend usage scanner,
  generator-version headers, and placeholder-order handling) are implemented;
  see the runtime and workflow additions below.

- **Runtime and workflow additions:** generated `go_runtime` embeds manifest/locales and exposes scoped catalog views/translation helpers; `namespace_manifest` emits server-readable namespace/key/tag/scope metadata; Vue runtime adds reactive locale, Intl formatting, `te`, and `I18nT` slot interpolation; `frontend_source_dirs` adds best-effort frontend usage/unknown-reference checks; `placeholder_order: any` handles natural named-placeholder reordering while counts stay strict; generated headers carry `schema/seed/version` provenance; `go_output` is self-contained (conditional minimal `MessageKey` type) and `go_runtime` exports `Source`/`Text`; Vue runtime adds global fallback and `createI18nPlugin`.

## Distribution design

Each channel has a dedicated page under [`install/`](install/README.md) and a
channel README where it lives in the repository:

- **GitHub Releases** ([guide](install/github-releases.md)): static
  `CGO_ENABLED=0` binaries for 16 modern 64-bit platforms (legacy 32-bit
  x86/ARM targets excluded; all supported by pure-Go SQLite) plus
  `.tar.gz`/`.zip` archives and
  `checksums.txt`; Windows assets are published but not runtime-tested.
- **go install** ([guide](install/go-install.md)): Go module proxy with Go
  1.27+; version is read from Go build info when no ldflag is set.
- **npm** ([guide](install/npm.md), [`npm/README.md`](../npm/README.md)): a
  JavaScript/TypeScript package scoped as `@good4everyone/ai18n` (npm rejects
  bare `ai18n` as similar to existing `a-i18n`; command remains `ain`). The
  Node.js CLI launcher downloads and SHA-256-verifies the matching release
  binary; the same package exposes the WebAssembly JS/TS API.
- **Source** ([guide](install/source.md)): `make build`, cross-compilation
  flags, and local `make dist`/`make wasm`/`make npm-pack`.

## Reviewability and invariants

- The manifest is the source of truth; locale files, generated code, and index
  rows derive from it.
- Tags and the manifest/locale format are frozen for the 1.1.x line; tag/slot
  semantics must not change without a format migration.
- Keep primary/additional locales symmetric; never hardcode a default target
  language in code or fixtures.
- Keep default seed `ai18n` unless a project explicitly opts into a custom
  seed at init; changing a seed resets all tags.
- Keep the repository free of AI authorship attribution; commits and releases
  attribute only the human maintainer.

### Formal locale examples

Common formal BCP-47-style tags (language + region) for reference:

| Formal locale example | Subtag | Code | Formal locale example | Subtag | Code |
| --- | --- | --- | --- | --- | --- |
| `ar-SA` | `ar` | `AR` | `bg-BG` | `bg` | `BG` |
| `bn-BD` | `bn` | `BD` | `cs-CZ` | `cs` | `CZ` |
| `da-DK` | `da` | `DK` | `de-DE` | `de` | `DE` |
| `el-GR` | `el` | `GR` | `en-US` | `en` | `EN` |
| `es-ES` | `es` | `ES` | `et-EE` | `et` | `EE` |
| `fa-IR` | `fa` | `IR` | `fi-FI` | `fi` | `FI` |
| `fr-FR` | `fr` | `FR` | `he-IL` | `he` | `HE` |
| `hi-IN` | `hi` | `HI` | `hr-HR` | `hr` | `HR` |
| `hu-HU` | `hu` | `HU` | `id-ID` | `id` | `ID` |
| `it-IT` | `it` | `IT` | `ja-JP` | `ja` | `JP` |
| `ko-KR` | `ko` | `KR` | `lt-LT` | `lt` | `LT` |
| `lv-LV` | `lv` | `LV` | `ms-MY` | `ms` | `MY` |
| `nl-NL` | `nl` | `NL` | `no-NO` | `no` | `NO` |
| `pl-PL` | `pl` | `PL` | `pt-BR` | `pt` | `PT` |
| `ro-RO` | `ro` | `RO` | `ru-RU` | `ru` | `RU` |
| `sk-SK` | `sk` | `SK` | `sl-SI` | `sl` | `SI` |
| `sr-RS` | `sr` | `RS` | `sv-SE` | `sv` | `SV` |
| `sw-KE` | `sw` | `KE` | `ta-IN` | `ta` | `IN` |
| `th-TH` | `th` | `TH` | `tl-PH` | `tl` | `PH` |
| `tr-TR` | `tr` | `TR` | `uk-UA` | `uk` | `UA` |
| `ur-PK` | `ur` | `PK` | `vi-VN` | `vi` | `VI` |
| `zh-CN` | `zh` | `CN` |  |  |  |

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

`ain check` validates these entries, and variable names/codegen use the
custom token consistently.

## Tested example stacks (latest stable, verified)

The three app examples exercise four locales (`en-US`, `zh-CN`, `es-ES`, `ja-JP`), and the README example exercises five (`en-US`, `zh-CN`, `ja-JP`, `ko-KR`, `es-ES`). Dependencies were installed inside examples only while testing and removed afterward; source files remain, while generated outputs/lockfiles are ignored except the tracked `examples/readme` generated README outputs.

| Example | Runtime / libraries actually tested | Language / version tested |
| --- | --- | --- |
| Vue 3 + Go | Vue 3.5.48, Vite 8.4.6, @vitejs/plugin-vue 6.1.2, TypeScript 6.0.3, vue-tsc 3.4.5; Go 1.27.5, Gin 1.13.0; Node.js 26.15.1 / npm 11.21.3 | Go, Python-independent JS/TS toolchain; `en-US`, `zh-CN`, `es-ES`, `ja-JP`; `npm run build` + Go tests/API tests |
| React + Python | React 19.3.1, React DOM 19.3.1, Vite 8.4.6, @vitejs/plugin-react 6.4.0, TypeScript 7.1.2; Python 3.14.3, Flask 3.1.3 (Werkzeug 3.1.9, Jinja2 3.1.6) | Python 3.14, JS/TS; `en-US`, `zh-CN`, `es-ES`, `ja-JP`; `npm run build` + Flask HTTP tests |
| Angular + Node.js | Angular 22.3.4 (core/common/compiler/platform-browser/forms), @angular/build 22.3.2, @angular/cli 22.3.2, @angular/compiler-cli 22.3.4, TypeScript 6.0.3, RxJS 7.8.2, tslib 2.9.1, Express 5.3.0 | TypeScript/JavaScript, Node.js 26.15.1 / npm 11.21.3; `en-US`, `zh-CN`, `es-ES`, `ja-JP`; `ng build` + Express HTTP tests |
