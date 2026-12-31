# Technical reference

How `ai18n` is put together: data model, deterministic tag algorithm, readable
variable naming, validation engine, library API, and packaging. The design is
human-reviewable by construction: every message is traceable from its stable
tag and readable variable to translations, generated interfaces, and exact
`file:line` locations. For task walkthroughs see [`../README.md`](../README.md)
and [`TUTORIAL.md`](TUTORIAL.md); for config and CLI details see
[`configuration.md`](configuration.md) and [`cli.md`](cli.md).

## Architecture and component layout

| Component | Responsibility |
| --- | --- |
| `internal/core/catalog.go` (package `core`) | `Manager`: manifest and locale file loading/writing, seed and `TagCodec` via handyid, sequential slot allocation (including tombstones in manifest `removed_slots`), locale-aware readable variable naming and manifest `locale_codes` resolution, per-message metadata (`key`, `strings_key`, `usage`, `context`, `description`, `namespace`, `scope`), placeholder/format-verb validation, Go `MessageKey` rendering, reference-location tracking, validation (`Check`), and Go AST scanning for `EN_<UNID>_<slug>` usages and raw `M("literal")` calls. |
| `internal/core/tools.go` (package `core`) | Strict JSON/YAML config (`ConfigFile`, `ConfigCandidates`, `FindConfig`, `LoadConfig`, `SaveConfig`, `ApplyConfig`, `Config` including `locations_db`, `ignore`, `scan_dirs`, `scan_ignore`, `frontend_skip_dirs`, `generated_version`, using `gopkg.in/yaml.v3`), CSV/TSV translation table export/import, and multi-language code generation for React, Vue, Angular, Go, Python, JavaScript/TypeScript, Rust, PHP, Java, C#, Ruby, Kotlin, Swift (including the self-contained Foundation-only Swift/AppKit runtime), and Apple `.strings` (`apple_strings` with locale directory aliases, `locale_dirs`, and `strings_key` keys). |
| `internal/core/swift.go` (package `core`) | Self-contained Swift codegen target (`renderSwiftCodegen`): `Messages` constants enum plus Foundation-only `I18n` embedded-catalog runtime with locale detection/normalization, runtime language switching notifications, tag/semantic-key/source lookup, and `{name}` interpolation. |
| `internal/core/scan.go` (package `core`) | Hardcoded-copy scanner (`Manager.Scan`, `ScanReport`, `ScanFinding`, `FormatScanFinding`): raw `i18n.M("literal")` errors and heuristic JSX/JS/Go/Python/Swift user-text warnings (including `js_language_ternary`, `js_language_map`, and `js_language_branch`), ignore comments/files, skipped directories, `ignore.go` shared ignore rules, scanner-only `scan_ignore`, `scan_allowlist`, and warning-kind `scan_ignore_kinds` handling. |
| `internal/core/scan_js_lang.go` (package `core`) | Language-condition ternary scanner (`scanJSLanguageTernaries`) invoked by scanJSFile (called from `Manager.Scan`) for JS/TS/JSX/TSX/MJS/CJS/Vue files: finds direct hardcoded user-facing literals in either branch of language-condition ternaries (including nested-ternary branches; non-interpolated backtick template literals are reported as before; interpolated template branches are reported with JavaScript guidance derived from simple identifier interpolations (`${count}` -> `{count}` reserving those names; complex expressions -> `value`/`value2` skipping reserved names; duplicate expressions share one placeholder; `${...}` with `}` inside strings/objects/nested templates is scanned; escapes are unescaped in suggestions/samples, with escaped-only `\${...}` text treated as literal copy) suggesting `ain add "<source with {placeholder} tokens>"` and `t("<tag-or-key>", { name: expr })` (for example `t("<tag-or-key>", { count: count, total: total })`), while interpolation-only templates and parenthesized single branch literals are skipped; `${...}` interpolations inside template literals are recursively scanned). Locale condition literals match case-insensitively (`'en'`, `'EN'`, `'en-US'`, `'EN-US'`, `'ZH-CN'`, `'zh-Hans'`) with bare 2-3 letter codes limited to the built-in common list, region/script suffix segments (2 letters, 3 digits, 4-letter script), and hyphenated class/copy tokens (`Log-in`, `Wi-Fi`, `Pre-order`, `Co-op`, `bg-red`) excluded; derived/alias language variables through simple `const`/`let`/`var` bindings (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), normalization/method conditions (`.toLowerCase()`/`.toUpperCase()`, no-argument getter calls, other normalization chains on the subject or inside method arguments such as `.toLocaleLowerCase()`/`.trim()`/`.slice(...)`/`.substring(...)`/`.split(...)`/`.replace(...)`/`.replaceAll(...)`/`.padStart(...)`/`.normalize()`/`.concat(...)`, `String(expr)`/`Number(expr)`/`Boolean(expr)` wrappers, parenthesized fallback subjects such as `(lang || 'en').toLowerCase() === 'zh'`, `(lang || 'en').toLocaleLowerCase() === 'zh'`, bracket indexing and optional chaining/calls (`?.(` accepted anywhere a method call is recognized, e.g. `navigator.languages?.[0]?.startsWith?.('zh')`, `Intl.DateTimeFormat().resolvedOptions().locale?.startsWith?.('zh')`, `lang?.toLowerCase?.() === 'zh'`), `.startsWith()`/`.endsWith()`/`.includes()` on language chains, reversed comparisons like `'zh' === lang?.toLowerCase?.()`, receiver-aware Map/Set `.has(lang)` checks (`const map = new Map([['zh', 'zh'], ['en', 'en']]); map.has(lang)`, inline `new Set(['zh', 'en']).has(lang)`, parenthesized/asserted equivalents; non-locale receivers stay silent), locale-existence checks (`lang in labels`, `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`, `Object.prototype.hasOwnProperty.call(labels, lang)`, `Object.keys(labels).includes(lang)` / `Object.keys(labels).some((k) => k === lang)` and other array methods over `Object.keys(labels)`, and truthy locale-map index checks like `labels[lang]` on locale-keyed objects like `{ zh: true, en: true }`; non-locale objects and non-locale `other[lang]` stay silent), variable-held locale arrays (`const arr = ['zh', 'en']`) with `.includes`/`.indexOf`/`.lastIndexOf`/`.some`/`.find`/`.every`/`.findIndex` (e.g. `arr.includes(lang)`, `arr.find((x) => x === lang)`, `arr.findIndex((x) => x === lang) >= 0`; non-locale arrays stay silent), regex literal checks containing a locale-code token with optional flags on language-ish subjects (`/^zh/i.test(navigator.language)`, `navigator.language.match(/^zh/i)`, `/^(zh|en)/i.test(String(navigator.language || ''))`, `(navigator.language || '').match(/^zh/i)`, plus result comparisons/combinations (`!== null`, `=== true`, `&& ...`), `.exec()`, `.search(...)`, and wrapped `(/^zh/i).test(...)`), and array literal `['en', 'zh'].includes(lang)` plus `.indexOf()` integer comparisons (`['zh', 'en'].indexOf(lang) >= 0`, `!== -1`, `> -1`, `=== -1`, reversed `0 <= ['zh', 'en'].indexOf(lang)` / `-1 !== ...`, parenthesized `(['zh', 'en'].indexOf(lang)) >= 0`, string `lang.indexOf('zh') >= 0`, and callback `lang.toLowerCase().indexOf(x) >= 0`) and `.some()`/`.find()`/`.every()`/`.findIndex()` callback checks such as `['zh', 'en'].some((x) => lang.startsWith(x))`, `['zh', 'en'].every((x) => x !== lang)`, reversed `['zh', 'en'].some(x => x === lang)`, `.findIndex((x) => x === lang) >= 0`/`!== -1`/`=== -1`, multi-parameter/`function`/rest/destructured/TypeScript typed callbacks, parenthesized arrays (including TS `as const`/`satisfies` assertions) and TypeScript typed callback parameters/return types, normalized/wrapped or extra arguments such as `lang.startsWith(x.toLowerCase())`/`lang.startsWith(x, 0)`, callback/fromIndex `indexOf` variants such as `(x) => lang.startsWith(x)`, `indexOf(lang, 0)`, `lastIndexOf(lang, 1)`, `includes(lang, 0)`, and `['zh', 'en'].find(x => lang === x)`) are also recognized, while `foo(lang) === 'en'` is not. Also emits `js_language_map` for hardcoded user-facing values in object literals with >=2 locale-code keys (`({ zh: '中文文案', en: 'English copy' })[lang]`, `{ 'zh-CN': '...', 'en-US': '...' }`), `Object.fromEntries` pair-array/`new Map(...)` locale maps (including nested object-literal values, optional `Object?.fromEntries`, trailing commas, TS `as const`, and template interpolation guidance), `new Map(...)` locale maps used with a language lookup (chained `.get(lang)`/`.get(locale)` (including optional chaining and wrapped/normalized subjects) or assigned variable later accessed with `.get(language)`; no lookup or non-language `.get(role)` stays silent), computed-key locale maps (`{ [lang]: 'Computed key copy' }`, `{ [(lang || 'en').toLowerCase()]: 'Copy' }`), and object literals inside language-condition ternary branches (`lang === 'zh' ? ({ name: '中文文案', email: '邮箱' }[field] || '') : t('k')`), including nested locale objects and interpolated template values with JavaScript placeholder guidance, skipping technical keys (HTTP/style/config keys) at field-map layers while scanning nested locale objects and suppressing map values only for known HTTP methods/ISO currency codes/timezone regions/direction tokens (`ltr`/`rtl`)/locale codes/CSS class tokens/code-like technical strings (uppercase UI copy `OK`/`CANCEL` and slash copy `Yes/No`/`N/A` still warn), and skipping non-language-branch objects; guidance is to add values to the catalog and select via `t(...)`. Also emits `js_language_branch` for hardcoded copy in language-conditioned imperative/logical branches: logical `&&`/`||` fallbacks (`(lang === 'zh' && 'Logical and copy') || 'English fallback'`, `lang === 'zh' && '...'`), `switch (lang) { case 'zh': return '中文 switch 文案'; case 'en': return 'English switch copy' }`, and `if (lang === 'zh') { return '中文 if 文案' } else { return 'English if copy' }` / assignment/declaration branches (braced or unbraced single-statement, e.g. `if (lang === 'zh') declared = '中文 declared assignment'; else declared = 'English declared assignment'`) / single-line `if (...) return '...'; return '...'` returns, with the same `ain add`/`t(...)` and `t("<tag-or-key>", { name: expr })` template guidance. Covers reversed comparisons, parentheses, multi-line branches, Vue `<script>`, template `{{ ... }}` interpolations, and bound attribute expressions, while skipping branch literals nested in call arguments/arrays/objects/parentheses, comments, strings/regex/HTML comments, locale-code and dotted key tokens, CSS declarations using known or hyphenated properties, CSS-like class tokens (CSS utility prefixes/suffixes, digits, BEM `__`/`--`, snake_case/mixed underscore-hyphen; arbitrary custom class tokens like `page-title`, `dir-rtl`, `step-by-step` are reported), and non-language ternaries; a language-condition ternary nested inside a call is still scanned. |
| `internal/core/ignore.go` (package `core`) | Shared ignore matcher (`IgnoreFileNames` = `.ai18nignore`, `ai18nIgnore`; `ignoreMatcher`): project config `ignore` plus layered directory ignore files with gitignore-like glob compilation and matching (`*`, `**`, `?`, `[...]`, leading `/` anchoring, trailing `/`, trailing `/**`, `!` negation); used by Go source discovery, the SQLite index, `watch`, and the scanner. |
| `internal/core/locations.go`, `internal/core/locations_db.go`, `internal/core/locations_db_stub.go` (package `core`) | SQLite variable-location index (`LocationRow` with 1-based `line` and 0-based `start_byte`/`end_byte`, `LocationFilter`, `Manager.Locations`, metadata-based incremental `refreshLocationsIndex` called by `Manager.Update`) backed by pure-Go `modernc.org/sqlite`; WebAssembly builds use a stub (`locations_db_stub.go`). |
| `internal/core/watch.go` (package `core`) | Live source watcher: `DefaultWatchInterval` (`30s`), `MinWatchInterval` (`100ms`), `MaxWatchInterval` (`24h`), `ValidateWatchInterval`, `Manager.Watch(ctx, interval, onChange)`, and `sourceMetadataSignature` (path, size, nanosecond mtime) polling. |
| `internal/localeid` | Built-in language-subtag → uppercase identifier token table (88 world languages; unknown subtags uppercased, empty → `XX`). |
| `internal/cli/cli.go` + `cmd/ain/main.go` / `cmd/ai18n/main.go` | Shared CLI implementation: full subcommand dispatch (init, new-locale, add, set, search, update, check, generate, missing, scan, locations, watch, status, doctor, migrate, convert, set-source-locale, remove, edit-source, merge, export, import, completion, version, help), interspersed flag parsing, config auto-discovery/`--config` override, terminal prompts, `--json` reports on every subcommand except `completion`, completion scripts, and exit codes. `cmd/ain` is the primary `ain` binary; `cmd/ai18n` is a deprecated compatibility wrapper sharing the same implementation. |
| `cmd/ai18n-wasm/main.go` and `npm/` | Go-compiled WebAssembly bridge exposing sync constants/tag/variable/locale-code helpers on `globalThis.__ai18n`, and the npm package (`npm/bin/ain.cjs` CLI launcher, `npm/index.mjs` + `index.d.ts` JS/TS API, `npm/wasm/` artifacts). |
| `.ai18n.json` / `.ai18n.yaml` / `.ai18n.yml` / `ai18n.yaml` / `ai18n.yml` / `ai18n.json` | Project config (schema version 1, same snake_case fields in JSON or YAML): primary locale, file paths, `locations_db`, Go/frontend source scan directories, `frontend_skip_dirs`, `generated_file_patterns`, shared `ignore`, scanner directories/ignores, `generated_version`, and codegen targets (including `apple_strings` `locale_dirs`). Auto-discovered in priority order; `.ai18n.json` is the default `init` output. |
| `manifest.json` | Catalog metadata (`schema_version` 1, or 2 when `removed_slots` tombstones are present; `seed`, `source_locale`, `tag_prefix`, `tag_length`, optional `locale_codes`, optional sorted `removed_slots`) and the ordered list of messages (`tag`, `source`, optional metadata including `key`, `strings_key`, and `usage`, `locations`). |
| `locales/<locale>.json` | One JSON object per locale mapping every manifest tag to its text. The primary locale file maps tags to canonical source strings. |
| Generated interfaces | `go_output` (`messages_gen.go`) plus every configured `generate` target, all deterministic; code-generating targets carry a `Code generated by ai18n ... DO NOT EDIT.` header comment (PHP starts with `<?php` and has none; `locale_json`/`locale_json_keyed`/`namespace_manifest` are comment-free JSON with no header; `markdown`/`template` emits only the rendered template text). |
| Exported tables | `tag,variable,source` plus one column per existing locale, in sorted locale order; `variable` uses the same manifest `locale_codes` token as generated interfaces. |
| Location index | `locations.sqlite` next to the manifest (config `locations_db`; `backend/i18n/locations.sqlite` for the default layout): SQLite tables `indexed_files(file, sha256, size, mtime_ns, scanned_at)`, `message_locations(tag, variable, source, file, line, start_byte, end_byte)`, and `index_meta(key, value)` (semantic-key/tag/source/extraction fingerprint). Maintained incrementally by `ain update`/`ain watch` (metadata fast path on size + nanosecond mtime when the fingerprint matches; SHA-256 fallback; missing/changed fingerprint forces full reparse). |

Repository layout:

- `ai18n.go` (package `ai18n`) — public facade re-exporting types, functions, constants, and variables from `internal/core` (including `MessageInput`, `MessageSelector`, `AddOptions`, `AddBatchReport`, and `DoctorReport`).
- `internal/core/catalog.go` — manifest/locale manager, seed and tag codec via handyid, Go
  `MessageKey` output, validation, codegen comment translation helpers, and Go source scanning.
- `internal/core/tools.go` — strict JSON/YAML config, translation table import/export, and
  multi-language and React/Vue/Angular code generation.
- `internal/core/scan.go` — hardcoded-copy scanner; split with domain files
  `scan_go.go`, `scan_javascript.go`, `scan_python.go`, `scan_swift.go`, and the
  JS language scanner family `scan_js_lang.go`, `scan_js_lang_{maps,subjects,conditions,containers,arrays,lexer,branches}.go`.
- `internal/core/catalog.go` — split with `catalog_locale_files.go`,
  `catalog_validate.go`, `catalog_generated.go`, `catalog_add.go`,
  `catalog_ops_lifecycle.go`, and `catalog_ops.go`.
- `internal/core/tools.go` — split with `tools_codegen.go`, `tools_table.go`,
  `tools_codegen_exports.go`, `tools_go_runtime.go`, and `tools_render.go`.
- `internal/cli/cli.go` — split with `cli_commands.go`, `cli_catalog_ops.go`,
  and `cli_help.go`.
- `internal/core/frontend.go` — frontend usage/unknown-reference scanning for `frontend_source_dirs`, including target-aware validation against configured web/swift codegen targets and frontend skip directories.
- `internal/core/backfill.go` — deterministic automatic semantic-key backfill.
- `internal/core/comments.go` — all-locale `Translations:` comment formatting.
- `internal/core/order.go` — deterministic SHA-256 shuffled output ordering.
- `internal/core/retag_hint.go` — stale `EN_<old-tag>_<slug>` retag candidate hints.
- `internal/core/ignore.go` — shared ignore matcher for config `ignore` and directory
  `.ai18nignore`/`ai18nIgnore` files (gitignore-like patterns).
