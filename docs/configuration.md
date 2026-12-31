# Configuration reference

Every `ai18n` project is described by one small config file (JSON or YAML).
The config records the primary locale, file paths, Go source-scanning and
ignore settings, and the generated interfaces you want. `ain init` writes it;
later commands auto-discover it, so you do not repeat init flags.

See [`../README.md`](../README.md) for the quick start and
[`cli.md`](cli.md) for the complete command reference.

## Config discovery

Without `--config`, commands look for the first existing file in the project
root (`--root`, default `.`) in this order:

1. `.ai18n.yaml`
2. `.ai18n.yml`
3. `ai18n.yaml`
4. `ai18n.yml`
5. `.ai18n.json`
6. `ai18n.json`

If none exists, the CLI falls back to `<root>/.ai18n.json` (the name `init`
writes by default). `--config <path>` (resolved against `--root`) overrides
discovery and may point at any reachable config file.

Format is chosen by extension:

- Paths ending in `.yaml` or `.yml` are parsed and written as strict YAML
  (2-space indent).
- All other paths are parsed and written as strict JSON (indented).

Both formats use the same snake_case field names, reject unknown fields, and
reject trailing data, so a typo fails loudly instead of being ignored.
Precedence is:

```text
--config flag  >  auto-discovered YAML/JSON config  >  built-in defaults
```

## `ain init` options

