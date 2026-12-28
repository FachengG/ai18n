# Changelog

All notable changes to `ai18n` are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.1.1] - 2026-12-28

### Added

- **Check JSON contract fields and diagnostics:** `ain check --json` now
  includes `ok` (`true` exactly when `violations` is empty), `go_usages`
  (same value as the legacy `usages` field, clarifying that it counts Go usage
  locations only), `stale_locations` (always present, `0` when clean), and `generator_version`
  (the effective provenance version used for generated headers). `ain check`
  also accepts `--verbose` to print individual stale-location lines in human
  output. Freshness comparison continues to ignore only the provenance
  `version=` token, now documented in both CLI docs and the FAQ.
- **Compact stale-location reporting:** human `ain check` output collapses
  multiple stale manifest location violations into one
  `manifest has N stale location entries (run "ain update")` summary line;
  `--verbose` restores per-entry details and `--json` keeps the complete
  `violations` array. Single stale entries keep their detailed line.
- **Provenance version pinning diagnostics:** new optional `generated_version`
  config field pins the version token in generated file provenance headers for
  local or private rebuilds (validated as a single non-empty token without
  whitespace or control characters). `doctor --json` and `status --json`
  expose `generator_version`, `generator_version_source`
  (`config:generated_version`/`cli`/`default`), `cli_version`, and
  `generated_version_pinned`, and `doctor` adds a hint when the pinned version
  differs from the running CLI binary version; `doctor --json` continues to
  report the effective provenance version as `version`.
- **Configurable generated-file patterns:** new optional
  `generated_file_patterns` config array accepts `path.Match` globs matched
  against base names and project-root-relative paths (for example `*.gen.ts`,
  `*_connect.ts`). Matching files are skipped by `ain scan` and
  `frontend_source_dirs` usage scanning in addition to built-in generated
  suffixes and configured ai18n outputs.
- **Update changed-file report:** `ain update` summary output now includes
  `changed=N` (and `--quiet` keeps showing that summary line); `--json` and
  `watch --json` reports include `changed`, always-present `changed_files`,
  and `provenance_only` (true when every changed file differs only in its
  provenance version header; the human summary then appends
  `(provenance version header only)`). `added` is always emitted as a JSON
  object (`{}` when none), and `stale_locations` is always emitted in
  `check --json` (`0` when clean) for a stable schema.
- **Compact structured `update --quiet --json`:** `--quiet` can now be combined
  with `--json`; it emits the compact structured update report (`messages`,
  `usages`, `vars`, `added`, `changed`, `changed_files`, `provenance_only`)
  without the full `generated` path array.

### Changed

- **handyid v1.0.9 upgrade:** dependency upgraded from handyid v1.0.8 to
  v1.0.9. ai18n now uses `NewPlainChecked`, `GeneratePlainSeed`,
  `BasicMinLength`/`BasicTotalSlots`, and `InspectSeed`/`SeedInfo`; plain Basic
  seed and tag outputs are unchanged (existing catalogs keep the same tags).
  `NewTagCodec` now rejects seeds with leading or trailing whitespace
  (`ErrSeedWhitespace`) and rejects control characters (for example newlines)
  in seeds; plain seeds are otherwise accepted verbatim (interior spaces remain
  valid).
- **Plain seed diagnostics terminology:** `init --json`, `doctor --json`, and
  `status --json` now report `seed_kind: "plain"` (previously `"legacy"`) for valid plain Basic
  seeds; `seed_profile` remains `"basic"` and invalid or unsupported seeds
  remain `"invalid"`.
- **README and example refresh:** added a License section to all five generated
  READMEs (short MIT line), added a first-line `ain` abbreviation comment to
  every fenced code block in every README containing code blocks (localized in
  translated READMEs), and refreshed example copy to positive text
  (`Hello World`, `Thank you`, `/hello`, `HelloButton`, `HelloNotice`, etc.)
  replacing loan-repayment and overdue-invoice examples across docs, tests,
  and examples. The supported-stack section records real-world adoption by two
  private Vue 3 + Go projects (full catalog migration completed efficiently) and
  notes that legacy migration suits AI-agent-assisted workflows, that Vue 3 +
  Go has been migrated end to end with good efficiency, and that other stack
  combinations still need more real-world data points before being marked
  validated.
