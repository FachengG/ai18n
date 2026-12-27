# Changelog

All notable changes to `ai18n` are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.5] - 2026-12-27

### Changed

- **npm package README refresh:** updated the npm channel README content and
  ensured the published tarball/registry metadata carry the package README
  (with explicit packaging checks). No CLI or catalog semantics changed.

## [1.0.4] - 2026-12-27

### Changed

- **Consolidated CI/release workflows:** merged the short CI and release jobs
  into single jobs that run lint/race tests/examples, cross-build all 21
  targets, verify checksums, publish the GitHub Release, and publish npm in one
  pipeline; extended release-matrix checks for the single-job packaging flow.

## [1.0.3] - 2026-12-27

### Changed

- **Language polish:** refined README and documentation wording across all
  five languages, verified npm package README inclusion, and regenerated the
  tracked README example outputs. No CLI or catalog semantics changed.

## [1.0.2] - 2026-12-27

### Added

- **Agent-friendly CLI with JSON everywhere practical:** every subcommand except
  `completion` now supports `--json` (`init`, `new-locale`, `add`, `set`,
  `search`, `update`, `check`, `generate`, `missing`, `scan`, `locations`,
  `watch`, `status`, `doctor`, `migrate`, `convert`, `export`, `import`,
  `version`, `help`), including machine-readable `help --json` command
  metadata, version OS/architecture metadata, update/generate paths,
  export/import table reports, and NDJSON `watch --json` events. Root and
  command help include runnable examples; `--json` never prompts.
- **Catalog and workflow commands:** `search`, `doctor`, `migrate` (legacy JSON
  with semantic keys and collision/conflict reports), `convert` (JSON ↔ `.i18n`
  bundle/split with optional tag-prefix stripping and rename maps), atomic
  `add --batch-file` with `--dry-run`, and complete CSV/TSV `export`/`import`.
- **Semantic metadata and richer codegen:** optional `key`, `context`,
  `description`, `namespace`, and `scope` metadata; semantic key maps/runtime
  lookup; `namespace_manifest`, `go_runtime`, shared `vue_runtime`, and
  markdown/template targets; `frontend_source_dirs` usage scanning; configurable
  `placeholder_order`; canonical locale hashes with provenance headers.
- **Human-editable `.i18n` locale format:** bundle (`all.i18n`) or split
  (`<locale>.i18n`) layouts with bare UNIDs, ordered locales, `#` metadata
  comments (`metadata_comments`), lossless JSON conversion, and HTML-free JSON
  targets.
- **Incremental SQLite location index and portable watch:** `locations` reports
  1-based lines with exact 0-based byte offsets; `update` refreshes rows
  incrementally; `watch` uses portable metadata polling (`--interval`,
  `--once`) with no fsnotify dependency.
- **Hardened scanner:** JSX/JS/Go/Python coverage, JSX text/attribute and
  dialog/toast checks, semantic-key literal recognition, `scan_allowlist`,
  `scan_ignore_kinds`, `.ai18nignore`/`ai18nIgnore` layered ignore rules, and
  `scan --strict` CI gating.
- **Complete release matrix (21 targets):** static `CGO_ENABLED=0` binaries,
  `.tar.gz`/`.zip` archives, and `checksums.txt` cover every `GOOS`/`GOARCH`
  target supported by pure-Go SQLite (Linux 386/amd64/arm/arm64/loong64/
  ppc64le/riscv64/s390x, macOS amd64/arm64, Windows 386/amd64/arm64, FreeBSD
  386/amd64/arm/arm64, illumos/amd64, NetBSD/amd64, OpenBSD/amd64+arm64). The
  npm launcher maps all 21 targets; `make release-matrix-check` validates
  Makefile/workflow/npm consistency; CI cross-builds and verifies all 42
  artifacts.
- **Four CI-checked examples and self-upgrade matrix:** Vue+Go, React+Python,
  Angular+Node.js, and multilingual Markdown README generation, with
  `make example-check`, `make example-matrix`, and `make example-matrix-upgrade`
  (dependency builds, frontend builds, HTTP tests, link/parity checks, and
  rollback-safe Go module upgrade).
- **Agent templates and workflows:** break-glass rules and workflows for
  coding agents under `docs/agents/`, plus an AI-automation helper set and
  integration-report issue template.

### Changed

