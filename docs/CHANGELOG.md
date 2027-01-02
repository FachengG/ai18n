# Changelog

All notable changes to `ai18n` are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.3.0] - 2027-01-02

### Added

- **Normative i18n conventions per language/framework:** new
  [`docs/conventions.md`](conventions.md) documents the two-way contract
  (catalog owns copy; code uses generated constants/semantic keys through the
  stack runtime), placement map, canonical vs rejected call shapes, scanner
  boundaries (best-effort migration aid—not a license for arbitrary dynamic
  copy), per-stack rules for Go, Python, JavaScript/TypeScript, React, Vue,
  Angular, Swift/Apple, Rust, PHP, Java, C#, Ruby, Kotlin, and resource
  targets, plus a PR review checklist. It also maps borrowed practices (BCP 47/CLDR,
  gettext context/comments, ICU-style full sentences and plural variants,
  Intl/CLDR value formatting, CSV/TSV translation pipelines, adapter-only
  frontend/native libraries, terminology/glossary ownership) and defines a
  project-control model (ownership, single pipeline, CI gates, change/rollout
  control, exception register, release hygiene) that explicitly bans parallel
  native i18n catalogs. Agent templates/workflows (absolute links in copied
  templates) and the frameworks/technical guides link to it.

- **Scanner follow-up #15 (maps, JSX fallback, ternary/logical subjects, parse errors, Vue blocks, mixed text, escapes):** `Map`/`Set` bindings assigned after declaration (`let late; late = new Map(...)`) and reassigned bindings (`let m = new Map(...initial); m = new Map(...second)`) are tracked, reporting the later and earlier values when used with a language lookup/condition. JSX parsed through grammar fallback in `.js`/`.mjs`/`.cjs` (and Vue `<script lang="jsx">`/`"tsx"`) now applies the generic JSX attribute/text rules. Nested non-language ternary branches inside a language-conditioned ternary report their literals as `js_language_ternary` (JS and Vue template expressions) without double-reporting nested language ternaries. Either operand of `||`/`??` counts as a locale subject for comparisons, derived bindings, array checks and Map lookups. `js_parse_error` findings now point at the real error offset in the original file with file-relative message coordinates and no internal `#template`/`#script0` wrapper paths; malformed or unterminated mustaches (`{{ foo( }}`, unbalanced braces, missing `}}`, unterminated literals; invalid statement-like `{{ ... }}`/bound expressions) yield a parse error instead of being silently dropped. Self-closing `<script ... />`/`<style ... />`/`<template />` Vue blocks are treated as skipped empty blocks so following `<script setup>` code is still parsed; Vue slot (`#`/`v-slot`) destructuring defaults and `v-for` `in`/`of` alias patterns parse cleanly, and Vue template assignments/`??=`/`||=`/`&&=` container receivers plus order-aware binding lookups are tracked. Static JSX/Vue text runs adjacent to `{...}`/`{{ ... }}` interpolations are reported as `jsx_text`. All scanner rules (language, generic, and Go/Python/Swift) use shell-safe `ain add` suggestions; language-rule string/template literals use decoded values for finding text, and technical/code filters classify decoded text so escaped `zh-CN`/`USD`/`GET`/`HH:mm` are filtered like unescaped values (decoded `$`, backticks, quotes and control bytes are quoted so the command round-trips through `/bin/sh`, except a decoded NUL which cannot pass through argv and is rendered as visible `\0`; tagged templates stay raw, while generic copy rules keep raw finding text and use the same shell-safe suggestion quoting) (`\u00e9` -> `é`, `\'` -> `'`, `\x41`/`\u{...}`/surrogate pairs decoded; escaped-only `\${...}` remains literal copy). Docs updated across technical, CLI, corpus README, and CHANGELOG.

- **Scanner/frontend follow-up #16 (actual-use feedback):** regex character
  classes/escapes (`[\da-f]`, `\d`) are no longer treated as locale codes;
  single-letter locale-subject heuristics no longer leak through member chains
  (`p.keyPrefix`, `p.localeKey`), while exact language-named members
  (`p.locale`, `e.lang`) remain subjects; logical branch literal collection ignores
  comparison operands (no more `ARGON2ID` false positive); function/arrow
  parameter defaults and Vue slot/v-for destructuring defaults are scanned;
  `v-pre` template subtrees are skipped; `js_parse_error` message columns count
  Unicode runes while byte offsets stay UTF-8; technical mixed-text fragments
  (`bp/`, `bp ·`, `B · v`, `· v`, `(v`, masked `ldr_••••`) are filtered from
  `jsx_text` while copy runs (`Hello`, `已保存`, `条记录`) remain; hoisted
  functions conservatively see later same-file assignments. Frontend usage
  scanning now scans string literals inside template interpolations, recognizes
  bounded dynamic template-literal and `+` concatenation key prefixes
  (`t(\`sync.lifecycle.${state}\`)`, `t("views.report." + period)`, including
  trailing-dynamic operands, helper returns, and Vue bound-attribute
  expressions) with scope-aware inline literal-union/literal-only-ternary
  narrowing (mixed ternaries and comments/object literals fall back to the
  wildcard), protects matching and `message_keys`/`message_keys_file`-selected
  messages from unused/prune, and updates doctor prune hints. Technical
  mixed-text filtering keeps single-character CJK copy and copy-like short
  word pairs (`OK/No`) while filtering unit/entity fragments. Conventions
  document bounded dynamic-key rules, narrowing limits, per-run mixed-text
  reporting (compose full catalog sentences manually), and the `v-pre`/rune-column
  boundaries.

- **Scanner/frontend follow-up #17 (actual-use feedback):**
  Vue `{{ ... }}` interpolations and copy-like bound attributes/directives
  (`:text`, `:title`, `:aria-label`, `v-text`, ...) now report literal-only
  rendered copy—including literal-only ternaries—as `jsx_text`/`jsx_attribute`
  while technical `:id`/`:class`/`:key`, `t(...)` calls and generated constants
  stay silent. Bounded dynamic key matching drops the arbitrary minimum static
  length so single-character static segments (`` t(`x.${v}`) ``) protect `x.*`
  (leading wildcards remain rejected), recognizes parenthesized static
  operands/groups and dynamic operands in `+` chains
  (`t(("views.report.") + period)`, `t(("views." + "grouped.") + period)`), and
  unannotated `const` literal/literal-only ternary initializers narrow dynamic
  keys (parentheses/`as`/`satisfies` transparent; `let`/`var`, non-literal typed
  initializers and `defineProps`/`ref` generics keep wildcard fallback).
  Frontend usage scanning now uses the parser-backed Vue splitter: only
  scripts and executable template expressions are scanned, so prose, HTML
  comments, `<pre>`/`<code>` samples and `v-pre` subtrees no longer protect
  dynamic keys (static template attributes retain only exact known
  semantic-key metadata such as `I18nT keypath`/`data-key`); `v-pre` on HTML void elements (`<img v-pre>`,
  `<input v-pre>`, `<br v-pre>`) skips only that start tag. Single-letter-root
  locale subjects retain explicit language-named members under indexing/accessor
  calls (`p.languages[0]`, `p["languages"][0]`, `p.languages.at(0)`, `q.lang[0]`,
  `q.locale.code`) while `p.keyPrefix`/`p.localeKey` stay silent. Mixed-text
  classification filters lowercase common health/fitness units (`min`, `hr`,
  `bpm`, `kcal`, `mi`, `ft`, `ml`, `spm`, `mg`, `yd`, `lb`, `oz`) while
  preserving ambiguous uppercase/title-case variants (`HR`, `Mi`, `ML`) as copy
  (follow-up #18 later also filters unambiguous lowercase-starting spellings
  such as `mL`).
  Prune-safety hardening: concatenation chains handle comments/trivia,
  non-interpolated static backtick operands, escaped static literals,
  parenthesized `as const`/`satisfies` operands, conditional precedence, and
  parenthesized groups after control statements; type-assertion suffix
  validation rejects trailing runtime comma/conditional/operator tails, supports
  chained assertions (including unparenthesized static operands and generic
  type arguments with commas)/conditional types without letting
  generic-internal `extends` strip runtime ternaries,
  angle-aware ternary question lookup and hex/exponent truthiness, and comma
  expressions use the last operand; nested-function `var` uses the innermost
  function scope (including computed/literal method names); Vue template-local
  bindings (v-for aliases, slot props, arrow/local declarations) resolve before
  setup bindings; unquoted JSX/TSX text (including JSX in `.ts` fallback) is
  masked from declaration collection; style-only/custom-block `.vue` files no
  longer fall back to script scanning (bare snippets containing literal
  `<template>` strings still do); built-in key callers (`$t`, `obj?.t`, multiline
  receivers) stay active with custom callers; Vue/static copy-attribute suffix
  matching and unspaced concat unit suffixes are consistent. New project vocabulary extension
  config fields: `scan_mixed_units_add`/`remove`,
  `scan_copy_attributes_add`/`remove`, and `frontend_key_callers_add`
  (validated, optional, remove wins for token/attribute sets, empty config
  preserves defaults). New practical [`coding-i18n.md`](coding-i18n.md) guide
  covers key naming, message writing, canonical per-stack call sites,
  dynamic-key rules, reactivity/SSR, tests/CI, extensions, and PR checklist.
  Docs and conventions document const initializer narrowing, generic/props
  fallbacks, runtime-prefix helper opacity, test-only key behavior, Vue
  executable-only usage, and the new scan rules.