- **Documentation alignment:** updated current handyid version references to
  v1.0.9, documented the new config/report fields and provenance-version
  behavior, and documented `generated_file_patterns` in scanner and frontend
  scanning docs.

## [1.1.0] - 2026-12-28

### Added

- **Flexible `message_keys` allowlists and entry-subset filters:**
  `generate[].message_keys` accepts a comma-separated string or a YAML/JSON
  list of strings (an explicit empty list such as `[]` fails with
  `message_keys must not be an empty list`; omitted or empty-string forms mean
  no filter) containing semantic-key/tag exact values or `path.Match` globs
  (`*` selects all; matched against both semantic key and tag, combined with
  `message_namespace`/`message_scope` via AND). New
  `generate[].message_keys_file` (plus `ain generate --message-keys-file`)
  reads one-or-more comma-separated patterns per line from a
  project-root-relative file (blank lines and `#` comments ignored;
  comment-only/empty files error; mutually exclusive with `message_keys`),
  and one-off `ain generate --message-keys` accepts the inline form. This
  keeps long entry allowlists reviewable and allows a `locale_json_keyed`
  entry slice of a shared namespace (for example `core` with
  `message_keys: "entry.*"`) without moving keys between namespaces.
- **Stale generated-variable retag hints:** when `ain check`/`update` or the
  frontend scanner finds an unknown generated variable shaped like
  `EN_<old-tag>_<slug>` and the manifest has a message with the same locale
  code and slug under a new tag, the fail-closed error appends
  `(did you mean EN_<new-tag>_<slug>? the catalog seed changed; generated
  variable names use the new tag)` (sorted candidates when multiple).
  Unrelated unknown variables keep the exact previous error text.
- **Quiet update output:** `ain update --quiet` prints only the summary line
  and suppresses the per-target `generated ... interface -> ...` listing;
  default output is unchanged and `--quiet` with `--json` is a usage error
  (exit 2).
- **Integration documentation and locale-alias tests:** documented the Vite
  JSON-entry recipe for per-namespace `locale_json_keyed` chunks (Rolldown/Vite
  input entries, root-relative manifest keys, dynamic dev import, object-key
  obfuscator exclusion, formatter/linter exclusions), thin Vue runtime adapter,
  `en` → `en-US` base-language resolution in both Vue `resolveLocale` and Go
  `Normalize` (including `Accept-Language: en`), entry-subset pattern, and the
  generator pipeline; added end-to-end Go/Vue runtime locale-alias tests.
- **Go runtime ergonomics and self-contained `go_output`:** generated
  `go_runtime` now exports `Source(key)` as an alias of `Text(key)` (while
  `M(key)` remains the stable tag), with migration notes for apps that
  expected source text from `M`. `messages_gen.go` now includes a minimal
  `MessageKey` type when no compatible `go_runtime` target or handwritten
  runtime file defines one (and omits it when another generated/handwritten
  file in the same package does), while `go_runtime` correspondingly omits
  its own `MessageKey` type when a non-test Go file in the same directory
  already declares one, so `go_output` compiles on its own and packages do
  not get duplicate declarations.
  Documented `Messages()`/`Catalog()`/`CatalogForScope()`/`CatalogKeyed()` as
  extension hooks for custom pattern/fragment/label adapters.
- **Vue runtime global fallback and plugin:** generated Vue runtime exports
  `setGlobalI18n(i18n)`, `clearGlobalI18n()`, and
  `createI18nPlugin(i18n)` (`app.use(...)` provides the plain injection key,
  or both reactive and derived plain keys for a reactive context, and sets
  `$t`/`$i18n` globals); `useI18n()`, `useReactiveI18n()`, and `I18nT` prefer
  injected providers over the configured global fallback for tests or
  standalone mounts.