- **CLI command name is now `ain`** solely because it is shorter and easier to
  type than `ai18n` (no digits); this is only a command-name convenience with
  no catalog/API/config semantic changes. `cmd/ai18n` remains a deprecated
  compatibility wrapper sharing the implementation and intentionally emits
  `ain`-branded help/version/errors; the npm package keeps an `ai18n` bin
  alias. Global `--root`/`--config`/`--help`/`--version`, interspersed flags,
  and exit codes `0`/`1`/`2` remain consistent.
- **Random seed defaults:** `--random-seed` now generates handyid Structured
  Seeds with Basic encoding plus no-adjacent-identical readability (no
  checksum, 4–12 char tags); `--seed-profile enhanced` opts into checksum +
  readability (4–16 chars). Seeds remain stored in config and manifest;
  explicit legacy and unsigned handyid Structured Seeds are accepted.
- **Dependency refresh:** `github.com/FachengG/handyid` upgraded to **v1.0.8**
  (latest at release time). Existing Basic/Enhanced/Cryptographic tag mappings
  are unchanged. Handyid v1.0.8's optional short producer-signature feature is
  not used for catalog tags (it requires an external signing key); catalog tags
  remain unsigned and signature-enabled Structured Seeds are rejected with a
  clear `unsupported catalog seed` error. Ed25519-signed Structured Seeds are
  accepted as seed metadata without changing tag generation.
- **Documentation layout and install channels:** docs moved under `docs/`
  (`docs/CHANGELOG.md`, `docs/CONTRIBUTING.md`, `docs/SECURITY.md`,
  `docs/TUTORIAL.md`, `docs/agents/`, `docs/readme/` translations); the README
  is dogfooded through the readme example; install docs use `@latest` and
  macOS/Linux `curl` instructions; the Homebrew channel was removed. The
  release workflow restores tag-triggered publishing; CI restores push/PR
  triggers.
- **Channel-specific release READMEs and `@latest` installs:** GitHub Releases
  archives now bundle the GitHub Releases channel guide
  (`docs/install/github-releases.md`, with absolute links) as `README.md`, while
  npm tarballs bundle `npm/README.md`; every channel guide includes channel
  usage/quick-start instructions, npm/global install commands use `@latest`,
  and `make release-matrix-check` verifies the packaging files copy the right
  channel README. Fixed `npm/scripts/package-js.sh` to resolve paths from the
  repository root, so `make npm-pack` actually stages and packs the npm
  package.
- **Examples are genuine ai18n showcases:** the README example keeps all
  Markdown/HTML layout, links, code fences, and commands in Root/localized
  templates while the catalog holds plain text (including glossary terms,
  nested `{{term.*}}` references, and localized language-switcher labels).
  Vue/React/Angular examples embed generated `EN_*`/`MessageKey` constants in
  both backend and frontend source, share catalog terminology across layers,
  and localize backend API errors/messages from the same generated identifiers
  rendered by the frontend. Angular preview proxies `/api`, Vue/React Vite
  `preview.proxy` configurations were added, and example docs/cleanup were
  corrected.
- **LaTeX support removed:** dropped the `latex` codegen target, `.tex` /
  `latex_untracked_term` scanner support, LaTeX example/papers, build artifacts,
  and documentation; focus is now frontend/backend applications plus the
  README example. Scanner/validation/JSON/platform documentation was
  reconciled across all languages.

### Fixed

- Scanner exit/error semantics documented consistently (`reported errors exit
  1`; markers/path ignores still exclude lines/files), config validation
  covers `generate[].locale` and required markdown/template files, and
  `new-locale` on an empty `.i18n` bundle now fails clearly instead of
  reporting success without persisting the locale.
- Validation now runs before write paths (`generate`, `set`, `new-locale`) so
  an invalid or unsupported seed cannot partially write generated files or
  locales; WASM constants honor the same seed validation.
- Numerous audit fixes across CLI help, JSON reports, release packaging,
  example READMEs, npm launcher mappings, and documentation consistency.

## [1.0.1] - 2026-12-26

### Added

- **Per-channel installation documentation**: `docs/install/README.md` index
  plus dedicated pages for [GitHub Releases](install/github-releases.md),
  [go install](install/go-install.md),
  [npm](install/npm.md), and
  [source builds](install/source.md).
- **Channel READMEs**: `npm/README.md` now explains the JavaScript/TypeScript
  npm package and its installation first (Node.js CLI launcher downloading the
  release binary + WebAssembly API).