- **Offline agent docs via `ain agent-read` (and `agent_read` alias):** embedded
  standards/reference docs for coding agents with no project config or network
  required (`ain agent-read python-standard`, `js-standard`, `go-standard`,
  `vue-standard`, `react-standard`, 14 stack standards, framework aliases,
  `quickstart`, concise `config`, and full docs topics; `--list`/`--json`).
  Standards render focused guidance from embedded `conventions.md` with
  target Where/How/Forbidden rules, rejected patterns, checklist, CLI loop,
  bounded dynamic keys/project extensions, and minimal valid config examples;
  the root package exposes `AgentTopics`, `AgentTopicIndexInfo`,
  `AgentTopicIndex`, `AgentTopic`, `AgentDocument`, `AgentReadDocument`,
  `AgentIndexMarkdown`, and `NormalizeAgentTopic` for Go embedders; index
  pseudo topics (`index`/`list`/`help`/`agent-docs`) and normalization
  (`_`/case/trailing `/`/`.md`/`docs/` prefixes) are supported.

- **Strict hierarchical dotted semantic keys (convention):** all new catalog
  keys must be dotted paths with at least two lowercase snake_case segments
  (`domain.purpose`, preferably `domain.feature.purpose[.variant]`), even for
  one-word labels (`yes` -> `default_language.yes`/`common.yes`); bare keys,
  camelCase/mixed segments, source slugs, and trailing numeric keys are
  prohibited. `docs/conventions.md`, `docs/coding-i18n.md`, agent templates,
  and `ain agent-read` standards/checklist state the rule and require explicit
  `--key` on `ain add`; CLI examples use dotted keys.

- **Scanner/frontend follow-up #18 (actual-use feedback):**
  Vue `<pre>`/`<code>` executable mustache/bound expressions still count for
  frontend key usage while copy findings stay skipped as code samples; Vue
  `v-for`/slot locals shadow setup bindings only inside their element subtree
  and destructuring defaults evaluate in the outer scope; escaped static
  segments in interpolated template-literal dynamic keys decode JS
  `\xHH`/`\uHHHH`/`\u{...}` escapes and line continuations; unannotated
  `const` initializer narrowing handles multiple declarators, static
  no-substitution template literals, and escaped string literals; Vue
  concatenated lowercase hyphen/underscore identifier fragments (`row-`,
  `-suffix`) are filtered as technical; health/fitness units
  (`mmHg`/`rpm`/`spO2`/`mmol`/`reps`/`sets`) and compound ratio units
  (`min/km`/`mL/kg/min`/`mmol/L`) plus unambiguous lowercase-starting
  mixed-case spellings (`mL`/`dL`/`mmHg`) are filtered while ambiguous
  uppercase/title-case variants (`HR`/`Mi`/`ML`) stay copy; Vue template
  literals that are only interpolation wrappers (`` `${cond ? 'Yes' : 'No'}` ``)
  report their nested literal-only ternary branches.

- **Strict-key diagnostics follow-up 21 (provenance-safe read-only rule):**
  removed the source-hash heuristic for explicit `default.*` legacy keys; the
  reserved namespace remains enforced for new explicit keys/renames, while
  `check --json`/`doctor --json` validate key grammar only so auto-derived keys
  do not become false nonconforming diagnostics after `ain edit-source` or
  `key_max_length` changes. Added regression tests for edit-source stability,
  `key_max_length` changes, and legacy/default write-time policy.

- **Strict-key diagnostics stability and follow-up 20 polish:** nonconforming
  key diagnostics are always present in `check --json`/`doctor --json` (`0`/`[]`
  when clean); the reserved `default.` namespace is enforced at write time for
  new/renamed explicit keys, while read-only diagnostics validate grammar only
  (auto-derived keys remain stable across `edit-source`/`key_max_length` changes
  and explicit legacy `default.*` keys are not heuristically reclassified);
  `--batch-file` prefers existing file paths even when they start with
  `[`/`{`; `agent-read` cleans interior `./`/`..` path segments and maps
  embedded agent doc paths; library `ai18n.New` legacy-compatible default
  (`StrictKeys=false`) and opt-in `strict_keys: true` / `AllowLegacyKey`
  are documented and pinned by tests.

- **Strict semantic-key CLI enforcement, inline batch JSON, and agent-read
  path normalization:** new `Manager.StrictKeys` / config `strict_keys`
  (CLI default true) rejects invalid explicit semantic keys and tag-targeted
  batch renames unless `AddOptions.AllowLegacyKey` / `ain add
  --allow-legacy-key` is passed. The strict grammar requires at least two
  dot-separated `[a-z][a-z0-9_]*` lowercase snake_case segments and no trailing
  word+digits final segment (`label1`/`trailing1`; underscore-separated numbers such as `step_2` are allowed). Omitted `--key` and backfill now auto-derive conforming
  `default.<source_slug>` keys while preserving source-slug variable names;
  existing legacy keys remain readable. `CheckReport` and `DoctorReport` expose
  `nonconforming_key_count`/`nonconforming_keys`, and `ain doctor` adds a
  non-fatal migration warning with tag-targeted batch-rename guidance.
  `ain add --batch-file` now accepts inline JSON arrays/objects/NDJSON as well
  as a file path or `-` stdin. `agent-read` normalization strips leading
  `./`/`.\` relative prefixes (for example `./docs/coding-i18n.md`).

- **Follow-up 22 (collision-key identifier stability and offline agent-doc
  gaps):** generated collision keys now rehash with `#n` until the hash suffix
  mixes digits and lowercase `a`–`f` letters (and is unused), and generated
  identifier slugs strip such mixed collision suffixes (`_<8 lowercase hex>`,
  6/7 hex with a one-rune base for `key_max_length` 8/9) from
  non-source-derived `default.*` remainders, unless the remainder matches a
  source-derived key for any allowed `key_max_length` (8..64). `ain edit-source`
  therefore keeps collision-suffixed generated variable names stable (including
  identities whose first hash slice was all digits or all letters), and
  `key_max_length` collision variables omit the hash. Date/number endings
  (`_20240101`), pure-letter hex words (`_deadbeef`), and source-matching
  truncated keys keep identifiers; because matching is structural (no stored
  provenance), explicit legacy `default.*` keys ending in mixed hash-like
  suffixes are stripped the same way, mixed lookalike endings such as
  `_2024abcd` and truncated mixed endings are treated structurally after
  `edit-source`, and older pure-digit/pure-letter collision hashes are left
  intact—prefer explicit semantic keys and migrate legacy `default.*` keys.
  `ain agent-read` normalizes `_` to `-` before embedded doc path mapping
  (`docs/agents/workflows/scan_hardcoded.md` resolves like the hyphenated
  path) and documents that the generic `AGENTS.md` template is the embedded
  offline template (other vendor-specific rule files are repository-only).
  Regression tests pin collision edit-source stability, mixed collision hash
  suffixes including all-digit/all-letter first hashes, collision variable
  naming under `key_max_length` limits 8/12/64, lookalike/truncated-key
  behavior (including the documented structural edit-source limit), reserved
  `default.*` batch-rename rejection, and underscore-variant embedded paths.