- **Automatic exclusion of generated outputs from scans:** configured
  `go_output` and `generate[].output` paths are skipped by Go source
  discovery, frontend usage scanning, `ain scan`, and the locations
  index/update/watch without requiring `ignore` patterns; freshness
  validation of generated outputs is unchanged.
- **Release version lockstep checks:** `scripts/ai/check_release_matrix.py`
  now verifies `npm/package.json` matches the latest `docs/CHANGELOG.md`
  version and accepts `RELEASE_VERSION=vX.Y.Z` to verify the release tag; the
  release workflow validates tag/package/changelog agreement before building.
- **Deterministic shuffled output ordering:** catalog-derived generated
  outputs now use a deterministic SHA-256 key/tag shuffle instead of
  lexicographic or source sorting: generic codegen targets, `locale_json` /
  `locale_json_keyed` JSON objects, `namespace_manifest` nested locale maps,
  `.i18n` bundle/split files, and legacy JSON locale files keep the same
  relative order across all locales/languages and regenerations (canonical
  locale hashes stay sorted/canonical). Adding new messages does not reorder
  existing entries.
- **Automatic semantic key backfill:** messages without a `key` now get a
  deterministic source-slug key on write paths (`ain add`, `ain update`,
  `ain convert`); collisions with a different source+context append a stable
  `_<8hex>` suffix, existing keys are preserved, and auto-derived keys keep
  source-based generated variable slugs (including original Unicode where
  supported) so existing generated references stay stable. Bare source+context
  inputs reuse an existing message even when it already has a key (keeping
  repeated bare adds idempotent); ambiguous multiple matches fail with
  `source ... with context ... matches multiple messages; pass --key to select
  one`.