- **Multilingual design documentation**: `docs/design.md` plus
  `docs/design.zh-CN.md`, `docs/design.ja.md`, `docs/design.ko.md`, and
  `docs/design.es.md` hold the design rationale and technical details moved out
  of the README, including the P.S. common locale identifier code reference
  tables and `locale_codes` guidance (removed from the READMEs and TUTORIAL).

### Changed

- **Concise READMEs** in all five languages focus on motivation, key
  features, installation channels, and quick start, linking technical details
  to the design and technical docs.
- README language switchers use plain text links with the active language in
  bold; npm badges and links point to the published scoped package
  `@good4everyone/ai18n`.
- Release version bumped to `v1.0.1` for the Go module/tag and npm package.

### Fixed

- README npm badge and link now point to the published scoped package
  `@good4everyone/ai18n` (the unscoped `ai18n` URL is not published), while
  the installed command remains `ai18n`.

## [1.0.0] - 2026-12-26

First public release: `ai18n` — i18n for the AI era, **Centralized ·
Traceable · Verifiable** and **human-reviewable by design** (AI generates,
humans review). One auditable catalog and locale directory link frontend copy
and backend errors through stable tags, readable variables, and exact
`file:line` locations.

### Added

- **Standalone Go CLI and library** (`github.com/FachengG/ai18n`) with
  subcommands `init`, `new-locale`, `add`, `set`, `update`, `check`,
  `generate`, `missing`, `scan`, `locations`, `watch`, `status`, `export`,
  `import`, `completion`, `version`, and `help`. Global `--root` and
  `--config`, interspersed flags, `--json` reports for `check`/`missing`/
  `status`/`scan`/`locations`, shell completion for bash/zsh/fish/powershell
  (`pwsh`), and `0`/`1`/`2` exit codes.
- **Stable built-in default seed** `ai18n.DefaultSeed` (value `"ai18n"`),
  stored in `manifest.json` as `"seed": "ai18n"`. Default seed alphabet is
  `5DP7fe4JRTFyn3trHajh` and slots 1–4 map to `DrFj`, `JF34`, `JehP`,
  `eH3P`.
- **Custom seed options at init only**: `--seed <seed>` for an explicit seed
  and `--random-seed` for a cryptographically random `ai18n-<16 hex>` seed
  (`RandomSeed()`), mutually exclusive. Custom seeds warn that changing or
  losing the seed resets every tag; `ai18n check` fails closed if the manifest
  seed is missing, invalid, or does not match the sequential slot set.
  Library: `Init` uses `DefaultSeed`, `InitWithSeed` takes an explicit seed.
- **Deterministic variable-length tags** via
  `github.com/FachengG/handyid v1.0.3`: tags are `m_` plus 4–12 characters from
  the shuffled handwriting-friendly 20-character alphabet (Fisher–Yates
  shuffle + four-round Feistel PRP, reversible to the slot, no runtime
  randomness). The first 160,000 slots are 4 characters; allocation then grows
  to 5 characters and continues through 12 characters as each width fills
  (4,311,578,947,360,000 total slots).