- `internal/core/doctor.go` — read-only `ain doctor` diagnostics, including non-fatal `warnings` for target output directories outside `scan_dirs`/`frontend_source_dirs`/`go_source_dirs` (`apple_strings` targets are excluded from those coverage warnings), configured `frontend_skip_dirs` hiding frontend source subdirectories, runtime codegen targets (including `go-runtime`/`vue-runtime` aliases and built-in `go_output`) that include `usage=resource` messages (`generate target <lang> (<output>) includes N usage=resource message(s) (<tags>); resource-only messages usually belong in resource targets such as apple_strings — use a dedicated namespace or message_namespace/message_scope/message_keys filters to keep them out of runtime output`; resource/data targets `apple_strings`, `markdown`, `template`, `locale_json`, `locale_json_keyed`, `namespace_manifest`, `key_map` do not trigger it), unused messages (excluding `usage: resource` and `apple_strings`-selected messages), and manifests with `removed_slots` tombstones when a pinned `generated_version` is older than `1.2.0`, plus base-semver comparison for the `generated_version` hint and the softened `locations_db` hint (`Run ain update to build the optional SQLite location index for ain locations, or keep locations_db on an ignored/untracked path if you do not commit it (doctor does not parse .gitignore).`, informational when you use `ain locations`).
- `internal/core/locations.go`, `internal/core/locations_db.go`, `internal/core/locations_db_stub.go` — SQLite
  variable-location index and WebAssembly stub.
- `internal/core/watch.go` — incremental source watcher (`Manager.Watch`) with metadata
  polling (`sourceMetadataSignature`).
- `internal/localeid/localeid.go` — built-in locale identifier code table.
- `internal/cli/` — shared CLI implementation; `cmd/ain/` — primary `ain` wrapper; `cmd/ai18n/` — deprecated compatibility wrapper.
- `cmd/ai18n-wasm/` — WebAssembly bridge; `npm/` — npm CLI launcher and JS/TS API.
- `.github/workflows/` — CI, release, and npm publish workflows.
- `examples/` — four committed, CI-checked examples (`vue/`: Go + Vue,
  `react/`: Python + React, `angular/`: JavaScript/Node.js + Angular,
  and `readme/`: multilingual README generator),
  with paired apps carrying `backend/i18n/` (manifest, locales,
  `locations.sqlite`, generated messages) and `frontend/`.
- `internal/tests/` — black-box library behavior suite (`internal/tests/catalog_test.go`) and
  end-to-end CLI suite against the built binary (`internal/tests/cli_test.go`).
- `examples/vue/backend/i18n/i18n_test.go` — Go runtime translation tests;
  `examples/react/backend/tests/test_runtime.py` — Python runtime tests;
  `examples/angular/backend/server/test.mjs` — Node.js runtime + HTTP tests.

## Core concepts

`ManifestMessage` optionally carries semantic metadata (`key`, `strings_key`, `usage`, `context`, `description`, `namespace`, `scope`; all omitted from JSON when empty). A non-empty `key` must be unique and drives generated variable names and key maps (`MessageKeys`/`messageKeys`/`MESSAGE_KEYS`). `strings_key` is an optional Apple `.strings` key override (1–128 characters starting with an ASCII letter or digit followed by letters/digits/`_ . : / -`, unique across the manifest via `duplicate manifest message strings_key ...`; omitted/empty is valid, while a blank CLI `--strings-key` is rejected) used by `apple_strings` before `key` and `tag`; metadata comments (`messageMetaComment`) include `strings_key=`. `usage` is optional and must be empty or `resource` (invalid values fail with `invalid message usage ... (expected resource or empty)`); `usage: resource` marks a resource-only message that counts as used, is excluded from `unused`/`unused_tags`/`unused_keys` and doctor unused warnings, and is protected from `ain remove --prune-unused`. Doctor also adds a non-fatal warning when a configured runtime codegen target includes `usage: resource` messages; resource/data targets (`apple_strings`, `markdown`, `template`, `locale_json`, `locale_json_keyed`, `namespace_manifest`, `key_map`) do not trigger it. Metadata comments include `usage=`; messages selected by any configured `apple_strings` target also count as used and are excluded from unused/prune automatically. Write paths ensure every message has a key: `assignMissingKeys` (`internal/core/backfill.go`) backfills messages without `key` on `AddBatch`/`Update`/`Convert` (and newly added messages in `AddBatch`) with the deterministic romanized source slug (`derivedKeyBase`, bounded like variable slugs); when that key is already used by a different identity (`source + "\x00" + context`), `_<8 lowercase hex>` from `SHA-256(identity)` is appended (and a numeric counter only on a hash collision). Identical unkeyed `source` + `context` duplicates derive the same key and still fail validation as duplicate keys. Existing keys are preserved; auto-derived keys (including collision-suffixed keys, recognized by `isDerivedKeyForSource`) keep source-based variable slugs so generated variable names stay stable across backfill. Read-only paths do not mutate a manifest; hand-edited manifests with unkeyed messages remain readable/checkable, and `Update`/`Convert`/`AddBatch` write the derived keys. Manifest `removed_slots` records sorted 1-based tombstoned slots (stable-slot removal); messages plus tombstones must cover `1..total` without overlap, and new messages allocate after `max(message slot, removed slot)+1`.

| Concept | Meaning |
| --- | --- |
| **Primary language / primary locale** | The canonical source language chosen for this project with `ain init --source-locale <locale>`. Every other locale is an additional language. |
| **Additional language / locale** | Any other BCP-47 locale tag you translate into (`zh-CN`, `ja-JP`, `ko-KR`, `fr-FR`, `it-IT`, `ar`, ...). Locale files are created with `ain new-locale` or automatically by `ain add --translation`. |
| **Message** | One human-readable text in the primary language with a canonical source string, for example `"Hello World"` or `"Welcome, {name}"`. |
| **Seed** | The string stored as `manifest.json` `"seed"` that drives tag generation. Built-in stable default: `"ai18n"`. Every tag depends on the seed and slot. |
| **Slot** | The 1-based sequential catalog index. Slots fill 4-character tags first, then 5 through 12 characters as each width segment fills. The first message added is slot 1, the second slot 2, and so on. |
| **Tag** | A short stable ID of the form `<UNID>` (4–12 characters, handyid Basic mode), for example `DrFj`. Assigned once from the next sequential slot and never recomputed from the text. |
| **Variable** | A readable, locale-aware generated identifier of the form `<PRIMARY>_<UNID>_<slug>`, for example `EN_DrFj_hello_world` (all targets; the slug is lowercase everywhere). Used in code instead of raw strings. |
| **Manifest** | `manifest.json`: the catalog metadata (`schema_version` 1 or 2 with `removed_slots` tombstones, `seed`, `source_locale`, `tag_prefix`, `tag_length`, optional `locale_codes`, optional sorted `removed_slots`) and messages with tag, canonical source, optional metadata (`key`, `strings_key`, `usage`, ...), and reference locations. |
| **Locale file** | `locales/<locale>.json`: a JSON object mapping every tag to its text in that locale. The primary locale file maps tags to the canonical source strings. |
| **Locale identifier code** | The uppercase token used as `<PRIMARY>` in variable names. Derived from the language subtag via `manifest.json` `locale_codes` or the built-in table in `internal/localeid` (`en`→`EN`, `zh`→`CN`, `ja`→`JP`, ...; unknown subtags uppercased; empty → `XX`). |
| **Generated interface** | A language-native module emitted from the manifest: Go `MessageKey` variables (or generic constants), React/Vue/Angular constants and runtimes, and Python/JS/TS/Rust/PHP/Java/C#/Ruby/Kotlin constants plus the self-contained Swift `I18n` runtime. |
| **Location** | A Go source file that references a generated variable or contains an exact known semantic-key literal in an i18n-importing file; kept current in the manifest and in the SQLite index by `ain update`/`ain watch` and used to detect unused messages. |
| **Location index** | `locations.sqlite` next to the manifest (config `locations_db`; e.g. `backend/i18n/locations.sqlite` or `i18n/locations.sqlite`): per-usage `tag`, `variable` (generated variable or `key:<semantic-key>`), `source`, `file`, 1-based `line`, and 0-based `start_byte`/`end_byte` offsets of the `i18n.VarName` selector or key string literal queried by `ain locations`. Maintained via metadata (size + nanosecond mtime) reuse and SHA-256 content checks, invalidated by `index_meta.semantic_keys` (semantic keys + tag/source + extraction version) when absent or changed. |
| **Ignore rules** | Project config `ignore` plus directory `.ai18nignore`/`ai18nIgnore` files excluded from Go source discovery, the SQLite index, `watch`, and `scan` (scanner-only `scan_ignore` adds more). |
| **Scanner** | `ain scan`: best-effort detector for raw `i18n.M("literal")` errors and suspected hardcoded frontend/backend copy warnings. |

Placeholders come in two styles and `ain check` validates both in every
locale against the canonical source:

- **Go-style format verbs** (`%s`, `%d`, `%0.2f`, `%v`, ...):
  `%[-+# 0]*\d*(?:\.\d+)?[a-zA-Z%]` tokens must keep the same count and order.
  The scanner recognizes literal `%%` and ordinary prose percentages such as
  `100% complete` / `100% organic` (digits followed by `%` + space + letter)
  rather than misreading them as `% c` verbs; real format verbs are still
  validated.
- **Brace placeholders** (`{name}`, `{count}`, `{user_name}`, ...):
  `\{[A-Za-z0-9_]+\}` tokens must keep the same count and order by default;
  mismatches fail with `placeholder count mismatch` or `placeholder order
  mismatch (set placeholder_order: any to allow reordering)`. Setting
  `placeholder_order: any` in config accepts the same placeholder multiset
  (names and counts) in any language-specific order.

The React/Vue/Angular `t(tag, params)` helpers interpolate `{name}` from
`params`; Go
code can use `fmt.Sprintf` with format verbs or replace braces explicitly;
Python can use `str.format(...)` after translation.

### Manifest and locale files

Manifest message entry:

```json
{
  "schema_version": 2,
  "seed": "ai18n",
  "source_locale": "en-US",
  "tag_prefix": "",
  "tag_length": 4,
  "removed_slots": [2],
  "messages": [
    {
      "tag": "DrFj",
      "source": "Hello World",
      "strings_key": "CFBundleDisplayName",
      "usage": "resource",
      "locations": ["backend/handlers/hello.go"]
    },
    {
      "tag": "JehP",
      "source": "Welcome",
      "locations": []
    }
  ]
}
```

`removed_slots` is optional and omitted when empty; it records tombstoned
1-based slots from `ain remove --keep-slots` / `--prune-unused`. Validation
requires messages plus tombstones to cover `1..total` without overlap or gaps,
tombstones are never reused, and allocation uses
`max(message slot, removed slot) + 1`. `--compact` clears tombstones and
compacts messages. `writeManifest` writes `schema_version: 2` when
`removed_slots` is non-empty and normalizes to `schema_version: 1` when no
tombstones exist (compacting away tombstones returns to 1). `validateManifest`
accepts both `1` and `2`: older `schema_version: 1` manifests that still carry
`removed_slots` are readable and upgrade to `2` on the next manifest write,
while any other version fails with `unsupported manifest header`. Older ai18n
binaries (before `1.2.0`) reject `schema_version: 2` at the header with
`unsupported manifest header` instead of an opaque slot error; bump
`generated_version` and upgrade before editing with older binaries. Manifest
message `strings_key` is optional and omitted when empty; it supplies the
`.strings` key override for `apple_strings` (`strings_key` → `key` → `tag`).
Manifest message `usage` is optional and omitted when empty; the only
non-empty value is `resource` (resource-only messages excluded from
unused/prune).

A locale file maps the same tags to text:

```json
{
  "DrFj": "Bonjour le monde"
}
```

An optional `locale_codes` object may override identifier tokens per language
subtag or full locale (keys must be valid locale tags; values must be 1–16
ASCII letters/digits starting with a letter):

```json
{
  "locale_codes": { "en": "ENG", "tlh": "KLI" }
}
```

`Manifest.LocaleIdentifierCode(locale)` checks the custom map first (exact
normalized locale, then language subtag), then falls back to
`internal/localeid`. `ain check` validates every key and value.

Generated Go `MessageKey` variables:

```go
// Code generated by ai18n. DO NOT EDIT.

package i18n

// Generated message keys (source text + stable variable-length tag suffix).
var (
	// EN_DrFj_hello_world is "Hello World" (DrFj).
	EN_DrFj_hello_world = MessageKey{source: "Hello World", tag: "DrFj"}

	// EN_JF34_welcome_name is "Welcome, {name}" (JF34).
	EN_JF34_welcome_name = MessageKey{source: "Welcome, {name}", tag: "JF34"}
)
```

## Seed and tag algorithm

Tags are computed by `github.com/FachengG/handyid v1.0.9` (frozen format v1)
from the seed and a 1-based slot. The built-in default is the stable constant
`ai18n.DefaultSeed = "ai18n"`, which `ain init` and `Manager.Init` store in
`manifest.json`. The seed can be customized only at init:

- `ain init --source-locale en-US --seed <seed>` stores an explicit plain seed
  string without control characters. Any seed containing non-whitespace is
  accepted (surrounding whitespace is trimmed and the stored seed is used verbatim as bytes);
  handyid structured seed values (serialized in the `...HIDSEED1...` form) are rejected with an
  `unsupported catalog seed` error because ai18n uses handyid Basic mode only.
- `ain init --source-locale en-US --random-seed` generates a random plain seed
  string (32 lowercase hexadecimal characters from 16 random bytes) for handyid
  Basic mode (4–12-character tags, no checksum, readability, cryptographic mode,
  or signatures). The generated seed is stored in both the config `seed` field
  and `manifest.json`, so it is preserved in version control. It exists for
  projects that intentionally want a separate tag namespace. `--seed` and
  `--random-seed` are mutually exclusive.
- `NewTagCodec` accepts plain seed strings without leading or trailing
  whitespace or control characters (blank, whitespace-padded, control-char,
  and handyid structured-seed shapes are rejected; interior spaces remain valid) and builds a handyid Basic format-v1
  generator (`TagCodec.MinLength`/`MaxLength` are 4/12; `TotalSlotsBig` exposes
  exact capacity). Catalog tags are not secrets; plain user-provided seeds are
  ideal.
- The resolved seed (default, explicit, or generated) is written to the config
  `seed` field; `Check` fails if config `seed` and `manifest.seed` disagree.

On custom seeds the CLI prints: `warning: custom seed controls every generated
tag; it is stored in the project config seed field and manifest.json; changing
or losing it later resets all tags (manifest entries, locale keys, generated
constants and code references)`. With `--json` the warning is omitted from
stderr and the `init` report instead includes `custom_seed: true` plus the
full seed and decoded seed diagnostics.
Human `init`/`doctor`/`status` output shortens seeds longer than 40 Unicode
code points (not grapheme clusters) to the first 12 code points plus `...`
(with an init hint pointing at config/manifest). Slicing is rune-safe so
multi-byte UTF-8 seeds are never split, though combining marks/emoji ZWJ
sequences may split between code points while remaining valid UTF-8.
`doctor --json`/`status --json` always include both full `seed` and
`seed_display` keys (even for short seeds, where both equal the seed value
such as `"ai18n"`; both are empty strings when no manifest seed is
available). They also always include decoded diagnostics from
`InspectSeed(seed)`: `seed_kind` (`plain`/`invalid`, empty for no seed),
`seed_profile` (`basic` for valid plain seeds; `invalid` for invalid or
unsupported non-empty seeds), `seed_min_length` (4), `seed_max_length` (12),
`seed_checksum`, `seed_readability`, and `seed_cryptographic` (all false in
Basic mode). Human `init`/`doctor`/`status` lines include `profile=basic` (or
`profile=unknown`/`profile=invalid` when unavailable/invalid). The built-in
`ai18n` seed is stable and appropriate for most projects.

### Steps

1. **Shuffled alphabet.** Start from the 20-character alphabet
   `3457DFHJPRTaefhjnrty` (case-sensitive; look-alike glyphs such as
   `0/O/o`, `1/I/i/L/l`, `2/Z/z`, `6/G/b`, `8/B`, `9/g`, `S/s`, `U/u`,
   `V/v`, and the `K/k` pair are excluded). handyid performs a deterministic
   Fisher-Yates shuffle: for `i` from 19 down to 1, compute
   `SHA-256(seed + ":shuffle:" + decimal(counter))`, take the first eight
   bytes as a big-endian `uint64`, derive `j = next mod (i+1)`, and swap
   positions `i` and `j`; `counter` increments on each iteration. For the
   default seed `ai18n` this yields `5DP7fe4JRTFyn3trHajh`.
2. **Round coefficients.** For rounds `0..3`, handyid derives constants from
   `SHA-256(seed + ":" + decimal(round))`: `k2`, `k1`, and `salt` in
   `[1, 1000003]`, and `k0` in `[0, 1000002]`.
3. **Fixed-width segments.** For handyid Basic mode, slots fill
   4-character codes first, then 5, 6, and so on up to 12. Each width `w`
   owns `20^w` slots. The total across widths 4–12 is
   `sum(20^4..20^12) = 4,311,578,947,360,000`.
4. **Four-round Feistel PRP.** For a zero-based index inside a width segment,
   split it into base-20 halves with moduli `20^floor(w/2)` and
   `20^ceil(w/2)` and apply four Feistel rounds
   `(a, b) -> (b, a + f(b) mod aMod)`, where `f(x)` is a deterministic
   quadratic polynomial using the round coefficients; the two moduli swap
   each round. A Feistel network is invertible for any `f`, so the mapping is
   a permutation of the entire segment: gapless, collision-free, and exactly
   reversible.
5. **Encode/decode.** Encoding permutes the segment index, renders it as
   most-significant-first base-20 digits, and maps digits through the seeded
   shuffled alphabet; decoding reverses the steps to recover the slot. There
   is no runtime randomness, clock, map-order dependence, collision retry,
   salt, or database lookup.