- **Follow-up 23 (`item_`-prefixed identifier stability and short-suffix
  limit gating):** non-source-matching `default.*` identifier remainders now
  also strip the conforming `item_` sanitization prefix when the inner slug
  starts with a digit or matches glued `word+digits`, so auto-derived keys for
  sources such as `x1`, `A1`, `v1!`, `data12`, `2024`, `1st place`, and
  `123abc` (plain and collision-suffixed) keep the same source-slug identifier
  across `ain edit-source` (including truncated and default-64 sanitized
  keys, which derive from the stripped key remainder). Short one-rune-base
  collision suffixes are recognized only at the configured limits that produce
  them (6-hex at `key_max_length` 8, 7-hex at 9), so lookalikes such as
  `default.a_abc1234`, `default.a_1a2b3c`, and `default.a_aabc123` are not
  stripped at default/limit-10 settings; changing from the limit that produced the short suffix (including 8↔9)
  after short-suffix collision keys exist can re-expose the suffix in
  generated identifiers (documented, keys unchanged). Structural caveats for
  natural `item_` source lookalikes (for example `Item x1`) after
  `edit-source` and explicit legacy `default.*` remainders looking like
  sanitized `item_` forms are documented. Regression tests cover the reported
  `item_` fixtures plus the collision variant and truncated/default-64
  sanitized cases, `key_max_length` 9 collision/identifier stability, the
  12→default transition, short-lookalike vectors, and explicit legacy
  `default.demo_ab12cd34` / pure-digit / pure-letter fixtures. The optional
  vendor-specific Cursor `.mdc` path-hint suggestion was intentionally skipped
  (generic agent template guidance only).

- **Follow-up 24 (persisted `identifier_slug` and truncated `item_` fix):**
  reserved `default.*` manifest messages now persist an optional
  `identifier_slug` field (validated as 1–64 Unicode letters/digits/underscore
  runes) capturing the generated identifier slug. Generated variables use it
  directly for targets accepting original Unicode, so `ain edit-source`,
  `key_max_length` changes, collision-hash transitions, and original Unicode
  source slugs (`zh-CN` `保存更改` → `CN_<tag>_保存更改`) keep identical
  identifiers. `ain add`/`update`/`convert`/`merge` backfill the field for
  `default.*` messages; `ain edit-source` and `ain set-source-locale` capture
  it before changing sources; key renames clear and recompute it. Legacy
  manifests without `identifier_slug` keep the structural remainder fallback
  (mixed digit/letter collision hash suffix stripping with 6/7-hex recognized
  only at configured limits 8/9, leading `item_` prefix stripping, non-sanitized
  source-matching truncated keys preserved). Leading `item_` stripping on the
  sanitized/glued-numeric fallback path now covers truncated keys (`data12`
  at limit 8 → `item_dat` → identifier `dat`; limit 9/10/12 cases likewise),
  while natural source slugs genuinely starting with `item_` (`Item foo bar
  baz` → `item_foo_bar`/`item_foo` when truncated) keep their prefix. Regression tests cover the Unicode fixtures and collision variant,
  the truncated glued-numeric matrix, natural `item_` truncated keys,
  persisted-field stability for former structural lookalikes, 8↔9 short-limit
  transitions, and legacy fallback unit rules. The optional
  vendor-specific Cursor `.mdc` path-hint suggestion remains intentionally
  skipped (generic agent template guidance only).

- **Follow-up 25 (schema_version 3 for `identifier_slug` and validation
  tightening):** manifests containing any `identifier_slug` field are now
  written with `schema_version: 3`; validation accepts schema versions `1`,
  `2`, and `3`, and older binaries that do not know schema 3 reject the
  manifest at the header instead of silently dropping `identifier_slug` and
  later renaming generated variables. `writeManifest` chooses `3` for
  `identifier_slug`, else `2` for `removed_slots`, else `1`. `identifier_slug`
  validation is tightened: reserved `default.*` keys only, lowercase Unicode
  letters/digits/underscore, at most 64 runes and 8 underscore-separated
  non-empty words (no uppercase, leading/trailing/double underscores, or
  overlong/wordy hand-edited values). Regression tests cover schema 3
  emission, invalid/overlong/non-default `identifier_slug` rejection, manifest
  persistence, `set-source-locale` preserving the field, batch key renames
  clearing and recomputing it, and truncated glued-numeric manifest
  `identifier_slug` persistence. The optional vendor-specific Cursor
  `.mdc` path-hint/guide suggestions remain intentionally skipped.

- **Follow-up 26 (schema-3 doctor compatibility warning and fixtures):**
  the published `1.2.0` release predates `schema_version: 3`
  (`identifier_slug`). `ain doctor` now emits a non-fatal compatibility warning
  when any message carries `identifier_slug` (or manifest schema 3 is present)
  and a pinned `generated_version` base semver is at or before `1.2.0`,
  paralleling the tombstone warning: `manifest uses identifier_slug
  (schema_version=...); ai18n releases up to 1.2.0 predate schema_version 3
  support and cannot read schema_version 3 manifests or may silently drop
  identifier_slug; bump generated_version to a schema_version 3 release and
  upgrade ai18n before editing with older binaries`. When the manifest is
  schema 3, the tombstone warning appends a note that schema 3 requires a
  binary with schema-3 support (added after ai18n 1.2.0); combined tombstone +
  schema-3 manifests emit both warnings. Compatibility warnings require a
  fully valid manifest header (`schema_version` 1–3, empty `tag_prefix`,
  `tag_length` 4, non-empty valid `source_locale`), so invalid headers emit no tombstone/schema-3 compatibility warnings
  (unrelated warnings such as unused-message counts may still appear).
  Because base-semver comparison strips `-`/`+` suffixes, a pinned `1.2.0`
  dev build also warns conservatively; docs recommend pinning a post-1.2.0
  release version or omitting `generated_version` during schema-3 development.
  Docs/CLI help cover both warnings. Regression tests cover a table-driven
  pinned-version matrix (`1.1.0`, `1.2.0`, `v1.2.0`, `1.2.0-<dev>`, `1.2.0+dirty`
  warn; `1.2.1`, `1.2.10`, `1.3.0`, `1.10.0`, `2.0.0`, unpinned do not),
  legacy schema 1/2 + `identifier_slug` at pinned `1.2.0`, schema 3 without
  `identifier_slug`, schema 4/invalid-header gating (bad `tag_prefix`,
  `tag_length`, empty/invalid `source_locale`), exact combined
  tombstone+schema-3 warning counts, schema 1/2 manifests with
  `identifier_slug` upgrading to schema 3 on write, lowercase Unicode
  `identifier_slug` acceptance through `check`, and the schema-4 header error
  message for both `update` and `check`.

- **Follow-up 27 (full-header gating for doctor compatibility warnings):**
  doctor tombstone/schema-3 compatibility warnings now require the full
  manifest header to be valid (`schema_version` 1–3, empty `tag_prefix`,
  `tag_length` 4, non-empty valid `source_locale`); invalid headers emit no
  tombstone/schema-3 compatibility warnings (unrelated warnings such as
  unused-message counts may still appear). The
  pinned-version boundary is pinned by a table-driven test (`1.1.0`, `1.2.0`,
  `v1.2.0`, `1.2.0-<dev>`, `1.2.0+dirty` warn; `1.2.1`, `1.2.10`, `1.3.0`,
  `1.10.0`, `2.0.0`, unpinned do not), combined tombstone+schema-3 tests assert
  exactly two compatibility warnings, and legacy schema 1/2 + `identifier_slug`
  warnings are exercised at the pinned `1.2.0` boundary. Docs explain that
  base-semver comparison strips `-`/`+` so pinned `1.2.0` dev builds warn
  conservatively; pin a post-1.2.0 release version or omit the pin during
  schema-3 development.