- **Locale-aware semantic variable names**:
  `<PRIMARY>_<UNID>_<slug>` — for example
  `EN_DrFj_repay_shareholder_loan` (Go), `EN_DrFj_repay_shareholder_loan`
  (JS/TS/React/Vue/Python), `EN_DrFj_repay_shareholder_loan`
  (Java/C#/Kotlin/Rust/PHP/Ruby), and `CN_eH3P_美好的一天`. Original source
  characters are kept when the target compiler accepts Unicode (all currently
  supported targets do); an automatic Unidecode romanization/pinyinization
  fallback (`github.com/mozillazg/go-unidecode v0.2.0`) covers targets that
  cannot accept them. Go scanning recognizes `M_*` variables and rejects raw
  `i18n.M("literal")` calls.
- **Built-in locale identifier codes and manifest `locale_codes`**: the
  `internal/localeid` table maps 88 common language subtags (`en`→`EN`,
  `zh`→`CN`, `hi`→`HI`, `es`→`ES`, `fr`→`FR`, `ar`→`AR`, `bn`→`BD`, `ru`→`RU`,
  `pt`→`PT`, `ur`→`PK`, `id`→`ID`, `de`→`DE`, `ja`→`JP`, `sw`→`KE`, `mr`→`MR`,
  `te`→`TE`, `tr`→`TR`, `ta`→`IN`, `ko`→`KR`, `vi`→`VI`, `it`→`IT`, `pa`→`PA`,
  `jv`→`JV`, `yue`→`HK`, ...; unknown subtags uppercase as-is; empty → `XX`).
  An optional `manifest.json` `locale_codes` map overrides or adds tokens per
  full locale or language subtag (keys must be valid locale tags; values 1–16
  ASCII letters/digits starting with a letter, stored uppercase). Resolution
  checks exact normalized locale first, then subtag, via
  `Manifest.LocaleIdentifierCode`; all generated variables, codegen targets,
  manifest location mapping, Add output, and the export `variable` column use
  it consistently. Invalid entries fail `ai18n check`.
- **YAML and JSON configuration with auto-discovery**: `.ai18n.yaml`,
  `.ai18n.yml`, `ai18n.yaml`, `ai18n.yml`, `.ai18n.json`, `ai18n.json` in
  priority order; strict parsing with unknown fields rejected; `init --config
  ai18n.yaml` writes YAML. Fields: `schema_version`, `source_locale`,
  `manifest`, `locales`, `go_output`, `table_output`, `locations_db`,
  `go_source_dirs`, `go_skip_dirs`, `ignore`, `scan_dirs`, `scan_ignore`,
  `watch_interval`, and `generate`. Default layout paths resolve under
  `backend/i18n/` (`manifest.json`, `locales/`, `messages_gen.go`,
  `locations.sqlite`) and `go_source_dirs` defaults to `backend` and `cmd`;
  every path is configurable for other project layouts.
  `ai18n init --locations-db` sets the SQLite index path and
  `ai18n init --watch-interval` sets the default `watch` polling interval.
  Library: `Config`, `ConfigCandidates`, `FindConfig`, `LoadConfig`,
  `SaveConfig`, `ApplyConfig`.
- **Gitignore-style ignore rules** (`ignore` config and directory ignore
  files): project config `ignore` plus optional `.ai18nignore` or
  `ai18nIgnore` files in any directory exclude paths from Go source discovery
  (manifest `locations` and the SQLite index), `ai18n watch`, and `ai18n scan`.
  One pattern per line; blank lines and `#` comments are ignored. Patterns
  support `*`, `**`, `?`, `[...]` character classes (`[!...]` negates),
  leading `/` anchoring, trailing `/` for directories, trailing `/**`
  subtrees, basename matching for slash-free patterns, and `!` negation (last
  match wins). Project patterns apply first, then ignore files from the
  project root down to the file's directory; ignore files themselves are never
  scanned. As with git, `!` cannot re-include a file beneath an ignored parent
  directory because ignored directories are skipped during traversal.
  `scan_ignore` remains scanner-only, and blank `ignore` entries fail config
  validation. Library: `Config.Ignore`, `Manager.Ignore`, `IgnoreFileNames`.
- **Code generation for mainstream frontends and backends**: `go`, `python`,
  `javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `angular`, `rust`, `php`, `java`,
  `csharp`/`cs`/`c#`, `ruby`/`rb`, and `kotlin`/`kt`. React emits constants plus
  `I18nProvider`/`useI18n`; Vue emits constants plus
  `createI18n`/`provideI18n`/`useI18n`; Angular emits constants plus an
  `@Injectable` `I18nService` (`configure`/`t`); Go emits `MessageKey` variables for
  `go_output` and constants for generic `go`. One-off
  `generate --language <lang> --out <path>` and configured `generate` entries
  with `package`, `namespace`, and `class` options.
- **One-command workflow**: `add` creates tags, manifest entries, locale
  entries, and translations and refreshes generated files; `set` and
  `export`/`import` modify translations; `update` syncs usage locations,
  incrementally refreshes the SQLite location index, scaffolds locales, and
  regenerates all targets; `generate` regenerates interfaces; `watch` polls
  Go source metadata and refreshes incrementally when it changes; `status`
  summarizes catalog health.
- **Fail-closed validation (`ai18n check`)**: manifest schema/seed/tag/slot
  integrity, `locale_codes` key/value validation, locale completeness and
  unknown tags, primary-locale source equality, `en*` CJK guard
  (case-insensitive), Go format-verb count/order, brace placeholder
  (`{name}`/`{count}`) count/order, stale manifest locations and generated
  files, unknown `M_*` variables, and raw literal calls. Unused messages are
  reported.
- **Hardcoded-copy scanner (`ai18n scan`)**: errors for definite raw
  `i18n.M("literal")` calls (`raw_i18n_literal`, reported errors exit `1`; not suppressible by `scan_ignore_kinds`/`scan_allowlist`) and warnings
  for suspected hardcoded user-facing text (`jsx_text`, `jsx_attribute`,
  `js_dialog`, `js_toast_message`, `go_error_text`, `go_http_error`,
  `go_response_message`, `python_error_text`, `python_http_error`,
  `python_response_message`). Warnings exit `0` unless `--strict`. `--json`
  prints `ScanReport {root,files,errors,warnings,ignored}`; text output prints
  `ai18n: scan files=N errors=N warnings=N ignored=N` plus indented
  `file:line: severity: message "text" (suggest: ai18n add "...")`. Ignore rules:
  line/previous line `ai18n-ignore`, file header `ai18n-ignore-file` (first
  2 KB), shared `ignore` and directory `.ai18nignore`/`ai18nIgnore` rules,
  scanner-only `scan_ignore` paths/prefixes/globs/trailing `/**`, built-in
  skipped directories and test/generated files; `scan_dirs` chooses scan roots.
- **SQLite variable-location index with byte offsets and metadata-based
  incremental scanning**: `ai18n update` maintains
  `backend/i18n/locations.sqlite` (config `locations_db`; pure-Go
  `modernc.org/sqlite v1.64.0`) with tables
  `indexed_files(file, sha256, size, mtime_ns, scanned_at)` and
  `message_locations(tag, variable, source, file, line, start_byte, end_byte)`,
  primary key `(tag, file, start_byte)`, and file/line/byte and variable
  indexes. `ai18n update` first compares each scanned Go file's `size` and
  nanosecond `mtime_ns` with `indexed_files`; matching metadata reuses stored
  rows without reading content. Otherwise it reads the file and computes
  SHA-256: the same hash (metadata-only change, for example `touch`) keeps
  rows and updates metadata; changed or new content is re-parsed and replaces
  that file's rows; deleted files' rows and `indexed_files` entries are
  removed (unknown variables are validated before the database commit). Each
  row's `line` is 1-based and `start_byte`/`end_byte` are 0-based byte offsets
  in the UTF-8 file covering the full `i18n.VarName` selector expression for
  direct agent edits. An edit preserving both size and nanosecond mtime is not
  observed by metadata comparison until metadata changes; `ai18n check`
  remains a full independent AST scan. `ai18n locations
  [--tag|--variable|--source|--file] [--json]` returns
  `file:line<TAB>start-end<TAB>tag<TAB>variable<TAB>source` rows (or a JSON
  array with `start_byte`/`end_byte`) and errors with
  `run "ai18n update" first` until the index exists. `add` does not sync the
  index; WebAssembly builds stub it out.
- **Live incremental watch (`ai18n watch`)**: `ai18n watch [--interval
  <duration>] [--once]` runs an initial update, then polls the metadata
  (relative path, size, nanosecond mtime) of scanned Go files at the interval
  without reading file content each tick, and runs `update` (incremental
  SQLite refresh for changed files, manifest locations, generated files)
  whenever the metadata signature changes, printing `ai18n: updated manifest
  messages=... usages=... vars=... new_tags=...` per update and stopping
  cleanly on SIGINT/SIGTERM. Metadata polling is used on every platform
  instead of fsnotify/inotify OS events (the same air-style `poll = true`
  trade-off), keeping watch usable across Windows, Docker Desktop, and WSL2
  `/mnt/c` boundaries where native event propagation is unreliable. The
  interval defaults to config `watch_interval` or `30s` and is bounded to
  `100ms..24h`; invalid values are usage errors (exit `2`) and config
  validation rejects out-of-range values. Metadata polling can miss edits that
  preserve both size and nanosecond mtime until metadata changes. Verified on
  macOS and Linux; Windows binaries are built and published, but Windows
  runtime/watch behavior is not yet tested (documented as unverified).
  Library: `DefaultWatchInterval` (`30s`), `MinWatchInterval` (`100ms`),
  `MaxWatchInterval` (`24h`), `ValidateWatchInterval`,
  `Manager.Watch(ctx, interval, onChange)`, and `Manager.WatchInterval`.
- **Three tested full-stack examples** under `examples/` with clear
  `backend/` + `frontend/` layouts, each using an auto-discovered `ai18n.yaml`,
  the default seed `ai18n`, and six locales (`en-US`, `fr-FR`, `it-IT`,
  `ja-JP`, `ko-KR`, `zh-CN`):
  - `examples/vue/` — Go backend (`backend/i18n` runtime glue, generated
    `MessageKey` variables, handler, tests, committed `locations.sqlite`) +
    Vue 3 frontend (`createI18n`/`provideI18n`/`useI18n`).
  - `examples/react/` — Python backend (`backend/app` generated constants,
    shared `runtime.py`, Flask/FastAPI/Django adapters, `unittest` suite) +
    React frontend (`I18nProvider`/`useI18n`).
  - `examples/angular/` — JavaScript/Node.js backend (`node:http` server,
    generated ESM constants, runtime, `node:test` suite) + Angular frontend
    (`@Injectable` `I18nService`).
  `make example-check` and CI validate all three and run their Go, Python, and
  Node tests.
- **Translation table round-trip**: `export` writes CSV (tab-separated for
  `.tsv` paths); `import` parses CSV/TSV strictly and atomically validates
  before writing, skipping blank cells, validating placeholders and format
  verbs, and reporting ignored columns.
- **Comprehensive documentation**: five README languages (`README.md`,
  `README.zh-CN.md`, `README.ja.md`, `README.ko.md`, `README.es.md`); split
  English guides under `docs/` (`README.md`, `configuration.md`, `cli.md`,
  `technical.md`, `codegen.md`, `integration.md`, `translation-tables.md`,
  `faq.md` runtime Q&A); `TUTORIAL.md`; `npm/README.md`; `agents/README.md`
  with drop-in templates (`templates/AGENTS.md`, `templates/cursor-ai18n.mdc`)
  and workflows (`workflows/add-message.md`, `scan-hardcoded.md`,
  `batch-translate.md`) for Claude Code, Cursor, and Codex; `CONTRIBUTING.md`;
  `SECURITY.md`.
- **Distribution across GitHub Releases, Go, npm/WASM, and source**:
  - Static (`CGO_ENABLED=0`) precompiled binaries for nine platforms
    (`linux/amd64`, `linux/arm64`, `linux/armv7`, `linux/386`,
    `darwin/amd64`, `darwin/arm64`, `windows/amd64.exe`,
    `windows/arm64.exe`, `freebsd/amd64`) as raw executable assets and as
    `.tar.gz`/`.zip` archives containing the binary, `LICENSE`, and
    `README.md`, with `checksums.txt`.
  - `go install github.com/FachengG/ai18n/cmd/ai18n@latest` with Go 1.27+.
  - npm package `@good4everyone/ai18n` (scoped because npm rejects bare `ai18n`
    as similar to the existing `a-i18n`; the installed command remains `ai18n`): CLI launcher (`npm/bin/ai18n.cjs`) that downloads the
    matching release binary, verifies SHA-256 against `checksums.txt`, caches
    it (`AI18N_BINARY`, `AI18N_CACHE_DIR`), and executes it; plus a
    JavaScript/TypeScript API over a Go-compiled WebAssembly core
    (`loadAi18n`, `constants`, `tagForSlot`, `slotForTag`, `messageVarName`,
    `localeCode`, `randomSeed`, `Ai18nError` codes; `index.mjs` + `index.d.ts`;
    Node 18+ and browsers). Built/tested/packed with `make wasm`,
    `make npm-test`, and `make npm-pack` (`npm/scripts/package-js.sh`); the release
    workflow publishes the package to npm.
  - Source builds for any Go-supported CPU/OS: `git clone && make build`,
    `CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go build -trimpath`,
    `make dist`, `make wasm`.
- **Test suite and lint hygiene**: black-box library tests under
  `tests/catalog_test.go`, end-to-end CLI tests under `tests/cli_test.go`,
  example runtime tests in `examples/vue/backend/i18n/i18n_test.go`,
  `examples/react/backend/tests/test_runtime.py`, and
  `examples/angular/backend/server/test.mjs`, Node tests under
  `npm/test/*.test.mjs`, race-enabled `go test -race -cover ./...`, and
  golangci-lint-clean code.
- **Dependencies**: `github.com/FachengG/handyid v1.0.3`,
  `github.com/mozillazg/go-unidecode v0.2.0`, `gopkg.in/yaml.v3 v3.0.1`, and
  `modernc.org/sqlite v1.64.0`; Go 1.27+.