| Flag | Required | Meaning |
| --- | --- | --- |
| `--source-locale <locale>` | Yes | Primary language (primary locale). Any BCP-47 style tag is valid, for example `en-US`, `zh-CN`, `ja-JP`, `fr-FR`, `ko-KR`, `ar`. There is no default. |
| `--seed <seed>` | No | Custom tag-generation seed stored in `manifest.json`, as a plain string used with handyid Basic mode (4–12-character tags, no checksum/readability/cryptographic/signature features). Default: the built-in stable seed `"ai18n"`. Any non-blank plain string without control characters is accepted (the CLI trims surrounding whitespace before storing; the library codec rejects surrounding whitespace verbatim); handyid structured seed values (serialized `...HIDSEED1...` form) are rejected. For deliberate separate tag namespaces only (for example multiple projects sharing catalogs or a custom seed convention). Mutually exclusive with `--random-seed`. **Choose it once at init; changing or losing it later resets every tag** (see [Seed and its consequences](#seed-and-its-consequences)). |
| `--random-seed` | No | Generate a random plain seed string (128 random bits as 32 lowercase hexadecimal characters) used with handyid Basic mode instead of the default `"ai18n"`. The generated seed is written to both the config `seed` field and `manifest.json`, so it is preserved in version control. Mutually exclusive with `--seed`. |
| `--manifest <path>` | No | Manifest path relative to the project root. Default `backend/i18n/manifest.json`. |
| `--locales <dir>` | No | Locales directory relative to the project root. Default `backend/i18n/locales`. |
| `--go-output <path\|none>` | No | Go `MessageKey` output path relative to the project root, or `none` (also `-`) to disable. Default `backend/i18n/messages_gen.go`. |
| `--locations-db <path>` | No | SQLite variable-location index path relative to the project root. Default `locations.sqlite` next to the manifest (`<manifest dir>/locations.sqlite`, e.g. `backend/i18n/locations.sqlite` for the default layout or `i18n/locations.sqlite` for `i18n/manifest.json`). Refreshed incrementally by `ain update` and `ain watch`. |
| `--watch-interval <duration>` | No | Default polling interval for `ain watch` as a Go duration (for example `2s`, `500ms`). Allowed `100ms..24h`; default `30s`. Invalid or out-of-range values are usage errors (exit `2`). Stored as `watch_interval`. |
| `--locale-format <fmt>` | No | Locale source format for newly created locale files: `json` (legacy default) or `i18n` (human-editable `.i18n`). Existing `.i18n` files auto-detect. Stored as `locale_format`. |
| `--locale-layout <layout>` | No | `.i18n` layout: `bundle` (default `all.i18n`) or `split` (`<locale>.i18n`). Stored as `locale_layout`. |
| `--locale-order <a,b,...>` | No | Comma-separated stable output order of non-primary locales in bundle `.i18n`; primary is always first. Stored as `locale_order`. |
| `--metadata-comments <mode>` | No | Generated `.i18n` metadata comments: `off`, `compact` (default: single-line comment for every entry with any metadata), `duplicates` (legacy alias for `compact`), or `all` (multi-line fields for every metadata entry). Stored as `metadata_comments`. |
| `--go-output-scope <scope>` | No | Optional strict filter for the default `go_output` (`frontend`/`backend`/`shared`; unset scope excluded). Stored as `go_output_scope`. |
| `--go-output-namespace <list>` | No | Optional comma-separated namespace filter/globs for `go_output`. Stored as `go_output_namespace`. |
| `--config <path>` | No | (Global flag) Config file path relative to the project root. If no config is auto-discovered, `init` writes `<root>/.ai18n.json`. Pass a `.yaml`/`.yml` path such as `--config ai18n.yaml` or `--config .ai18n.yml` to write YAML. If an auto-discovered config already exists, `init` updates that config file in its existing format and preserves existing `generate` targets and `go_source_dirs`. |

`ain init` writes the resolved `source_locale` and paths to the config file
(`.ai18n.json` by default, or the `--config` path you pass) and stores the
seed, tag prefix, and tag length in `manifest.json`. Later commands
auto-discover the config in the project root and do not repeat the flags.
`ain init` fails if the manifest already exists.

`ain init` creates the config file, `backend/i18n/manifest.json`, the
primary locale file (`locales/<primary>.json` or `.i18n` with
`--locale-format i18n`), and the empty Go `MessageKey` output when enabled, so
`init` followed immediately by `check` is green. Later
`ain add`/`update`/`generate` refreshes it.

## Config schema

JSON (`schema_version` 1), using `.ai18n.json`:

```json
{
  "schema_version": 1,
  "source_locale": "en-US",
  "seed": "ai18n",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "backend/i18n/messages_gen.go",
  "go_output_scope": "backend",
  "table_output": "translations.csv",
  "locations_db": "backend/i18n/locations.sqlite",
  "go_source_dirs": ["backend", "cmd"],
  "go_skip_dirs": ["node_modules"],
  "ignore": ["frontend/src/generated/**", "*.pb.go"],
  "scan_dirs": ["backend", "cmd", "frontend/src", "app"],
  "frontend_source_dirs": ["frontend/src"],
  "frontend_skip_dirs": ["legacy_generated"],
  "scan_ignore": ["frontend/src/vendor/**", "*.generated.tsx"],
  "scan_allowlist": ["Acme"],
  "scan_ignore_kinds": ["go_error_text", "go_http_error"],
  "scan_swift_multiline": false,
  "key_max_length": 64,
  "watch_interval": "30s",
  "unused_threshold": 50,
  "generate": [
    { "language": "react", "output": "frontend/src/i18n/messages.ts" },
    { "language": "vue", "output": "console/src/i18n/messages.ts", "message_scope": "frontend", "message_namespace": "app" },
    { "language": "go_runtime", "output": "backend/i18n/runtime_gen.go", "package": "i18n", "message_scope": "backend" },
    { "language": "namespace_manifest", "output": "frontend/src/i18n/namespaces.json" },
    { "language": "python", "output": "app/i18n/messages.py" },
    { "language": "apple_strings", "output": "macapp/Resources", "class": "Localizable" }
  ]
}
```

The same configuration as YAML (`ai18n.yaml`):

```yaml
schema_version: 1
source_locale: en-US
seed: ai18n
manifest: backend/i18n/manifest.json
locales: backend/i18n/locales
go_output: backend/i18n/messages_gen.go
go_output_scope: backend
table_output: translations.csv
locations_db: backend/i18n/locations.sqlite
go_source_dirs:
  - backend
  - cmd
go_skip_dirs:
  - node_modules
ignore:
  - frontend/src/generated/**
  - "*.pb.go"
scan_dirs:
  - backend
  - cmd
  - frontend/src
  - app
frontend_source_dirs:
  - frontend/src
frontend_skip_dirs:
  - legacy_generated
scan_ignore:
  - frontend/src/vendor/**
  - "*.generated.tsx"
scan_allowlist:
  - Acme
scan_ignore_kinds:
  - go_error_text
  - go_http_error
scan_swift_multiline: false
key_max_length: 64
watch_interval: 30s
unused_threshold: 50
generate:
  - language: react
    output: frontend/src/i18n/messages.ts
  - language: vue
    output: console/src/i18n/messages.ts
    message_scope: frontend
    message_namespace: app
  - language: go_runtime
    output: backend/i18n/runtime_gen.go
    package: i18n
    message_scope: backend
  - language: namespace_manifest
    output: frontend/src/i18n/namespaces.json
  - language: python
    output: app/i18n/messages.py
  - language: apple_strings
    output: macapp/Resources
    class: Localizable
```

### Field table (identical in JSON and YAML)

| Field | Type | Default | Meaning |
| --- | --- | --- | --- |
| `schema_version` | number | required | Must be `1`. |
| `source_locale` | string | optional | Primary language (primary locale) chosen at `ain init --source-locale`. Any BCP-47 tag is valid. Recommended and written by `init`; if set, it must be a valid locale tag and match `manifest.source_locale` (`ain check` verifies the match). |
| `seed` | string | optional | Catalog seed recorded in the config for provenance/persistence (written by `init`; for `--random-seed` it is a random 32-character lowercase hex plain seed). If set, it must be a valid plain seed string without control characters used with handyid Basic mode (the CLI trims surrounding whitespace; structured seed values in serialized `...HIDSEED1...` form are rejected) and match `manifest.seed` (`ain check` verifies the match). |
| `manifest` | string | `backend/i18n/manifest.json` | Manifest path, relative to the project root. |
| `locales` | string | `backend/i18n/locales` | Directory containing locale sources, relative to the project root: `.i18n` bundle `all.i18n` (or `bundle.i18n`), split `<locale>.i18n`, or legacy `<locale>.json`/JSONC files. When both `.i18n` and JSON exist, `.i18n` is authoritative; split `.i18n` overrides same-named JSON. Generated locale files write tags in deterministic shuffled order (SHA-256 of the tag) consistent across locales, not lexicographic/source order; `manifest.json` keeps slot order and generated code comments include all locale translations. |
| `go_output` | string | `backend/i18n/messages_gen.go` | Generated Go `MessageKey` file, relative to the project root. Set to `"none"` (or `"-"`) to disable it. Optional `go_output_scope` (`frontend`/`backend`/`shared`; `frontend`/`backend` include `shared`, unset excluded) and `go_output_namespace` (comma-separated names/globs) filter which messages are emitted into this file; a filter selecting zero messages in a non-empty catalog fails generation/update/check with `go_output filter selected 0 messages` plus migration guidance (an empty/new catalog still initializes with an empty Go output file). When no `go_runtime` target generates the same package directory/package and no other non-test `.go` file in that package (a handwritten runtime or an already-generated runtime file such as `runtime_gen.go`) declares `MessageKey`, the generated file includes a minimal `type MessageKey struct { source string; tag string }` so it compiles standalone; pairing with `go_runtime` (or a handwritten/generated runtime defining `MessageKey`) omits the fallback type. For a separate Go module or Wails shell pairing `go_output` with `go_runtime`, see the [Wails recipe](integration.md#separate-go-module--wails-style-shell). |
| `go_output_scope` | string | empty (all) | Optional scope filter for `go_output` (`frontend`, `backend`, or `shared`; `frontend`/`backend` include `shared`, `shared` keeps only shared; unset-scope messages are excluded). A `go_output` filter that selects zero messages fails generation/update/check with `go_output filter selected 0 messages (go_output_scope="...", go_output_namespace="..."); check the filter; if a message namespace/scope change emptied go_output, update go_output_scope/go_output_namespace accordingly (empty-target guard triggered by this batch) or disable go_output with go_output: none`. `go_output` has no `allow_empty` bypass; migrate metadata in two steps with `ain add --batch-file moves.json --no-generate`, update `go_output_scope`/`go_output_namespace`, then run `ain update`. |
| `go_output_namespace` | string | empty (all) | Optional comma-separated namespace filter/globs for `go_output` (unset namespace = `default`). |
| `table_output` | string | `translations.csv` | Default output path for `ain export` when no path argument is given. Relative paths resolve against the process working directory (same as an explicit export path); an explicit positional path overrides it. |
| `locations_db` | string | `locations.sqlite` next to the manifest (`<manifest dir>/locations.sqlite`: `backend/i18n/locations.sqlite` for the default layout, e.g. `i18n/locations.sqlite` when `manifest` is `i18n/manifest.json`) | SQLite variable-location index maintained incrementally by `ain update` and `ain watch`, relative to the project root. Set to `none` or `-` to disable the index entirely (manifest locations still refresh from Go source scanning; `ain locations` reports that the index is disabled). Stores `indexed_files` (`file`, `sha256`, `size`, `mtime_ns`, `scanned_at`), `index_meta` (`key`, `value`; semantic-key/tag/source/extraction fingerprint), and one `message_locations` row per generated variable usage or recognized semantic-key string literal (`tag`, `variable`, `source`, `file`, `line`, `start_byte`, `end_byte`); `variable` is the generated variable name or `key:<semantic-key>` for a literal key, `line` is 1-based, and byte offsets cover the `i18n.VarName` selector or string literal in the UTF-8 file. Distinctive keys with namespaced delimiters (`.`, `-`, `/`, `:`, for example `health.ok`) match anywhere in i18n-importing Go files; ambiguous simple-word and underscore-only snake_case keys (for example `ok` or automatic source-slug keys like `currency_market`) need an i18n lookup call, a `key`-named field, or a `key`-named variable context, and blank imports/import paths/struct tags are excluded. When a file's `size` and nanosecond `mtime_ns` match `indexed_files` and the semantic-key fingerprint matches, its stored rows are reused without reading content; otherwise SHA-256 distinguishes a metadata-only change (rows kept) from changed/new content (re-parsed, replacing that file's rows); a missing/changed fingerprint (including upgrades from older indexes) forces a full reparse so added/removed semantic keys refresh cached rows; deleted files are removed. `ain add` does not sync it; run `ain update` before `ain locations`. If you do not commit the index, point `locations_db` at an ignored/untracked path. The `ain doctor` hint is informational when you use `ain locations` and reads `Run ain update to build the optional SQLite location index for ain locations, or keep locations_db on an ignored/untracked path if you do not commit it (doctor does not parse .gitignore).` (doctor does not parse `.gitignore`). |
| `go_source_dirs` | array of strings | `["backend", "cmd"]` | Directories scanned for Go message-variable usages (`i18n.EN_*`), exact known semantic-key string literals in i18n-importing files, and raw `i18n.M("literal")` calls, subject to the ignore rules below. Go usage discovery requires `go_source_dirs` (it is separate from `frontend_source_dirs` and `scan_dirs`). Configured generated output paths (`go_output` and every `generate[].output`) are skipped automatically even inside these directories. Relative paths resolve against the project root. See the Wails recipe in [`integration.md`](integration.md#separate-go-module--wails-style-shell) when sharing a catalog with a separate Go module. |
| `go_skip_dirs` | array of strings | empty | Additional directory base names skipped while scanning Go sources, added to the built-in skip list (dot-prefixed names plus `rpc`, `db`, `i18n`, `testdata`, `node_modules`, `vendor`, `dist`, `build`, `tmp`). Entries must be non-empty base names without `/` or `\`. |
| `ignore` | array of strings | empty | Project-relative paths, directory prefixes, or gitignore-like glob patterns ignored by Go source scanning (including manifest locations and the SQLite index), `ain watch`, and `ain scan`. Supports `*`, `**`, `?`, `[...]`, leading `/` anchoring, trailing `/` for directories, trailing `/**` for subtrees, and `!` negation (last match wins). Entries must not be empty. Configured generated output paths (`go_output` + every `generate[].output`) are excluded automatically, so `ignore` is only needed for additional files (for example an optional `frontend/src/i18n/**` for broader ad-hoc generated trees). Directory-level `.ai18nignore`/`ai18nIgnore` files are also honored; see [Ignore rules](#ignore-rules). |
| `scan_dirs` | array of strings | project root (`["."]`) | Directories scanned by `ain scan` for suspected hardcoded user-facing text and raw `i18n.M("literal")` calls. Omitting `scan_dirs` scans the project root, so there are no scan-coverage warnings; listing directories restricts scanning to those trees. Configured generated output paths are skipped automatically. `apple_strings` targets are excluded from doctor's `scan_dirs` coverage warnings (their `.strings` outputs are generated resources; freshness is checked by `ain check`). Relative paths resolve against the project root; entries must not be empty. |
| `scan_allowlist` | array of strings | empty | Exact warning texts to suppress from `ain scan` (for intentional brand/technical labels such as `Acme` or `UTC`); only warnings are suppressed, so `raw_i18n_literal` errors cannot be suppressed by this option (line/file ignore markers and path ignore rules can still exclude lines/files). Entries must not be empty. |
| `scan_ignore_kinds` | array of strings | empty | Warning kinds to suppress from `ain scan` (for example `[go_error_text, go_http_error]` to ignore advisory Go error-text warnings on backend trees). Allowed kinds: `jsx_text`, `jsx_attribute`, `js_string_assignment`, `js_dialog`, `js_toast_message`, `js_language_ternary`, `js_language_map`, `js_language_branch`, `go_error_text`, `go_http_error`, `go_response_message`, `go_html_template`, `python_error_text`, `python_http_error`, `python_response_message`, `swift_ui_string`, `swift_ui_property`, `swift_i18n_literal`, `swift_localized_error_text`, `swift_interpolated_string`, `swift_multiline_string`. Errors (`raw_i18n_literal`) cannot be suppressed by these options (line/file ignore markers and path ignore rules still exclude lines/files as usual); invalid/unknown kinds fail config validation. Suppressed warnings increment `ignored_kinds` (and the total `ignored`) in the scan report. The JS language kinds cover all recognized language-condition forms, including `Object.keys(labels)` array-method and truthy `labels[lang]` locale-existence checks. |
| `scan_swift_multiline` | boolean | `false` | Opt-in scanning of Swift multiline (`"""..."""`) and raw (`#"..."#`) string literals. By default they are skipped because they usually hold templates or embedded HTML. When `true`, user-facing multiline/raw strings are reported as `swift_multiline_string` warnings (suppressible via `scan_ignore_kinds` or `ai18n-ignore`). |
| `generated_file_patterns` | array of strings | empty | Extra generated-file name patterns skipped by `ain scan` and `frontend_source_dirs` usage scanning, in addition to built-in generated suffixes (`_pb.ts`, `_pb.js`, `_connect.ts`/`.js`/`.mjs`/`.cjs`, `.d.ts`, standard Go generated headers) and automatically excluded configured outputs. Each entry is a `path.Match` glob matched against the file base name and the project-root-relative slash path (for example `*.gen.ts` or `web/src/grpc/gen/*.ts`; `*` does not cross `/`). Generated trees that are not configured outputs (for example `web/src/grpc/gen/**`) are not skipped automatically; exclude them with `ignore` (shared by frontend scanning and `ain scan`) or `scan_ignore` (`ain scan` only), which support trailing `/**` trees. Entries must be non-empty valid patterns. |
| `scan_ignore` | array of strings | empty | Additional scanner-only paths and patterns ignored by `ain scan`, applied in addition to `ignore`, directory ignore files, built-in skips, and automatic configured-output exclusion: relative paths or directory prefixes, `path.Match` globs compared with the root-relative path and with the base name, or a trailing `/**` for a directory tree. Entries must not be empty. Inner text of HTML/JSX `<code>` and `<pre>` elements is skipped for markup scanning so code samples are not reported as copy. Frontend JS/TS/JSX/TSX/MJS/CJS/Vue files are scanned for language-condition ternaries (`js_language_ternary`): direct hardcoded user-facing literals in either branch of `lang`/`language`/`locale` conditions (including nested-ternary branches; non-interpolated backtick template literals are reported as before; interpolated template branches are reported under the same kind with JavaScript guidance derived from simple identifier interpolations (`${count}` -> `{count}` reserving names; complex expressions -> `value`/`value2` skipping reserved names; duplicates share a placeholder; `${...}` with `}` inside strings/objects/nested templates is scanned; escapes are unescaped, escaped-only `\${...}` text is literal copy) suggesting `ain add "<source with {placeholder} tokens>"` and `t("<tag-or-key>", { name: expr })`, while interpolation-only `${name}` templates and parenthesized single branch literals are skipped) with `===`/`!==`/`==`/`!=` and a case-insensitive locale code (for example `lang === 'en' ? 'Sports & Health Workbench' : t('nav.workbench')`, `'EN'`, `'EN-US'`, `'ZH-CN'`, script tags such as `'zh-Hans'`; bare 2-3 letter codes must be common language codes from the built-in list, region/script suffixes 2 letters/3 digits/4-letter script are accepted, and hyphenated class/copy tokens such as `Log-in`, `Wi-Fi`, `Pre-order`, `Co-op`, `bg-red` are not locale codes, so capitalized/mixed-case copy like `Log-in` is scanned, not skipped; reversed `'en' === lang ? ...`, multi-line branches, Vue `<script>`, template `{{ ... }}` interpolations, and bound attribute expressions such as `:title="lang === 'en' ? 'Copy' : t('title')"`), or with derived/alias language variables bound with simple `const`/`let`/`var` declarations (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), or with normalization/method conditions: `.toLowerCase()`/`.toUpperCase()` and no-argument getter calls on the language chain (`lang?.toLowerCase() === 'en'`, `lang.toUpperCase() === 'EN'`, `getLang() === 'en'`, `getLang()?.toLowerCase() === 'en'`, `lang.trim().toLowerCase() === 'en'`), other normalization chains on the subject or inside method arguments (`.toLocaleLowerCase()`, `.toLocaleUpperCase()`, `.trimStart()`, `.trimEnd()`, `.slice(...)`, `.substring(...)`, `.substr(...)`, `.split(...)`, `.replace(...)`, `.replaceAll(...)`, `.padStart(...)`, `.padEnd(...)`, `.normalize()`, `.concat(...)`), `String(expr)`/`Number(expr)`/`Boolean(expr)` wrappers and parenthesized fallback subjects (`(lang || 'en').toLowerCase() === 'zh'`, `(lang || 'en').toLocaleLowerCase() === 'zh'`), bracket indexing and optional chaining/calls (`?.(` accepted anywhere a method call is recognized, e.g. `navigator.languages?.[0]?.startsWith?.('zh')`, `Intl.DateTimeFormat().resolvedOptions().locale?.startsWith?.('zh')`, `lang?.toLowerCase?.() === 'zh'`), `.startsWith('en')`/`.endsWith('zh')`/`.includes('en')` on language chains (`navigator.language?.toLowerCase?.().startsWith('zh')`, `lang.includes('en')`, reversed `'zh' === lang?.toLowerCase?.()`), Map/Set `.has()` locale checks (`map.has(lang)`, `set.has(lang.toLowerCase())`, inline `new Map([...]).has(String(lang))` / `new Set([...]).has(...)`, optional `map?.has(lang)` / `map.has?.(lang)`, wrapped/normalized subjects such as `String(lang)` or `(lang || 'en').toLowerCase()`; receiver-aware: only inline or variable-bound Map/Set receivers whose literal entries are locale codes are recognized, such as `new Map([['zh', 'zh'], ['en', 'en']])`, `new Set(['zh', 'en'])`, `const map = new Map(...)` / `const set = new Set(...)`, and parenthesized/asserted equivalents, while non-locale receivers like `new Map([['a', 'A']])`/`new Set(['read', 'write'])` and non-language `.has(role)` stay silent), locale-existence checks (`(lang in labels)` / `lang in labels` with a locale-keyed object literal/binding like `{ zh: true, en: true }`, `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`, and `Object.prototype.hasOwnProperty.call(labels, lang)`; non-locale objects like `{ a: true }` stay silent), regex literal checks containing a locale code token with optional flags on language-ish subjects (`/^zh/i.test(navigator.language)`, `navigator.language.match(/^zh/i)`, `/^(zh|en)/i.test(String(navigator.language || ''))`, `(navigator.language || '').match(/^zh/i)`, plus result comparisons/combinations (`!== null`, `=== true`, `&& ...`), `.exec()`, `.search(...)`, and wrapped `(/^zh/i).test(...)`), and array literal checks (`['en', 'zh'].includes(lang)`, variable-held locale arrays such as `const arr = ['zh', 'en']` with `.includes`/`.indexOf`/`.lastIndexOf`/`.some`/`.find`/`.every`/`.findIndex` (e.g. `arr.includes(lang)`, `arr.indexOf(lang) !== -1`, `arr.find((x) => x === lang)`, `arr.findIndex((x) => x === lang) >= 0`; non-locale arrays stay silent), `['EN-US'].includes(lang?.toLowerCase())`, `['zh-CN', 'zh-Hans', 'zh'].includes((lang || '').toLowerCase())`, `.indexOf()` comparisons to integer literals (`['zh', 'en'].indexOf(lang) >= 0`, `!== -1`, `> -1`, `=== -1`, reversed `0 <= ['zh', 'en'].indexOf(lang)` / `-1 !== ...`, parenthesized `(['zh', 'en'].indexOf(lang)) >= 0`, string `lang.indexOf('zh') >= 0`, and callback `lang.toLowerCase().indexOf(x) >= 0`, `>= 0`), `.some()`/`.find()`/`.every()`/`.findIndex()` callbacks (`['zh', 'en'].some((x) => lang.startsWith(x))`, `['zh', 'en'].every((x) => x !== lang)`, reversed `['zh', 'en'].some(x => x === lang)`, `.findIndex((x) => x === lang) >= 0`/`!== -1`/`=== -1`, multi-parameter/`function`/rest/destructured/TypeScript typed callbacks, parenthesized arrays (including TS `as const`/`satisfies` assertions) and TypeScript typed callback parameters/return types, normalized/wrapped or extra args `lang.startsWith(x.toLowerCase())`/`lang.startsWith(x, 0)`, `['zh', 'en'].find(x => lang === x)`, callback/fromIndex `indexOf` variants such as `(x) => lang.startsWith(x)`, `indexOf(lang, 0)`, `lastIndexOf(lang, 1)`, `includes(lang, 0)`); `foo(lang) === 'en'` is not treated as a language condition, and interpolated locale-condition literals still do not match. Separate `js_language_map` warnings report hardcoded user-facing values in object literals keyed by locale codes (>=2 locale-code keys, optional `default`/`fallback` keys, for example `({ zh: '中文文案', en: 'English copy' })[lang]` or quoted keys `{ 'zh-CN': '...', 'en-US': '...' }`), in `Object.fromEntries` locale maps from pair arrays or `new Map(...)` (optional `Object?.fromEntries`, trailing commas, TS `as const`, >=2 locale-code keys, optional `default`/`fallback` keys, same technical/CSS/placeholder value filters including nested object-literal values, template interpolation with placeholder guidance; locale-code values such as `zh-CN`/`en-US` and non-locale key arrays stay silent), in `new Map(...)` maps used with a language lookup (chained `.get(lang)`/`.get(locale)` — including optional chaining `map?.get`/`map.get?.(...)` and wrapped/normalized subjects such as `String(lang)` or `(lang || 'en').toLowerCase()` — or a variable later accessed with `.get(language)`; maps without a lookup and non-language `.get(role)` stay silent), in computed-key maps keyed by a bare language subject (for example `const u = { [lang]: 'Computed key copy' }` or `{ [(lang || 'en').toLowerCase()]: 'Copy' }`), and in object literals inside language-condition ternary branches (for example `lang === 'zh' ? ({ name: '中文文案', email: '邮箱' }[field] || '') : t('k')`), including nested locale objects and interpolated template values with JavaScript placeholder guidance; technical keys (HTTP/style/config keys) are skipped at field-map layers, nested locale objects are scanned, and map values suppress only known HTTP methods, ISO currency codes, timezone regions, direction tokens (`ltr`/`rtl`), locale codes, CSS/class tokens, and code-like/technical strings while plain uppercase UI copy like `OK`/`CANCEL` and slash copy `Yes/No`/`N/A` still warn; guidance tells users to add values to the catalog and select via `t(...)` instead of locale-keyed/language-branch maps, and findings are suppressible via `scan_ignore_kinds`, `scan_allowlist`, or line ignore and count in `ignored_kinds`/`ignored_allowlist`/`ignored_lines`. Language-conditioned imperative/logical branches are reported separately as `js_language_branch`: logical fallbacks without a ternary (`(lang === 'zh' && 'Logical and copy') || 'English fallback'`, `lang === 'zh' && '...'`), `switch (lang) { case 'zh': return '中文 switch 文案'; case 'en': return 'English switch copy' }`, `if (lang === 'zh') { return '中文 if 文案' } else { return 'English if copy' }`, assignment/declaration branches inside `if`/`switch` blocks including unbraced single-statement assignments (e.g. `if (lang === 'zh') { label = '中文 assignment' } else { label = 'English assignment' }`, `if (lang === 'zh') declared = '中文 declared assignment'; else declared = 'English declared assignment'`), and single-line `if (...) return '...'; return '...'` returns; branch conditions also recognize derived/alias language variables through simple `const`/`let`/`var` bindings (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), locale Map/Set `.has(lang)` checks (`map.has(lang)`, `set.has(lang.toLowerCase())`, inline `new Map([...]).has(String(lang))` / `new Set([...]).has(...)`, optional `map?.has(lang)` / `map.has?.(lang)`, wrapped/normalized subjects such as `String(lang)` or `(lang || 'en').toLowerCase()`; receiver-aware: only inline or variable-bound Map/Set receivers with locale-code literal entries are recognized, so non-locale `new Map([['a', 'A']])` / `new Set(['read', 'write'])` receivers and non-language `.has(role)` stay silent), and locale-existence checks (`(lang in labels)` / `lang in labels` with a locale-keyed object literal/binding like `{ zh: true, en: true }`, `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`, `Object.prototype.hasOwnProperty.call(labels, lang)`; non-locale objects like `{ a: true }` stay silent); single-letter lowercase identifiers (including function parameters) used as language subjects are inferred for branch conditions and switch discriminants (`function byParam(l) { if (l === 'zh') return '中文 param copy'; return 'English param fallback' }`), language-named parameters (`locale`, `lang`) work as before, and arbitrary non-language parameters (`action`, `role`) stay skipped; in `.js` files plain assignments are not misclassified as `jsx_attribute` (JSX attributes remain in JSX/Vue/JSX-context `.js`); guidance adds values to the catalog and uses `t(...)`, template interpolation uses `t("<tag-or-key>", { name: expr })` + `ain add` like ternary, and findings honor `scan_ignore_kinds`, `scan_allowlist`, ignored lines, and ignored counters. Branch literals nested inside call arguments/arrays/objects/parentheses (for example `t('key')` arguments), comments, strings/regex/HTML comments, locale-code tokens, dotted key tokens, and non-language ternaries are skipped; `${...}` interpolations inside template literals are recursively scanned; CSS declarations using known or hyphenated properties (`font-weight: 600`, `color: red`; arbitrary lowercase colon copy such as `status: Active` is still scanned), CSS-like class tokens (tokens whose first segment is a CSS utility prefix, whose last segment is a CSS utility suffix or digits, BEM `__`/`--` names, or snake_case/mixed underscore-hyphen tokens such as `btn-primary`, `bg-red`, `text-red-500`, `foo_bar`, `foo_bar-baz`, `btn__icon`, `btn--primary`; arbitrary custom class tokens such as `page-title`, `dir-rtl`, and `step-by-step` are reported), and interpolated class templates (`btn-${size}`/`btn-${variant}-${size}`) are skipped as styling rather than copy (intentional custom classes and other style strings can still be suppressed with `scan_allowlist`, `ai18n-ignore`, or `scan_ignore_kinds: [js_language_ternary]`); a language-condition ternary nested inside a call is still scanned. Built-in skipped directories (dot dirs, `node_modules`, `vendor`, `dist`, `build`, `bin`, `tmp`, `testdata`, `tests`, `Tests`, `test`, `__tests__`, `fixtures`, `coverage`, `i18n`, `locales`, ...) and test/generated files (including Go files with the standard `// Code generated ... DO NOT EDIT.` header before the package clause, `Package.swift`, and configured ai18n outputs) are always skipped. Swift sources are scanned for UI string arguments/properties (`swift_ui_string` / `swift_ui_property`, including `localizedReason` labels, `LAContext` `localizedCancelTitle`/`localizedFallbackTitle` assignments, and ternary property assignments such as `label.stringValue = en ? "a" : "b"` including multi-line branches), literal user-facing text passed to `I18n.t`/`I18n.translate` (`swift_i18n_literal`, while semantic keys/generated tags are ignored), NSError `userInfo` localized keys (`NSLocalizedDescriptionKey`/`NSLocalizedFailureReasonErrorKey`/`NSLocalizedRecoverySuggestionErrorKey`/`NSLocalizedFailureReason`/`NSLocalizedRecoveryOptions`; `swift_localized_error_text`), `LocalizedError` `errorDescription`/`failureReason`/`recoverySuggestion` strings, error-named String/String?-returning helpers (`describe*`, `*errorMessage*`, `*failureMessage*`, `*cleanMessage*`; `swift_localized_error_text` heuristic), same-file String/String?-returning helper return literals with user-facing text (non-error helpers emit `swift_ui_string`; generic helper return scanning skips technical helper names with suffixes `code`/`key`/`id`/`identifier`/`token`/`status`/`state`/`path`/`url`/`uri`/`ext`/`extension`/`mime`/`format`/`date`/`time`/`timestamp`/`slug`/`hash`/`signature`/`header`/`query`/`scheme`/`host`/`port`/`version` and names containing `language`/`locale`/`authorization`, plus short lowercase technical tokens such as `en`, `zh`, `authorized`; code-like and date/time format tokens excluded), top-level string-literal arguments passed to same-file String-returning helpers with >=1 String parameter (for example `wizardText("中文", "English")`; `swift_ui_string`; skipped helper names `log`, `debug`, `print`, `trace`, `NSLog`, `dump`, `debugPrint`, `assert`, `precondition`, `fatalError`, `write`, `append`, `query`, `exec`; dictionary keys and nested call arguments such as `["brand": x]` inside `I18n.t(...)` are not flagged), and string literals passed as associated values to `LocalizedError` enum/struct/class cases (`swift_localized_error_text`; suppress internal non-UI helpers with `scan_ignore_kinds` or `ai18n-ignore`). Dictionary keys inside `I18n.t` parameter dictionaries or `LocalizedError` dictionaries are not flagged. Matched literals containing interpolation (`\(...)`) are reported as `swift_interpolated_string` instead of the domain kind, except `LocalizedError`-context strings which keep `swift_localized_error_text` with the no-`ain add` interpolation guidance. Comments are masked before matching; multiline Swift strings (`"""..."""`) and raw string literals (`#"..."#`) are skipped unless `scan_swift_multiline: true` is set (then reported as `swift_multiline_string`). |
| `locale_format` | string | `json` | Locale source format for newly created locale files: `json` (legacy, default for compatibility) or `i18n` (human-editable `.i18n`). Existing `.i18n` files are auto-detected regardless. |
| `locale_layout` | string | `bundle` | `.i18n` layout: `bundle` (default aggregate `locales/all.i18n`) or `split` (per-locale `locales/<locale>.i18n`). |
| `locale_order` | array of locale tags | empty | Stable output order of non-primary locales in bundle `.i18n`; the primary locale is always first, unlisted locales follow in sorted order. |
| `metadata_comments` | string | `compact` | Generated `# ai18n ...` metadata comments in `.i18n` files: `off` (none), `compact` (default: one single-line `# ai18n key="..." strings_key="..." usage="..." context="..." namespace="..." scope="..." description="..."` comment for every entry with any metadata field, including backend and unique-source entries), `duplicates` (legacy alias for `compact`; it no longer filters to duplicate-source entries), or `all` (multi-line `key`/`strings_key`/`usage`/`context`/`namespace`/`scope`/`description` fields for every entry with metadata). Generated comments are refreshed from the manifest and filtered from user comment preservation. |
| `placeholder_order` | string | `strict` | Named `{placeholder}` validation: `strict` requires identical order; `any` requires the same count and multiset of placeholder names (allows natural-language reordering such as `{month}/{day}/{year}` → `{year}-{month}-{day}`). Counts always must match. |
| `unused_threshold` | integer | omitted (disabled) | Optional non-negative fail threshold: `ain check` reports a violation when the unused message count exceeds this value. `0` fails if any message is unused. Omit to keep unused counts informational only. `ain check --max-unused N` overrides it for one run. |
| `key_max_length` | integer | `64` (allowed `8..64` when set; `0`/omitted selects the default) | Maximum length in runes for auto-derived semantic key slugs (from source text when `--key` is omitted). Explicit `--key` values are never truncated. Generated identifier slugs are separately capped at 8 words / 64 runes. Non-zero values outside `8..64` fail config validation. Prefer explicit semantic keys (`--key`) or choose a `key_max_length` that keeps auto-derived keys readable to avoid very long keys and variable names. |
| `frontend_source_dirs` | array of strings | empty (disabled) | TS/TSX/JS/JSX/MJS/CJS/Vue/Swift source directories scanned by `ain check` for generated frontend identifiers (`EN_<UNID>_<slug>`), semantic `messageKeys["key"]`/`t("key")`/`te("key")`/`i18n.t("key")` lookups, and exact known semantic keys appearing as ordinary string literals (dynamic metadata such as `{ key: "admin.backup.kicker" }`, ternary branches such as `cond ? 'a.b' : 'c.d'`, and Vue bound-attribute expressions). Built-in frontend skips are only test/build/vendor/output names (`tests`, `test`, `Tests`, `__tests__`, `e2e`, `dist`, `build`, `node_modules`, `vendor`, `coverage`, `testdata`, `__pycache__`) plus dot directories; application folders such as `web/src/rpc` and `web/src/db` are scanned. Add directory base names with `frontend_skip_dirs`. Generated `_pb.ts`/`_pb.js` protocol files and `*_connect.ts`/`.js`/`.mjs`/`.cjs` gRPC files are skipped (`_grpc_web_pb` already ends `_pb`); exclude other generated trees (for example `web/src/grpc/gen/**`) with `ignore` (shared by frontend scanning and `ain scan`) or `scan_ignore` (`ain scan` only), which support trailing `/**`; `generated_file_patterns` accepts base-name/root-relative `path.Match` globs (`*` does not cross `/`). References are validated against the union of messages included by relevant configured targets: web targets (`javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `angular`, `key_map`, `locale_json`, `locale_json_keyed`, `namespace_manifest`; `vue_runtime` is runtime-only and does not count as a message-bearing target) for TS/JS/Vue sources and `swift` targets for Swift sources, after their `message_scope`/`message_namespace`/`message_keys`/`message_keys_file`/`exclude_shared` filters. A static reference to a frontend-visible message (`frontend`, `shared`, unset scope; explicitly `backend`-scoped messages remain unavailable) not included by any relevant target is a fail-closed violation naming the key/identifier, tag, scope, category (`web`/`swift`), and target labels/filters (for example `vue web/src/i18n/messages.gen.ts [message_scope=frontend, exclude_shared=true]`). Excluded dynamic-key string literals do not violate and do not mark the message used; allowed dynamic literals still count as used. When no relevant targets are configured for a category, the previous visible-scope behavior applies. Unknown generated identifiers, unknown `messageKeys["key"]` keys, and unknown namespaced `t("dotted.key")`/`te("dotted.key")`/`i18n.t("dotted.key")` calls fail with `file:line` (simple unqualified call keys are not flagged), matched/dynamic keys count as used for `unused_entries` (`frontend_usages`, `frontend_dynamic_usages`, `frontend_used`, `used` in the report), and `ai18n-ignore` markers/ignore rules apply. Only TS/TSX/JS/JSX/MJS/CJS/Vue/Swift files are scanned here; Go usage discovery requires `go_source_dirs` (a Go target output directory outside `go_source_dirs` triggers a doctor warning). Unknown `EN_...` identifiers shaped like a stale generated variable include a `(did you mean EN_<new-tag>_<slug>? the catalog seed changed; generated variable names use the new tag)` candidate hint when a message with the same locale-code prefix and slug exists (for example after a tag/seed change); multiple candidates are listed sorted as `(did you mean one of A, B, C, ...? the catalog seed changed; generated variable names use the new tag)` up to three shown, then `...`. Configured generated output paths (`go_output` + every `generate[].output`) are skipped automatically even under these directories. Comments and ordinary strings are masked for identifier matching, test files/directories (including Swift `Tests/` and `Package.swift`) are skipped. Swift sources use the same generated `Messages.<PRIMARY>_...` constants (the prefix derives from the catalog source locale, for example `CN_...` for `zh-CN` and `EN_...` for `en-US`, or `manifest.locale_codes` overrides) and match `I18n.t("key")` through the dotted method call pattern. Usage/`unused` counts are global across all configured `frontend_source_dirs` (and Go `go_source_dirs`): `shared` messages referenced from native Swift/Go code count toward `frontend_used`/`used` even when a web target excludes shared scope with `exclude_shared: true`; per-target usage breakdown is not computed (`check --json` reports `usage_by_language`/`used_by_language` per language). Entries must not be empty; missing directories are violations. |
| `frontend_skip_dirs` | array of strings | empty | Additional directory base names skipped while scanning `frontend_source_dirs`, added to the built-in frontend skip list (test/build/vendor/output names and dot directories). Typical examples: `legacy_generated`, `third_party`. Entries must be non-empty base names without `/` or `\`. Skipping application source hides its references from usage checks: `ain doctor` emits a non-fatal warning when a configured entry matches a subdirectory under a `frontend_source_dirs` entry that contains frontend source files (for example `frontend_source_dirs entry "web/src" skips subdirectory web/src/skipme via frontend_skip_dirs (skipme) containing N frontend source file(s); references there are not scanned`). |
| `generated_version` | string | empty (CLI/build version) | Optional pin for the version token in generated provenance headers (`// ai18n schema=1 seed=<seed> version=<value>`). Useful for local/private builds so rebuilding with a development version string does not dirty generated files; must be a single non-empty token without whitespace/control characters. `ain check` ignores the provenance version token when checking generated freshness (body changes still fail); `check --json` reports the effective value as `generator_version`, while `doctor --json`/`status --json` report `generator_version`, `generator_version_source` (`config:generated_version`/`cli`/`default`), `cli_version` (the running CLI binary version), and `generated_version_pinned`; `doctor` adds a hint when the pinned version differs from the running CLI binary version. Comparison uses the base semver before `-`/`+` and a leading `v`, so a pin matching the CLI's release line (for example `1.2.0` with CLI `v1.2.0-0.20261231052257-e8ed7c53f4d3` or `+dirty`) does not warn; genuinely different versions still do. |
| `watch_interval` | string | `30s` | Default polling interval for `ain watch` as a Go duration string (for example `2s`, `500ms`). Allowed range `100ms..24h`; `--interval` on the command line overrides it. Each tick compares metadata (path, size, nanosecond mtime) of scanned Go source files and runs an incremental update when it changes. Polling is used on every platform — no OS file-event API such as fsnotify/inotify is required — so it remains usable across Windows, Docker Desktop, and WSL2 `/mnt/c` (9P) boundaries where native events can be lost; see [Watch platform behavior](#watch-platform-behavior). Invalid or out-of-range values fail config validation and `ain init --watch-interval`. |
| `generate` | array | empty | Generated interfaces. `language` and `output` are required; optional per-target options are `package`, `namespace`, `class`, `locale`, `template`, `runtime_import`, `message_namespace`, `message_scope`, `message_keys`, `message_keys_file`, `exclude_shared`, `allow_empty`, and (for `apple_strings` only) `locale_dirs`. `apple_strings` supports directory outputs (`<out>/<locale-dir>.lproj/<Class>.strings`, using Apple locale directory aliases by default) or patterns containing `{locale}`/`{locale_dir}`, plus `locale_dirs` overrides and the same message filters. Refreshed by `ain add`/`ain set`/`ain update`/`ain generate`; verified by `ain check` (including every `.strings` file for `apple_strings`). Messages selected by any configured `apple_strings` target (after filters) automatically count as used and are excluded from `unused`/pruning. Runtime codegen targets (`go`, `go_runtime` (alias `go-runtime`), `python`, `javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `vue_runtime` (alias `vue-runtime`), `angular`, `rust`, `php`, `java`, `csharp`/`cs`/`c#`, `ruby`/`rb`, `kotlin`/`kt`, `swift`) that include `usage: resource` messages trigger a non-fatal `ain doctor` warning (see below). |

### `generate` entries

| Field | Required | Meaning |
| --- | --- | --- |
| `language` | Yes | One of `go`, `go_runtime`, `namespace_manifest`, `key_map`, `locale_json`, `locale_json_keyed`, `markdown`/`template`, `python`, `javascript` (alias `js`), `typescript` (alias `ts`), `react`, `vue`, `vue_runtime` (alias `vue-runtime`), `angular`, `rust`, `php`, `java`, `csharp` (aliases `cs`, `c#`), `ruby` (alias `rb`), `kotlin` (alias `kt`), `swift`, or `apple_strings`. |
| `output` | Yes | Output file path relative to the project root. For `apple_strings`, either a directory (`<output>/<locale-dir>.lproj/<Class>.strings`, using Apple locale directory aliases such as `en-US` → `en` and `zh-CN` → `zh-Hans`) or a pattern containing `{locale}` (raw locale tag, for example `macapp/Resources/{locale}.lproj/Localizable.strings`) or `{locale_dir}` (mapped directory alias). |
| `package` | No | Go package name (default `i18n`), Java package declaration, or Kotlin package declaration. |
| `namespace` | No | PHP namespace or C# namespace. |
| `class` | No | PHP, Java, C#, or Kotlin class/object name, or Swift constants enum name (default `Messages`; `I18n` is reserved in Swift). For `apple_strings`, the `.strings` table name (default `Localizable`; use `InfoPlist` for `InfoPlist.strings`). |
| `locale` | No | Target locale for language-specific targets: `locale_json`, `locale_json_keyed`, and `markdown`/`template` (default: primary locale); for `apple_strings`, restricts output to one locale (default: all locales). |
| `template` | No | Template path for `markdown`/`template` targets, relative to the project root. |
| `runtime_import` | No | `vue` target only: module specifier of a shared `vue_runtime` output (for example `./runtime.js`) to `export * from` instead of inlining the runtime in every namespace chunk; TS/Vite bundler resolution accepts extensionless `./runtime` too, while raw Node ESM requires an explicit `.js`/`.ts` extension. Existing extensionless configurations remain supported with no migration required; prefer an explicit `./runtime.js` for new targets or raw Node ESM consumers. Use `Symbol.for` injection keys (shared across modules) and pass a shared `key_map` resolver when resolving semantic keys across tag-keyed chunks. |
| `message_namespace` | No | Comma-separated namespace filter/globs (for example `admin,common` or `views-*`; `*` selects all) applied before rendering. Messages with no namespace belong to `default`. Use one target per namespace to emit lazy per-view chunks or per-namespace locale slices (for example a dedicated `macapp_resources` namespace for resource-only InfoPlist entries so runtime targets can exclude them). Changing message namespaces can empty a target filter; see the two-step metadata migration below. |
| `message_scope` | No | Scope filter: `frontend`, `backend`, or `shared`. `frontend` keeps `frontend` + `shared` messages; `backend` keeps `backend` + `shared` messages; `shared` keeps only `shared`. Messages with unset scope are excluded whenever this filter is set. Combine with `message_namespace` for per-namespace/per-scope chunks, or with `exclude_shared: true` for a strict frontend-only/backend-only target. Changing message scopes can empty a target filter; see the two-step metadata migration below. |
| `message_keys` | No | Semantic-key/tag exact values or `path.Match` globs (for example `entry.*,core.login` or `*` for all), matched against each message's semantic key or stable tag (matching either selects the message). Accepts either a comma-separated string or a non-empty YAML/JSON list of strings (an explicit empty list `[]` is rejected with `message_keys must not be an empty list`; omit the field or use an empty string for no filter); list items are combined with the same semantics. Combines with `message_namespace` and `message_scope` using AND. Use with `locale_json_keyed` (or any other target) to emit a key subset of a shared namespace without moving keys between namespaces in the manifest. Mutually exclusive with `message_keys_file`. |
| `message_keys_file` | No | Path relative to the project root to a UTF-8 key allowlist file for long exact allowlists (an alternative to inline `message_keys`). One or more comma-separated patterns per line; lines are trimmed, and blank lines and lines starting with `#` are ignored. A file with no patterns fails (`message_keys_file <path> contains no patterns`); read errors are reported with `message_keys_file <path>: ...`. Same exact key/tag + `path.Match` glob semantics and AND combination as `message_keys`. Editing the file makes generated outputs stale until `ain update`/`ain generate` refreshes them. Mutually exclusive with `message_keys`. |
| `exclude_shared` | No | Boolean (default `false`). Excludes `shared`-scoped messages in addition to any scope/namespace/key filter. Use with `message_scope: frontend` to generate strictly frontend-only web bundles without native/shared copy (for example a Vue target or `locale_json`/`locale_json_keyed` slices), or with `message_scope: backend` to get strict backend-only output. |
| `allow_empty` | No | Boolean (default `false`). By default a target whose filters select zero messages fails generation and `ain check` (catching mismatched `message_scope`/`message_namespace` filters or empty shared scopes) with `target <lang> (<output>) filter selected 0 messages; check message_scope/message_namespace/message_keys/exclude_shared or set allow_empty: true (--allow-empty); if a message namespace/scope/key change emptied this target, update the target's message_namespace/message_scope/message_keys accordingly (empty-target guard triggered by this batch) — migrate in two steps with ain add --batch-file ... --no-generate, update the target config, then run ain update`. Set `allow_empty: true` only as a temporary escape hatch or when an intentionally empty output is desired; use the two-step migration below for metadata changes. |
| `locale_dirs` | No | `apple_strings` only. Map of catalog locale tag to output locale directory name (for example `{"en-US":"en-GB","zh-CN":"zh-Hans-CN"}`) overriding built-in aliases for directory output and `{locale_dir}` pattern output. Keys must be valid locale tags (normalized case/underscore-insensitively; duplicate normalized keys are rejected); values must be safe directory names without path separators (letters, digits, `_`, `.`, `-`; not `.` or `..`). If two locales resolve to the same output path, rendering fails; set `locale_dirs` to distinguish them. `generate[<n>]: locale_dirs is only supported for apple_strings targets` fails config validation on other targets. |

`apple_strings` output is either a directory (`<output>/<locale-dir>.lproj/<Class>.strings`)
or a pattern containing `{locale}`/`{locale_dir}`. Built-in directory aliases map
Apple-style locales (for example `en-US` → `en`, `zh-CN`/`zh-SG` → `zh-Hans`,
`zh-TW`/`zh-HK` → `zh-Hant`, `ja-JP` → `ja`, `ko-KR` → `ko`, `es-ES` → `es`,
`fr-FR` → `fr`, `sr-Latn-RS` → `sr-Latn`); other locales fall back to the
language subtag (or language-script when a script subtag is present).
`locale_dirs` overrides aliases per target. `class` selects
the `.strings` table (default `Localizable`, use `InfoPlist` for
`InfoPlist.strings`) and `locale` may restrict generation to one locale. Keys
use per-message manifest `strings_key` when set, then semantic `key`, then
`tag`. See [`codegen.md`](codegen.md#apple-strings-apple_strings)
and the Apple recipe in [`integration.md`](integration.md#apple-strings--infopliststrings).
For shared catalogs with a separate Go module/Wails shell, pair `go_output`
with a `go_runtime` target in the same package (`message_namespace` /
`go_output_namespace`, `message_scope`, `exclude_shared` for web bundles,
`go_source_dirs` / `frontend_source_dirs`); see the
[Wails recipe](integration.md#separate-go-module--wails-style-shell).

See [`codegen.md`](codegen.md) for each target's generated file shape and
runtime helpers. `message_namespace`, `message_scope`, `message_keys`,
`message_keys_file`, `exclude_shared`, and `allow_empty` apply to every target,
including `vue`/React/Angular constants, `key_map`, `locale_json`,
`locale_json_keyed`, `namespace_manifest`, `go_runtime`, `apple_strings`,
and `markdown`; the
filters combine with AND and map to `ain generate --message-namespace` /
`--message-scope` / `--message-keys` / `--message-keys-file` /
`--exclude-shared` / `--allow-empty` for one-off runs (`--message-keys` and
`--message-keys-file` are mutually exclusive). A filtered target selecting zero
messages fails unless `allow_empty: true`.

**Two-step metadata migration:** when a batch changes message
`namespace`/`scope`/`key` metadata so an existing target's
`message_namespace`/`message_scope`/`message_keys` filter would select zero
messages, the empty-target guard rejects the batch atomically (the error
appends migration guidance). `allow_empty: true` is only a temporary escape
hatch. Migrate in two steps:

1. Update metadata without rendering codegen targets:
   `ain add --batch-file moves.json --no-generate`. Batch items select existing
   messages by `tag`/`unid`, or by `key` together with the matching
   `source`/`context`, for example
   `[{"tag":"DrFj","namespace":"macapp_resources","usage":"resource"}]`.
   `--no-generate` skips configured codegen targets while still updating the
   manifest, locales, and Go output.
2. Update each affected target's `message_namespace`/`message_scope`/
   `message_keys` to match the new metadata, then run `ain update` (or
   `ain generate`) to regenerate the targets. If `go_output` is also affected,
   disable it with `go_output: none` before step 1 or update its
   `go_output_scope`/`go_output_namespace` first, because `--no-generate` still
   refreshes Go output and `go_output` has no `allow_empty` bypass.

A one-step batch with codegen enabled fails because the old target filter
matches zero messages after the metadata change and the guard rejects the whole
batch. See the Apple `.strings` recipe in
[`integration.md`](integration.md#apple-strings--infopliststrings).

Example lazy per-namespace Vue chunks plus a shared full key map:

```yaml
generate:
  - language: key_map
    output: frontend/src/i18n/keyMap.ts
  - language: vue
    output: frontend/src/i18n/admin.ts
    message_namespace: admin
    message_scope: frontend
  - language: vue
    output: frontend/src/i18n/common.ts
    message_namespace: common
    message_scope: frontend
  - language: locale_json_keyed
    output: server/locales/admin.zh-CN.json
    locale: zh-CN
    message_namespace: admin
  - language: locale_json_keyed
    output: frontend/src/i18n/generated/locales/en-US/entry.json
    locale: en-US
    message_namespace: core
    message_scope: frontend
    message_keys: "entry.*,core.login"
  - language: namespace_manifest
    output: server/namespaces.json
```

The `entry.json` target emits an entry subset of the `core` namespace selected
by `message_keys` without moving keys into a separate namespace. For long exact
allowlists, write `message_keys` as a YAML/JSON list or move the list into a
dedicated file such as `i18n/entry-keys.txt` and reference it with
`message_keys_file: i18n/entry-keys.txt` (one key per line; `#` comments
allowed); both forms avoid one giant comma-separated config line.

Each generated namespace module keeps its own `messageKeys` for its messages;
pass `{ resolveKey: resolveMessageKey }` from `keyMap.ts` to
`createReactiveI18n`/`createI18n` when one runtime instance handles multiple
namespaces dynamically.

## Path resolution rules

- Config paths and the CLI paths handled by the catalog manager (`--config`,
  `init --manifest`/`--locales`/`--go-output`/`--locations-db`, and
  `generate --out`) resolve against the project root (`--root`). `locations_db`,
  `go_source_dirs`, `frontend_source_dirs`, `scan_dirs`, `ignore`, and
  `scan_ignore` patterns follow
  the same root-relative rule. Directory-level `.ai18nignore`/`ai18nIgnore`
  patterns are relative to the directory containing the ignore file.
- Paths passed directly to file reads/writes (`add --file`, `export [path]`,
  `import <path>`) resolve against the current working directory.
- Absolute paths are used as-is.
- `go_source_dirs` only affects validation and manifest/SQLite location
  scanning; it does not change what is generated. Configured generated output
  paths (`go_output` and all `generate[].output` values) are excluded from Go
  source discovery, frontend usage scanning, `ain scan`, and the SQLite
  location index/`update`/`watch` automatically, even when they live under a
  scanned source directory; freshness checks still verify those files.
- `scan_dirs` and `scan_ignore` only affect `ain scan`; they do not change
  catalog validation or generation. `ignore` applies to Go source discovery,
  the SQLite location index, `ain watch`, and `ain scan`.
- `ain update` incrementally refreshes the `locations_db` SQLite
  variable-location index after refreshing manifest locations and generated
  files. For each scanned Go file, a matching `size` and nanosecond `mtime_ns`
  in `indexed_files` reuses stored rows without reading content; otherwise the
  file is read and hashed (SHA-256): an unchanged hash keeps rows and updates
  metadata, while changed/new content is re-parsed and replaces that file's
  rows; deleted files are removed. `ain check` remains a full independent
  scan. `ain add` refreshes generated files but does not touch the index, so
  run `ain update` before querying `ain locations`. `ain watch` polls the
  metadata (path, size, nanosecond mtime) of scanned Go source files and runs
  the same update when it changes; an edit that preserves both size and
  nanosecond mtime is not observed by metadata polling until the metadata
  changes (or until metadata changes for another reason). See
  [Watch platform behavior](#watch-platform-behavior).
- `--go-output none` disables the default Go file. Use it for non-Go projects,
  or when you configure a generic `go` target under `generate`.

## Watch platform behavior

`ain watch` deliberately uses **metadata polling instead of OS file-event
notifications** (the same trade-off as air's `poll = true` /
`poll_interval` fallback; see https://github.com/air-verse/air). Native event APIs such as inotify and
`ReadDirectoryChangesW` do not propagate reliably across Docker Desktop,
WSL2, and `/mnt/c` (9P) boundaries, so edits made on the Windows side can be
missed even while a watcher claims to be running. Metadata polling is
independent of that event plumbing:

- **macOS and Linux:** verified working (local macOS test suite and Linux
  tests/CI). Prefer the default `30s` interval for low overhead, or set
  `watch_interval` / `--interval` (for example `500ms` or `2s`) for faster
  refreshes; minimum `100ms`.
- **Windows (unverified):** Windows binaries are built and published, but
  Windows is **not yet tested** by the maintainers. The same polling path is
  expected to work natively because it relies only on file metadata
  (`size` and nanosecond `mtime`) and directory traversal. If you run `ain
  watch` on Windows or under Docker Desktop/WSL2, treat it as unverified and
  report issues; `ain update` / `ain check` are the reliable fallbacks.
- **WSL2 tips:** keep the project inside WSL2's native ext4 filesystem
  (for example `~/project`) when possible. If the project must live under
  `/mnt/c/...` or be edited from Windows, polling still works for normal
  saves, but an edit that keeps both size and nanosecond mtime unchanged can
  be missed until the metadata changes (the general polling limitation).
- **Building for Windows from source:** `CGO_ENABLED=0 GOOS=windows
  GOARCH=amd64 go build -trimpath -o ain.exe ./cmd/ain` emits the same
  pure-Go polling watcher; this build path is cross-compiled but not
  runtime-tested on Windows.

## Ignore rules

`ignore` in the project config and directory-level ignore files keep
generated, vendored, or unrelated files out of Go source discovery (manifest
`locations` and the SQLite location index), `ain watch`, and `ain scan`.
Configured generated output paths (`go_output` plus every `generate[].output`)
are excluded automatically before these rules, so they do not self-scan even
when placed under a scanned source directory; use `ignore` only for additional
files or broader trees (for example an optional `frontend/src/i18n/**` when
ad-hoc generated files are not listed as targets).

- **Project config `ignore`:** array of patterns relative to the project root.
- **Directory ignore files:** any directory may contain `.ai18nignore` or
  `ai18nIgnore` (both names are read; if both exist, `ai18nIgnore` lines follow
  `.ai18nignore` lines). One pattern per line; blank lines and lines whose
  trimmed text starts with `#` are comments. Patterns are relative to the
  directory containing the file. Layering is gitignore-like: project `ignore`
  patterns apply first, then ignore files from the project root down to the
  file's directory, with later matches overriding earlier ones.
- **Pattern syntax:** `*` matches any run of non-`/` characters within a path
  segment; `**` matches across directories (including `/`); `**/` matches zero
  or more leading directories; `?` matches one non-`/` character; `[...]`
  matches a character class (`[!...]` negates); a leading `/` anchors the
  pattern to the config/ignore-file root; a trailing `/` matches directories
  and everything beneath them; a trailing `/**` matches the directory
  subtree's contents. Patterns without `/` (and without a leading anchor)
  match any path segment/basename at any depth. `!pattern` re-includes a path
  matched by an earlier rule; the last matching rule wins.
- **Scope and precedence:** config `ignore` is evaluated first, then the
  ignore files from the project root down to the file's directory. Ignore
  files themselves (`.ai18nignore`, `ai18nIgnore`) are never scanned or
  indexed. `scan_ignore` is scanner-only and applies in addition to these
  rules.
- **Limitation (same as git):** a file cannot be re-included with `!` when one
  of its parent directories is ignored, because ignored directories are
  skipped during traversal. Negation rules only apply to paths that traversal
  still reaches.

Example directory ignore file `backend/generated/.ai18nignore`:

```text
# skip generated code and fixtures in this subtree
*.gen.go
fixtures/
```

With project config `ignore` entries:

```json
{
  "ignore": ["frontend/src/vendor/**", "*.pb.go", "!keep.pb.go"]
}
```

`*.pb.go` is ignored at any depth, and `!keep.pb.go` re-includes files named
`keep.pb.go` because the later negation overrides the earlier match (provided
no parent directory is ignored). A directory matched by `generated/` is
skipped along with everything beneath it.

## Config validation and failure modes

- JSON and YAML configs are strict: unknown fields are rejected, so typos fail
  loudly instead of being silently ignored. Malformed JSON/YAML is reported
  with the config path (for example `invalid config .ai18n.json: ...`).
- `schema_version` must be `1`.
- `source_locale`, if present, must be a valid locale tag.
- `go_source_dirs` and `scan_dirs` entries must not be empty.
- `ignore` entries must not be empty (`ignore[<n>]: pattern must not be empty`).
- `scan_ignore` entries must not be empty.
- `scan_dirs` defaults to the project root; omitting it scans the root (and yields no scan-coverage warnings in `ain doctor`).
- `scan_allowlist` entries must not be empty; `scan_ignore_kinds` entries must be known warning kinds (errors/`raw_i18n_literal` are rejected).
- `generated_file_patterns` entries must be non-empty valid `path.Match` patterns; `generated_version`, if present, must be a non-empty single token without whitespace or control characters.
- `locale_format` must be `json` or `i18n`; `locale_layout` must be `bundle` or `split`; `locale_order` entries must be unique valid locale tags.
- `placeholder_order`, if present, must be `strict` or `any`.
- `metadata_comments`, if present, must be `off`, `duplicates`, `compact`, or `all`.
- `go_output_scope` must be `frontend`, `backend`, or `shared`; `go_output_namespace` entries must be non-empty valid `path.Match` patterns.
- `seed`, if present, must be a valid plain handyid Basic-mode seed and match `manifest.seed` (handyid structured seed values in serialized `...HIDSEED1...` form are rejected).
- `generate[].runtime_import` is only allowed on `vue` targets.
- `unused_threshold`, if present, must be non-negative.
- `key_max_length` may be omitted/`0` (default `64`) or an integer between `8` and `64`; explicit `--key` values are never truncated.
- `scan_swift_multiline`, if present, is a boolean (default `false`).
- `frontend_source_dirs` entries must not be empty; it scans TS/TSX/JS/JSX/MJS/CJS/Vue/Swift sources only (Go usage requires `go_source_dirs`). When relevant web/swift codegen targets are configured, frontend references are validated against the union of messages included by those target filters.
- `frontend_skip_dirs` entries must be non-empty directory base names without `/` or `\`.
- `generate[].class` for `apple_strings` must be a table name using letters, digits, `_`, `.`, or `-` (default `Localizable`).
- `generate[].locale_dirs` is only allowed on `apple_strings` targets; keys must be valid locale tags with no duplicate normalized (case/underscore-insensitive) keys, and values must be safe directory names without path separators.
- Manifest message `strings_key` values must be 1–128 characters starting with an ASCII letter or digit followed by letters, digits, `_`, `.`, `:`, `/`, or `-`, and unique across the manifest (omitted/empty is valid; explicitly passing a blank `--strings-key ""` on the CLI is rejected); `usage` must be empty or `resource` (invalid values fail with `invalid message usage ... (expected resource or empty)`); `removed_slots` must be sorted ascending, unique positive integers covering `1..messages+removed_slots` together with message slots without overlap (unsorted lists are rejected with `manifest removed_slots must be sorted ascending`).
- `ain doctor` reports non-fatal `warnings` (codegen target output directories outside `scan_dirs`, frontend-language target directories not covered by `frontend_source_dirs`, Go/`go_runtime` target directories not covered by `go_source_dirs`, configured `frontend_skip_dirs` entries hiding subdirectories with frontend source files, runtime codegen targets that include `usage=resource` messages, unused-message counts with pruning guidance, and `removed_slots` tombstones when the pinned `generated_version` is older than `1.2.0`); warnings do not affect `ok` or the exit code. Runtime targets covered by the `usage=resource` warning are `go`, `go_runtime` (alias `go-runtime`), `python`, `javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `vue_runtime` (alias `vue-runtime`), `angular`, `rust`, `php`, `java`, `csharp`/`cs`/`c#`, `ruby`/`rb`, `kotlin`/`kt`, `swift`, and built-in `go_output` when enabled; resource/data targets (`apple_strings`, `markdown`, `template`, `locale_json`, `locale_json_keyed`, `namespace_manifest`, `key_map`) do not trigger it. `apple_strings` targets are excluded from `scan_dirs` and `frontend_source_dirs` coverage warnings because their generated `.strings` outputs are resources, not scan roots with code references (freshness is checked by `ain check`); do not add `macapp/Resources` to those lists just to silence doctor. Frontend-language coverage warnings cover `swift`, `ts`/`typescript`, `js`/`javascript`, `react`, `vue`, `vue_runtime`, and `angular` only.
- `generate[].message_scope`, if present, must be `frontend`, `backend`, or `shared`.
- `generate[].message_namespace` entries must be non-empty and valid `path.Match` patterns.
- Inline `generate[].message_keys` entries (from the comma-separated string or YAML/JSON list) are validated at config load: non-empty and valid `path.Match` patterns (each entry matches a message's semantic key or stable tag). A non-empty YAML/JSON list is required when using the list form (`message_keys must not be an empty list`; omit the field or use an empty string for no filter).
- `generate[].message_keys_file` contents are read and validated with the same pattern rules when generating/checking (not at config load); an empty or comment-only file is rejected (`message_keys_file <path> contains no patterns`), and file paths are resolved against the project root.
- `generate[].message_keys` and `generate[].message_keys_file` cannot be used together (`generate[<n>]: message_keys and message_keys_file cannot be used together`).
- `watch_interval`, if present, must be a valid Go duration within
  `100ms..24h`.
- `go_skip_dirs` entries must be non-empty base names without `/` or `\`.
- `generate[].locale`, if present, must be a valid locale tag.
- `generate[].template` is required for `markdown` and `template` targets.
- Every `generate` entry must have a non-empty `language` and `output`.
- Precedence: `--config` > auto-discovered YAML/JSON config (candidate order
  above) > built-in defaults (`<root>/.ai18n.json` is the conventional init
  filename).
- A hand-edited `generate` target or `go_output` that is missing or stale
  makes `ain check` fail. Run `ain update` or `ain generate` and commit
  the result.

## Examples

### Non-Go frontend-only project

```bash
ain init --source-locale en-US \
  --manifest i18n/manifest.json --locales i18n/locales --go-output none
```

### YAML config

```bash
ain init --source-locale en-US --config ai18n.yaml
# writes ai18n.yaml; later commands auto-discover it without --config
ain add "Hello" --translation zh-CN="你好"
ain check
```

### Any primary locale

A Japanese-first project:

```bash
ain init --source-locale ja-JP
ain add "こんにちは世界" \
  --translation en-US="Hello world" \
  --translation fr-FR="Bonjour le monde" \
  --translation zh-CN="你好世界"
```

A Chinese-first project:

```bash
ain init --source-locale zh-CN
ain add "保存成功" --translation en-US="Saved successfully" --translation ko-KR="저장되었습니다"
```

### Generic Go output alongside `MessageKey` mode

If you use a generic `go` target, set `go_output` to `"none"` so the default
`MessageKey` generator and the generic Go target do not write the same file:

```json
{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "none",
  "generate": [
    { "language": "go", "package": "i18n", "output": "backend/i18n/messages_gen.go" },
    { "language": "python", "output": "app/i18n/messages.py" },
    { "language": "react", "output": "frontend/src/i18n/messages.ts" },
    { "language": "vue", "output": "console/src/i18n/messages.ts" }
  ]
}
```

### Wails / separate Go module shell

A Wails desktop shell in its own Go module can share one catalog with the main server/web project. Emit both constants (`go_output`) and runtime helpers (`go_runtime`) into the same package, scope both to the shell's messages, and include the Vue/Wails shell sources in `frontend_source_dirs`:

```yaml
go_output: wailsapp/i18n/messages_gen.go
go_output_scope: backend
go_output_namespace: wails        # or "wails,common" when shared messages exist
go_source_dirs:
  - wailsapp
frontend_source_dirs:
  - frontend/src                 # Vue/Wails shell sources
  - wailsapp/frontend
generate:
  - language: go_runtime
    output: wailsapp/i18n/runtime_gen.go
    package: i18n
    message_scope: backend
    message_namespace: wails      # keep shared native/web copy out of the shell binary
  - language: vue
    output: wailsapp/frontend/src/i18n/messages.ts
    message_scope: frontend
    exclude_shared: true          # strict web-only bundle
  - language: vue_runtime
    output: wailsapp/frontend/src/i18n/runtime.js
```

`message_scope: backend` includes `shared` messages, so add `message_namespace` on the `go_runtime` target and `go_output_namespace` on the constants when native Swift/shared messages exist in other namespaces. `message_scope: frontend` includes `shared` too; pair it with `exclude_shared: true` for web-only bundles. After adding or moving shell sources, run `ain update` to refresh manifest reference locations and the SQLite index before `ain check`. See the full recipe in [`integration.md`](integration.md#separate-go-module--wails-style-shell).

## Message metadata and automatic keys

Each manifest message may carry optional metadata: `key` (unique semantic
identifier), `strings_key` (optional Apple `.strings` key override), `usage`
(optional resource-only marker), `context`, `description`, `namespace`, and
`scope`. Write paths ensure every message ends up with a semantic key:

- **Automatic derived keys:** `ain add` (including batch adds), `ain update`,
  and `ain convert` backfill a deterministic key for any message that has no
  `key`. The derived key is the romanized lowercase ASCII source slug (for
  example `Deletion Time` → `deletion_time`, `Delivery Confirmation Time` →
  `delivery_confirmation_time`; no scope prefix), bounded to `key_max_length`
  runes (default 64) and generated identifier slugs independently capped at 8
  words / 64 runes. Explicit `--key` values are never truncated. Because
  auto-derived keys from long sources can still be long, prefer explicit
  semantic keys (or lower `key_max_length`) when source copy is verbose. If that key is already used by a *different* message
  identity (`source` + `context`), `_<8 lowercase hex>` from
  `SHA-256(source + "\x00" + context)` is appended (and a numeric counter only
  on collision). Identical unkeyed `source` + `context` duplicates derive the
  same key and still fail validation as duplicate keys.
- Existing keys are preserved. Auto-derived keys (including the collision
  `_<hash>` form) keep the source-based generated variable slug, so generated
  variable names for Go/Python/JS/TS/React/Vue/Angular/Rust/PHP/Java/C#/Ruby/
  Kotlin remain stable across backfill; only the manifest gains `key` metadata.
- Because every message receives a key and usually a `scope`, metadata comments
  in `.i18n` files annotate all entries (including backend and unique-source
  messages), and generated key maps (`MessageKeys`/`messageKeys`) include every
  message.
- **Per-message Apple `.strings` key (`strings_key`):** optional manifest
  metadata used by `apple_strings` rendering as the `.strings` key before the
  semantic `key`, falling back to the generated `tag` (`strings_key` → `key` →
  `tag`). It must be 1–128 characters starting with an ASCII letter or digit
  followed by letters, digits, `_`, `.`, `:`, `/`, or `-`, and unique across
  the manifest (`duplicate manifest message
  strings_key ...` on collision); omit it (or leave it empty) when unused,
  while explicitly passing a blank `--strings-key ""` is rejected. Set it with `ain add --strings-key <key>`,
  batch JSON `strings_key`, or `ain edit-source (--tag|--key) --strings-key
  <key>`; `MessageInfo`/`ManifestMessage` JSON and metadata comments include
  `strings_key`, and `edit-source` reports `old_strings_key`,
  `new_strings_key`, and `strings_key_changed`. Message selection filters
  (`message_keys`) still match the semantic key or stable tag, not
  `strings_key`, so select InfoPlist entries by their semantic keys or filter
  appropriately. Typical values are `CFBundleDisplayName`,
  `NSCameraUsageDescription`, and other `Info.plist` keys.
- **Resource-only message usage (`usage: "resource"`):** optional manifest
  metadata whose only allowed values are empty (omitted) or `resource`; any
  other value fails validation with `invalid message usage ... (expected
  resource or empty)`. Messages with `usage: resource` are excluded from
  `unused` counts, `unused_tags`, and `unused_keys`, count as `used`, do not
  trigger `ain doctor` unused warnings, and are protected from
  `ain remove --prune-unused`. Use it for resource-only entries that have no
  static code references (for example markdown/template/manual `.strings`
  keys). Set it with `ain add --usage resource`, batch JSON `usage`, or `ain
  edit-source (--tag|--key) --usage resource` (an empty `--usage ""` clears
  it); `MessageInput`/`MessageInfo`/`ManifestMessage` JSON and `.i18n`
  metadata comments include `usage` (`usage="resource"` compact / `usage:
  resource` in `all` mode), and `ain edit-source` reports `old_usage`,
  `new_usage`, and `usage_changed`. `ain migrate` leaf objects and `ain merge`
  carry the field through. `ain doctor` adds a non-fatal warning when a
  configured runtime codegen target (`go`, `go_runtime` (alias `go-runtime`), `python`,
  `javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `vue_runtime` (alias `vue-runtime`),
  `angular`, `rust`, `php`, `java`, `csharp`/`cs`/`c#`, `ruby`/`rb`,
  `kotlin`/`kt`, `swift`, and built-in `go_output`) includes `usage: resource` messages:
  `generate target <lang> (<output>) includes N usage=resource message(s) (<tags>); resource-only messages usually belong in resource targets such as apple_strings — use a dedicated namespace or message_namespace/message_scope/message_keys filters to keep them out of runtime output`.
  Resource/data targets (`apple_strings`, `markdown`, `template`,
  `locale_json`, `locale_json_keyed`, `namespace_manifest`, `key_map`) do not
  trigger this warning. Use a dedicated namespace (for example
  `macapp_resources`) or target filters to keep resource messages out of
  runtime output.
- **Automatic usage for `apple_strings` targets:** messages selected by any
  configured `apple_strings` target (after `message_scope`,
  `message_namespace`, and `message_keys`/`message_keys_file` filters) also
  automatically count as used and are excluded from `unused`/`unused_tags`/
  `unused_keys` and `ain remove --prune-unused`, because generated `.strings`
  resources have no static code references. InfoPlist strings therefore do not
  need fake Swift references, and `remove --prune-unused` will not delete them.
  Explicit `usage: resource` covers other resource-only messages outside
  `apple_strings` targets.
- **Hover comments with all translations:** generated code comments for
  `go_output` and every codegen target that emits message comments now include
  the primary source and all locale translations as
  `Translations: en-US="..."; zh-CN="...".` (ordered primary locale,
  `locale_order`, then remaining locales sorted; single-line escaped values).
  Hovering a generated variable such as `i18n.EN_H3JT_deletion_time` in an IDE
  therefore shows every language directly. Generated outputs depend on locale
  translations for freshness; `ain set`, `ain import`, and `ain new-locale`
  refresh `go_output` and configured targets so `ain check` stays clean after
  translation changes.

## Seed and its consequences

The seed lives in `manifest.json` as `"seed"` and is mirrored into the config
file's `seed` field so it is preserved with the project configuration; persisted
tags are always checked against the manifest seed (`check` also fails if the two
copied values disagree). Tags are a deterministic function of `(seed, slot)`. The full algorithm is in
[`technical.md`](technical.md#seed-and-tag-algorithm).

- **Built-in default:** the tool ships with the stable constant
  `ai18n.DefaultSeed = "ai18n"`. `ain init` stores `"seed": "ai18n"` in
  `manifest.json` and writes the same `seed` into the config file. Every
  project using the default gets the same tags
  for the same slots, with no date or installation-day dependency.
- **Custom `--seed`:** `ain init --source-locale en-US --seed <custom-seed>`
  stores the explicit plain seed string you pass (surrounding whitespace is
  trimmed). Any seed containing non-whitespace and no control characters is
  accepted and used verbatim with handyid Basic mode (4–12-character tags, no checksum, readability,
  cryptographic mode, or signatures). handyid structured seed values (serialized `...HIDSEED1...` form)
  are rejected with a clear error. Catalog tags are ordinary identifiers, not
  secrets, so a familiar memorable seed string is fine.
  Use this only when you intentionally want a separate tag namespace (for example multiple projects
  sharing catalogs or a custom seed convention). `--seed` and `--random-seed`
  are mutually exclusive.
- **Random `--random-seed`:** `ain init --source-locale en-US --random-seed`
  generates a random plain seed string (32 lowercase hexadecimal characters
  from 16 random bytes) used with handyid Basic mode. The generated seed is
  written to **both** the config file (`seed: ...`) and `manifest.json`, so it
  is preserved in version control and is not lost. It is for deliberate
  separate namespaces; the seed cannot be reconstructed from the default.
- **Reproducible:** the same seed and slot always produce the same tag on every
  machine. With the built-in default seed `ai18n` (shuffled alphabet
  `5DP7fe4JRTFyn3trHajh`), slots 1–4 give `DrFj`, `JF34`, `JehP`,
  `eH3P`. Custom seeds (explicit `--seed` or `--random-seed`) map slots to
  different tags; no custom-seed tags are pinned in this documentation.
- **Custom seed warning:** on any custom seed (`--seed` or `--random-seed`),
  human-mode `ain init` prints:
  `warning: custom seed controls every generated tag; it is stored in the project config seed field and manifest.json; changing or losing it later resets all tags (manifest entries, locale keys, generated constants and code references)`.
  With `--json` the warning is not written to stderr; the JSON report carries
  `custom_seed: true` plus the full `seed` and decoded seed diagnostics.
- **Human output shortening:** human-readable `init`/`doctor`/`status` output
  shows a short prefix (first 12 code points + `...`) for any seed longer than
  40 Unicode code points (not grapheme clusters), so truncation is rune-safe
  for multi-byte UTF-8 seeds; combining marks/emoji ZWJ sequences may split
  between code points while remaining valid UTF-8 (long user-provided seeds
  alike). `init` adds a `(full seed stored in config and manifest)` hint when
  shortened. Full seeds remain in the config `seed` field, `manifest.json`,
  and `--json` reports; `doctor --json` and `status --json` always include
  both full `seed` and `seed_display` (even for short seeds such as `"ai18n"`),
  plus read-only decoded seed diagnostics: `seed_kind` (`plain`/`invalid`),
  `seed_profile` (`basic` for valid plain seeds; `invalid` for invalid or
  unsupported non-empty seeds), `seed_min_length` (4), `seed_max_length` (12),
  `seed_checksum`, `seed_readability`, and `seed_cryptographic` (always false
  in Basic mode; all empty/zero/false when no seed is available). Human
  `init`/`doctor`/`status` lines also show `profile=basic`.

> **Warning — changing or losing the seed resets every tag.**
>
> The seed drives every tag mapping. Changing the seed after messages exist —
> by editing `"seed"` in `manifest.json`, restoring an older manifest,
> re-initializing with another seed, or losing a random seed and expecting the
> default to reproduce its tags — makes every existing tag invalid or
> reassigned. Existing `manifest.json` tag entries, every locale JSON key,
> generated Go `MessageKey`/constant files, React/Vue constants, code
> references, and exported tables all stop matching, and `ain check` fails.
>
> The built-in default `"ai18n"` is stable and appropriate for most projects;
> customize it only with `ain init --seed` or `--random-seed` **before
> adding messages**, when you deliberately want a separate namespace. If a
> seed must change later, do a deliberate full migration: regenerate the
> manifest, locale files (re-keyed from verified source/tag data), all
> generated interfaces, and every code reference, then commit and validate
> together. Never hand-edit the seed, `tag_prefix`, `tag_length`, or message
> tags in `manifest.json`.

### Initial manifest

`backend/i18n/manifest.json` after `ain init --source-locale en-US`:

```json
{
  "schema_version": 1,
  "seed": "ai18n",
  "source_locale": "en-US",
  "tag_prefix": "",
  "tag_length": 4,
  "messages": []
}
```

Each message entry stores its stable `tag`, canonical primary-language
`source`, and reference `locations` (plus optional metadata such as `key`,
`strings_key`, and `usage`). Locale files live at `locales/<locale>.json` and
map each tag to its text in that locale.

The manifest header `schema_version` is `1` for a regular manifest and `2`
when `removed_slots` tombstones are present. `writeManifest` writes `2` when
`removed_slots` is non-empty and normalizes to `1` otherwise, so compacting
away all tombstones returns the manifest to `schema_version: 1`. Validation
accepts both `1` and `2`; older `schema_version: 1` manifests that still
contain `removed_slots` remain readable and upgrade to `2` on the next
manifest write, while any other schema version fails with `unsupported
manifest header`.

### Stable slots and `removed_slots`

The manifest may optionally record `removed_slots`: a sorted list of 1-based
slots tombstoned by stable-slot removal (for example `"removed_slots": [2]`).
Tombstoned slots are never reused, so existing messages keep their tags and
generated variables. Validation requires `messages` plus `removed_slots` to
cover `1..total` sequentially with no overlap or gaps; new messages allocate
the slot after `max(message slot, removed slot) + 1`. `ain remove <tag|key>
--keep-slots` and `ain remove --prune-unused` (the default) tombstone slots;
`--compact` clears tombstones and compacts remaining messages into sequential
slots. A manifest with tombstones is written with `schema_version: 2`; older
ai18n binaries (before `1.2.0`) reject `schema_version: 2` at the header with
an `unsupported manifest header` error instead of an opaque slot error. Bump
`generated_version` and upgrade ai18n before editing with older binaries, and
upgrade before pruning with stable slots. When the manifest has tombstones
and a pinned `generated_version` base semver is older than `1.2.0`, `ain
doctor` emits a non-fatal warning (`manifest uses removed_slots tombstones
(schema_version=2); ai18n binaries before 1.2.0 cannot read it; bump
generated_version and upgrade ai18n before editing with older binaries`); a
pinned `1.2.0` or later emits no such warning.

### Manifest `locale_codes`

The manifest may also carry an optional `locale_codes` object mapping a
language subtag or full locale tag to a custom identifier token used as the
`<PRIMARY>` segment of generated variable names:

```json
{
  "locale_codes": { "en": "ENG", "tlh": "KLI" }
}
```

Keys must be valid locale tags; values must be 1–16 ASCII letters/digits
starting with a letter (used uppercase; the manifest preserves the written value). Resolution checks an exact
normalized locale key first, then the language subtag, then the built-in
common-language table in `internal/localeid`. `ain check` validates every
entry and fails on invalid keys or values. See
[`technical.md`](technical.md#variable-name-derivation).

## Related documentation

- [`../README.md`](../README.md) — project overview and quick start.
- [`cli.md`](cli.md) — every command, flag, JSON report, and exit code.
- [`technical.md`](technical.md) — tag algorithm, variable naming, validation
  engine, library API, and packaging.
- [`codegen.md`](codegen.md) — generated interfaces and runtime helpers.
