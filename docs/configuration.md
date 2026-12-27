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
| `--seed <seed>` | No | Custom tag-generation seed stored in `manifest.json`. Default: the built-in stable seed `"ai18n"`. Any seed containing non-whitespace is accepted, except handyid Structured Seeds with the v1.0.8 optional producer-signature feature enabled (catalog tags are unsigned, so those are rejected). For deliberate separate tag namespaces only (for example multiple projects sharing catalogs or a custom seed convention). Mutually exclusive with `--random-seed`. **Choose it once at init; changing or losing it later resets every tag** (see [Seed and its consequences](#seed-and-its-consequences)). |
| `--random-seed` | No | Generate a cryptographically random, high-entropy **Structured Seed** (`<master_hex32>.HIDSEED1.<config_b64url>.<sha256_hex>`) via handyid's 128-bit CSPRNG Master Seed, HKDF-SHA-256 encoding seed, canonical config, and SHA-256 integrity digest instead of the default `"ai18n"`. By default it uses handyid Basic encoding options plus readability (`max_consecutive_same=1`, no adjacent identical characters) with no checksum and 4–12-character tags (faster than the Enhanced profile). The generated seed is written to both the config `seed` field and `manifest.json`, so it is preserved in version control. Mutually exclusive with `--seed`. |
| `--seed-profile <profile>` | No | With `--random-seed` only: `basic` or `custom` (default; handyid Basic encoding + readability, no checksum, 4–12 chars) or opt-in `enhanced` (handyid Enhanced profile: checksum + readability with checksum-boundary check, 4–16 chars). Fails if used without `--random-seed`; invalid values are usage errors. |
| `--manifest <path>` | No | Manifest path relative to the project root. Default `backend/i18n/manifest.json`. |
| `--locales <dir>` | No | Locales directory relative to the project root. Default `backend/i18n/locales`. |
| `--go-output <path\|none>` | No | Go `MessageKey` output path relative to the project root, or `none` (also `-`) to disable. Default `backend/i18n/messages_gen.go`. |
| `--locations-db <path>` | No | SQLite variable-location index path relative to the project root. Default `backend/i18n/locations.sqlite`. Refreshed incrementally by `ain update` and `ain watch`. |
| `--watch-interval <duration>` | No | Default polling interval for `ain watch` as a Go duration (for example `2s`, `500ms`). Allowed `100ms..24h`; default `30s`. Invalid or out-of-range values are usage errors (exit `2`). Stored as `watch_interval`. |
| `--locale-format <fmt>` | No | Locale source format for newly created locale files: `json` (legacy default) or `i18n` (human-editable `.i18n`). Existing `.i18n` files auto-detect. Stored as `locale_format`. |
| `--locale-layout <layout>` | No | `.i18n` layout: `bundle` (default `all.i18n`) or `split` (`<locale>.i18n`). Stored as `locale_layout`. |
| `--locale-order <a,b,...>` | No | Comma-separated stable output order of non-primary locales in bundle `.i18n`; primary is always first. Stored as `locale_order`. |
| `--metadata-comments <mode>` | No | Generated `.i18n` metadata comments: `off`, `duplicates` (default: duplicate-source or contextual entries), `compact` (single-line), or `all` (multi-line). Stored as `metadata_comments`. |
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
  "scan_ignore": ["frontend/src/vendor/**", "*.generated.tsx"],
  "scan_allowlist": ["Acme"],
  "scan_ignore_kinds": ["go_error_text", "go_http_error"],
  "watch_interval": "30s",
  "unused_threshold": 50,
  "generate": [
    { "language": "react", "output": "frontend/src/i18n/messages.ts" },
    { "language": "vue", "output": "frontend/src/i18n/messages.ts", "message_scope": "frontend", "message_namespace": "app" },
    { "language": "go_runtime", "output": "backend/i18n/runtime_gen.go", "package": "i18n", "message_scope": "backend" },
    { "language": "namespace_manifest", "output": "frontend/src/i18n/namespaces.json" },
    { "language": "python", "output": "app/i18n/messages.py" }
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
scan_ignore:
  - frontend/src/vendor/**
  - "*.generated.tsx"
scan_allowlist:
  - Acme
scan_ignore_kinds:
  - go_error_text
  - go_http_error
watch_interval: 30s
unused_threshold: 50
generate:
  - language: react
    output: frontend/src/i18n/messages.ts
  - language: vue
    output: frontend/src/i18n/messages.ts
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
```

### Field table (identical in JSON and YAML)

| Field | Type | Default | Meaning |
| --- | --- | --- | --- |
| `schema_version` | number | required | Must be `1`. |
| `source_locale` | string | optional | Primary language (primary locale) chosen at `ain init --source-locale`. Any BCP-47 tag is valid. Recommended and written by `init`; if set, it must be a valid locale tag and match `manifest.source_locale` (`ain check` verifies the match). |
| `seed` | string | optional | Catalog seed recorded in the config for provenance/persistence (written by `init`; for `--random-seed` it is a high-entropy handyid Structured Seed using Basic+readability by default, or Enhanced when `--seed-profile enhanced` is selected). If set, it must be a valid unsigned handyid seed (signature-enabled handyid Structured Seeds are rejected) and match `manifest.seed` (`ain check` verifies the match). |
| `manifest` | string | `backend/i18n/manifest.json` | Manifest path, relative to the project root. |
| `locales` | string | `backend/i18n/locales` | Directory containing locale sources, relative to the project root: `.i18n` bundle `all.i18n` (or `bundle.i18n`), split `<locale>.i18n`, or legacy `<locale>.json`/JSONC files. When both `.i18n` and JSON exist, `.i18n` is authoritative; split `.i18n` overrides same-named JSON. |
| `go_output` | string | `backend/i18n/messages_gen.go` | Generated Go `MessageKey` file, relative to the project root. Set to `"none"` (or `"-"`) to disable it. Optional `go_output_scope` (`frontend`/`backend`/`shared`, strict; unset excluded) and `go_output_namespace` (comma-separated names/globs) filter which messages are emitted into this file. |
| `go_output_scope` | string | empty (all) | Optional strict scope filter for `go_output` (`frontend`, `backend`, or `shared`; included messages have that scope or `shared`; unset-scope messages are excluded). |
| `go_output_namespace` | string | empty (all) | Optional comma-separated namespace filter/globs for `go_output` (unset namespace = `default`). |
| `table_output` | string | `translations.csv` | Default output path for `ain export` when no path argument is given. Relative paths resolve against the process working directory (same as an explicit export path); an explicit positional path overrides it. |
| `locations_db` | string | `backend/i18n/locations.sqlite` | SQLite variable-location index maintained incrementally by `ain update` and `ain watch`, relative to the project root. Set to `none` or `-` to disable the index entirely (manifest locations still refresh from Go source scanning; `ain locations` reports that the index is disabled). Stores `indexed_files` (`file`, `sha256`, `size`, `mtime_ns`, `scanned_at`), `index_meta` (`key`, `value`; semantic-key/tag/source/extraction fingerprint), and one `message_locations` row per generated variable usage or recognized semantic-key string literal (`tag`, `variable`, `source`, `file`, `line`, `start_byte`, `end_byte`); `variable` is the generated variable name or `key:<semantic-key>` for a literal key, `line` is 1-based, and byte offsets cover the `i18n.VarName` selector or string literal in the UTF-8 file. Distinctive keys with delimiters (for example `health.ok`) match anywhere in i18n-importing Go files; simple-word keys need an i18n lookup call, a `key`-named field, or a `key`-named variable context, and blank imports/import paths/struct tags are excluded. When a file's `size` and nanosecond `mtime_ns` match `indexed_files` and the semantic-key fingerprint matches, its stored rows are reused without reading content; otherwise SHA-256 distinguishes a metadata-only change (rows kept) from changed/new content (re-parsed, replacing that file's rows); a missing/changed fingerprint (including upgrades from older indexes) forces a full reparse so added/removed semantic keys refresh cached rows; deleted files are removed. `ain add` does not sync it; run `ain update` before `ain locations`. |
| `go_source_dirs` | array of strings | `["backend", "cmd"]` | Directories scanned for Go message-variable usages (`i18n.EN_*`), exact known semantic-key string literals in i18n-importing files, and raw `i18n.M("literal")` calls, subject to the ignore rules below. Relative paths resolve against the project root. |
| `go_skip_dirs` | array of strings | empty | Additional directory base names skipped while scanning Go sources, added to the built-in skip list (dot-prefixed names plus `rpc`, `db`, `i18n`, `testdata`, `node_modules`, `vendor`, `dist`, `build`, `tmp`). Entries must be non-empty base names without `/` or `\`. |
| `ignore` | array of strings | empty | Project-relative paths, directory prefixes, or gitignore-like glob patterns ignored by Go source scanning (including manifest locations and the SQLite index), `ain watch`, and `ain scan`. Supports `*`, `**`, `?`, `[...]`, leading `/` anchoring, trailing `/` for directories, trailing `/**` for subtrees, and `!` negation (last match wins). Entries must not be empty. Directory-level `.ai18nignore`/`ai18nIgnore` files are also honored; see [Ignore rules](#ignore-rules). |
| `scan_dirs` | array of strings | project root (`["."]`) | Directories scanned by `ain scan` for suspected hardcoded user-facing text and raw `i18n.M("literal")` calls. Relative paths resolve against the project root; entries must not be empty. |
| `scan_allowlist` | array of strings | empty | Exact warning texts to suppress from `ain scan` (for intentional brand/technical labels such as `Acme` or `UTC`); only warnings are suppressed, so `raw_i18n_literal` errors cannot be suppressed by this option (line/file ignore markers and path ignore rules can still exclude lines/files). Entries must not be empty. |
| `scan_ignore_kinds` | array of strings | empty | Warning kinds to suppress from `ain scan` (for example `[go_error_text, go_http_error]` to ignore advisory Go error-text warnings on backend trees). Allowed kinds: `jsx_text`, `jsx_attribute`, `js_string_assignment`, `js_dialog`, `js_toast_message`, `go_error_text`, `go_http_error`, `go_response_message`, `python_error_text`, `python_http_error`, `python_response_message`. Errors (`raw_i18n_literal`) cannot be suppressed by these options (line/file ignore markers and path ignore rules still exclude lines/files as usual); invalid/unknown kinds fail config validation. Suppressed warnings increment `ignored` in the scan report. |
| `scan_ignore` | array of strings | empty | Additional scanner-only paths and patterns ignored by `ain scan`, applied in addition to `ignore`, directory ignore files, and built-in skips: relative paths or directory prefixes, `path.Match` globs compared with the root-relative path and with the base name, or a trailing `/**` for a directory tree. Entries must not be empty. Built-in skipped directories (dot dirs, `node_modules`, `vendor`, `dist`, `build`, `bin`, `tmp`, `testdata`, `tests`, `test`, `__tests__`, `fixtures`, `coverage`, `i18n`, `locales`, ...) and test/generated files are always skipped. |
| `locale_format` | string | `json` | Locale source format for newly created locale files: `json` (legacy, default for compatibility) or `i18n` (human-editable `.i18n`). Existing `.i18n` files are auto-detected regardless. |
| `locale_layout` | string | `bundle` | `.i18n` layout: `bundle` (default aggregate `locales/all.i18n`) or `split` (per-locale `locales/<locale>.i18n`). |
| `locale_order` | array of locale tags | empty | Stable output order of non-primary locales in bundle `.i18n`; the primary locale is always first, unlisted locales follow in sorted order. |
| `metadata_comments` | string | `duplicates` | Generated `# ai18n ...` metadata comments in `.i18n` files: `off` (none), `duplicates` (default: compact single-line `# ai18n key="..." context="..." namespace="..." scope="..." description="..."` comment for entries whose source appears more than once or that have context/description), `compact` (the same single-line comment with context/namespace/scope/description included when populated, for every entry with metadata), or `all` (multi-line fields `key`/`context`/`namespace`/`scope`/`description` for every entry with metadata). Generated comments are refreshed from the manifest and filtered from user comment preservation. |
| `placeholder_order` | string | `strict` | Named `{placeholder}` validation: `strict` requires identical order; `any` requires the same count and multiset of placeholder names (allows natural-language reordering such as `{month}/{day}/{year}` → `{year}-{month}-{day}`). Counts always must match. |
| `unused_threshold` | integer | omitted (disabled) | Optional non-negative fail threshold: `ain check` reports a violation when the unused message count exceeds this value. `0` fails if any message is unused. Omit to keep unused counts informational only. `ain check --max-unused N` overrides it for one run. |
| `frontend_source_dirs` | array of strings | empty (disabled) | TS/JS/TSX/Vue source directories scanned by `ain check` for generated frontend identifiers (`EN_<UNID>_<slug>`), semantic `messageKeys["key"]`/`t("key")`/`te("key")`/`i18n.t("key")` lookups, and exact known semantic keys appearing as ordinary string literals (dynamic metadata such as `{ key: "admin.backup.kicker" }`, ternary branches such as `cond ? 'a.b' : 'c.d'`, and Vue bound-attribute expressions); unknown references fail with `file:line`, matched/dynamic keys count as used for `unused_entries` (`frontend_usages`, `frontend_dynamic_usages`, `frontend_used`, `used` in the report), and `ai18n-ignore` markers/ignore rules apply. Comments and ordinary strings are masked for identifier matching, test files/directories are skipped, and `_pb.ts`/`_pb.js` generated protocol files are skipped. Entries must not be empty; missing directories are violations. |
| `watch_interval` | string | `30s` | Default polling interval for `ain watch` as a Go duration string (for example `2s`, `500ms`). Allowed range `100ms..24h`; `--interval` on the command line overrides it. Each tick compares metadata (path, size, nanosecond mtime) of scanned Go source files and runs an incremental update when it changes. Polling is used on every platform — no OS file-event API such as fsnotify/inotify is required — so it remains usable across Windows, Docker Desktop, and WSL2 `/mnt/c` (9P) boundaries where native events can be lost; see [Watch platform behavior](#watch-platform-behavior). Invalid or out-of-range values fail config validation and `ain init --watch-interval`. |
| `generate` | array | empty | Generated interfaces. `language` and `output` are required; optional per-target options are `package`, `namespace`, `class`, `locale`, `template`, `runtime_import`, `message_namespace`, and `message_scope`. Refreshed by `ain add`/`ain set`/`ain update`/`ain generate`; verified by `ain check`. |

### `generate` entries

| Field | Required | Meaning |
| --- | --- | --- |
| `language` | Yes | One of `go`, `go_runtime`, `namespace_manifest`, `key_map`, `locale_json`, `locale_json_keyed`, `markdown`/`template`, `python`, `javascript` (alias `js`), `typescript` (alias `ts`), `react`, `vue`, `vue_runtime`, `angular`, `rust`, `php`, `java`, `csharp` (aliases `cs`, `c#`), `ruby` (alias `rb`), or `kotlin` (alias `kt`). |
| `output` | Yes | Output file path relative to the project root. |
| `package` | No | Go package name (default `i18n`), Java package declaration, or Kotlin package declaration. |
| `namespace` | No | PHP namespace or C# namespace. |
| `class` | No | PHP, Java, C#, or Kotlin class/object name (default `Messages`). |
| `locale` | No | Target locale for language-specific targets: `locale_json`, `locale_json_keyed`, and `markdown`/`template` (default: primary locale). |
| `template` | No | Template path for `markdown`/`template` targets, relative to the project root. |
| `runtime_import` | No | `vue` target only: module specifier of a shared `vue_runtime` output (for example `./runtime.js`) to `export * from` instead of inlining the runtime in every namespace chunk; TS/Vite bundler resolution accepts extensionless `./runtime` too, while raw Node ESM requires an explicit `.js`/`.ts` extension. Existing extensionless configurations remain supported with no migration required; prefer an explicit `./runtime.js` for new targets or raw Node ESM consumers. Use `Symbol.for` injection keys (shared across modules) and pass a shared `key_map` resolver when resolving semantic keys across tag-keyed chunks. |
| `message_namespace` | No | Comma-separated namespace filter/globs (for example `admin,common` or `views-*`; `*` selects all) applied before rendering. Messages with no namespace belong to `default`. Use one target per namespace to emit lazy per-view chunks or per-namespace locale slices. |
| `message_scope` | No | Strict scope filter: `frontend`, `backend`, or `shared`; included messages have that scope or `shared` (unset-scope messages are excluded whenever this filter is set). Combine with `message_namespace` for per-namespace/per-scope chunks. |

See [`codegen.md`](codegen.md) for each target's generated file shape and
runtime helpers. `message_namespace` and `message_scope` apply to every target,
including `vue`/React/Angular constants, `key_map`, `locale_json`,
`locale_json_keyed`, `namespace_manifest`, `go_runtime`, and `markdown`.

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
  - language: namespace_manifest
    output: server/namespaces.json
```

Each generated namespace module keeps its own `messageKeys` for its messages;
pass `{ resolveKey: resolveMessageKey }` from `keyMap.ts` to
`createReactiveI18n`/`createI18n` when one runtime instance handles multiple
namespaces dynamically.

## Path resolution rules

- Config paths and the CLI paths handled by the catalog manager (`--config`,
  `init --manifest`/`--locales`/`--go-output`/`--locations-db`, and
  `generate --out`) resolve against the project root (`--root`). `locations_db`,
  `go_source_dirs`, `scan_dirs`, `ignore`, and `scan_ignore` patterns follow
  the same root-relative rule. Directory-level `.ai18nignore`/`ai18nIgnore`
  patterns are relative to the directory containing the ignore file.
- Paths passed directly to file reads/writes (`add --file`, `export [path]`,
  `import <path>`) resolve against the current working directory.
- Absolute paths are used as-is.
- `go_source_dirs` only affects validation and manifest/SQLite location
  scanning; it does not change what is generated.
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
- `scan_allowlist` entries must not be empty; `scan_ignore_kinds` entries must be known warning kinds (errors/`raw_i18n_literal` are rejected).
- `locale_format` must be `json` or `i18n`; `locale_layout` must be `bundle` or `split`; `locale_order` entries must be unique valid locale tags.
- `placeholder_order`, if present, must be `strict` or `any`.
- `metadata_comments`, if present, must be `off`, `duplicates`, `compact`, or `all`.
- `go_output_scope` must be `frontend`, `backend`, or `shared`; `go_output_namespace` entries must be non-empty valid `path.Match` patterns.
- `seed`, if present, must be a valid unsigned handyid seed and match `manifest.seed` (structured seeds include an integrity hash and are validated by handyid; handyid v1.0.8 producer-signature-enabled seeds are rejected because catalog tags are unsigned).
- `generate[].runtime_import` is only allowed on `vue` targets.
- `unused_threshold`, if present, must be non-negative.
- `frontend_source_dirs` entries must not be empty.
- `generate[].message_scope`, if present, must be `frontend`, `backend`, or `shared`.
- `generate[].message_namespace` entries must be non-empty and valid `path.Match` patterns.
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
ain add "返済が完了しました" \
  --translation en-US="Repayment completed" \
  --translation fr-FR="Remboursement effectué" \
  --translation zh-CN="还款已完成"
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
    { "language": "vue", "output": "frontend/src/i18n/messages.ts" }
  ]
}
```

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
  stores the explicit seed string you pass (surrounding whitespace is trimmed).
  Any seed containing non-whitespace is accepted, except handyid Structured
  Seeds with the v1.0.8 optional producer-signature feature enabled (catalog
  tags are unsigned; signature-enabled seeds are rejected). **Unsigned**
  handyid Structured Seed strings are accepted (embedded handyid configuration
  drives tag generation; default generated seeds use Basic encoding plus
  no-adjacent-identical readability, while `--random-seed --seed-profile
  enhanced` generates an Enhanced-profile seed). Handyid v1.0.8's optional
  short producer-signature feature is not used for catalog tags (it requires
  an external signing key); signature-enabled Structured Seeds are rejected
  with a clear error.
  Use this only when you intentionally want a separate tag namespace (for example multiple projects
  sharing catalogs or a custom seed convention). `--seed` and `--random-seed`
  are mutually exclusive.
- **Random `--random-seed`:** `ain init --source-locale en-US --random-seed`
  generates a cryptographically random, high-entropy **Structured Seed**
  through handyid using Basic encoding options plus readability
  (`max_consecutive_same=1`, no adjacent identical characters; no checksum;
  4–12-character tags): a 128-bit CSPRNG Master Seed, HKDF-SHA-256-derived
  encoding seed, canonical config, and SHA-256 integrity digest in the form
  `<master_hex32>.HIDSEED1.<config_b64url>.<sha256_hex>`. The generated seed
  is written to **both** the config file (`seed: ...`) and `manifest.json`, so
  it is preserved in version control and is not lost. It is for deliberate
  separate namespaces; the seed cannot be reconstructed from the default.
  The embedded handyid configuration for these default generated seeds has
  `"profile": "custom"` (Basic encoding options plus readability
  `max_consecutive_same=1`; checksum disabled) — handyid's named `basic`
  profile requires all optional features disabled. To opt into handyid's
  Enhanced profile (checksum + readability with checksum-boundary check, 4–16
  character tags) for a newly generated seed, pass
  `--seed-profile enhanced` (for example
  `ain init --source-locale en-US --random-seed --seed-profile enhanced`);
  `--seed-profile basic`/`custom` selects the default explicitly. Projects
  that already use a handyid Enhanced/checksum Structured Seed can also pass
  it explicitly with `--seed <structured-seed>` (for example a seed produced
  by `handyid.GenerateStructuredSeedString(handyid.EnhancedOptions())`).
- **Reproducible:** the same seed and slot always produce the same tag on every
  machine. With the built-in default seed `ai18n` (shuffled alphabet
  `5DP7fe4JRTFyn3trHajh`), slots 1–4 give `DrFj`, `JF34`, `JehP`,
  `eH3P`. Custom seeds (explicit `--seed` or `--random-seed`) map slots to
  different tags; no custom-seed tags are pinned in this documentation.
- **Custom seed warning:** on any custom seed (`--seed` or `--random-seed`),
  human-mode `ain init` prints (without repeating a long Structured Seed):
  `warning: custom seed controls every generated tag; it is stored in the project config seed field and manifest.json; changing or losing it later resets all tags (manifest entries, locale keys, generated constants and code references)`.
  With `--json` the warning is not written to stderr; the JSON report carries
  `custom_seed: true` plus the full `seed` and decoded seed diagnostics.
- **Human output shortening:** human-readable `init`/`doctor`/`status` output
  shows a short prefix (first 12 code points + `...`) for any seed longer than
  40 Unicode code points (not grapheme clusters), so truncation is rune-safe
  for multi-byte UTF-8 seeds; combining marks/emoji ZWJ sequences may split
  between code points while remaining valid UTF-8 (ASCII Structured Seeds and
  long legacy seeds alike). `init` adds a `(full seed stored in config and
  manifest)` hint when shortened. Full seeds remain in the config `seed`
  field, `manifest.json`, and `--json` reports; `doctor --json` and
  `status --json` always include both full `seed` and `seed_display` (even for
  short seeds such as `"ai18n"`), plus read-only decoded seed diagnostics:
  `seed_kind` (`structured`/`legacy`/`invalid`), `seed_profile` (the handyid
  config profile, for example `custom` or `enhanced`; `basic` for legacy
  seeds; `invalid` for invalid non-empty seeds), `seed_min_length`, `seed_max_length`, `seed_checksum`,
  `seed_readability`, and `seed_cryptographic` (all empty/zero/false when no
  seed is available). Human `init`/`doctor`/`status` lines also show
  `profile=<profile>` (for example `profile=enhanced`) so operators can
  verify an opt-in Enhanced seed without decoding it.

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
`source`, and reference `locations`. Locale files live at
`locales/<locale>.json` and map each tag to its text in that locale.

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
starting with a letter (stored uppercase). Resolution checks an exact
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