### Changed

- **Source layout and parser-backed scanner refactor:** split the former
  monolithic implementation into focused packages — `internal/catalog`,
  `internal/scan` (`js`, `jsparse`, `text`), `internal/codegen` (target
  registry and embedded `templates/*.tmpl`), `internal/config`, `internal/index`,
  `internal/doctor`, `internal/naming`, and `internal/localeid` — with thin
  `internal/catalog` bridges (`config_bridge.go`, `codegen_bridge.go`,
  `doctor_bridge.go`) and the root `ai18n.go` facade kept compatible;
  `internal/cli/cli.go` is split into `cli_{commands,catalog_ops,help}.go`.
  JS/TS/JSX/TSX/Vue scanning is now a parser-backed AST engine over the
  vendored official esbuild v0.28.2 parser (`internal/thirdparty/esbuild`, MIT;
  provenance in `UPSTREAM.md`, regeneration/verification via
  `scripts/update_esbuild_parser.sh`) with the rule registry in
  `internal/scan/rules.go` and fixture corpora under `internal/scan/testdata/`;
  unparseable JS/TS/Vue units emit a suppressible `js_parse_error` warning,
  while Go/Python/Swift rules remain lightweight heuristics. Code generation now
  uses a 23-target registry (`internal/codegen/registry.go`, canonical targets,
  aliases, and categories) with embedded templates and golden tests.

### Removed

- **Legacy 32-bit x86/ARM release targets:** dropped `freebsd/386`,
  `freebsd/arm`, `linux/386`, `linux/arm` (ARMv7), and `windows/386` from
  `make dist`, the CI/release workflows, npm launcher support, and docs. The
  release matrix now covers 16 modern 64-bit targets (`darwin/amd64`,
  `darwin/arm64`, `freebsd/amd64`, `freebsd/arm64`, `illumos/amd64`,
  `linux/amd64`, `linux/arm64`, `linux/loong64`, `linux/ppc64le`,
  `linux/riscv64`, `linux/s390x`, `netbsd/amd64`, `openbsd/amd64`,
  `openbsd/arm64`, `windows/amd64`, `windows/arm64`) with 32 checksum
  entries and uniform `ain-<goos>-<goarch>` asset naming (the historical
  `ain-linux-armv7` alias and `GOARM=7` handling are removed). `npm` rejects
  `ia32` and 32-bit `arm` as unsupported platforms.

## [1.2.0] - 2027-01-01

### Added

- **Resource-only message usage and automatic `apple_strings` usage:** new
  optional manifest message metadata `usage` (empty or `resource`; invalid
  values rejected with `invalid message usage ... (expected resource or
  empty)`). Messages with `usage: "resource"` are excluded from `unused`
  counts/`unused_tags`/`unused_keys`, count as `used`, do not trigger doctor
  unused warnings, and are protected from `ain remove --prune-unused` (use for
  resource-only entries such as markdown/template/manual `.strings` keys). New
  `ain add --usage resource` and `ain edit-source --usage resource` (empty
  clears; report adds `old_usage`/`new_usage`/`usage_changed`, human output
  includes them); batch JSON `usage`, `MessageInput`/`MessageInfo`/
  `ManifestMessage` JSON `usage`, and `.i18n` metadata comments `usage=...`
  are supported; `ain migrate` leaf objects and `ain merge` carry it through.
  Messages selected by any configured `apple_strings` target (after
  `message_scope`/`namespace`/`keys` filters) automatically count as used and
  are excluded from unused/prune because generated `.strings` resources have no
  static code references—InfoPlist strings no longer need fake Swift
  references. `ain remove --prune-unused` never deletes these messages.
- **Manifest `schema_version: 2` for `removed_slots` tombstones:** manifests
  with tombstones are written with `schema_version: 2`; manifests without
  tombstones keep/normalize to `schema_version: 1` (compacting away tombstones
  returns to 1). `validateManifest` accepts both 1 and 2, so older
  `schema_version: 1` manifests with `removed_slots` stay readable and upgrade
  on the next write; any other version fails with `unsupported manifest
  header`. Older ai18n binaries (before `1.2.0`) reject `schema_version: 2` at
  the header instead of an opaque slot error. `ain doctor` adds a non-fatal
  warning when a tombstoned manifest's pinned `generated_version` base semver
  is older than `1.2.0` (pinned `1.2.0` or later emits none).