6. **Stability and consequences.** Tags are persisted in `manifest.json`;
   decoding and validation use the stored seed. The format (v1), alphabet,
   shuffle, and Feistel construction are frozen with persisted tags. Changing
   or losing the seed after messages exist changes every slot-to-tag mapping,
   so all persisted tags, locale keys, generated constants, and code
   references become invalid and `ain check` fails. Only set a custom seed
   at `ain init --seed` or `--random-seed` before adding messages (and
   store the manifest seed safely, since a random seed cannot be reconstructed
   from the default), or plan a full migration.

### Width segments and boundary values

Each width segment fills completely before allocation moves to the next:

| Width | Capacity (`20^w`) | Slot range | Boundary note |
| --- | --- | --- | --- |
| 4 | 160,000 | 1 – 160,000 | Slot 1 is the first 4-char tag; slot 160,000 is the last 4-char tag. |
| 5 | 3,200,000 | 160,001 – 3,360,000 | Slot 160,001 is the first 5-char tag; slot 3,360,000 is the last. |
| 6 | 64,000,000 | 3,360,001 – 67,360,000 | Slot 3,360,001 is the first 6-char tag. |
| 7 | 1,280,000,000 | 67,360,001 – 1,347,360,000 | Cumulative capacity after width 7: 1,347,360,000. |
| 8 | 25,600,000,000 | 1,347,360,001 – 26,947,360,000 | |
| 9 | 512,000,000,000 | 26,947,360,001 – 538,947,360,000 | |
| 10 | 10,240,000,000,000 | 538,947,360,001 – 10,778,947,360,000 | |
| 11 | 204,800,000,000,000 | 10,778,947,360,001 – 215,578,947,360,000 | Slot 215,578,947,360,001 is the first 12-char tag. |
| 12 | 4,096,000,000,000,000 | 215,578,947,360,001 – 4,311,578,947,360,000 | Slot 4,311,578,947,360,000 is the final Basic/default slot. |

Slots outside `1..4,311,578,947,360,000` are rejected (`tag space exhausted`
when allocating, or an invalid tag when decoding). All tags use no prefix;
the manifest header pins the frozen `tag_prefix = ""` and minimum width
`tag_length = 4`: codes are 4–12 characters (handyid Basic mode).

Example mappings:

| Seed | Shuffled alphabet | Slot 1 | Slot 2 | Slot 3 | Slot 4 |
| --- | --- | --- | --- | --- | --- |
| `ai18n` (built-in default) | `5DP7fe4JRTFyn3trHajh` | `DrFj` | `JF34` | `JehP` | `eH3P` |
| `<custom-seed>` (user-provided or `--random-seed`) | derived by handyid from the seed string | not pinned (each seed maps slots differently) | | | |

`TotalSlots` is `4,311,578,947,360,000` for every Basic seed (the table and
slot-limit sentence above); handyid's tests pin that sum as
`sum(20^4..20^12)`. `TotalSlotsBig` reports the same exact capacity. The
format, alphabet, shuffle, and Feistel construction are frozen with persisted
tags and must not change.

## Variable name derivation

Generated identifiers follow the locale-aware pattern:

```text
<PRIMARY>_<UNID>_<slug>
```

- **Prefix and case:** every target uses `<PRIMARY>_<UNID>_<slug>` with the
  UNID immediately after the locale token and lowercase slug words
  (`EN_DrFj_hello_world`), including constant-style targets
  (`rust`, `php`, `java`, `csharp`, `ruby`, `kotlin`, `swift`). The UNID keeps names
  unique even when two messages share the same readable slug. Slugs come from
  the message's explicit semantic `key` when present, otherwise from the source
  text.
- **Meaningful words:** up to 8 words from the source text, extracted as
  Unicode letters/digits runs and joined by `_`, lowercased, at most 64 runes
  (otherwise the slug is `message`). For example `"Hello World"`
  becomes `hello_world`; `"Welcome, {name}"` becomes
  `welcome_name` (braces and punctuation split words). Auto-derived semantic key
  slugs (when `--key` is omitted) use the same source slug bounded by config
  `key_max_length` (`8..64`, default 64); explicit `--key` values are never
  truncated and generated identifier slugs remain capped at 8 words/64 runes.
- **Promoting source locale:** `ain set-source-locale` preserves tags/slots/keys
  but changes the `<PRIMARY>` locale-code prefix and source-derived slug of
  generated variables (`EN_DrFj_...` → `CN_DrFj_...`); `--mapping-out` writes the
  old→new variable mapping, after which code references must be updated and
  `ain update` run. `remove` compacts slots and reports `old_tag → new_tag`
  variable mappings for later messages.