- **All-locale translations in generated hover comments:** generated comments
  for `messages_gen.go` and every codegen target that emits message comments
  (Go, Python, JavaScript, TypeScript, React, Vue, Angular, Rust, PHP, Java,
  C#, Ruby, Kotlin) append `Translations: en-US="..."; zh-CN="..."` for the
  primary source and every locale translation in primary-first / configured
  `locale_order` / sorted order. `ain set`, `ain import`, and
  `ain new-locale` refresh generated outputs so hover comments and freshness
  stay consistent.
- **Metadata comments annotate every entry:** `metadata_comments` now defaults
  to `compact`, emitting one single-line `# ai18n key="..." scope="..." ...`
  comment for every message carrying metadata (frontend, backend, unique, and
  duplicate entries alike); `duplicates` is a legacy alias of `compact`, `all`
  emits multi-line fields for all metadata entries, and `off` disables them.
- **Scanner skips `<code>`/`<pre>` content:** HTML/JSX inner text of `<code>`
  and `<pre>` elements (for example `<code>POST</code>`) is masked before
  hardcoded-copy scanning so code samples and format placeholders are not
  reported as user-facing copy; documentation includes a starter full-stack
  `scan_ignore_kinds`/`scan_allowlist` recipe.
- **CLI root help command-name clarification:** root help states that the
  installed command is `ain` while `ai18n` is the program name shown in help,
  usage, version, and error output; batch-add docs note that translation maps
  must omit the primary locale.

### Changed

- **Seeds are user-provided plain strings with handyid Basic mode only:**
  `ain init --seed <seed>` accepts any non-blank plain seed string and
  `--random-seed` generates a random plain seed string (32 lowercase hex
  characters); the resolved seed is stored in config and `manifest.json` and
  tags regenerate deterministically from `(seed, slot)` within this Basic seed
  system. Catalog tags only need to be short deterministic identifiers that are
  hard to mistype; seeds are not secrets and no cryptographic unpredictability,
  checksum, or signature features are used.
- **CLI self-identifies as `ai18n`:** help title, usage lines, error/status/log
  prefixes, version output (`ai18n <version>`), and `--json` `name`/`usage`
  metadata now say `ai18n`. The installed command remains `ain` (the legacy
  `cmd/ai18n` wrapper produces identical output), and shell completion
  registration remains for `ain`.
- **`InspectSeed`/doctor/status seed diagnostics are Basic-only:**
  `seed_kind` is `legacy` or `invalid`, `seed_profile` is `basic` or `invalid`,
  and `seed_min_length`/`seed_max_length` are 4/12 with
  `seed_checksum`/`seed_readability`/`seed_cryptographic` always `false`.

### Fixed

- **Frontend runtime keyed-catalog fallback:** generated React and Angular
  runtimes now fall back to the raw semantic-key catalog entry after the
  resolved tag lookup, matching the documented parity with Vue for
  `locale_json_keyed` catalogs.
- **Locale tag primary-subtag validation:** locale tags now require a 2–3
  ASCII letter primary language subtag (digits are rejected, for example
  `12-US`/`e1-US`); optional following subtags remain 1–12 alphanumeric
  characters (`zh-Hans-CN`, `en-419`).
- **Empty `.i18n` bundle initialization:** `ain init --locale-format i18n
  --locale-layout bundle` now leaves an empty zero-message catalog that passes
  an immediate `ain check` (`locales=en-US`) instead of reporting a missing
  source locale; adding the first message persists the locale normally.
- **Go snake_case semantic-key literal false usages:** automatic semantic-key
  backfill produces underscore-only snake_case keys (for example
  `currency_market` from `Currency Market`) that routinely equal Go
  JSON/API field-name string literals. Go source extraction no longer treats
  `_` alone as a context-free distinctive delimiter: underscore-only keys now
  require an explicit i18n lookup call (`TranslateKey`/`Translate`/`T`), a
  `key`-named composite field, or a `key`-named variable/assignment target,
  while keys containing `.`, `-`, `/`, or `:` keep context-free matching and
  explicit lookup calls still count. This prevents inflated `usages`/`used`
  counts and false manifest `locations` entries; the SQLite extraction
  fingerprint is bumped so existing indexes reparse automatically, and
  existing catalogs should rerun `ain update` to refresh polluted locations.
- **Frontend scan scope filtering:** `ain check` frontend scanning now ignores
  messages whose scope is explicitly `backend` when building its identifier and
  semantic-key maps. Backend-only keys no longer inflate
  `frontend_dynamic_usages`, mark backend messages `used` from frontend
  literals, or mask unknown frontend key violations (for example after
  automatic semantic key backfill added keys to backend messages).
  Frontend scanning also skips `_pb.ts`/`_pb.js` generated protocol files as
  documented; behavior for `frontend`, `shared`, and unset-scope messages is
  unchanged.
- **Scanner generated Go file noise:** `ain scan` now skips Go files carrying
  the standard `// Code generated ... DO NOT EDIT.` header before the package
  clause (for example protobuf, Connect, or sqlc outputs) instead of reporting
  their error strings as hardcoded copy. Only hardcoded-copy scanning is
  skipped; `ain check` freshness and reference checks are unchanged.
- **Scanner date/time format false positives:** `ain scan` no longer reports
  date/time format tokens (`YYYY-MM-DD`, `MM/YY`, `YYYY-MM`, `HH:mm`,
  `YYYY年MM月`, and similar placeholder templates) in JSX/Vue text or string
  attributes as hardcoded user-facing copy; real copy warnings and ignore rules
  are unchanged.

### Removed

- **HandyID Structured Seed and seed profile support:** handyid Structured
  Seeds (`HIDSEED1...`), Enhanced/checksum and readability profiles,
  Cryptographic mode, producer signatures, `--seed-profile`,
  `RandomSeedWithProfile`, and the npm/WASM `randomSeed(profile)` argument are
  removed; structured seed values are rejected with a clear
  `unsupported catalog seed` error. Projects that previously used a handyid
  Structured Seed must choose a plain seed string and regenerate their tags.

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