- **Frontend skip directory split and `frontend_skip_dirs`:** `frontend_source_dirs`
  no longer applies Go/scanner-side built-in skip names (`rpc`, `db`, `i18n`,
  ...); built-in frontend skips are limited to test/build/vendor/output
  names (`tests`, `test`, `Tests`, `__tests__`, `e2e`, `dist`, `build`,
  `node_modules`, `vendor`, `coverage`, `testdata`, `__pycache__`) plus dot
  dirs, so application folders such as `web/src/rpc` and `web/src/db` are
  scanned. New config `frontend_skip_dirs` adds non-empty directory base names
  (no `/` or `\`), and `ain doctor` warns when a configured entry hides a
  subdirectory containing frontend source files. Generated gRPC frontend files
  `*_connect.ts`/`.js`/`.mjs`/`.cjs` are skipped like `*_pb.ts`/`.js`
  (`_grpc_web_pb` already ends `_pb`); exclude other generated trees such as
  `web/src/grpc/gen/**` with `ignore` (shared by frontend scanning and `ain
  scan`) or `scan_ignore` (`ain scan` only), both supporting trailing `/**`,
  or base-name/one-level `generated_file_patterns` `path.Match` globs (`*`
  does not cross `/`).
- **Target-aware frontend validation:** when web codegen targets
  (`javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `angular`, `key_map`,
  `locale_json`, `locale_json_keyed`, `namespace_manifest`; runtime-only
  `vue_runtime` does not count) or `swift` targets are configured, frontend scanning
  validates static references against the union of messages included by
  relevant targets after their scope/namespace/key/`exclude_shared` filters. A
  visible message excluded by every relevant target fails Check naming the
  key/identifier, tag, scope, category, and target labels/filters (for example a
  shared `common.ok` included by Swift but excluded by all web targets via
  `exclude_shared: true` fails a web `t("common.ok")` while Swift usage remains
  valid). Excluded dynamic-key literals do not violate and do not mark messages
  used; allowed dynamic literals still mark usage. Without relevant targets the
  previous visible-scope behavior applies.
- **Stable-slot removal and unused pruning:** the manifest optionally records
  sorted 1-based tombstoned slots in `removed_slots`; validation accepts
  messages plus tombstones covering `1..total` without overlap, tombstones are
  never reused, and new messages allocate after
  `max(message slot, removed slot)+1`. `ain remove <tag|key> --keep-slots`
  tombstones the slot so no remaining tag/variable changes (default removal
  still compacts and prints a tip when retagged > 0). New
  `ain remove --prune-unused [--compact] [--dry-run] [--json]` removes every
  message currently reported unused (`unused_tags`) in one batch with stable
  slots by default; `--compact` compacts once and reports mappings, and
  `--compact`/`--keep-slots` are mutually exclusive. Reports add `keep_slots`,
  `tombstoned_slots`, `removed_tags`, and `removed_keys`; `ain doctor` adds a
  non-fatal unused-message warning and updates its hint to point at the pruning
  workflow. Tombstoned manifests carry `schema_version: 2`; older ai18n
  binaries (before `1.2.0`) reject them at the header with `unsupported
  manifest header`, so upgrade before pruning. `ain remove --prune-unused`
  protects messages with `usage: resource` and messages selected by
  configured `apple_strings` targets.
- **Apple `.strings` locale directories and `strings_key`:** directory output
  now uses Apple-standard locale directory aliases by default
  (`<out>/<locale-dir>.lproj/<Class>.strings`, e.g. `en-US` → `en.lproj`,
  `zh-CN`/`zh-SG` → `zh-Hans.lproj`, `zh-TW`/`zh-HK` → `zh-Hant.lproj`,
  `ja-JP` → `ja.lproj`, `ko-KR` → `ko.lproj`, `es-ES` → `es.lproj`,
  `fr-FR` → `fr.lproj`, `sr-Latn-RS` → `sr-Latn.lproj`; other locales fall
  back to the language subtag/script). Patterns accept `{locale}` (raw tag) and
  `{locale_dir}` (mapped alias); new `apple_strings` target config `locale_dirs`
  overrides aliases (valid locale keys, safe directory names without path
  separators) to resolve colliding output paths. New per-message manifest
  metadata `strings_key` (1–128 chars starting with an ASCII letter/digit,
  then letters/digits/`_ . : / -`, unique across the manifest via `duplicate
  manifest message strings_key`; omitted/empty valid, blank CLI value rejected)
  overrides the
  `.strings` key before semantic key/tag (`strings_key` → `key` → `tag`);
  message filters (`message_keys`) still match semantic keys/tags. New
  `ain add --strings-key`, batch JSON `strings_key`, and `ain edit-source
  (--tag|--key) [--source <text>] [--strings-key <key>]` (report adds
  `old_strings_key`, `new_strings_key`, `strings_key_changed`); `MessageInfo`/
  `ManifestMessage` JSON and metadata comments include `strings_key`.
  `apple_strings` also gains usage handling: selected messages automatically
  count as used and are excluded from unused/prune (so InfoPlist strings need
  no fake Swift references), and `usage: resource` covers other resource-only
  entries. `ain doctor` excludes `apple_strings` targets from `scan_dirs` and
  `frontend_source_dirs` coverage warnings because generated `.strings` outputs
  are resources, not scan roots; freshness is checked by `ain check`, so
  `macapp/Resources` does not need to be added to those lists.
- **Doctor `generated_version` base-semver comparison:** `ain doctor` compares
  pinned `generated_version` and CLI versions by base semver before `-`/`+` and
  a leading `v`, so same-release pseudo-versions/build metadata (for example
  pin `1.2.0` with CLI `v1.2.0-0.20261231052257-e8ed7c53f4d3` or `+dirty`) no
  longer emit the bump hint while genuinely different versions still do.
- **Catalog maintenance commands:** `ain set-source-locale <locale>
  [--dry-run] [--mapping-out <path>] [--json]` (and `ain convert
  --promote-locale <locale>`) promotes an existing locale to canonical source
  while preserving tags/slots/keys/metadata/translations, validating placeholders
  and `en*` CJK rules up front, updating config `source_locale`, reporting all
  rejected messages, and writing old→new variable mappings (variable names embed
  the primary locale prefix). `ain remove <tag|key>` removes a message and
  compacts sequential slots, reporting retagged variables. `ain edit-source
  (--tag|--key) [--source <text>] [--strings-key <key>]` updates canonical
  source text and/or Apple `.strings` key overrides in place after validating
  translations. `ain merge <manifest.json|dir>` merges a catalog with
  the same seed/source locale by key/tag/source+context, appending new messages
  and copying translations, with `--dry-run`/`--no-generate`/`--json`.
- **Built-in Apple `.strings` codegen (`apple_strings`):** new target writes
  `<out>/<locale-dir>.lproj/<Class>.strings` (Apple aliases by default) or a
  `{locale}`/`{locale_dir}` output pattern for
  all locales in deterministic order (primary, `locale_order`, sorted), with
  optional `--class` (`Localizable` default, `InfoPlist` for InfoPlist.strings)
  and `--locale` restriction, `locale_dirs` overrides, `strings_key` → key → tag
  keys, canonical-source fallback,
  duplicate-key errors, `.strings` escaping, provenance comments, freshness
  checking, and multi-path `generate --json` output. Apple integration recipe
  replaces the hand-written `.strings` script.
- **Richer scan reporting and Go/Swift coverage:** `ScanReport` adds split
  counters `ignored_paths`, `ignored_allowlist`, `ignored_kinds`, and
  `ignored_lines` alongside the `ignored` total (all printed in human output);
  new `go_html_template` warning for Go strings containing HTML markup with
  user-facing copy (Wails 503-style pages) with template-extraction guidance;
  new opt-in `scan_swift_multiline: true` config to report Swift multiline/raw
  strings as `swift_multiline_string`; expanded Swift heuristics for NSError
  `userInfo` localized keys, same-file localized helper calls (top-level string
  arguments only), and String/String?-returning helper returns (technical
  helper names/tokens excluded).
- **Doctor coverage warnings:** `DoctorReport` adds non-fatal `warnings` (and
  human `doctor` prints a `warnings:` section) for codegen target output
  directories outside `scan_dirs`, frontend-language targets (`swift`,
  `ts`/`typescript`, `js`/`javascript`, `react`, `vue`, `vue_runtime` (alias `vue-runtime`),
  `angular`) not covered by `frontend_source_dirs`, and Go targets not covered
  by `go_source_dirs`; `apple_strings` targets are excluded from both coverage
  warning sets (generated `.strings` resources are not scan roots, and
  freshness is checked by `ain check`); `ok`/exit status remains based on
  violations only.
- **Doctor warning for `usage: resource` messages in runtime targets:** `ain
  doctor` adds a non-fatal warning when a configured runtime codegen target
  (`go`, `go_runtime` (alias `go-runtime`), `python`, `javascript`/`js`, `typescript`/`ts`,
  `react`, `vue`, `vue_runtime` (alias `vue-runtime`), `angular`, `rust`, `php`, `java`,
  `csharp`/`cs`/`c#`, `ruby`/`rb`, `kotlin`/`kt`, `swift`, and built-in `go_output`) includes messages
  marked `usage: resource`: `generate target <lang> (<output>) includes N
  usage=resource message(s) (<tags>); resource-only messages usually belong in
  resource targets such as apple_strings — use a dedicated namespace or
  message_namespace/message_scope/message_keys filters to keep them out of
  runtime output`. Resource/data targets (`apple_strings`, `markdown`,
  `template`, `locale_json`, `locale_json_keyed`, `namespace_manifest`,
  `key_map`) do not trigger this warning.
- **Check report totals and per-language usage:** `ain check --json` now
  includes `missing_total` (matching `ain missing --json` length),
  `usage_by_language` (static recognized references per language), and
  `used_by_language` (distinct referenced messages per language, including
  frontend dynamic-key recognition). Full `check --json` field list documented.
- **Scan and config additions:** new `scan_swift_multiline` boolean and
  `key_max_length` integer (8..64, default 64) bounding auto-derived semantic
  key slugs (explicit `--key` values are never truncated). `locations_db` now
  defaults to `locations.sqlite` next to the manifest (e.g.
  `i18n/locations.sqlite` for custom layouts).
- **Integration guidance:** documented the Vue module-scope `t()` freeze
  pitfall (use `computed`/getters/inline template calls), duplicate source
  lookup ambiguity (`--key`/`--context`), CJK error details (code point,
  category, rune index) and batch item context, Swift runtime locale
  persistence/startup recipe (`UserDefaults`/`AppStorage`,
  `I18n.setLocale`, `didChangeNotification`), and an expanded Wails/go_output +
  go_runtime config example with scope/namespace/exclude_shared/frontend
  scanning guidance.

- **Strict frontend-only/backend-only codegen targets:** new `exclude_shared`
  target option (and `ain generate --exclude-shared`) drops `shared`-scoped
  messages in addition to `message_scope`/`message_namespace`/`message_keys`
  filters. Use `message_scope: frontend` + `exclude_shared: true` to keep native
  Swift/shared copy out of Vue/React/Angular bundles and `locale_json` slices,
  or `message_scope: backend` + `exclude_shared: true` for strict backend-only
  output. Docs clarify that `message_scope: frontend` and `backend` include
  `shared` by default and that usage counts are global across configured source
  directories.
- **Empty filtered target detection:** a configured target whose filters select
  zero messages now fails `ain generate`/`ain update`/`ain check` with
  `target ... filter selected 0 messages` instead of silently emitting an empty
  runtime; set `allow_empty: true` (or `--allow-empty`) only for intentionally
  empty outputs.
- **Empty-target migration hints and two-step metadata migration:** zero-filter
  errors now append migration guidance. Codegen targets report
  `target <lang> (<output>) filter selected 0 messages; check message_scope/message_namespace/message_keys/exclude_shared or set allow_empty: true (--allow-empty); if a message namespace/scope/key change emptied this target, update the target's message_namespace/message_scope/message_keys accordingly (empty-target guard triggered by this batch) — migrate in two steps with ain add --batch-file ... --no-generate, update the target config, then run ain update`;
  `go_output` reports
  `go_output filter selected 0 messages (go_output_scope="...", go_output_namespace="..."); check the filter; if a message namespace/scope change emptied go_output, update go_output_scope/go_output_namespace accordingly (empty-target guard triggered by this batch) or disable go_output with go_output: none`.
  Because the empty-target guard rejects atomically, changing metadata and
  target filters in one batch fails when the old target filter matches zero
  messages; migrate in two steps: update message metadata via
  `ain add --batch-file moves.json --no-generate` (batch items select existing
  messages by `tag`/`unid`, or by `key` with matching `source`/`context` and `--no-generate` skips codegen targets while still
  updating manifest/locales/Go output), update the target's
  `message_namespace`/`message_scope`/`message_keys`, then run `ain update`.
  `allow_empty: true` is only a temporary escape hatch.
- **Exact unused lists in `ain check --json`:** `unused_tags` and `unused_keys`
  (sorted, omitted when zero) name the messages counted by `unused`, making
  cleanup/triage possible from JSON without extra commands.
- **Integration recipes:** documented strict frontend-only targets, separate
  Go module / Wails-style shell wiring (`go_output` + `go_runtime`, namespace
  filters for shared native copy), hand-managed Apple `.strings` /
  `InfoPlist.strings` generation from `locale_json_keyed`, and migrating the
  catalog `source_locale` while preserving tags/slots/keys/scopes.

- **Swift scanner coverage for error text and interpolation:** `ain scan` now
  reports `swift_localized_error_text` for string literals returned from
  `LocalizedError` `errorDescription` implementations and conservative
  String-returning helpers named like `describe*` / `errorMessage` /
  `cleanMessage` (heuristic; suppress internal helpers with
  `scan_ignore_kinds` or `ai18n-ignore`). Matched Swift literals containing
  interpolation (`\(...)`) are emitted as `swift_interpolated_string` in
  non-`LocalizedError` contexts instead of the domain kind with no `ain add`
  suggestion, guiding migration to catalog `{name}` placeholders plus
  `I18n.t(..., ["name": expr])`.
  `swift_ui_property` also matches `LAContext` `localizedCancelTitle` /
  `localizedFallbackTitle` assignments, `swift_ui_string` includes
  `localizedReason` labels, and multiline `"""..."""` / raw `#"..."#` Swift
  strings are intentionally not scanned.
- **Swift ternary assignments, localized helper arguments, and error
  payloads:** `ain scan` now reports ternary UI property assignments (including
  multi-line branches), string arguments to same-file String-returning helpers
  with 2+ String parameters (for example `wizardText("中文", "English")`),
  `LocalizedError` associated-value payloads (`VaultError.commandFailed("…")`,
  including types conforming via a same-file `extension`), and
  `failureReason` / `recoverySuggestion` returns. All new warnings honor
  `scan_ignore_kinds`/`ai18n-ignore`, and interpolated UI matches continue to
  use `swift_interpolated_string` (LocalizedError-context strings keep
  `swift_localized_error_text`; see Changed). Both new kinds are accepted by
  `scan_ignore_kinds` and documented with the other scan kinds.
- **JS/Vue language-ternary scanner warning:** new `js_language_ternary`
  warning for direct hardcoded user-facing string literals in either branch
  of language-condition ternaries (including nested-ternary branches;
  non-interpolated backtick template literals are reported; interpolated
  template branches are reported with template-interpolation guidance and
  interpolation-only templates and parenthesized single branch literals are
  skipped; a language-condition ternary nested inside a call is still scanned) in
  JS/TS/JSX/TSX/MJS/CJS/Vue files (for
  example `lang === 'en' ? 'Sports & Health Workbench' : t('nav.workbench')`,
  `effectiveLanguage.value === 'en' ? 'Copy' : t('key')`, `!==`/`==`/`!=`,
  reversed `'en' === lang ? ...`, optional parentheses/keyword grouping (`return (...)`, `await (...)`, `export default (...)`) and multi-line
  branches), including Vue `<script>`, template `{{ ... }}` interpolations,
  and bound attribute expressions such as `:title="lang === 'en' ? 'Copy' :
  t('title')"`. Branch literals nested inside call arguments/arrays/objects/
  parentheses (`t('key')` arguments), comments, strings/regex/HTML comments,
  locale-code tokens, dotted key tokens, and non-language ternaries are
  skipped. Suppressible via `ai18n-ignore`,
  `scan_allowlist`, or `scan_ignore_kinds: [js_language_ternary]`; participates
  in `ignored_lines`/`ignored_allowlist`/`ignored_kinds` and `--strict`
  warnings. Documented across CLI, configuration, technical, framework,
  integration, tutorial, FAQ, and agent workflow docs.
- **`js_language_ternary` recognition improvements:** locale condition literals
  now match case-insensitively (`'en'`, `'EN'`, `'en-US'`, `'EN-US'`,
  `'ZH-CN'`, script tags such as `'zh-Hans'`); bare 2-3 letter codes must be
  common language codes from the built-in list, region/script suffix segments
  (2 letters, 3 digits, 4-letter script) are accepted, and hyphenated
  class/copy tokens such as `Log-in`, `Wi-Fi`, `Pre-order`, `Co-op`, and
  `bg-red` are not locale codes (capitalized/mixed-case copy like `Log-in` is scanned,
  not skipped). Normalization/method conditions are recognized:
  `.toLowerCase()`/`.toUpperCase()` and no-argument getter calls on language
  chains (`lang?.toLowerCase() === 'en'`, `lang.toUpperCase() === 'EN'`,
  `getLang() === 'en'`, `getLang()?.toLowerCase() === 'en'`, `lang.trim().toLowerCase() === 'en'`), `.startsWith('en')`/`.endsWith('zh')`/`.includes('en')`
  on language chains (`navigator.language.startsWith('en')`,
  `lang.includes('en')`), and array literal checks
  (`['en', 'zh'].includes(lang)`, `['EN-US'].includes(lang?.toLowerCase())`);
  `foo(lang) === 'en'` is not treated as a language condition. `${...}`
  interpolations inside template literals are recursively scanned; interpolated
  template branches are reported under `js_language_ternary` with
  template-interpolation guidance, while interpolation-only templates and
  interpolated locale-condition literals still do not match/report. CSS/style
  false positives are reduced: literal branches matching CSS declarations using
  known or hyphenated properties (`font-weight: 600`, `color: red`; arbitrary
  lowercase colon copy such as `status: Active` is still scanned) or CSS-like
  class tokens (`btn-primary`, `bg-red`, `text-red-500`, `foo_bar`) are skipped
  as styling, while other style strings remain suppressible with
  `scan_allowlist`, `ai18n-ignore`, or `scan_ignore_kinds:
  [js_language_ternary]`. Docs updated across CLI, configuration, technical,
  framework, integration, tutorial, FAQ, agents, and README index.
- **`js_language_ternary` expanded condition coverage:** recognizes wrapped subjects
  (`String(expr)`, `Number(expr)`, `Boolean(expr)`, parenthesized fallback
  `(lang || 'en')`), normalization chains on the subject/LHS or inside
  `.includes()`/`.startsWith()`/`.endsWith()` arguments (`toLocaleLowerCase`,
  `toLocaleUpperCase`, `trimStart`, `trimEnd`, `slice`, `substring`, `substr`,
  `split`, `replace`, `replaceAll`, `padStart`, `padEnd`, `normalize`,
  `concat`), bracket indexing and optional chaining/calls (`?.(` accepted
  anywhere a method call is recognized, e.g.
  `navigator.languages?.[0]?.startsWith?.('zh')`,
  `Intl.DateTimeFormat().resolvedOptions().locale?.startsWith?.('zh')`,
  `lang?.toLowerCase?.() === 'zh'`, `navigator.language?.toLowerCase?.()
  .startsWith('zh')`, reversed `'zh' === lang?.toLowerCase?.()`), and array
  literal `.some()`/`.find()` callback checks (`['zh', 'en'].some((x) =>
  lang.startsWith(x))`, reversed `['zh', 'en'].some(x => x === lang)`,
  multi-parameter, `function (x) { ... }`, and TypeScript typed callbacks, parenthesized arrays (including TS `as const`/`satisfies` assertions) and TypeScript typed callback parameters/return types,
  normalized/wrapped or extra callback arguments such as
  `lang.startsWith(x.toLowerCase())` or `lang.startsWith(x, 0)`, and
  `['zh', 'en'].find(x => lang === x)`).
  JS/TS/JSX/TSX/Vue interpolated template branch suggestions now use
  JavaScript syntax with placeholder names derived from simple identifier
  interpolations (`${count}` -> `{count}`, reserving identifier names so
  `${value}` stays `{value}` even when a complex expression appears earlier;
  complex expressions use `value`/`value2` skipping reserved names; duplicate
  expressions share one placeholder; `${...}` with `}` inside
  strings/objects/nested templates is scanned correctly; template escapes are
  unescaped in suggestions/samples, `\${literal}` -> `${literal}`, and
  escaped-only `\${...}` text is treated as literal copy), an `ain add` source
  sample suggestion, and `t("<tag-or-key>", { name: expr })` (no
  `Messages.…`/Swift dictionary syntax). The CSS/class heuristic is narrowed so
  only CSS-like tokens (CSS utility prefixes/suffixes, digits, BEM `__`/`--`,
  snake_case and mixed underscore-hyphen tokens, and interpolated class
  templates) are skipped; arbitrary custom class tokens such as `page-title`,
  `dir-rtl`, and `step-by-step` are now reported (suppress intentional custom
  classes with `ai18n-ignore`, `scan_allowlist`, or `scan_ignore_kinds`),
  while CSS declarations still require a known or hyphenated property. Docs
  updated across the same set of files.
- **`js_language_ternary` index and regex conditions plus new `js_language_map`:** recognizes
  array `.indexOf()` locale checks compared to integer literals
  (`['zh', 'en'].indexOf(lang) >= 0`, `!== -1`, `> -1`, `=== -1`, reversed `0 <= ['zh', 'en'].indexOf(lang)` / `-1 !== ...`, parenthesized `(['zh', 'en'].indexOf(lang)) >= 0`, string `lang.indexOf('zh') >= 0`, and callback `lang.toLowerCase().indexOf(x) >= 0`), array
  `.every()` callbacks alongside `.includes()`/`.some()`/`.find()`
  (e.g. `['zh', 'en'].every((x) => x !== lang)` with the same
  reversed/multi-parameter/`function`/normalized/wrapped/extra-arg forms),
  regex literal language checks on language-ish subjects
  (`/^zh/i.test(navigator.language)`, `navigator.language.match(/^zh/i)`,
  `/^(zh|en)/i.test(String(navigator.language || ''))`,
  `(navigator.language || '').match(/^zh/i)`, plus result comparisons/combinations (`!== null`, `=== true`, `&& ...`), `.exec()`, `.search(...)`, and wrapped `(/^zh/i).test(...)`; locale-code token patterns with
  optional flags), and explicitly documents `.toLocaleLowerCase()`/
  `.toLocaleUpperCase()` normalization chains including
  `(lang || 'en').toLocaleLowerCase() === 'zh'`. New `js_language_map` warning
  reports hardcoded user-facing values in object literals keyed by locale
  codes (>=2 locale-code keys, optional `default`/`fallback` keys, unquoted or quoted, mixed non-string/computed/numeric properties tolerated, e.g.
  `({ zh: '中文文案', en: 'English copy' })[lang]`,
  `{ 'zh-CN': '...', 'en-US': '...' }`) and in object literals inside
  language-condition ternary branches (e.g.
  `lang === 'zh' ? ({ name: '中文文案', email: '邮箱' }[field] || '') : t('k')`),
  including nested locale-map objects and interpolated template map values with JavaScript placeholder guidance, while skipping technical keys/values (HTTP/style keys, locale codes, CSS/class tokens, known HTTP methods/ISO currency codes/timezone regions/direction tokens and code-like/technical strings) and non-language-branch objects; its suggestion
  tells users to add values to the catalog and select via `t(...)` instead of
  locale-keyed or language-branch maps. `js_language_map` is accepted by
  `scan_ignore_kinds`, suppressible via `scan_allowlist`/line ignore, and
  participates in `ignored_kinds`/`ignored_allowlist`/`ignored_lines`. Docs
  updated across CLI, configuration, technical, framework, integration,
  tutorial, FAQ, agents, README, and CHANGELOG.
- **`js_language_ternary` `.findIndex()` conditions plus new `js_language_branch`:** recognizes
  array `.findIndex()` locale callbacks (`['zh', 'en'].findIndex((x) => x ===
  lang) >= 0`, `!== -1`, `=== -1`) with the same callback variants and
  logical continuation, and `indexOf` callback/fromIndex variants plus
  TypeScript typed, rest, and destructured callback parameters. New
  `js_language_branch` warning reports hardcoded copy in language-conditioned
  imperative/logical branches: logical `&&`/`||` fallbacks without a ternary
  (`(lang === 'zh' && 'Logical and copy') || 'English fallback'`,
  `lang === 'zh' && '...'`), `switch (lang)` case returns, and `if (lang ===
  'zh')` returns (block `if`/`else` and single-line fallback); guidance adds
  values to the catalog and uses `t(...)`, template interpolation uses JS
  `t("<tag-or-key>", { name: expr })` with an `ain add` sample, and findings
  support `scan_ignore_kinds`/`scan_allowlist`/line ignore and ignored
  counters. `js_language_map` also recognizes computed-key locale maps with a
  bare language-subject key (`const u = { [lang]: 'Computed key copy' }`,
  `[(lang || 'en').toLowerCase()]`); technical keys are skipped at field-map
  layers, nested locale objects are scanned, and map values suppress only
  known HTTP methods, ISO currency codes, timezone regions, and direction
  tokens while uppercase UI copy (`OK`/`CANCEL`) and slash copy
  (`Yes/No`/`N/A`) still warn. Docs updated across configuration, CLI,
  technical, frameworks, integration, FAQ, TUTORIAL, README, agents, and
  CHANGELOG.
- **`js_language_branch` assignment branches, `js_language_map` `Object.fromEntries`, and `.js` attribute classification:** `js_language_branch` also reports hardcoded copy in language-conditioned assignment/declaration branches inside `if`/`switch` blocks (e.g. `if (lang === 'zh') { label = '中文 assignment' } else { label = 'English assignment' }`) in addition to returns. Single-letter function parameters used as language subjects are inferred for branch conditions and switch discriminants (e.g. `function byParam(l) { if (l === 'zh') return '中文 param copy'; return 'English param fallback' }`); language-named parameters (`locale`, `lang`) work as before and arbitrary non-language parameters (`action`, `role`) stay skipped. In `.js` files plain assignments are no longer misclassified as `jsx_attribute` (JSX attributes remain reported in JSX/Vue/JSX-context `.js`). `js_language_map` also detects `Object.fromEntries([['zh', '中文 fromEntries'], ['en', 'English fromEntries']])` locale maps (at least 2 locale-code keys, optional `default`/`fallback` keys; values validated with the same technical/CSS/placeholder filters as object-literal maps; locale-code values like `zh-CN`/`en-US` and non-locale key arrays stay silent). Docs updated across frameworks, integration, CLI, FAQ, TUTORIAL, technical, configuration, README, agents, and CHANGELOG.
- **`js_language_branch` unbraced assignments and `js_language_map` Map/`Object.fromEntries` lookups:** `js_language_branch` also collects unbraced single-statement assignment branches (e.g. `if (lang === 'zh') declared = '中文 declared assignment'; else declared = 'English declared assignment'`) in addition to braced assignment/declaration blocks and returns. `js_language_map` also covers `Object.fromEntries(new Map([['zh', '中文 fromEntries Map'], ['en', 'English fromEntries Map']]))`, `new Map([['zh', '中文 new Map'], ['en', 'English new Map']])` only when used with a language lookup (chained `.get(lang)`/`.get(locale)` — including optional chaining `map?.get`/`map.get?.(...)` and wrapped/normalized subjects such as `String(lang)` or `(lang || 'en').toLowerCase()` — or a variable later accessed with `.get(language)`; maps without a language lookup and non-language `.get(role)` stay silent), and nested object-literal pair values in `Object.fromEntries` (`[['zh', { title: '中文 nested value' }], ['en', { title: 'English nested value' }]]`) with technical key/value filtering. Existing locale pair arrays, optional `Object?.fromEntries`, trailing commas, TypeScript `as const`, and template interpolation guidance remain. Docs updated across frameworks, integration, CLI, FAQ, TUTORIAL, technical, configuration, README, agents, and CHANGELOG.

- **`js_language_map` optional and normalized Map lookups:** Map locale lookups recognize optional chaining on the receiver/method (`map?.get(lang)`, `map.get?.(lang)`, `new Map([...])?.get(lang)`) and wrapped/normalized `.get(...)` arguments such as `map.get(String(lang))` and `map.get((lang || 'en').toLowerCase())`; regression coverage added (non-locale/CSS maps stay silent).
- **`js_language_ternary` and `js_language_branch` Map/Set `.has` checks:** recognize `.has(<language subject>)` checks on locale Maps/Sets (`map.has(lang)`, `set.has(lang.toLowerCase())`, inline `new Map([...]).has(String(lang))` / `new Set([...]).has(...)`, optional `map?.has(lang)` / `map.has?.(lang)`, and wrapped/normalized subjects such as `String(lang)` or `(lang || 'en').toLowerCase()`). Ternary branches report `js_language_ternary`; if/switch returns and assignments report `js_language_branch`; non-language `.has(role)` stays silent. Docs updated across frameworks, integration, CLI, FAQ, TUTORIAL, technical, configuration, README, agents, and CHANGELOG.
- **Receiver-aware Map/Set and locale-existence checks:** `.has(<language subject>)` locale checks are receiver-aware and recognized only when the receiver is an inline or variable-bound Map/Set whose literal entries are locale codes (`new Map([['zh', ...], ['en', ...]])`, `new Set(['zh', 'en'])`, `const map = new Map(...)` / `const set = new Set(...)`, or parenthesized/asserted equivalents; variable bindings use the same guard as `js_language_map` container detection), so non-locale receivers such as `new Map([['a', ...]])` and `new Set(['read', 'write'])` with `.has(lang)` stay silent. Locale-existence conditions via the `in` operator (`(lang in labels)` / `lang in labels`) and `Object.hasOwn(labels, lang)` / `Object.prototype.hasOwnProperty.call(labels, lang)` on locale-keyed object literals/bindings (`{ zh: true, en: true }`) report ternary branches as `js_language_ternary` and return/assignment branches as `js_language_branch`; non-locale objects like `{ a: true }` stay silent. Variable-held locale arrays such as `const arr = ['zh', 'en']; arr.includes(lang) ? ...` report `js_language_ternary` like inline arrays; non-locale arrays stay silent. Docs updated across frameworks, integration, CLI, FAQ, TUTORIAL, technical, configuration, README, agents, and CHANGELOG.
- **Derived language variables, array lookup methods, and direct `hasOwnProperty`:** derived/alias language variables bound with simple `const`/`let`/`var` declarations (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`, storage/getter language-key calls) are recognized in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`), while non-language bindings such as `other.getItem('theme')` stay silent. Variable-held locale arrays such as `const arr = ['zh', 'en']` now support all array lookup methods (`.includes`, `.indexOf`, `.lastIndexOf`, `.some`, `.find`, `.every`, `.findIndex`) matching inline array behavior; non-locale arrays stay silent. Direct `labels.hasOwnProperty(lang)` is recognized for locale-keyed object literals/bindings, analogous to `Object.hasOwn(labels, lang)` and `Object.prototype.hasOwnProperty.call(labels, lang)`; non-locale objects stay silent. Docs updated across frameworks, integration, CLI, FAQ, TUTORIAL, technical, configuration, README, agents, and CHANGELOG.
- **`Object.keys` and locale-map index checks:** `Object.keys(labels).includes(lang)` and `Object.keys(labels).some((k) => k === lang)` (and the other supported array methods over `Object.keys(labels)`) are recognized for locale-keyed object literals/bindings, while non-locale objects like `{ a: true }` stay silent. Truthy locale-map index checks such as `labels[lang] ? ... : ...` are recognized for boolean locale-keyed objects like `{ zh: true, en: true }`; non-locale `other[lang]` stays silent. Ternary branches report `js_language_ternary`; `if`/return/assignment branches report `js_language_branch`. Docs updated across frameworks, integration, CLI, FAQ, TUTORIAL, technical, configuration, README, agents, and CHANGELOG.

### Changed

- **Source layout refactor:** split oversized files into focused same-package
  files without behavior changes: `internal/core/scan_js_lang.go` into
  `scan_js_lang_{maps,subjects,conditions,containers,arrays,lexer,branches}.go`,
  `internal/core/scan.go` into `scan_{go,javascript,python,swift}.go`,
  `internal/core/catalog.go` into `catalog_{locale_files,validate,generated,add,ops_lifecycle}.go`,
  `internal/core/tools.go` into `tools_{codegen,table,codegen_exports,go_runtime,render}.go`,
  and `internal/cli/cli.go` into `cli_{commands,catalog_ops,help}.go`.
- **Softened `doctor` `locations_db` hint:** when the optional SQLite index is
  absent, the hint now reads `Run ain update to build the optional SQLite
  location index for ain locations, or keep locations_db on an
  ignored/untracked path if you do not commit it (doctor does not parse
  .gitignore).` The hint is informational when you use `ain locations` and
  explains that doctor does not parse `.gitignore`.
- **`locations_db` default beside the manifest:** when not explicitly
  configured, the SQLite location index resolves to `<manifest dir>/locations.sqlite`
  (still `backend/i18n/locations.sqlite` for the default layout, and e.g.
  `i18n/locations.sqlite` when the manifest is `i18n/manifest.json`). Explicit
  `locations_db` paths and `none`/`-` disable behavior are unchanged.
- **Source-locale migration and Apple `.strings` docs updated:** the manual
  `set-source-locale` migration script is replaced by `ain set-source-locale`
  (documented with `--mapping-out` variable mappings), and hand-written Apple
  `.strings` generation is replaced by the `apple_strings` target.
- **Interpolated LocalizedError strings keep their domain kind:** Swift error
  strings returned from `LocalizedError` helpers/`errorDescription` or passed
  as `LocalizedError` case payloads remain `swift_localized_error_text` when
  they contain interpolation, instead of being reclassified as
  `swift_interpolated_string`. They still carry no `ain add` suggestion and
  include the `{name}` + `I18n.t(..., ["name": expr])` migration guidance;
  non-error UI interpolations continue to use `swift_interpolated_string`.
- **Swift/macOS documentation and validation:** Swift docs now recommend
  native target filtering (`message_namespace` / `message_scope`), explain
  that generated constant prefixes derive from the catalog source locale
  (`CN_...` for `zh-CN`, `EN_...` for `en-US`, overridable via
  `manifest.locale_codes`), show the AppKit language-switching pattern
  (stored preference mapping, `I18n.setLocale`, `I18n.didChangeNotification`,
  re-applying AppKit controls), document Swift interpolation conversion with
  the `String(describing:)` caveat, and note that the generated runtime covers
  Swift code literals only (`InfoPlist.strings` / `.lproj` resources remain
  hand-managed). Swift codegen/runtime was validated on a real Swift 6
  macOS/AppKit app (scratch copy; original project untouched), and the
  support matrix reflects that validation.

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