- **Primary locale code:** the uppercase token is resolved by
  `Manifest.LocaleIdentifierCode(locale)`: first a matching entry in the
  manifest's optional `locale_codes` map (exact normalized locale key, then
  language subtag), then the built-in common-language table in
  `internal/localeid/localeid.go` (88 world-language subtags: `en`→`EN`,
  `zh`→`CN`, `ja`→`JP`, `ko`→`KR`, `fr`→`FR`, `it`→`IT`, `de`→`DE`,
  `es`→`ES`, `pt`→`PT`, `ru`→`RU`, `ar`→`AR`, `hi`→`HI`, `bn`→`BD`,
  `sw`→`KE`, `ta`→`IN`, `te`→`TE`, `vi`→`VI`, `yue`→`HK`, etc.). Unknown
  language subtags are uppercased as-is; an empty subtag becomes `XX`.
  Note that the built-in token is based only on the language subtag, so
  variants sharing a language share a code (`zh-CN`/`zh-TW` → `CN`,
  `pt-BR`/`pt-PT` → `PT`, `en-US`/`en-GB` → `EN`), unless a custom
  `locale_codes` entry overrides an exact locale or subtag. Custom values must
  be 1–16 ASCII letters/digits starting with a letter and are used uppercase
  (the manifest preserves the written value). See the P.S. reference section in
  [`design.md`](design.md#ps-common-locale-identifier-codes-reference)
  (and its localized counterparts `design.zh-CN.md`, `design.ja.md`,
  `design.ko.md`, `design.es.md`) for the built-in reference list.
- **Original Unicode vs romanization fallback:** all currently supported
  targets accept Unicode letters directly in identifiers, so the original
  source words are kept (for example `CN_eH3P_美好的一天`). The naming code
  also has a fallback that romanizes/pinyinizes words with
  `github.com/mozillazg/go-unidecode v0.2.0` into lowercase ASCII identifier
  words (for identifier policies that cannot accept Unicode). The suffix is
  the bare UNID (`DrFj`), so the variable remains
  unique and stable.

`MessageVarName(sourceLocale, source, tag)` returns the exported Go variable
name using the built-in `localeid` table; `ai18n.LocaleIdentifierCode(locale)`
exposes the same built-in lookup. Codegen, manifest location mapping, and the
export table `variable` column use `Manifest.LocaleIdentifierCode`, so a
custom `locale_codes` token applies everywhere consistently.

## Validation engine

`ain check` runs a fixed validation pipeline, collects every violation
instead of stopping at the first, and exits `1` when any violation exists (the
terminal summary shows up to 80 violations; `--json` includes the full list):

- **Manifest header:** `schema_version` is `1` or `2` (`2` is used when
  `removed_slots` tombstones are present; other versions fail with
  `unsupported manifest header: got schema_version=...`, and older ai18n
  binaries before `1.2.0` reject schema_version 2 at this header), frozen
  `tag_prefix` (`""`) and
  `tag_length` (4), non-empty valid `source_locale`, non-empty valid seed.
  Optional `locale_codes` entries must have valid locale-tag keys and values of
  1–16 ASCII letters/digits starting with a letter (failures report
  `invalid locale_codes key ...` / `invalid locale_codes value ...`).
  `removed_slots` must be sorted ascending and contain unique positive 1-based
  slots (validation rejects unsorted entries with
  `manifest removed_slots must be sorted ascending`); messages plus tombstones
  must cover `1..(messages+removed_slots)` sequentially without overlap,
  duplicates, or gaps (invalid header/slot failures report
  `invalid or duplicate removed slot ...` / `removed slot ... exceeds ...` /
  `does not match the sequential slot for seed ...`).
- **Message entries:** non-empty tag/source, unique tags and sources, tag
  decodes under the manifest seed, and message slots plus `removed_slots` cover
  exactly `1..total` without duplicates or gaps (a violation catches a changed
  seed or hand-edited tags). Tags are assigned in sequential slot order;
  tombstoned slots are never reused and new messages allocate after
  `max(message slot, removed slot)+1`. Optional metadata is validated:
  `key`/`strings_key` use 1–128 characters starting with an ASCII letter or
  digit followed by letters, digits, `_ . : / -` and must be unique across the
  manifest (`duplicate manifest message key ...` / `duplicate manifest message
  strings_key ...`; omitted/empty `strings_key` is valid, while blank CLI
  `--strings-key` is rejected), `usage` must be empty or `resource` (invalid
  values fail with `invalid message usage ... (expected resource or empty)`),
  and `scope` must be
  `frontend`, `backend`, or `shared`.
- **Locale files:** the primary locale file exists; every locale contains
  every manifest tag with a non-empty value; no unknown tags; the primary
  locale value equals the canonical source.
- **Generic language rules keyed only by declared locale codes:** `en*`
  locales reject CJK characters (Han, CJK punctuation, full-width forms); an
  `en*` primary locale also rejects CJK in sources. No language is hardcoded.
  Every other locale is accepted as written, including RTL locales such as
  `ar`, `he`, `fa`, and `ur`.
- **Format verbs:** tokens matching
  `%[-+# 0]*\d*(?:\.\d+)?[a-zA-Z%]` (excluding literal `%%` and prose
  percent phrases such as `100% complete`) must have the same count and order
  in every translation as in the canonical source (`fmt verb count mismatch` /
  `fmt verb order mismatch`).
- **Brace placeholders:** tokens matching `\{[A-Za-z0-9_]+\}` (`{name}`,
  `{count}`, ...) must have the same count and order in every translation as
  in the canonical source by default (`placeholder count mismatch` /
  `placeholder order mismatch`); `placeholder_order: any` requires the same
  multiset of placeholder names instead of the same order.
- **Reference locations:** manifest `locations` equal the files that actually
  reference each generated variable or contain an exact known semantic-key
  literal in an i18n-importing Go file (`ain update` refreshes them,
  honoring project `ignore` and directory ignore files; configured generated
  output paths are excluded automatically).
- **Generated freshness:** the `go_output` file (unless `none`) and every
  configured `generate` target must byte-match regeneration from the current
  manifest.
- **Go AST scan:** non-test Go files under `go_source_dirs` that import a
  package whose import path is `i18n` or ends in `/i18n` are parsed (respecting
  `ignore` and directory ignore files, and automatically skipping configured
  generated output paths `go_output` + every `generate[].output`); calls of the
  form `i18n.M("literal")`
  (using the import's local name) fail with `file:line`. Built-in skip
  directories are dot-prefixed names plus `rpc`, `db`, `i18n`, `testdata`,
  `node_modules`, `vendor`, `dist`, `build`, and `tmp`; `go_skip_dirs` adds
  more base names. Unknown `i18n.EN_*` generated variable references (a
  variable not in the manifest) are also violations; when the unknown name has
  the shape `EN_<old-tag>_<slug>` and a manifest message matches its
  locale-code prefix and slug, the violation appends a `(did you mean
  EN_<new-tag>_<slug>? the catalog seed changed; generated variable names use
  the new tag)` hint (sorted candidates when several match; multiple use
  `(did you mean one of A, B, C, ...? ...)`) to speed
  retagging after a seed change, while keeping the fail-closed
  `unknown message variables` label unchanged. Exact known manifest
  semantic-key string literals in these i18n-importing Go files count as
  usages and feed manifest locations, while ignoring blank-import-only files,
  import paths and struct tags. Distinctive namespaced keys containing `.`,
  `-`, `/`, or `:` match anywhere in such files; ambiguous simple-word keys
  (for example `ok` or `error`) and underscore-only snake_case keys (including
  automatic source-slug keys such as `currency_market`) require an i18n lookup
  call (`TranslateKey`/`Translate`/`T` arguments), a `key`-named composite
  field, or a `key`-named variable/assignment target (`TranslateForScope` uses
  key arg index 2) so ordinary map values, JSON/API field names, or status
  strings do not become false usages. Context-free literal matching only
  applies to keys present in the manifest; a literal in the explicit key
  argument of a direct `TranslateKey(...)` call is instead reported as an
  `unknown message key` violation when no manifest message has that key
  (while unknown ordinary string literals remain ignored).
- **Frontend references:** `frontend_source_dirs` TS/TSX/JS/JSX/MJS/CJS/Vue
  and Swift files are scanned for generated identifiers and semantic key
  lookups. When relevant codegen targets are configured, each static reference
  is checked against the union of messages included by configured web targets
  (for web files) or `swift` targets (for Swift files) after target filters;
  visible messages excluded by every relevant target fail closed, naming
  key/identifier, tag, scope, category, and target labels/filters. Excluded
  dynamic-key string literals do not violate and do not mark messages used;
  allowed dynamic literals do. Without relevant targets the previous
  visible-scope behavior applies.
- **Unused messages** are counted and reported as `unused_entries` in the
  human summary (JSON field `unused`) but do not fail. Messages with
  `usage: "resource"` and messages selected by any configured `apple_strings`
  target (after `message_scope`/`message_namespace`/`message_keys` filters)
  count as `used` and are excluded from `unused`, `unused_tags`, and
  `unused_keys`; they therefore do not trigger `unused_threshold` or doctor
  unused warnings and are protected from `ain remove --prune-unused`.
  `--json` emits the structured `CheckReport`.

Additional validation applies whenever a translation is written by `add
--translation`, `set`, `import`, or validation: translations must be non-empty
(except scaffolds in non-primary locales, which `check` reports as missing),
the primary locale value must equal the canonical source, an `en*` locale
must not contain CJK, and format verbs and brace placeholders must match the
source in count and order. The SQLite location index is derived by `update`
and is not itself validated by `check`; `check` always parses Go sources
directly.

### `CheckReport` JSON shape

```json
{
  "ok": true,
  "locales": ["en-US", "zh-CN"],
  "messages": 2,
  "vars": 2,
  "usages": 0,
  "go_usages": 0,
  "used": 0,
  "unused": 2,
  "unused_tags": ["3rPj", "JehP"],
  "unused_keys": ["entry.one", "entry.two"],
  "missing_total": 0,
  "generator_version": "v1.2.0",
  "violations": [],
  "stale_locations": 0
}
```

`frontend_usages`, `frontend_dynamic_usages`, and `frontend_used` are
`omitempty`; `conflict_counts` is included only when conflicts exist.
`unused_tags` and `unused_keys` are sorted `omitempty` lists naming the exact
messages counted by `unused` (messages without a semantic key appear only in
`unused_tags`). Messages with `usage: resource` and messages selected by
configured `apple_strings` targets count in `used` and are omitted from both
unused lists. `missing_total` counts missing or blank translations across
locales and matches the length of `ain missing --json` (which returns the
array itself). `usage_by_language` maps each language with static recognized
references (`go`, `ts`, `tsx`, `js`, `jsx`, `mjs`, `cjs`, `vue`, `swift`) to
its usage count; frontend dynamic-key literals are excluded from usage counts.
`used_by_language` maps each language to the number of distinct messages
referenced, including frontend dynamic-key recognition. Both maps are
`omitempty` (omitted when empty). Usage counts are global across all configured
source directories, so shared messages referenced by native Swift/Go code count
toward `frontend_used`/`used` even when a web target excludes shared scope.

`used` counts messages referenced by Go locations or frontend scanning;
`frontend_usages` counts static frontend identifier/key-call matches;
`frontend_dynamic_usages` counts exact known frontend-visible semantic-key
string literal occurrences outside static calls (metadata resolved through
`t(variable)`); `frontend_used` counts distinct frontend-referenced messages.
Frontend scanning uses only `frontend`, `shared`, and unset-scope messages;
explicitly `backend`-only messages are excluded. For statically referenced
visible messages, configured web/swift targets narrow the allowed set to their
union: excluded static references are violations and are not marked used,
while excluded dynamic-key literals are ignored for both violations and usage
(allowed dynamic literals still count). `unused` counts messages with neither
Go locations nor frontend references, excluding messages with `usage:
resource` and messages selected by configured `apple_strings` targets. Missing `frontend_source_dirs`
directories, unknown frontend identifiers/keys, target-excluded static
references, and `unused_threshold` overruns (or `--max-unused`) are violations.

## SQLite location index and incremental scanning

`ain update` (and every update triggered by `ain watch`) incrementally
refreshes the variable-location index at `locations_db` (default
`locations.sqlite` next to the manifest, e.g. `backend/i18n/locations.sqlite`
for `backend/i18n/manifest.json` or `i18n/locations.sqlite` for
`i18n/manifest.json`) after
refreshing manifest locations and generated files. `ain add` refreshes
generated files but does not sync the index; run `ain update` before
querying it. `ain check` remains a full independent Go AST scan and never
reads the index.

- **Engine:** pure-Go `modernc.org/sqlite` (no CGO), so release binaries stay
  static and cross-compile. WebAssembly builds compile `internal/core/locations_db_stub.go`
  instead: `refreshLocationsIndex` returns an error and `Locations` reports
  that the index is unavailable.
- **Schema:** `indexed_files(file TEXT PRIMARY KEY, sha256 TEXT NOT NULL,
  size INTEGER NOT NULL, mtime_ns INTEGER NOT NULL, scanned_at TEXT NOT NULL)`
  and `message_locations(tag, variable, source, file, line, start_byte,
  end_byte)` with primary key `(tag, file, start_byte)` and indexes
  `idx_message_locations_file(file, line, start_byte)` and
  `idx_message_locations_variable(variable)`, plus
  `index_meta(key TEXT PRIMARY KEY, value TEXT NOT NULL)`. `index_meta`
  stores a `semantic_keys` fingerprint over the sorted manifest semantic keys
  with their tag/source mapping and extraction version; when it is missing (for
  example upgrading an older database) or changes (keys added/removed/renamed,
  or a key's tag/source changed), `refreshLocationsIndex` forces one full
  reparse so cached semantic-key rows are refreshed instead of repeated
  forever by the metadata/SHA fast paths.
- **Incremental scan:** each update walks the configured Go source
  directories through `sourceFiles` (built-in Go skips, automatic exclusion of
  configured generated output paths `go_output` + every `generate[].output`,
  plus project `ignore` and directory `.ai18nignore`/`ai18nIgnore` files). For
  each file it first
  compares the on-disk `size` and nanosecond `mtime_ns` with `indexed_files`:
  when both match, the stored `message_locations` rows are reused **without
  reading the file content at all**. Otherwise it reads the file and computes
  SHA-256: if the hash matches the stored hash, it is a metadata-only change
  (for example `git touch`), so the rows are kept and only `size`, `mtime_ns`,
  and `scanned_at` are updated; a different hash (or a new file) is parsed
  with `go/parser` and replaces that file's rows; rows and `indexed_files`
  entries for deleted files are removed, and `index_meta.semantic_keys` is
  updated in the same transaction. All work commits in one transaction, and
  unknown variable names/semantic keys are validated before the database
  commit so a failure never leaves a partial index. Semantic-key literal
  usages are stored with `variable = "key:<key>"` and the literal's byte
  range; generated-variable rows keep the variable name and selector range.
- **Metadata caveat:** an edit that preserves both file size and nanosecond
  mtime matches the fast path and is not re-read until the metadata changes;
  `ain check` remains a full independent AST scan and does not consult the
  index.
- **Byte offsets:** `line` is 1-based (human-friendly) and `start_byte` /
  `end_byte` are 0-based byte offsets in the UTF-8 file covering the full
  `i18n.VarName` selector expression (for example the bytes of
  `i18n.EN_DrFj_hello_world`) or the full quoted semantic-key
  string literal, so agents can edit the exact reference without searching.
  Invalid ranges cannot be produced by the AST positions.
- **Rows:** one row per generated variable usage (`variable` is the generated
  variable name using the manifest `locale_codes` token) and per exact known
  semantic-key string literal in scanned Go sources (respecting `ignore` and
  directory ignore files; `variable` is `key:<key>` and byte offsets cover the
  string literal). Returned usages (including reused rows) also drive the
  manifest `locations` refresh in the same `Update` call.
- **Query API:** `Manager.Locations(LocationFilter)` (and `ain locations`)
  returns `[]LocationRow` ordered by `file`, `line`, `start_byte`, `tag`. `Tag`
  and `Variable` match exactly; `Source` and `File` match substrings. A missing
  database returns
  `locations database not found: <path> (run "ain update" first)`; with
  `locations_db: none` it returns `locations index is disabled (locations_db: none)`.
When the optional index is absent, `ain doctor` hints: `Run ain update to build the optional SQLite location index for ain locations, or keep locations_db on an ignored/untracked path if you do not commit it (doctor does not parse .gitignore).` The hint is informational when you use `ain locations`; doctor does not parse `.gitignore`.

## Incremental watch

`ain watch [--interval <duration>] [--once]` (`Manager.Watch`) runs an
initial `Update` immediately, then polls a metadata signature
(`sourceMetadataSignature`) of the scanned Go files at the interval. The
signature hashes only each file's relative path, `size`, and nanosecond
`mtime_ns` — it reads no file content — and respects configured generated
output exclusion, project `ignore`, and directory ignore files. When the signature changes, `Update` runs again
(incrementally refreshing the SQLite index for changed files via the metadata
fast path and SHA-256 check, manifest locations, and generated files) and
reports the `UpdateReport`; it stops cleanly when the context is canceled
(SIGINT/SIGTERM in the CLI). `--once` runs one update and exits. Bounds:
`DefaultWatchInterval` = `30s`, `MinWatchInterval` = `100ms`,
`MaxWatchInterval` = `24h`, `ValidateWatchInterval(duration)` rejects
out-of-range values; the interval comes from `--interval`, then config
`watch_interval` / `Manager.WatchInterval`, then the default. `Manager.Watch`
also checks its final interval with `ValidateWatchInterval`. Because detection
compares only metadata, an edit preserving both size and nanosecond mtime is
not observed until the metadata changes; `ain check` remains a full
independent AST scan.

**Cross-platform design (air-style polling).** `watch` intentionally has no
fsnotify/inotify event backend: like [air](https://github.com/air-verse/air)'s `poll = true` / `poll_interval`
fallback, it relies on deterministic metadata polling because native events
(notably `ReadDirectoryChangesW`/inotify propagation across Docker Desktop,
WSL2, and `/mnt/c` 9P mounts) can be silently lost. The trade-off is periodic
metadata stat cost instead of near-zero event cost; the interval is
configurable from `100ms` to `24h` (air defaults to 500ms when polling). The
polling path was verified on macOS locally and Linux in the container test
run; **Windows is not yet tested** even though Windows binaries are built and
published. The unverified Windows solution is the same metadata-polling code
path plus `--interval 500ms`/`watch_interval: 500ms` (or the default `30s`),
preferably with sources on native WSL2 ext4 (`~/project`) rather than
`/mnt/c`.

## Ignore rules

`internal/core/ignore.go` implements one ignore matcher shared by Go source discovery
(`Manager.sourceFiles`, driving manifest locations and the SQLite index), the
hardcoded-copy scanner (`Manager.Scan`), and `watch`
(`sourceMetadataSignature`). Configured generated output paths (`go_output`
plus every `generate[].output`) are excluded automatically before this matcher
(and by frontend usage scanning), so generated files under source directories
never self-scan; freshness checks still validate their contents. Broader
ad-hoc generated trees can be excluded with `ignore` (for example
`frontend/src/i18n/**`).

- **Sources, in evaluation order:** project config `ignore` patterns
  (relative to the project root), then directory-level `.ai18nignore` and
  `ai18nIgnore` files from the project root down to the file's directory
  (patterns relative to each containing directory). Within one directory
  `.ai18nignore` lines precede `ai18nIgnore` lines. Later matching rules
  override earlier ones (`!pattern` sets the result back to not ignored).
- **File syntax:** one pattern per line; lines are trimmed; blank lines and
  lines starting with `#` are ignored. `IgnoreFileNames` is
  `[".ai18nignore", "ai18nIgnore"]`.
- **Pattern syntax** (`compileIgnorePattern` / `globToRegexp`): `*` matches
  any run of non-`/` characters within a segment; `**` matches anything
  including `/`; `**/` compiles to optional directory prefix `(?:.*/)?`; `?`
  matches one non-`/` character; `[...]` is a character class (`[!...]`
  negates); a leading `/` anchors to the config/ignore-file root; a trailing
  `/` sets `dirOnly` and regex suffix `(?:/.*)?$` so the directory and
  everything beneath it match; a trailing `/**` matches the subtree contents;
  a pattern with no `/` and no leading anchor sets `anyDir` and matches any
  path segment/basename at any depth. A malformed regexp pattern is skipped.
- **Matching and traversal:** ignored directories return
  `filepath.SkipDir` during `filepath.WalkDir`; ignored files are skipped.
  Ignore files themselves (`.ai18nignore`, `ai18nIgnore`) are always ignored.
  Ignore files are read lazily and cached per directory in `ignoreMatcher`.
- **Limitation (same as git):** because ignored directories are pruned during
  traversal, `!` cannot re-include a file beneath an ignored parent directory;
  negation only applies to paths traversal still reaches.
- **Scanner-specific `scan_ignore`:** `Manager.Scan` applies `scan_ignore`
  after the shared matcher. It supports exact relative paths, directory
  prefixes, `path.Match` globs against the root-relative path and base name,
  and trailing `/**` trees; matching files increment `ScanReport.Ignored`
  (unlike paths pruned by shared ignore rules or built-in skips).

## Hardcoded-copy scanner

`ain scan` (`Manager.Scan`) walks `scan_dirs` (default: project root),
skipping dot-directories and built-in generated/vendor/test directories
(`node_modules`, `vendor`, `dist`, `build`, `bin`, `tmp`, `testdata`, `tests`,
`Tests`, `test`, `__tests__`, `fixtures`, `coverage`, `i18n`, `locales`,
`__pycache__`, `.next`, `.nuxt`), and recognizes `.go`, `.js`, `.jsx`, `.ts`, `.tsx`, `.mjs`,
`.cjs`, `.vue`, `.py`, and `.swift` files. Config `generated_file_patterns` adds
base-name/relative-path globs skipped by both `ain scan` and
`frontend_source_dirs` scanning. Test files (`*_test.go`, `*.test.*`,
`*.spec.*`), minified files (`*.min.js`, `*.min.css`), `*.d.ts`, files
containing `Code generated by ai18n` in the first 2 KiB, `_pb.ts`/`_pb.js`
protocol files, Go files with the standard
`// Code generated ... DO NOT EDIT.` header before the package clause, and
configured generated output paths (`go_output` + every `generate[].output`)
are skipped before header/ignore rules. Frontend usage scanning additionally
skips generated gRPC `*_connect.ts`/`.js`/`.mjs`/`.cjs` files (`_grpc_web_pb`
already ends `_pb`), uses its own built-in skip list limited to
test/build/vendor/output names (`tests`, `test`, `Tests`, `__tests__`, `e2e`,
`dist`, `build`, `node_modules`, `vendor`, `coverage`, `testdata`,
`__pycache__`) plus dot dirs, and honors `frontend_skip_dirs` base names; Go
names such as `rpc`, `db`, `i18n`, and `locales` are not skipped for frontend
sources, so application folders like `web/src/rpc` and `web/src/db` are
scanned. Generated trees not listed as outputs (for example
`web/src/grpc/gen/**`) should be excluded with `ignore` (shared by frontend
scanning and `ain scan`) or `scan_ignore` (`ain scan` only), both supporting
trailing `/**`; `generated_file_patterns` accepts base-name/root-relative
`path.Match` globs (`*` does not cross `/`). Project config `ignore`, directory `.ai18nignore`/`ai18nIgnore` files,
and scanner-only `scan_ignore` also exclude paths (`scan_ignore` adds relative
paths, directory prefixes, `path.Match` globs against the root-relative path
and base name, or trailing `/**` tree patterns). Ignore files themselves are
never scanned.

| Severity | Kind | Trigger |
| --- | --- | --- |
| error | `raw_i18n_literal` | `i18n.M("literal")` (string or backtick literal) in a scanned `.go` file. Detected by regex (no import analysis; the Go AST check in `ain check` adds import-aware validation). Reported errors exit `1`; `scan_ignore_kinds`/`scan_allowlist` cannot suppress them (ignore markers/path rules still exclude lines/files). |
| warning | `js_string_assignment` | `const`/`let`/`var` declarations of UI-like names (`message`, `title`, `label`, `description`, ...) with a string literal; only the string value is reported, not the whole statement. |
| warning | `jsx_text` | Text between JSX/template tags (`>Submit</...>`, including text before nested tags, after closing tags, adjacent compact tags, and `{...}` expressions containing `<`/`>`); the opening `>` is matched by scanning backward across quoted attribute values and balanced `{...}` expressions to a plausible JSX opening/closing tag or fragment. TypeScript generic/type-argument lists preceded by an identifier or `.` (`apiCall<T>`, `useState<...>`) are rejected. In `.vue` files `<script>`/`<style>` blocks are masked first so code is never reported as copy. |
| warning | `jsx_attribute` | User-facing JSX/HTML attributes (`title`, `placeholder`, `alt`, `aria-label`, `label`, `tooltip`, `helperText`, `description`, `message`, `errorMessage`, `heading`, `subheading`, `subtitle`) with letter-containing values; in `.js` files only inside JSX tags (plain `.js` assignments are not reported as `jsx_attribute`). |
| warning | `js_dialog` | `alert("...")`, `confirm("...")`, `prompt("...")`. |
| warning | `js_toast_message` | `message`/`toast`/`notification`/`notify` `.show`/`.success`/`.error`/`.warning`/`.info`/`.warn`/`.open("...")`. |
| warning | `js_language_ternary` | Direct hardcoded user-facing string literals in either branch of a language-condition ternary (including nested-ternary branches; non-interpolated backtick template literals are reported as before; interpolated template branches are reported under this kind with JavaScript guidance derived from simple identifier interpolations (`${count}` -> `{count}` reserving those names; complex expressions -> `value`/`value2` skipping reserved names; duplicate expressions share one placeholder; `${...}` with `}` inside strings/objects/nested templates is scanned; escapes are unescaped in suggestions/samples, with escaped-only `\${...}` text treated as literal copy) suggesting `ain add "<source with {placeholder} tokens>"` and `t("<tag-or-key>", { name: expr })`, while interpolation-only `${name}` templates and parenthesized single branch literals are skipped; `${...}` interpolations inside template literals are recursively scanned) in `.js`/`.jsx`/`.ts`/`.tsx`/`.mjs`/`.cjs`/`.vue` files. The condition compares a case-insensitive `lang`/`language`/`locale` identifier chain or property such as `effectiveLanguage.value` with `===`/`!==`/`==`/`!=` to a case-insensitive locale-code literal (`'en'`, `'EN'`, `'en-US'`, `'EN-US'`, `'ZH-CN'`, script tags such as `'zh-Hans'`; bare 2-3 letter codes must be in the built-in common list, region/script suffix segments are 2 letters/3 digits/4-letter script, and hyphenated class/copy tokens such as `Log-in`, `Wi-Fi`, `Pre-order`, `Co-op`, `bg-red` are not locale codes, so capitalized/mixed-case copy like `Log-in` is scanned rather than skipped; e.g. `xx` or variable RHS is not matched), recognizes derived/alias language variables through simple `const`/`let`/`var` bindings (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), or recognizes normalization/method checks: `.toLowerCase()`/`.toUpperCase()` and no-argument getter calls on the language chain (`lang?.toLowerCase() === 'en'`, `lang.toUpperCase() === 'EN'`, `getLang() === 'en'`, `getLang()?.toLowerCase() === 'en'`, `lang.trim().toLowerCase() === 'en'`), other normalization chains on the subject or inside method arguments (`.toLocaleLowerCase()`, `.toLocaleUpperCase()`, `.trimStart()`, `.trimEnd()`, `.slice(...)`, `.substring(...)`, `.substr(...)`, `.split(...)`, `.replace(...)`, `.replaceAll(...)`, `.padStart(...)`, `.padEnd(...)`, `.normalize()`, `.concat(...)`), `String(expr)`/`Number(expr)`/`Boolean(expr)` wrappers and parenthesized fallback subjects (`(lang || 'en').toLowerCase() === 'zh'`, `(lang || 'en').toLocaleLowerCase() === 'zh'`), bracket indexing and optional chaining/calls (`?.(` accepted anywhere a method call is recognized, e.g. `navigator.languages?.[0]?.startsWith?.('zh')`, `Intl.DateTimeFormat().resolvedOptions().locale?.startsWith?.('zh')`, `lang?.toLowerCase?.() === 'zh'`), `.startsWith('en')`/`.endsWith('zh')`/`.includes('en')` on language chains (`navigator.language?.toLowerCase?.().startsWith('zh')`, `lang.includes('en')`, reversed `'zh' === lang?.toLowerCase?.()`), Map/Set `.has()` locale checks (`map.has(lang)`, `set.has(lang.toLowerCase())`, inline `new Map([...]).has(String(lang))` / `new Set([...]).has(...)`, optional `map?.has(lang)` / `map.has?.(lang)`, wrapped/normalized subjects such as `String(lang)` or `(lang || 'en').toLowerCase()`; receiver-aware: only inline or variable-bound Map/Set receivers whose literal entries are locale codes are recognized, such as `new Map([['zh', 'zh'], ['en', 'en']])`, `new Set(['zh', 'en'])`, `const map = new Map(...)` / `const set = new Set(...)`, and parenthesized/asserted equivalents, while non-locale receivers like `new Map([['a', 'A']])`/`new Set(['read', 'write'])` and non-language `.has(role)` stay silent), locale-existence checks (`(lang in labels)` / `lang in labels` with a locale-keyed object literal/binding like `{ zh: true, en: true }`, `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`, `Object.prototype.hasOwnProperty.call(labels, lang)`, `Object.keys(labels).includes(lang)` / `Object.keys(labels).some((k) => k === lang)` and other array methods over `Object.keys(labels)`, and truthy locale-map index checks like `labels[lang] ? ... : ...` (`{ zh: true, en: true }`); non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent), regex literal checks containing a locale code token with optional flags on language-ish subjects (`/^zh/i.test(navigator.language)`, `navigator.language.match(/^zh/i)`, `/^(zh|en)/i.test(String(navigator.language || ''))`, `(navigator.language || '').match(/^zh/i)`, plus result comparisons/combinations (`!== null`, `=== true`, `&& ...`), `.exec()`, `.search(...)`, and wrapped `(/^zh/i).test(...)`), and array literal checks (`['en', 'zh'].includes(lang)`, `['EN-US'].includes(lang?.toLowerCase())`, `['zh-CN', 'zh-Hans', 'zh'].includes((lang || '').toLowerCase())`, variable-held locale arrays such as `const arr = ['zh', 'en']` with `.includes`/`.indexOf`/`.lastIndexOf`/`.some`/`.find`/`.every`/`.findIndex` (e.g. `arr.includes(lang)`, `arr.indexOf(lang) !== -1`, `arr.find((x) => x === lang)`, `arr.findIndex((x) => x === lang) >= 0`; non-locale arrays stay silent), `.indexOf()` comparisons to integer literals such as `['zh', 'en'].indexOf(lang) >= 0`, `!== -1`, `> -1`, `=== -1`, reversed `0 <= ['zh', 'en'].indexOf(lang)` / `-1 !== ...`, parenthesized `(['zh', 'en'].indexOf(lang)) >= 0`, string `lang.indexOf('zh') >= 0`, and callback `lang.toLowerCase().indexOf(x) >= 0`, and `.some()`/`.find()`/`.every()`/`.findIndex()` callbacks such as `['zh', 'en'].some((x) => lang.startsWith(x))`, `['zh', 'en'].every((x) => x !== lang)`, reversed `['zh', 'en'].some(x => x === lang)`, `.findIndex((x) => x === lang) >= 0`/`!== -1`/`=== -1`, multi-parameter/`function`/rest/destructured/TypeScript typed callbacks, parenthesized arrays (including TS `as const`/`satisfies` assertions) and TypeScript typed callback parameters/return types, normalized/wrapped or extra arguments such as `lang.startsWith(x.toLowerCase())`/`lang.startsWith(x, 0)`, callback/fromIndex `indexOf` variants such as `indexOf(lang, 0)`/`lastIndexOf(lang, 1)`/`includes(lang, 0)`, and `['zh', 'en'].find(x => lang === x)`); `foo(lang) === 'en'` is not treated as a language condition. Includes reversed `'en' === lang ? ...`, optional parentheses/keyword grouping (`return (...)`, `await (...)`, `export default (...)`)/newlines, and multi-line branches; covers Vue `<script>`, template `{{ ... }}` interpolations, and bound attribute expressions (`:title="lang === 'en' ? 'Copy' : t('title')"`). Branch literals nested inside call arguments/arrays/objects/parentheses (such as `t('key')` arguments), comments, strings/regex/HTML comments, locale-code tokens, dotted key tokens, CSS declarations using known or hyphenated properties (`font-weight: 600`, `color: red`; arbitrary lowercase colon copy such as `status: Active` is still scanned), CSS-like class tokens (tokens whose first segment is a CSS utility prefix, whose last segment is a CSS utility suffix or digits, BEM `__`/`--` names, or snake_case/mixed underscore-hyphen tokens such as `btn-primary`, `bg-red`, `text-red-500`, `foo_bar`, `foo_bar-baz`, `btn__icon`, `btn--primary`; arbitrary custom class tokens such as `page-title`, `dir-rtl`, and `step-by-step` are reported), and non-language ternaries are skipped; a language-condition ternary nested inside a call is still scanned. Interpolated locale condition literals still do not match. Suppress with `ai18n-ignore`, `scan_allowlist`, or `scan_ignore_kinds: [js_language_ternary]`. |
| warning | `js_language_map` | Hardcoded user-facing string values in object literals keyed by locale codes (>=2 locale-code keys, optional `default`/`fallback` keys, unquoted or quoted, mixed non-string/computed/numeric properties tolerated, e.g. `({ zh: '中文文案', en: 'English copy' })[lang]`, `{ 'zh-CN': '...', 'en-US': '...' }`), `Object.fromEntries` locale maps from pair arrays or `new Map(...)` (>=2 locale-code keys, optional `default`/`fallback` keys, optional `Object?.fromEntries`, trailing commas, TS `as const`, nested object-literal pair values with technical keys/values filtered, template interpolation guidance; values validated with the same technical/CSS/placeholder filters; locale-code values such as `zh-CN`/`en-US` and non-locale key arrays stay silent), `new Map(...)` maps only when used with a language lookup (chained `.get(lang)`/`.get(locale)` (including optional chaining and wrapped/normalized subjects) or assigned to a variable later accessed with `.get(language)`; maps without a language lookup and non-language `.get(role)` stay silent), computed-key maps with a bare language-subject key (e.g. `const u = { [lang]: 'Computed key copy' }`, `{ [(lang || 'en').toLowerCase()]: 'Copy' }`), and object literals inside language-condition ternary branches (e.g. `lang === 'zh' ? ({ name: '中文文案', email: '邮箱' }[field] || '') : t('k')`) in JS/TS/JSX/TSX/MJS/CJS/Vue files, including nested locale objects and interpolated template values with JavaScript placeholder guidance. Technical keys (HTTP/style/config keys) are skipped at field-map layers; nested locale objects are scanned; map values suppress only known HTTP methods, ISO currency codes, timezone regions, direction tokens (`ltr`/`rtl`), locale codes, CSS/class tokens, and code-like/technical strings, while plain uppercase UI copy like `OK`/`CANCEL` and slash copy `Yes/No`/`N/A` still warn; non-language-branch objects are skipped. The suggestion tells users to add each value to the catalog and select it via `t(...)` instead of a locale-keyed/language-branch map. Suppress with `ai18n-ignore`, `scan_allowlist`, or `scan_ignore_kinds: [js_language_map]`. |
| warning | `js_language_branch` | Hardcoded user-facing copy in language-conditioned imperative/logical branches without a ternary in JS/TS/JSX/TSX/MJS/CJS/Vue files: logical `&&`/`||` fallbacks (`(lang === 'zh' && 'Logical and copy') || 'English fallback'`, `lang === 'zh' && '...'`), `switch (lang) { case 'zh': return '中文 switch 文案'; case 'en': return 'English switch copy' }`, `if (lang === 'zh') { return '中文 if 文案' } else { return 'English if copy' }`, assignment/declaration branches inside `if`/`switch` blocks including unbraced single-statement assignments (e.g. `if (lang === 'zh') { label = '中文 assignment' } else { label = 'English assignment' }`, `if (lang === 'zh') declared = '中文 declared assignment'; else declared = 'English declared assignment'`), or single-line `if (lang === 'zh') return '中文 if 单行'; return 'English fallback line'` returns; branch conditions also recognize derived/alias language variables through simple `const`/`let`/`var` bindings (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), locale Map/Set `.has(lang)` checks (`map.has(lang)`, `set.has(lang.toLowerCase())`, inline `new Map([...]).has(String(lang))` / `new Set([...]).has(...)`, optional `map?.has(lang)` / `map.has?.(lang)`, wrapped/normalized subjects such as `String(lang)` or `(lang || 'en').toLowerCase()`; receiver-aware: only inline or variable-bound Map/Set receivers with locale-code literal entries are recognized, so non-locale `new Map([['a', 'A']])`/`new Set(['read', 'write'])` receivers and non-language `.has(role)` stay silent), and locale-existence checks (`(lang in labels)` / `lang in labels` with a locale-keyed object literal/binding like `{ zh: true, en: true }`, `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`, `Object.prototype.hasOwnProperty.call(labels, lang)`, `Object.keys(labels).includes(lang)` / `Object.keys(labels).some((k) => k === lang)` and other array methods over `Object.keys(labels)`, and truthy locale-map index checks like `labels[lang]`; non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent); single-letter lowercase identifiers (including function parameters) used as language subjects are inferred for branch conditions/switch discriminants (`function byParam(l) { if (l === 'zh') ... }`), language-named parameters work as before, and arbitrary non-language parameters (`action`, `role`) stay skipped. In `.js` files plain assignments are not misclassified as `jsx_attribute` (JSX attributes remain in JSX/Vue/JSX-context `.js`). Guidance adds values to the catalog and uses `t(...)`; template interpolation uses `t("<tag-or-key>", { name: expr })` with an `ain add` source sample like ternary. Supports suppression via `scan_ignore_kinds`, `scan_allowlist`, and ignored lines, and participates in ignored counters. |
| warning | `go_error_text` | `errors.New("...")` or `fmt.Errorf("...")`. |
| warning | `go_http_error` | `http.Error(w, "...", ...)`. |
| warning | `go_response_message` | `gin.H{"message"|"error"|"msg": "..."}`. |
| warning | `go_html_template` | Go raw/interpreted string literals containing HTML markup with visible user-facing copy (for example Wails 503 error pages); suggestion is to extract visible text into catalog messages and render HTML with a template using translated strings (no whole-HTML `ain add` suggestion). |
| warning | `python_error_text` | `raise SomeError("...")` / `raise SomeException("...")`. |
| warning | `python_http_error` | `abort(400, description="...")`. |
| warning | `python_response_message` | `flash(...)` / `jsonify(...)` message literals. |
| warning | `swift_ui_string` | SwiftUI text constructors/modifiers, labeled UI string arguments (including `localizedReason`), `withTitles: [...]`/`titles: [...]` arrays, top-level string-literal arguments to same-file String-returning helpers with >=1 String parameter (skipped helper names `log`/`debug`/`print`/`trace`/`NSLog`/`dump`/`debugPrint`/`assert`/`precondition`/`fatalError`/`write`/`append`/`query`/`exec`), and user-facing return literals from same-file String/String?-returning helpers (excluding technical helper names/tokens; see below) in `.swift` files (comments masked). |
| warning | `swift_ui_property` | AppKit/SwiftUI UI property assignments (`title`, `messageText`, `informativeText`, `stringValue`, `toolTip`, `LAContext` `localizedCancelTitle`/`localizedFallbackTitle`, ...) with string literals, including ternary branches (`= cond ? "a" : "b"`). |
| warning | `swift_i18n_literal` | Literal user-facing text passed to `I18n.t`/`I18n.translate` in Swift; semantic keys and generated tags are not flagged. |
| warning | `swift_localized_error_text` | NSError `userInfo` localized keys (`NSLocalizedDescriptionKey`, `NSLocalizedFailureReasonErrorKey`, `NSLocalizedRecoverySuggestionErrorKey`, `NSLocalizedFailureReason`, `NSLocalizedRecoveryOptions`), strings returned from `LocalizedError` `errorDescription`/`failureReason`/`recoverySuggestion` implementations, error-named String/String?-returning helpers (`describe*`, `*errorMessage*`, `*failureMessage*`, `*cleanMessage*`), and string literals passed as associated values to `LocalizedError` cases (heuristic; suppress with `scan_ignore_kinds` or `ai18n-ignore`). Interpolated literals in this context keep this kind and carry the no-`ain add` interpolation migration guidance. |
| warning | `swift_interpolated_string` | Matched Swift literal containing interpolation `\(...)` in non-`LocalizedError` contexts; emitted instead of the domain kind with no `ain add` suggestion; convert to catalog `{name}` placeholder plus `I18n.t(..., ["name": expr])`. |
| warning | `swift_multiline_string` | Opt-in (`scan_swift_multiline: true`) user-facing Swift multiline `"""..."""` / raw `#"..."#` string literals; skipped by default because they usually hold templates/embedded HTML; no `ain add` suggestion. |

JS/Vue language-ternary scanning reports direct user-facing literals in both
`?` and `:` branches (including nested-ternary branches) when the condition
compares a language-like identifier chain (including `.value`/property chains)
to a case-insensitive locale code, recognizes derived/alias language variables bound with simple `const`/`let`/`var` declarations (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), or uses a recognized normalization/method
check (`.toLowerCase()`/`.toUpperCase()`, no-argument getter calls, other
normalization chains on the subject or inside method arguments,
`String(expr)`/`Number(expr)`/`Boolean(expr)` wrappers, parenthesized fallback
subjects, bracket indexing and optional chaining/calls (`?.(` accepted
anywhere a method call is recognized, e.g.
`navigator.languages?.[0]?.startsWith?.('zh')`,
`Intl.DateTimeFormat().resolvedOptions().locale?.startsWith?.('zh')`,
`lang?.toLowerCase?.() === 'zh'`), Map/Set `.has()` locale checks
(`map.has(lang)`, `set.has(lang.toLowerCase())`, inline
`new Map([...]).has(String(lang))` / `new Set([...]).has(...)`, optional
`map?.has(lang)` / `map.has?.(lang)`, wrapped/normalized subjects such as
`String(lang)` or `(lang || 'en').toLowerCase()`; receiver-aware: only inline
or variable-bound Map/Set receivers whose literal entries are locale codes
are recognized, such as `new Map([['zh', 'zh'], ['en', 'en']])`,
`new Set(['zh', 'en'])`, `const map = new Map(...)` / `const set = new Set(...)`,
and parenthesized/asserted equivalents, while non-locale receivers like
`new Map([['a', 'A']])`/`new Set(['read', 'write'])` and non-language
`.has(role)` stay silent), locale-existence checks (`(lang in labels)` /
`lang in labels` with a locale-keyed object literal/binding like
`{ zh: true, en: true }`, `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`,
`Object.prototype.hasOwnProperty.call(labels, lang)`, `Object.keys(labels).includes(lang)` /
`Object.keys(labels).some((k) => k === lang)` and other array methods over `Object.keys(labels)`,
and truthy locale-map index checks like `labels[lang] ? ... : ...` (`{ zh: true, en: true }`);
non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent), `.startsWith()`/`.endsWith()`/`.includes()`
on language chains, reversed comparisons such as `'zh' === lang?.toLowerCase?.()`,
or `['en', 'zh'].includes(lang)` (including variable-held locale arrays such
as `const arr = ['zh', 'en']` with `.includes`/`.indexOf`/`.lastIndexOf`/`.some`/`.find`/`.every`/`.findIndex` (e.g. `arr.includes(lang)`, `arr.find((x) => x === lang)`); non-locale arrays stay
silent) plus `.indexOf()` integer comparisons
(`['zh', 'en'].indexOf(lang) >= 0`, `!== -1`, `> -1`, `=== -1`, reversed `0 <= ['zh', 'en'].indexOf(lang)` / `-1 !== ...`, parenthesized `(['zh', 'en'].indexOf(lang)) >= 0`, string `lang.indexOf('zh') >= 0`, and callback `lang.toLowerCase().indexOf(x) >= 0`) and
`.some()`/`.find()`/`.every()`/`.findIndex()` array literal callbacks
(including reversed comparisons `['zh', 'en'].some(x => x === lang)`,
`['zh', 'en'].every((x) => x !== lang)`, and `.findIndex((x) => x === lang) >= 0`/`!== -1`/`=== -1`,
multi-parameter, `function`, rest/destructured, and TypeScript typed callbacks, parenthesized arrays (including TS `as const`/`satisfies` assertions) and TypeScript typed callback parameters/return types,
normalized/wrapped or extra callback arguments such as
`lang.startsWith(x.toLowerCase())` and `lang.startsWith(x, 0)`,
callback/fromIndex `indexOf` variants such as `indexOf(lang, 0)`/`lastIndexOf(lang, 1)`/`includes(lang, 0)`), or regex
literal checks containing a locale code token with optional flags on
language-ish subjects (`/^zh/i.test(navigator.language)`,
`navigator.language.match(/^zh/i)`, `/^(zh|en)/i.test(String(navigator.language || ''))`,
`(navigator.language || '').match(/^zh/i)`, plus result comparisons/combinations (`!== null`, `=== true`, `&& ...`), `.exec()`, `.search(...)`, and wrapped `(/^zh/i).test(...)`), so hardcoding
copy in only one language branch (the
other often calling `t(...)`) is flagged. Locale matching accepts bare 2-3
letter common language codes, region/script suffix segments, and script tags,
but not hyphenated class/copy tokens (`Log-in`, `Wi-Fi`, `Pre-order`, `Co-op`,
`bg-red`); `foo(lang) === 'en'` is not a language condition. Non-interpolated
backtick template branches are reported normally; interpolated template
branches are reported under the same kind with JavaScript guidance derived
from simple identifier interpolations (`${count}` -> `{count}` reserving names
so `${value}` stays `{value}`; complex expressions use `value`/`value2`
skipping reserved names; duplicate expressions share one placeholder; `${...}`
with `}` inside strings/objects/nested templates is scanned; escapes are
unescaped in suggestions/samples, with escaped-only `\${...}` text treated as
literal copy; because catalog placeholders use `{name}`, literal braces from an
escaped `${literal}` sample still match placeholder syntax, so edit the sample
if they are intended as literal text) suggesting `ain add "<source with {placeholder} tokens>"`
and `t("<tag-or-key>", { name: expr })`, while interpolation-only templates
are skipped, and `${...}` interpolations inside template literals are
recursively scanned. CSS declarations (`font-weight: 600`, `color: red`; known
or hyphenated properties) and CSS-like class tokens (CSS utility
prefixes/suffixes, digits, BEM `__`/`--`, and snake_case/mixed
underscore-hyphen tokens such as `btn-primary`, `bg-red`, `text-red-500`,
`foo_bar`, `foo_bar-baz`, `btn__icon`, `btn--primary`; arbitrary custom class
tokens such as `page-title`, `dir-rtl`, and `step-by-step` are reported) are
skipped as styling rather than copy; intentional custom classes and other
style strings can still be suppressed with `scan_allowlist`,
`ai18n-ignore`,
or `scan_ignore_kinds: [js_language_ternary]`. `js_language_map` separately
reports hardcoded user-facing values in object literals with >=2
locale-code keys (`({ zh: '中文文案', en: 'English copy' })[lang]`,
`{ 'zh-CN': '...', 'en-US': '...' }`), `Object.fromEntries` locale maps from
pair arrays or `new Map(...)` (optional `Object?.fromEntries`, trailing commas,
TS `as const`, >=2 locale-code keys, optional `default`/`fallback` keys, values
validated with the same technical/CSS/placeholder filters including nested
object-literal values with technical keys/values filtered, template
interpolation with placeholder guidance; locale-code values such as
`zh-CN`/`en-US` and non-locale key arrays stay silent),
`new Map([['zh', '中文 new Map'], ['en', 'English new Map']])` maps only when
used with a language lookup (chained `.get(lang)`/`.get(locale)` (including optional chaining and wrapped/normalized subjects) or a variable
later accessed with `.get(language)`; maps without a lookup and non-language
`.get(role)` stay silent), computed-key locale maps
(`const u = { [lang]: 'Computed key copy' }`, `{ [(lang || 'en').toLowerCase()]: 'Copy' }`),
and object literals inside
language-condition ternary branches (`lang === 'zh' ? ({ name: '中文文案',
email: '邮箱' }[field] || '') : t('k')`), including nested locale objects and interpolated template map values with JavaScript placeholder guidance, while skipping technical keys (HTTP/style/config keys) at field-map layers, scanning nested locale objects, and suppressing map values only for known HTTP methods/ISO currency codes/timezone regions/direction tokens (`ltr`/`rtl`)/locale codes/CSS class tokens/code-like technical strings (uppercase UI copy `OK`/`CANCEL` and slash copy `Yes/No`/`N/A` still warn), and skipping non-language-branch
objects; it suggests adding values to the catalog and selecting via `t(...)`,
and honors `ai18n-ignore` lines, `scan_allowlist`, and
`scan_ignore_kinds: [js_language_map]` with the same ignored counters.
`js_language_branch` reports hardcoded copy in language-conditioned
imperative/logical branches without a ternary: logical `&&`/`||` fallbacks
(`(lang === 'zh' && 'Logical and copy') || 'English fallback'`,
`lang === 'zh' && '...'`), `switch (lang) { case 'zh': return '中文 switch
文案'; case 'en': return 'English switch copy' }`, `if (lang === 'zh') {
return '中文 if 文案' } else { return 'English if copy' }`,
assignment/declaration branches inside `if`/`switch` blocks, including
unbraced single-statement assignments (e.g.
`if (lang === 'zh') { label = '中文 assignment' } else { label = 'English
assignment' }`, `if (lang === 'zh') declared = '中文 declared assignment'; else
declared = 'English declared assignment'`), or single-line `if (lang === 'zh')
return '中文 if 单行'; return 'English fallback line'` returns. Single-letter function parameters
used as language subjects are inferred for branch conditions and switch
discriminants (`function byParam(l) { if (l === 'zh') return '中文 param
copy'; return 'English param fallback' }`); language-named parameters
(`locale`, `lang`) work as before and arbitrary non-language parameters
(`action`, `role`) stay skipped. In `.js` files plain assignments are not
misclassified as `jsx_attribute` (JSX attributes remain reported in
JSX/Vue/JSX-context `.js`). Guidance adds values to the catalog and uses `t(...)`; template
interpolation uses `t("<tag-or-key>", { name: expr })` with an `ain add`
source sample, and findings honor `ai18n-ignore` lines, `scan_allowlist`, and
`scan_ignore_kinds: [js_language_branch]` with the same ignored counters. Branch literals nested inside
call arguments/arrays/objects/parentheses are skipped, while a
language-condition ternary nested inside a call is still scanned. It runs in
addition to the other JS/JSX/Vue warning patterns and honors `ai18n-ignore`
lines, `scan_allowlist`, and `scan_ignore_kinds: [js_language_ternary]`,
incrementing the `ignored_lines`/`ignored_allowlist`/`ignored_kinds` counters as
usual. Vue SFC handling masks `<script>`/`<style>` blocks for the
text/attribute patterns, then scans `<script>` contents, template `{{ ... }}`
interpolations, and bound attribute expressions for language-condition
ternaries.

Swift scanner heuristic boundaries: same-file `String`-returning helpers with
at least one `String` parameter are treated as localized helpers; only
top-level string-literal arguments are reported (dictionary keys and nested
call arguments such as `["brand": x]` inside `I18n.t(...)` are not flagged).
All same-file `String`/`String?`-returning helper return literals with
user-facing text are reported; error-named helpers emit
`swift_localized_error_text`, others `swift_ui_string`. Generic helper return
scanning skips technical helper names (suffixes `code`, `key`, `id`,
`identifier`, `token`, `status`, `state`, `path`, `url`, `uri`, `ext`,
`extension`, `mime`, `format`, `date`, `time`, `timestamp`, `slug`, `hash`,
`signature`, `header`, `query`, `scheme`, `host`, `port`, `version`; names
containing `language`, `locale`, or `authorization`) and short lowercase
technical tokens (for example `en`, `zh`, `authorized`). Dictionary keys inside
`I18n.t` parameter dictionaries or `LocalizedError` dictionaries are not
flagged (regression-covered). LocalizedError interpolation keeps
`swift_localized_error_text` without an `ain add` suggestion. Raw/triple
strings are skipped unless `scan_swift_multiline` is enabled.

Warning matches are filtered through `looksLikeUserText` (at least two
characters and a letter, excluding URLs, MIME types, paths, etc.) and
`looksLikeCode` (code operators/placeholders) to keep warnings reviewable.
Date/time placeholder tokens (`YYYY-MM-DD`, `MM/YY`, `YYYY-MM`, `HH:mm`,
`YYYY年MM月`, and similar) in JSX/Vue text or attributes are not reported as
copy. Warnings exit `0` unless `--strict` is passed. Ignore rules: a line or the
immediately preceding line containing `ai18n-ignore` (case-insensitive), a
file containing `ai18n-ignore-file` in its first 2 KB, or a path matched by
shared `ignore`/directory ignore rules or scanner-only `scan_ignore`.
`ScanReport` holds `root`, `files`, `errors`, `warnings`, `ignored` (total
skipped files/findings), and split counters `ignored_paths` (`scan_ignore`,
`ai18n-ignore-file`, file-level ignore rules), `ignored_allowlist`,
`ignored_kinds`, and `ignored_lines`; `ignored` always equals their sum. Each finding carries `start_byte`/`end_byte`
(0-based offsets of the matched value in the file) and duplicate findings at
the same file/line/range/text are collapsed; same-line attribute and text
candidates remain separate because they can be distinct copy. `FormatScanFinding`
renders one `file:line: severity: [kind] message "text" (bytes start-end)
(suggest: ...)` line.

## Generated identifiers and locale notes

- Generated variable names use `<PRIMARY>_<UNID>_<slug>` (for example `EN_DrFj_landing_title`); the UNID is the tag suffix, followed by the readable key/source slug. The stable tag value (`DrFj`) remains unchanged in locale files and generated constants. Long declarations wrap the value to the next line; entries are separated by blank lines.
- Locale source files use JSON by default (`locales/<locale>.json`); opt into human-editable `.i18n` with `locale_format: i18n` (`--locale-format i18n`): aggregate `all.i18n` (`"UNID":` then explicit `en-US:` language markers and indented quoted values) or split `<locale>.i18n`; `#` comments are preserved, primary locale is always first and `locale_order` controls remaining order. Entry order is deterministic shuffled (SHA-256 of the tag via `orderedLocaleTags`/`shuffledKeyOrder`), identical across locale files, not manifest/source/lexicographic order. Legacy JSON/JSONC is still supported; `locale_json` emits generated JSON artifacts for runtimes with the same shuffled key order.
- `ain search` matches tag/UNID, variable, key, source, and translations; `set --tag` and batch items with `tag`/`unid` update by stable UNID.

## Library API

```go
import ai18n "github.com/FachengG/ai18n"

m := ai18n.New(".")
// Init requires a non-empty primary locale and uses the built-in stable seed
// ai18n.DefaultSeed ("ai18n"). Changing or losing the seed later resets all tags.
_, err := m.Init("ja-JP")
// Or deliberately pick your own custom seed at init:
// _, err = m.InitWithSeed("ja-JP", "<custom-seed>")
// Or generate a random plain seed string for handyid Basic mode:
// seed, err := ai18n.RandomSeed() // 32 lowercase hex chars, 4..12-char tags
// _, err = m.InitWithSeed("ja-JP", seed)

// Init writes the manifest, primary locale file, and scaffolded Go output
// (when go_output is enabled). Write a config for
// later commands (the CLI's `ain init` does this for you), or set Manager
// fields directly.
cfg := ai18n.Config{
	SchemaVersion:  1,
	SourceLocale:   "ja-JP",
	Manifest:       "backend/i18n/manifest.json",
	Locales:        "backend/i18n/locales",
	GoOutput:       "backend/i18n/messages_gen.go",
	TableOutput:    "translations.csv",
	LocationsDB:    "backend/i18n/locations.sqlite",
	GoSourceDirs:   []string{"backend", "cmd"},
	GoSkipDirs:     []string{"generated"},
	Ignore:         []string{"backend/generated/**", "*.pb.go"},
	ScanDirs:       []string{"backend", "cmd", "frontend/src"},
	ScanIgnore:     []string{"frontend/src/vendor/**"},
	WatchInterval:  "2s",
	Generate:       []ai18n.CodegenTarget{{Language: "react", Output: "frontend/src/i18n/messages.ts"}},
}
err = ai18n.SaveConfig(".ai18n.json", cfg)
cfg, err = ai18n.LoadConfig(".ai18n.json")
err = m.ApplyConfig(cfg)
info, err := m.Add("こんにちは世界", map[string]string{
	"en-US": "Hello world",
	"fr-FR": "Bonjour le monde",
	"ko-KR": "안녕하세요 세계",
	"zh-CN": "你好世界",
})
err = m.SetTranslation("ko-KR", "こんにちは世界", "안녕하세요 세계")
report, err := m.Update()        // incremental SQLite index refresh + manifest + codegen
rows, err := m.Locations(ai18n.LocationFilter{Tag: info.Tag})
// rows[i].Line is 1-based; rows[i].StartByte/EndByte are 0-based offsets of the i18n.VarName selector or key literal.
// Watch polls Go source metadata and runs Update on changes until ctx is canceled:
ctx, cancel := context.WithCancel(context.Background())
defer cancel()
err = m.Watch(ctx, 2*time.Second, func(ai18n.UpdateReport) {})
scanReport, err := m.Scan()      // errors/warnings/ignored; see ScanReport
check, err := m.Check()        // check.Violations must be empty
missing, err := m.Missing()
table, err := m.ExportTable("translations.csv")
importReport, err := m.ImportTable("translations.csv")
paths, err := m.GenerateAll()  // go_output (when enabled) + every generate target
path, err := m.Generate(ai18n.CodegenOptions{
	Language: "react",
	Output:   "frontend/src/i18n/messages.ts",
})
```

`m.Add(source, translations)` accepts a map of any BCP-47 locale to translation
text; locales whose files do not exist are created automatically, and a key
equal to the primary locale is an error. `m.ResolveSourceLocale()` returns the
configured primary locale, or `""` when none is configured yet.

Seeds and tags:

```go
seed := ai18n.DefaultSeed                   // built-in stable "ai18n"
codec, err := ai18n.NewTagCodec(seed)       // plain string seed (handyid Basic mode)
codec.Alphabet()                            // "5DP7fe4JRTFyn3trHajh" for the default
codec.TagForSlot(1)                         // "DrFj"
codec.SlotForTag("DrFj")                  // 1, true
codec.TotalSlots()                          // 4311578947360000

// Custom seeds are for deliberate separate namespaces; store the manifest safely
// because changing or losing the seed later resets all tags.
custom, err := ai18n.RandomSeed()           // random plain seed string (32 lowercase hex)
customCodec, err := ai18n.NewTagCodec(custom) // codec.Seed() keeps the full seed string
```

Package-level helpers: `New`, `DefaultSeed`, `RandomSeed`, `InspectSeed`, `DisplaySeed`, `SeedInfo`, `NewTagCodec`,
`ConfigFile` (`.ai18n.json`), `ConfigCandidates`, `FindConfig(root)`,
`LoadConfig`, `SaveConfig`, `MarshalManifestJSON`, `MessageVarName`,
`LocaleIdentifierCode`, `FormatScanFinding`, and `IgnoreFileNames`
(`[".ai18nignore", "ai18nIgnore"]`).

`LoadConfig` and `SaveConfig` dispatch by extension: `.yaml`/`.yml` are parsed
and written as strict YAML (2-space indent), all other paths as strict JSON.
`FindConfig(root)` returns the first existing path among `ConfigCandidates`
(`.ai18n.yaml`, `.ai18n.yml`, `ai18n.yaml`, `ai18n.yml`, `.ai18n.json`,
`ai18n.json`), or `("", false)` when none exists. `Manager.Init(sourceLocale)`
uses `DefaultSeed`; use `InitWithSeed(sourceLocale, seed)` for a custom seed.
`MessageVarName(sourceLocale, source, tag)` returns the exported Go
`MessageKey` variable name (for example
`EN_DrFj_hello_world`) using the built-in `internal/localeid`
table; `ai18n.LocaleIdentifierCode(locale)` exposes the same built-in lookup,
while `Manifest.LocaleIdentifierCode(locale)` first checks the manifest's
optional `locale_codes` map (exact normalized locale, then language subtag).
Codegen, manifest location mapping, and the export `variable` column use
`Manifest.LocaleIdentifierCode`.

`Config` fields: `SchemaVersion`, `SourceLocale`, `Seed`, `Manifest`,
`Locales`, `GoOutput`, `GoOutputScope`, `GoOutputNamespace`, `TableOutput`,
`LocationsDB`, `GoSourceDirs`, `FrontendSourceDirs`, `FrontendSkipDirs`,
`GoSkipDirs`, `ScanDirs`, `ScanIgnore`, `ScanAllowlist`, `ScanIgnoreKinds`,
`ScanSwiftMultiline`, `GeneratedFilePatterns`, `GeneratedVersion`,
`LocaleFormat`, `LocaleLayout`, `MetadataComments`, `LocaleOrder`,
`PlaceholderOrder`, `UnusedThreshold`, `KeyMaxLength`, `WatchInterval`,
`Ignore`, and `Generate` (`[]CodegenTarget`). `Manager.ApplyConfig` validates
the config and copies non-empty values into the manager (including
`ScanAllowlist`, `ScanIgnoreKinds`, `FrontendSourceDirs`, `FrontendSkipDirs`,
`GeneratedFilePatterns`, `GeneratedVersion`/`GeneratorVersion`,
`ScanSwiftMultiline`, `KeyMaxLength`, `WatchInterval`, and the configured
`Generate` targets). Config validation rejects unknown fields, a non-1
`schema_version`, invalid `source_locale`, empty
`go_source_dirs`/`frontend_source_dirs`/`scan_dirs`/`ignore`/`scan_ignore`/
`scan_allowlist` entries, empty or unknown `scan_ignore_kinds` (and
`raw_i18n_literal`, which is an error kind), invalid or out-of-range
`watch_interval`, empty or slash-containing `go_skip_dirs`/`frontend_skip_dirs`
entries, invalid `generate[].locale` tags, invalid `generate[].locale_dirs`
keys/values or use on non-`apple_strings` targets, missing
`generate[].template` for `markdown`/`template` targets, invalid `message_keys`
patterns, both `message_keys` and `message_keys_file` on one target, and
`generate` entries missing `language` or `output`. `message_keys_file`
contents are read at render/check time (empty pattern lists and unreadable
files are errors); since generated output is compared byte-for-byte, editing
the keys file marks the target stale until regenerated.

`TagCodec` methods: `Seed`, `Alphabet`, `MinLength`, `MaxLength`, `TotalSlots`, `TotalSlotsBig`, `TagForSlot`, `SlotForTag`.

Watch constants and helper: `DefaultWatchInterval` (`30s`),
`MinWatchInterval` (`100ms`), `MaxWatchInterval` (`24h`), and
`ValidateWatchInterval(time.Duration) error` (rejects intervals outside
`100ms..24h`).

`Manager` methods: `Init`, `InitWithSeed`, `NewLocale`, `Locales`,
`ResolveSourceLocale`, `Paths`, `ApplyConfig`, `Add`, `AddMessage`,
`AddMessageWithOptions`, `AddBatch`, `SetTranslation`, `SetTranslationForKey`,
`SetTranslationFor`, `EditMessage`, `RemoveMessage`,
`RemoveMessageWithOptions`, `PruneUnusedMessages`, `Update`, `Watch`, `Check`,
`Missing`, `ExportTable`, `ImportTable`, `Generate`, `GenerateAll`,
`GenerateConfigured`, `Search`, `Doctor`, `Convert`, `ConvertWithOptions`,
`Scan`, `Locations`.

`Manager` fields: `Root`, `SourceLocale`, `ManifestFile`, `LocalesPath`,
`GoOutput`, `GoOutputScope`, `GoOutputNamespace`, `TableOutput`,
`GoSourceDirs`, `GoSkipDirs`, `FrontendSourceDirs`, `FrontendSkipDirs`,
`GeneratedFilePatterns`, `ScanSwiftMultiline`, `Ignore`, `ScanDirs`,
`ScanIgnore`, `ScanAllowlist`, `ScanIgnoreKinds`, `LocationsDB`,
`LocaleFormat`, `LocaleLayout`, `LocaleOrder`, `MetadataComments`,
`ConfigSeed`, `PlaceholderOrder`, `UnusedThreshold`, `GeneratorVersion`,
`GeneratedVersionPinned`, `CLIVersion`, `KeyMaxLength`, `WatchInterval`, and
`CodegenTargets`.
`GoSourceDirs` overrides the directories scanned for Go message usages and
raw literal calls; `GoSkipDirs`/`FrontendSkipDirs` add skipped directory base
names; `FrontendSourceDirs` drives frontend usage/reference checking;
`Ignore` lists shared project-relative paths/patterns honored by Go source
discovery, the SQLite index, `Watch`, and `Scan` in addition to directory
ignore files; `ScanDirs`/`ScanIgnore` configure `Scan` (`ScanIgnore` is
scanner-only); `LocationsDB` overrides the SQLite index path; `WatchInterval`
is the polling interval `Watch` uses when its interval argument is zero (zero
falls back to `DefaultWatchInterval`). `EditMessage` updates source, `strings_key`, and/or `usage` (empty clears
`usage`); `RemoveMessageWithOptions` supports `KeepSlots` tombstones in
`removed_slots` (written as manifest `schema_version: 2`);
`PruneUnusedMessages(dryRun, keepSlots)` removes all messages reported unused
by Check while protecting messages with `usage: resource` and messages
selected by configured `apple_strings` targets. `m.GenerateAll()` refreshes the Go
output and every configured `generate` target in one call;
`m.GenerateConfigured()` writes only the configured targets. `m.Update()`
also incrementally refreshes the SQLite index (metadata fast path then
SHA-256 check); `m.Add()` does not. `m.Watch(ctx, interval, onChange)` runs an
initial `Update`, then polls source metadata and runs `Update` again on each
change. `m.SetTranslation*` writes the locale and refreshes configured codegen
targets so generated JSON/runtime/template outputs stay fresh.

Types:

- `MissingTranslation` (`locale`, `tag`, `source`); `UpdateReport`
  (`messages`, `usages`, `vars`, `added`, `changed`, `changed_files`,
  `provenance_only`); `TableReport` (`path`, `rows`,
  `locales`); `ImportTableReport` (`path`, `rows`, `changed`, `locales`,
  `ignored_columns`); `CheckReport` (`ok`, `locales`, `messages`, `vars`,
  `usages`, `go_usages`, `used`, `frontend_usages`, `frontend_dynamic_usages`,
  `frontend_used`, `unused`, `unused_tags`, `unused_keys`, `missing_total`,
  `usage_by_language`, `used_by_language`, `generator_version`,
  `violations`, `stale_locations`, `conflict_counts`); `MessageInfo` (`tag`, `source`,
  `key`, `strings_key`, `usage`, `context`, `description`, `namespace`, `scope`, `var_name`,
  `existed`), `MessageInput` (`tag`, `source`, `key`, `strings_key`, `usage`, ...); `CodegenOptions` (`language`, `output`, `package`, `namespace`,
  `class`, `locale`, `template`, `runtime_import`, `message_namespace`,
  `message_scope`, `message_keys`, `message_keys_file`, `exclude_shared`,
  `allow_empty`, `locale_dirs`; `MessageKeysList` is exported as `ai18n.MessageKeysList`);
  `CodegenTarget` uses
  the same fields in JSON/YAML config (`message_keys` accepts a string or a
  YAML/JSON string list). `RemoveReport` includes `dry_run`, `removed_tag`,
  `removed_key`, `removed_source`, `remaining`, `retagged`, `keep_slots`,
  `tombstoned_slots`, `removed_translations`, `removed_tags`, `removed_keys`,
  and `mappings`; `RemoveOptions` has `DryRun`/`KeepSlots`; `EditMessageOptions`
  has `Source`/`StringsKey`/`Usage` pointers and `EditSourceReport` includes
  `old_strings_key`/`new_strings_key`/`strings_key_changed`,
  `old_usage`/`new_usage`/`usage_changed`.
  `AddBatchReport` includes `source_collisions` (duplicate-source groups with
  sorted `tags` and parallel `keys`/`contexts`/`namespaces`/`scopes` arrays
  aligned to `tags`, plus differing translation values) and `mappings` (`key`,
  `tag`, `variable`, `source`, `existed`); `ConvertReport` includes
  `rename_map` when requested; `SearchResult` includes `match_kind`
  (`manifest`/`translation`). `Config` adds `seed`, `metadata_comments`,
  `go_output_scope`, `go_output_namespace`, and target `runtime_import`, `message_keys`, and
  `message_keys_file`.
- `ScanReport` (`root`, `files`, `errors`, `warnings`, `ignored`,
  `ignored_paths`, `ignored_allowlist`, `ignored_kinds`, `ignored_lines`) and
  `ScanFinding` (`severity`, `file`, `line`, `start_byte`, `end_byte`, `kind`,
  `text`, `message`, `suggestion`); `FormatScanFinding(finding)` renders one
  finding line.
- `LocationRow` (`tag`, `variable`, `source`, `file`, `line`, `start_byte`,
  `end_byte`) and `LocationFilter` (`tag`, `variable`, `source`, `file`);
  `Locations` returns rows ordered by `file`, `line`, `start_byte`, `tag` or
  the not-found error until `Update` has run. `line` is 1-based and
  `start_byte`/`end_byte` are 0-based byte offsets covering the full
  `i18n.VarName` selector expression or semantic-key string literal. JSON
  field names match the snake_case
  output shown in [`cli.md`](cli.md#json-reports).

## Code generation architecture

`go_output` renders Go `MessageKey{source: "...", tag: "..."}` variables named
`<PRIMARY>_<UNID>_<slug>` (for example `EN_DrFj_hello_world`).
`messages_gen.go` is self-contained when needed: it emits a minimal
`type MessageKey struct { source string; tag string }` automatically if no
`go_runtime` target generates the same package directory/package and no other
non-test `.go` file there (handwritten or already-generated runtime such as
`runtime_gen.go`) already declares `MessageKey`; when a generated or
handwritten runtime defines it, the fallback type is omitted so the package
compiles without duplicates. Pairing `go_output` with
`go_runtime` is still recommended for `M`/`Text`/`Source` and translation
helpers.

**Hover comments with all translations:** `go_output` and every codegen target
that emits message comments (`go`, `python`, `javascript`, `typescript`,
`react`, `vue`, `angular`, `rust`, `php`, `java`, `csharp`, `ruby`, `kotlin`, `swift`)
append a single-line `Translations: <locale>=<quoted text>; ...` suffix to
each message comment (`internal/core/comments.go`). Locale order is the primary
locale first, then configured `locale_order`, then remaining locales sorted;
`commentTranslations` includes the primary source text plus every locale value
(quoted with `strconv.Quote`, newlines escaped) so IDE hover over
`i18n.EN_<UNID>_<slug>` shows the source and all translations. Example:
`// EN_H3JT_deletion_time is "Deletion Time" (H3JT) [key=deletion_time; scope=backend]. Translations: en-US="Deletion Time"; zh-CN="删除时间".`
Because comments depend on locale data, translation/locale edits affect
generated freshness; `SetTranslationFor` (`ain set`), `ImportTable`
(`ain import`), and `NewLocale` (`ain new-locale`) refresh `go_output`
(`syncGeneratedGo`) and configured targets (`generateTargets`) so `ain check`
stays clean.

Generated outputs use deterministic shuffled display order (`internal/core/order.go`):
`shuffledKeyLess` orders by `SHA-256(key)` bytes (ties by key string), which
avoids lexicographic clustering while keeping identical relative order across
all locales/languages and stable relative order of existing keys when new keys
are added. `shuffledTagLess`/`sortMessagesShuffled` order messages by
`SHA-256(tag)`; generic `generate` targets, `locale_json`/`locale_json_keyed`
objects (using an ordered JSON writer in the same 2-space no-HTML-escape
format), `namespace_manifest` messages and nested locale objects
(`orderedLocaleMap.MarshalJSON`), `.i18n` bundle/split entries, and legacy JSON
locale writers all use this order. `manifest.json` slot order and
`messages_gen.go` variable order remain manifest order. `locale_hashes` in
`namespace_manifest` still hash the canonical lexicographically sorted
`ai18n-cjson-v1` bytes; `locale_json`/`locale_json_keyed`/`namespace_manifest`
keep `&`, `<`, `>` literal.

Generic `generate` targets render constants in shuffled tag order (not
source-text order); every output is deterministic. `language` and `output` are
required; `package`, `namespace`, and `class` are optional per-target options:

- `go`: `const EN_<UNID>_<slug> = "<UNID>"` in `package <package>` (default `i18n`); strings constants plus optional `MessageKeys` map (semantic key -> tag).
  Use `go_output` for `MessageKey{source, tag}` mode instead of a generic `go` target.
- `python`: lowercase module-level constants.
- `javascript`/`typescript`: lowercase ES module constants.
- `react`: lowercase constants plus `LocaleCatalogs`, `I18nProvider`,
  `useI18n` (backed by `createContext`/`createElement`/`useContext`/`useMemo`).
- `vue`: lowercase constants plus `createI18n`, `provideI18n`, `useI18n`,
  `I18nInjectionKey`, global fallback `setGlobalI18n`/`clearGlobalI18n`,
  `createI18nPlugin`, and reactive helpers (`createReactiveI18n`,
  `provideReactiveI18n`, `useReactiveI18n`, `createVueI18nCompat`) backed by
  `provide`/`inject`. A `vue` target already emits `messageKeys`/
  `resolveMessageKey`; for legacy semantic-key apps prefer `vue_runtime` +
  `key_map` + per-namespace `locale_json`/`locale_json_keyed` without a `vue`
  constants target to avoid duplicating those maps.
- `angular`: lowercase constants plus `LocaleCatalogs` and an `@Injectable({
  providedIn: "root" })` `I18nService` with `configure(locale, catalogs,
  fallbackLocale?)` and `t(key, params?)` (backed by `@angular/core`'s
  `Injectable`).
- `rust`, `php`, `java`, `csharp`, `ruby`, `kotlin`, `swift`: constant names keep the lowercase slug (for example `EN_DrFj_hello_world`);
  PHP/Java/C#/Kotlin/Swift wrap constants in a class/object/enum (default `Messages`,
  configurable via `class`); `namespace` supports PHP/C#; `package` supports
  Java/Kotlin.
- `apple_strings`: emits `<out>/<locale-dir>.lproj/<Class>.strings` for
  directory outputs or replaces `{locale}` (raw locale tag) / `{locale_dir}`
  (mapped alias) in pattern outputs. Built-in directory aliases follow Apple
  conventions (`en-US` → `en`, `zh-CN`/`zh-SG` → `zh-Hans`,
  `zh-TW`/`zh-HK` → `zh-Hant`, `ja-JP` → `ja`, `ko-KR` → `ko`, `es-ES` → `es`,
  `fr-FR` → `fr`, `sr-Latn-RS` → `sr-Latn`; other locales fall back to the
  language subtag/script). Target `locale_dirs` overrides aliases and defaults
  to empty; colliding output paths fail rendering (`set locale_dirs` to
  distinguish locales). Keys use `strings_key` → semantic `key` →
  `tag`, with duplicate-key errors; values use canonical source fallback and
  `.strings` escaping; generated files carry provenance headers. Messages
  selected by configured `apple_strings` targets count as used and are excluded
  from unused/prune; explicit `usage: resource` covers other resource-only
  messages. Targets
  validate `locale_dirs` keys as locale tags and values as safe directory names
  (letters, digits, `_`, `.`, `-`, no path separators) and reject `locale_dirs`
  on non-`apple_strings` targets.

The three frontend helpers look up tag → text in the active locale, fall back
to `fallbackLocale` (defaulting to the manifest `source_locale`), and
interpolate `{name}` parameters. All generator outputs are deterministic;
generic targets use shuffled tag order, every output is regenerated
by `ain add`, `ain set`, `ain update`, and `ain generate` (and `ain import`/
`ain new-locale` refresh translated/commented outputs) and validated for
freshness by `ain check`. Constant names use
`Manifest.LocaleIdentifierCode` for the `<PRIMARY>` segment, so `locale_codes`
overrides apply to every target.

All targets except PHP emit a `// Code generated by ai18n ... DO NOT EDIT.`
header (Python and Ruby use `#`); PHP starts with `<?php` and has no generated
header comment. Full generated shapes, runtime helper signatures, and
one-off generation examples are in [`codegen.md`](codegen.md). End-to-end
Go + React + Vue integration is in [`integration.md`](integration.md).

### Codegen filters and runtime targets

Every target first applies optional `message_namespace` (comma-separated
names/globs; unset = `default`), `message_scope`
(`frontend`/`backend`/`shared`; `frontend` and `backend` include `shared`,
`shared` matches only shared, unset-scope excluded when set),
`exclude_shared` (drop shared messages even with a scope filter, for strict
frontend-only/backend-only targets), and `message_keys` filters
(semantic-key/tag exact values or `path.Match` globs;
`*` = all; matched against a message's semantic key or stable tag). Config
`message_keys` also accepts a YAML/JSON string list (items joined with commas;
an explicit empty list is rejected with `message_keys must not be an empty
list`; non-string items are rejected), and `message_keys_file` reads a
root-relative UTF-8 file with one or more comma-separated patterns per line
(lines trimmed; blank and `#` lines ignored; empty pattern lists fail with
`message_keys_file <path> contains no patterns`). `message_keys` and
`message_keys_file` are mutually exclusive. All filters combine with AND. A
filtered target that selects zero messages fails generation and `ain check`
unless `allow_empty: true` is set. The error appends migration guidance
(`target <lang> (<output>) filter selected 0 messages; check message_scope/message_namespace/message_keys/exclude_shared or set allow_empty: true (--allow-empty); if a message namespace/scope/key change emptied this target, update the target's message_namespace/message_scope/message_keys accordingly (empty-target guard triggered by this batch) — migrate in two steps with ain add --batch-file ... --no-generate, update the target config, then run ain update`);
`allow_empty: true` is only a temporary escape hatch. Because the empty-target
guard rejects atomically, metadata migrations use two steps:
`ain add --batch-file moves.json --no-generate` (batch items select existing
messages by `tag`/`unid`, or by `key` with matching `source`/`context`; `--no-generate` skips codegen targets while still
updating manifest/locales/Go output), update the target filters (if `go_output`
is also affected, disable it with `go_output: none` before step 1 or update its
filter first because `--no-generate` still refreshes Go output; `go_output` reports
`go_output filter selected 0 messages (go_output_scope="...", go_output_namespace="..."); check the filter; if a message namespace/scope change emptied go_output, update go_output_scope/go_output_namespace accordingly (empty-target guard triggered by this batch) or disable go_output with go_output: none`
and has no `allow_empty` bypass), then run `ain update`. This allows per-namespace Vue/TS chunks,
per-namespace or key-subset `locale_json` / `locale_json_keyed` slices (for
example an `entry.*,core.login` subset of `core` without moving messages into
another namespace), namespace-scoped `namespace_manifest` (which contains each
namespace's per-locale tag->text slices and SHA-256 hashes), `key_map` for a
shared semantic-key map, `vue_runtime` plus `runtime_import` for shared Vue
runtime modules, and filtered `go_runtime` builds that embed only matching
messages/locales.
Generated `go_runtime` `Normalize` and Vue `resolveLocale`/`normalizeLocale`
resolve an exact catalog locale first, then case-insensitive, then base-language
match (`en` → `en-US` when the catalog source is `en-US`), then fall back to the
primary/fallback locale; a thin app adapter can therefore keep existing
`Accept-Language: en`/`DEFAULT_LOCALE = "en"` contracts while catalogs stay
keyed by `en-US`. The default `go_output` file supports the same
filters via `go_output_scope` / `go_output_namespace` (checked for freshness
using the filtered render). `go_runtime` also exposes `Source` (alias for `Text`), `TranslateForScope`,
`CatalogKeyed`, `CatalogSHA256`, `CatalogForScopeSHA256`, and
`ServerContractVersion`/`ContractVersion`; `M(key)` returns the stable tag,
`Text`/`Source` return the canonical source text, `Translate` is exact-match
only, and `Messages`/`Catalog`/`CatalogForScope`/`CatalogKeyed` are the
extension hooks for custom pattern/fragment/label adapters. `CatalogForScope`
is strict (unset scope excluded). Vue runtime includes global fallback
(`setGlobalI18n`/`clearGlobalI18n`) and `createI18nPlugin` for tests/standalone
mounts; `I18nT`/`useI18n`/`useReactiveI18n` prefer injected contexts
(reactive, then plain), then the global fallback, then throw. See
[`codegen.md`](codegen.md#runtime-targets-namespaces-and-provenance) for the
full runtime API.

### `.i18n` metadata comments

`.i18n` writers (bundle and split, including `add`, `set`, `update`, `convert`,
and `new-locale`) emit generated `# ai18n` metadata comments according to
`metadata_comments` (default `compact`): `off` (none), `compact` (one
single-line `# ai18n key="..." strings_key="..." usage="..." context="..." namespace="..." scope="..." description="..."`
comment for every entry with any metadata field, including backend and
unique-source entries, for example `# ai18n key="a.status" context="tab badge"`),
`duplicates` (legacy alias for `compact`; it no longer filters to duplicate
entries), or `all` (multi-line `key`/`strings_key`/`usage`/`context`/`namespace`/`scope`/`description`
fields for every metadata entry). `.i18n` writers keep `&`/`<`/`>` literal
instead of HTML-escaping them; JSON strings still round-trip control characters
and quotes. These lines are regenerated from the manifest and filtered out when
preserving user-authored `#` comments, so translator context is visible without
duplicating comments on rewrite.

### Frontend scanning and dynamic keys

Configured generated output paths (`go_output` + every `generate[].output`)
are skipped automatically by frontend usage scanning before ignore rules (the
files still participate in freshness validation). `scan_allowlist` suppresses
exact warning texts (for intentional brand or technical labels) without
suppressing errors. `scan_ignore_kinds` suppresses
selected warning kinds (`jsx_text`, `jsx_attribute`, `js_string_assignment`,
`js_dialog`, `js_toast_message`, `js_language_ternary`, `js_language_map`, `js_language_branch`, `go_error_text`,
`go_http_error`,
`go_response_message`, `python_error_text`, `python_http_error`,
`python_response_message`, `swift_ui_string`, `swift_ui_property`,
`swift_i18n_literal`, `swift_localized_error_text`,
`swift_interpolated_string`, `go_html_template`, `swift_multiline_string`) and
counts them in `ScanReport.IgnoredKinds` (and the `Ignored` total);
`raw_i18n_literal` errors and unknown kinds are rejected
by config validation; `scan_ignore_kinds`/`scan_allowlist` never suppress
errors (line/file `ai18n-ignore*` markers and path ignore rules can still
exclude lines/files as usual). Example: `scan_ignore_kinds: [go_error_text,
 go_http_error]` for advisory Go backend trees with `ain scan --strict`. Swift
sources also report `swift_localized_error_text` (NSError `userInfo` localized
keys, LocalizedError `errorDescription`/`failureReason`/`recoverySuggestion`,
error case payload literals, and error-named helper returns), `swift_ui_property`
ternary branches, `swift_ui_string` top-level arguments to same-file localized
helpers and non-error String/String?-returning helper returns (technical helper
names/tokens excluded), and `swift_interpolated_string` for interpolated
literals (LocalizedError interpolation keeps `swift_localized_error_text`);
multiline `"""..."""` and raw `#"..."#` Swift strings are skipped unless
`scan_swift_multiline: true` (then `swift_multiline_string`).
`frontend_source_dirs` scans TS/TSX/JS/JSX/MJS/CJS/Vue and Swift files while
masking comments and ordinary string literals for identifier matching, skipping
test files, generated outputs, `_pb.ts`/`_pb.js`, generated gRPC
`*_connect.ts`/`.js`/`.mjs`/`.cjs` files, and ignored paths; Go usage
requires `go_source_dirs`. Built-in frontend skip directories are only
test/build/vendor/output names (`tests`, `test`, `Tests`, `__tests__`, `e2e`,
`dist`, `build`, `node_modules`, `vendor`, `coverage`, `testdata`,
`__pycache__`) plus dot dirs; Go/scanner-side names (`rpc`, `db`, `i18n`, ...) are not
skipped, and `frontend_skip_dirs` adds base names. Doctor warns
when a configured `frontend_skip_dirs` entry matches a subdirectory containing
frontend source files. Swift sources use the generated `Messages.<PRIMARY>_...`
constants (prefix from the source locale, for example `CN_...` for `zh-CN`).
Static references are generated identifiers and `messageKeys["key"]` /
`t("key")` / `te("key")` / `i18n.t("key")` calls. When relevant web targets
(`javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `angular`, `key_map`,
`locale_json`, `locale_json_keyed`, `namespace_manifest`; runtime-only
`vue_runtime` does not count) are configured, static references in web files are
compared against the union of messages included by those targets after their
filters; Swift files compare against configured `swift` targets. A static
reference to a frontend-visible message excluded by every relevant target is a
fail-closed violation naming key/identifier, tag, scope, category, and target
labels/filters (for example a shared message included by Swift but excluded by
all web targets with `exclude_shared: true`). Excluded dynamic-key literals do
not violate and do not mark messages used; allowed dynamic literals do. When no
relevant targets are configured, visible-scope behavior applies. Unknown
generated identifiers, unknown `messageKeys["key"]` keys, and
unknown namespaced `t("dotted.key")`/`te("dotted.key")`/`i18n.t("dotted.key")`
calls are violations (unknown `EN_<old-tag>_<slug>` identifiers with a matching
manifest locale-code prefix and slug include the same sorted retag hint with
the `the catalog seed changed; generated variable names use the new tag`
reason). Exact known
frontend-visible (`frontend`, `shared`, or unset scope; not `backend`-only)
semantic keys appearing as ordinary string literals outside those static calls
(view/prop metadata resolved through `t(variable)`, ternary branches such as
`cond ? 'a.b' : 'c.d'`, and Vue bound-attribute expressions such as
`:title="t(cond ? 'a.b' : 'c.d')"`) count as `frontend_dynamic_usages` and mark
the tag used when allowed by target filters; object property keys such as
`{ 'a.b': 'text' }` and unknown dotted strings in plain literals are ignored.
`scan` masks Vue bound attributes and `<script>`/`<style>` blocks before
reporting suspected hardcoded copy, except that `js_language_ternary`,
`js_language_map`, and `js_language_branch` also scan Vue `<script>` contents,
template `{{ ... }}` interpolations, and bound attribute expressions for
hardcoded literals in language-condition ternaries,
locale-keyed/computed-key/language-branch object maps (including
`Object.fromEntries` array/`new Map` maps with nested object values and
`new Map(...).get(lang)` lookups; receiver-aware `.has(lang)` checks on
inline or variable-bound locale-literal Map/Set receivers, and
`in`/`Object.hasOwn`/`labels.hasOwnProperty(lang)`/`Object.prototype.hasOwnProperty.call`/`Object.keys(labels).includes`/`Object.keys(labels).some` checks and truthy `labels[lang]` locale-map checks on
locale-keyed objects), and language-conditioned
switch/if/logical branches (including unbraced single-statement assignment
branches).
It also recursively scans `${...}` interpolations inside template literals,
reserves simple identifier placeholder names (complex expressions use
`value`/`value2` skipping reserved names; duplicates share one placeholder;
escapes are unescaped in suggestions, with escaped-only `\${...}` text treated
as literal copy), and skips CSS declarations and CSS-like class tokens as
styling (BEM `__`/`--`, snake_case and mixed underscore-hyphen tokens are
skipped; arbitrary custom class tokens such as `page-title`, `dir-rtl`, and
`step-by-step` are reported).

## Translation table round-trip

`ain export` writes CSV by default (TSV when the path ends in `.tsv`):
header `tag,variable,source` followed by locale columns in sorted order, one
row per manifest message. `ain import` parses CSV/TSV (UTF-8 with or without
BOM), validates the entire file against the manifest first, and only then
writes changed locale files, so a failure leaves every locale untouched. Blank
cells are skipped and never overwrite existing translations; unknown
non-locale columns (other than reserved `variable`/`key`) are ignored and
reported as `ignored_columns=...`; unknown/duplicate tags, a changed `source`,
a primary-locale cell that differs from the canonical source, duplicate locale
columns, and invalid translations (fmt verb or `{placeholder}` mismatches, or
`en*` CJK violations) fail the whole import. The exported `variable` column
uses `Manifest.LocaleIdentifierCode`.

The table workflow, batching guidance, and an AI-agent prompt are in
[`translation-tables.md`](translation-tables.md).

## CLI execution and packaging

`internal/cli` (wrapped by `cmd/ain`/`cmd/ai18n`) is a hand-rolled subcommand dispatcher. Flags are pre-sorted into
flag and positional lists so they work before or after positionals; global
`--root` (default `.`), `--config`, and `-h`/`--help` are accepted by every
subcommand. Without `--config`, the CLI auto-discovers the first existing
config file in the project root among `.ai18n.yaml`, `.ai18n.yml`,
`ai18n.yaml`, `ai18n.yml`, `.ai18n.json`, `ai18n.json`, and falls back to
`<root>/.ai18n.json`; `--config` overrides discovery. Format is selected by
extension (`.yaml`/`.yml` strict YAML, others strict JSON), and `init` writes
YAML when given a YAML `--config` path. Exit codes are `0` success, `1`
validation or operation failure, and `2` usage error. Interactive prompting
for missing translations only happens when stdin is a terminal, no
`--translation` value is supplied, and the source was not entered with
`--interactive`. The dispatcher exposes 25 subcommands: `init`, `new-locale`,
`add`, `set`, `search`, `update`, `check`, `generate`, `missing`, `doctor`,
`migrate`, `convert`, `set-source-locale`, `remove`, `edit-source`, `merge`,
`scan`, `locations`, `watch`, `status`, `export`,
`import`, `completion`, `version`, and `help`. `scan` exits `1` on reported
errors (lines or files excluded by ignore markers/path rules are not reported)
and, with `--strict`, on warnings; `locations` queries the SQLite index;
`update` accepts `--quiet` to print only the summary line and suppress the
per-target `generated ...` lines (`--quiet --json` emits the compact structured
report without `generated`);
`watch` runs an initial update then refreshes incrementally when scanned Go
source metadata changes (with `--interval` and `--once`); `generate` accepts
`--message-keys` or `--message-keys-file` (mutually exclusive) alongside
`--message-namespace`/`--message-scope`; `status`
is informational (exit `0` even with check violations); `completion` prints
scripts for bash, zsh, fish, or powershell (`pwsh`).
Machine-readable JSON (`--json`) is available for every subcommand except
`completion`: `init`, `new-locale`, `add`, `set`, `search`, `update`, `check`,
`generate`, `missing`, `scan`, `locations`, `watch`, `status`, `doctor`,
`migrate`, `convert`, `set-source-locale`, `remove`, `edit-source`, `merge`,
`export`, `import`, `version`, and `help` (root command
catalog or selected command help). Prompts are disabled with `--json`; `help`
also includes runnable examples and `--version` is accepted before the command.

### Release and packaging architecture

Release builds are static (`CGO_ENABLED=0`) cross-compiled binaries for all 21
`GOOS`/`GOARCH` targets that `cmd/ain` compiles with pure-Go SQLite:

| Platform | Raw binary asset | Archive |
| --- | --- | --- |
| Linux x86-64 | `ain-linux-amd64` | `ain-linux-amd64.tar.gz` |
| Linux ARM64 | `ain-linux-arm64` | `ain-linux-arm64.tar.gz` |
| Linux ARMv7 | `ain-linux-armv7` | `ain-linux-armv7.tar.gz` |
| Linux x86 (32-bit) | `ain-linux-386` | `ain-linux-386.tar.gz` |
| Linux LoongArch64 | `ain-linux-loong64` | `ain-linux-loong64.tar.gz` |
| Linux ppc64le | `ain-linux-ppc64le` | `ain-linux-ppc64le.tar.gz` |
| Linux RISC-V 64 | `ain-linux-riscv64` | `ain-linux-riscv64.tar.gz` |
| Linux s390x | `ain-linux-s390x` | `ain-linux-s390x.tar.gz` |
| macOS Intel | `ain-darwin-amd64` | `ain-darwin-amd64.tar.gz` |
| macOS Apple Silicon | `ain-darwin-arm64` | `ain-darwin-arm64.tar.gz` |
| Windows x86-64 | `ain-windows-amd64.exe` | `ain-windows-amd64.zip` |
| Windows ARM64 | `ain-windows-arm64.exe` | `ain-windows-arm64.zip` |
| Windows x86 (32-bit) | `ain-windows-386.exe` | `ain-windows-386.zip` |
| FreeBSD x86-64 | `ain-freebsd-amd64` | `ain-freebsd-amd64.tar.gz` |
| FreeBSD x86 (32-bit) | `ain-freebsd-386` | `ain-freebsd-386.tar.gz` |
| FreeBSD ARM64 | `ain-freebsd-arm64` | `ain-freebsd-arm64.tar.gz` |
| FreeBSD ARMv7 | `ain-freebsd-arm` | `ain-freebsd-arm.tar.gz` |
| illumos x86-64 | `ain-illumos-amd64` | `ain-illumos-amd64.tar.gz` |
| NetBSD x86-64 | `ain-netbsd-amd64` | `ain-netbsd-amd64.tar.gz` |
| OpenBSD x86-64 | `ain-openbsd-amd64` | `ain-openbsd-amd64.tar.gz` |
| OpenBSD ARM64 | `ain-openbsd-arm64` | `ain-openbsd-arm64.tar.gz` |

Assets are named `ain-<goos>-<goarch>` (raw Windows binaries add `.exe`;
archives use `.tar.gz`, or `.zip` on Windows), except `linux/arm`, which keeps
the historical `ain-linux-armv7` name; `freebsd/arm` is named
`ain-freebsd-arm`. Both ARMv7 targets are built with `GOARM=7`.

Each raw binary is directly executable on its platform. Each archive contains
`ain`/`ain.exe`, `LICENSE`, and `README.md`. `checksums.txt` covers all raw
binaries and archives. Assets are uploaded to GitHub Releases by the release
workflow on `v*` tags; version is injected with
`-ldflags "-X main.Version=<version>"`. Version lockstep is enforced before
publishing: `scripts/ai/check_release_matrix.py` requires the
`npm/package.json` version to equal the latest `docs/CHANGELOG.md` heading and,
when `RELEASE_VERSION` is set, to equal the release tag; the release workflow
validates the tag against both (an optional leading `v` is accepted) before
lint/tests/build.

Go developers can `go install github.com/FachengG/ai18n/cmd/ain@latest`
with Go 1.27+.

**npm package (CLI launcher + WebAssembly API).** The
`@good4everyone/ai18n` npm package ships two things built from this
repository (the package is scoped because npm rejects the unscoped `ai18n`
as too similar to the existing `a-i18n` package; the installed command is
`ain`, with an `ai18n` bin alias retained for compatibility):

- `npm/bin/ain.cjs`: a launcher for the `ain` binary. On first run it maps
  `process.platform`/`process.arch` to the matching raw release asset for all
  21 targets (Node `sunos` maps to `illumos`, `win32` to `windows`, and
  `linux`/`freebsd` Node `arm` maps to the ARMv7 assets),
  downloads `checksums.txt` and the binary from the release tagged with the
  package version, verifies SHA-256, caches the binary under
  `~/.cache/ai18n` (`$XDG_CACHE_HOME/ai18n` when set;
  `%LOCALAPPDATA%\ai18n` on Windows; override with `AI18N_CACHE_DIR`), and
  executes it. `AI18N_BINARY=/path/to/ain` bypasses downloading.
- `npm/index.mjs` + `npm/index.d.ts`: an ESM JavaScript/TypeScript API over
  the Go-compiled WebAssembly bridge in `cmd/ai18n-wasm/main.go`. `make wasm` compiles
  `GOOS=js GOARCH=wasm ./cmd/ai18n-wasm` to `npm/wasm/ai18n.wasm` and copies Go's
  `wasm_exec.js`. `loadAi18n()` instantiates the module and exposes
  `constants`, `tagForSlot`, `slotForTag`, `messageVarName`, `localeCode`,
  and `randomSeed()` (a random plain Basic-mode seed string, 32 lowercase hex
  chars); errors use `Ai18nError` with stable `code` values. Node.js
  18+ and browsers are supported (browsers pass explicit `wasmURL` /
  `wasmExecURL`). `make npm-test` runs the Node test suite (`node --test
  npm/test/*.test.mjs`, including the launcher test via `AI18N_BINARY`);
  `make npm-pack` (or `npm/scripts/package-js.sh`) stages and packs the package
  into `dist/npm/`. The single-job release workflow publishes the staged
  package when `NPM_TOKEN` is configured (the launcher downloads assets from
  the same tagged GitHub release).

**Source builds for uncovered platforms.** Source code is provided, so if
your CPU/OS is not covered by the prebuilt assets, compile it yourself with
Go 1.27+:

```bash
# Clone and build the host binary
git clone https://github.com/FachengG/ai18n.git
cd ai18n
make build                       # -> bin/ain (static, CGO_ENABLED=0, trimpath)

# Or install from the module proxy
go install github.com/FachengG/ai18n/cmd/ain@latest

# Cross-compile for any Go-supported OS/arch
CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go build -trimpath -o ain ./cmd/ain

# Build the full 21-target release matrix plus archives and checksums locally
make dist

# Build the WebAssembly core and npm package locally
make wasm
make npm-test
make npm-pack
```

`make dist` cross-builds the full release matrix (`linux/amd64`,
`linux/arm64`, `linux/arm` with `GOARM=7` → `ain-linux-armv7`, `linux/386`,
`linux/loong64`, `linux/ppc64le`, `linux/riscv64`, `linux/s390x`,
`darwin/amd64`, `darwin/arm64`, `windows/amd64`, `windows/arm64`,
`windows/386`, `freebsd/amd64`, `freebsd/arm64`, `freebsd/arm` with
`GOARM=7` → `ain-freebsd-arm`, `freebsd/386`, `illumos/amd64`,
`netbsd/amd64`, `openbsd/amd64`, `openbsd/arm64`), packages `.tar.gz`
archives (`.zip` for Windows) with `LICENSE` and `README.md`, and writes
`checksums.txt` into `dist/`. The matrix is exactly the set of targets that
compile with `CGO_ENABLED=0`; `modernc.org/sqlite` (pure-Go SQLite, no CGO)
excludes platforms it rejects, including `aix`, `dragonfly`, `mips*`,
`ppc64`, `plan9`, `solaris`, `netbsd/386`, `netbsd/arm`, `netbsd/arm64`,
`openbsd/386`, `openbsd/arm`, `openbsd/ppc64`, and `openbsd/riscv64`.
Both workflows use consolidated single jobs: `.github/workflows/ci.yml` runs
gofmt, golangci-lint, `go vet`, `go test -race -cover`, a build,
`make release-matrix-check`, `make example-check`, `make example-matrix`,
`make example-matrix-upgrade`, `make npm-test`, `make npm-pack`,
`make dist`, and checksum/artifact verification; `.github/workflows/release.yml`
validates the version, runs the same lint/test/example/npm checks,
cross-builds all 21 targets into `dist/`, verifies the 42 artifact checksums,
publishes the GitHub Release, and publishes the staged npm package.

Dependencies are `github.com/FachengG/handyid v1.0.9`,
`github.com/mozillazg/go-unidecode v0.2.0`, `gopkg.in/yaml.v3 v3.0.1`, and
`modernc.org/sqlite v1.64.0` (pure-Go SQLite for the location index); the CLI
still installs and runs as a single static binary.

## Related documentation

- [`configuration.md`](configuration.md) — config discovery, schema, paths,
  and seed consequences.
- [`cli.md`](cli.md) — commands, flags, JSON reports, exit codes, and
  troubleshooting.
- [`codegen.md`](codegen.md) — generated interfaces for every target.
- [`integration.md`](integration.md) — Go + React + Vue end-to-end integration
  and CI patterns.
- [`translation-tables.md`](translation-tables.md) — CSV/TSV workflow and
  AI-agent editing.
- [`faq.md`](faq.md) — runtime Q&A for Go/JS/Python backends and React/Vue.
- [`../npm/README.md`](../npm/README.md) — npm launcher and JS/TS WASM API.
- [`agents/README.md`](agents/README.md) — agent templates and workflows.
- [`../README.md`](../README.md) — overview, installation, quick start.
