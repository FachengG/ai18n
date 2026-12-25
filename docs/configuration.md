# Configuration reference

Every `ai18n` project is described by one small config file (JSON or YAML).
The config records the primary locale, file paths, Go source-scanning and
ignore settings, and the generated interfaces you want. `ai18n init` writes it;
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

## `ai18n init` options

| Flag | Required | Meaning |
| --- | --- | --- |
| `--source-locale <locale>` | Yes | Primary language (primary locale). Any BCP-47 style tag is valid, for example `en-US`, `zh-CN`, `ja-JP`, `fr-FR`, `ko-KR`, `ar`. There is no default. |
| `--seed <seed>` | No | Custom tag-generation seed stored in `manifest.json`. Default: the built-in stable seed `"ai18n"`. Any seed containing non-whitespace is accepted. For deliberate separate tag namespaces only (for example multiple projects sharing catalogs or a custom seed convention). Mutually exclusive with `--random-seed`. **Choose it once at init; changing or losing it later resets every tag** (see [Seed and its consequences](#seed-and-its-consequences)). |
| `--random-seed` | No | Generate a cryptographically random custom seed `ai18n-<16 hex chars>` (using `crypto/rand`) instead of the default `"ai18n"`. For deliberate separate tag namespaces only. Mutually exclusive with `--seed`. Store the resulting manifest safely: the random seed cannot be reconstructed from the default, and losing it resets every tag. |
| `--manifest <path>` | No | Manifest path relative to the project root. Default `backend/i18n/manifest.json`. |
| `--locales <dir>` | No | Locales directory relative to the project root. Default `backend/i18n/locales`. |
| `--go-output <path\|none>` | No | Go `MessageKey` output path relative to the project root, or `none` (also `-`) to disable. Default `backend/i18n/messages_gen.go`. |
| `--locations-db <path>` | No | SQLite variable-location index path relative to the project root. Default `backend/i18n/locations.sqlite`. Refreshed incrementally by `ai18n update` and `ai18n watch`. |
| `--watch-interval <duration>` | No | Default polling interval for `ai18n watch` as a Go duration (for example `2s`, `500ms`). Allowed `100ms..24h`; default `30s`. Invalid or out-of-range values are usage errors (exit `2`). Stored as `watch_interval`. |
| `--config <path>` | No | (Global flag) Config file path relative to the project root. If no config is auto-discovered, `init` writes `<root>/.ai18n.json`. Pass a `.yaml`/`.yml` path such as `--config ai18n.yaml` or `--config .ai18n.yml` to write YAML. If an auto-discovered config already exists, `init` updates that config file in its existing format and preserves existing `generate` targets and `go_source_dirs`. |

`ai18n init` writes the resolved `source_locale` and paths to the config file
(`.ai18n.json` by default, or the `--config` path you pass) and stores the
seed, tag prefix, and tag length in `manifest.json`. Later commands
auto-discover the config in the project root and do not repeat the flags.
`ai18n init` fails if the manifest already exists.

`ai18n init` itself creates only the config file, the
`backend/i18n/manifest.json` file, and the primary locale file
(`locales/<primary>.json`). The Go `MessageKey` file is written by the first
`ai18n add`, `ai18n update`, or `ai18n generate`.

## Config schema

JSON (`schema_version` 1), using `.ai18n.json`:

```json
{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "backend/i18n/messages_gen.go",
  "table_output": "translations.csv",
  "locations_db": "backend/i18n/locations.sqlite",
  "go_source_dirs": ["backend", "cmd"],
  "go_skip_dirs": ["node_modules"],
  "ignore": ["frontend/src/generated/**", "*.pb.go"],
  "scan_dirs": ["backend", "cmd", "frontend/src", "app"],
  "scan_ignore": ["frontend/src/vendor/**", "*.generated.tsx"],
  "watch_interval": "30s",
  "generate": [
    { "language": "react", "output": "frontend/src/i18n/messages.ts" },
    { "language": "vue", "output": "frontend/src/i18n/messages.ts" },
    { "language": "python", "output": "app/i18n/messages.py" }
  ]
}
```

The same configuration as YAML (`ai18n.yaml`):

```yaml
schema_version: 1
source_locale: en-US
manifest: backend/i18n/manifest.json
locales: backend/i18n/locales
go_output: backend/i18n/messages_gen.go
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
watch_interval: 30s
generate:
  - language: react
    output: frontend/src/i18n/messages.ts
  - language: vue
    output: frontend/src/i18n/messages.ts
  - language: python
    output: app/i18n/messages.py
```

### Field table (identical in JSON and YAML)

| Field | Type | Default | Meaning |
| --- | --- | --- | --- |
| `schema_version` | number | required | Must be `1`. |
| `source_locale` | string | optional | Primary language (primary locale) chosen at `ai18n init --source-locale`. Any BCP-47 tag is valid. Recommended and written by `init`; if set, it must be a valid locale tag and match `manifest.source_locale` (`ai18n check` verifies the match). |
| `manifest` | string | `backend/i18n/manifest.json` | Manifest path, relative to the project root. |
| `locales` | string | `backend/i18n/locales` | Directory containing one `<locale>.json` per locale, relative to the project root. |
| `go_output` | string | `backend/i18n/messages_gen.go` | Generated Go `MessageKey` file, relative to the project root. Set to `"none"` (or `"-"`) to disable it. |
| `table_output` | string | `translations.csv` | Default output path for `ai18n export` when no path argument is given. Relative paths resolve against the process working directory (same as an explicit export path); an explicit positional path overrides it. |
| `locations_db` | string | `backend/i18n/locations.sqlite` | SQLite variable-location index maintained incrementally by `ai18n update` and `ai18n watch`, relative to the project root. Stores `indexed_files` (`file`, `sha256`, `size`, `mtime_ns`, `scanned_at`) and one `message_locations` row per generated variable usage (`tag`, `variable`, `source`, `file`, `line`, `start_byte`, `end_byte`); `line` is 1-based and the byte offsets cover the `i18n.VarName` selector in the UTF-8 file. When a file's `size` and nanosecond `mtime_ns` match `indexed_files`, its stored rows are reused without reading content; otherwise SHA-256 distinguishes a metadata-only change (rows kept) from changed/new content (re-parsed, replacing that file's rows); deleted files are removed. `ai18n add` does not sync it; run `ai18n update` before `ai18n locations`. |
| `go_source_dirs` | array of strings | `["backend", "cmd"]` | Directories scanned for Go message-variable usages and raw `i18n.M("literal")` calls, subject to the ignore rules below. Relative paths resolve against the project root. |
| `go_skip_dirs` | array of strings | empty | Additional directory base names skipped while scanning Go sources, added to the built-in skip list (dot-prefixed names plus `rpc`, `db`, `i18n`, `testdata`, `node_modules`, `vendor`, `dist`, `build`, `tmp`). Entries must be non-empty base names without `/` or `\`. |
| `ignore` | array of strings | empty | Project-relative paths, directory prefixes, or gitignore-like glob patterns ignored by Go source scanning (including manifest locations and the SQLite index), `ai18n watch`, and `ai18n scan`. Supports `*`, `**`, `?`, `[...]`, leading `/` anchoring, trailing `/` for directories, trailing `/**` for subtrees, and `!` negation (last match wins). Entries must not be empty. Directory-level `.ai18nignore`/`ai18nIgnore` files are also honored; see [Ignore rules](#ignore-rules). |
| `scan_dirs` | array of strings | project root (`["."]`) | Directories scanned by `ai18n scan` for suspected hardcoded user-facing text and raw `i18n.M("literal")` calls. Relative paths resolve against the project root; entries must not be empty. |
| `scan_ignore` | array of strings | empty | Additional scanner-only paths and patterns ignored by `ai18n scan`, applied in addition to `ignore`, directory ignore files, and built-in skips: relative paths or directory prefixes, `path.Match` globs compared with the root-relative path and with the base name, or a trailing `/**` for a directory tree. Entries must not be empty. Built-in skipped directories (dot dirs, `node_modules`, `vendor`, `dist`, `build`, `bin`, `tmp`, `testdata`, `tests`, `test`, `__tests__`, `fixtures`, `coverage`, `i18n`, `locales`, ...) and test/generated files are always skipped. |
| `watch_interval` | string | `30s` | Default polling interval for `ai18n watch` as a Go duration string (for example `2s`, `500ms`). Allowed range `100ms..24h`; `--interval` on the command line overrides it. Each tick compares metadata (path, size, nanosecond mtime) of scanned Go source files and runs an incremental update when it changes. Polling is used on every platform — no OS file-event API such as fsnotify/inotify is required — so it remains usable across Windows, Docker Desktop, and WSL2 `/mnt/c` (9P) boundaries where native events can be lost; see [Watch platform behavior](#watch-platform-behavior). Invalid or out-of-range values fail config validation and `ai18n init --watch-interval`. |
| `generate` | array | empty | Generated interfaces. `language` and `output` are required; `package`, `namespace`, and `class` are optional per-target options. Refreshed by `ai18n add`/`ai18n update`/`ai18n generate`; verified by `ai18n check`. |

### `generate` entries

| Field | Required | Meaning |
| --- | --- | --- |
| `language` | Yes | One of `go`, `python`, `javascript` (alias `js`), `typescript` (alias `ts`), `react`, `vue`, `angular`, `rust`, `php`, `java`, `csharp` (aliases `cs`, `c#`), `ruby` (alias `rb`), `kotlin` (alias `kt`). |
| `output` | Yes | Output file path relative to the project root. |
| `package` | No | Go package name (default `i18n`), Java package declaration, or Kotlin package declaration. |
| `namespace` | No | PHP namespace or C# namespace. |
| `class` | No | PHP, Java, C#, or Kotlin class/object name (default `Messages`). |

See [`codegen.md`](codegen.md) for each target's generated file shape and
runtime helpers.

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
- `scan_dirs` and `scan_ignore` only affect `ai18n scan`; they do not change
  catalog validation or generation. `ignore` applies to Go source discovery,
  the SQLite location index, `ai18n watch`, and `ai18n scan`.
- `ai18n update` incrementally refreshes the `locations_db` SQLite
  variable-location index after refreshing manifest locations and generated
  files. For each scanned Go file, a matching `size` and nanosecond `mtime_ns`
  in `indexed_files` reuses stored rows without reading content; otherwise the
  file is read and hashed (SHA-256): an unchanged hash keeps rows and updates
  metadata, while changed/new content is re-parsed and replaces that file's
  rows; deleted files are removed. `ai18n check` remains a full independent
  scan. `ai18n add` refreshes generated files but does not touch the index, so
  run `ai18n update` before querying `ai18n locations`. `ai18n watch` polls the
  metadata (path, size, nanosecond mtime) of scanned Go source files and runs
  the same update when it changes; an edit that preserves both size and
  nanosecond mtime is not observed by metadata polling until the metadata
  changes (or until metadata changes for another reason). See
  [Watch platform behavior](#watch-platform-behavior).
- `--go-output none` disables the default Go file. Use it for non-Go projects,
  or when you configure a generic `go` target under `generate`.

## Watch platform behavior

`ai18n watch` deliberately uses **metadata polling instead of OS file-event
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
  (`size` and nanosecond `mtime`) and directory traversal. If you run `ai18n
  watch` on Windows or under Docker Desktop/WSL2, treat it as unverified and
  report issues; `ai18n update` / `ai18n check` are the reliable fallbacks.
- **WSL2 tips:** keep the project inside WSL2's native ext4 filesystem
  (for example `~/project`) when possible. If the project must live under
  `/mnt/c/...` or be edited from Windows, polling still works for normal
  saves, but an edit that keeps both size and nanosecond mtime unchanged can
  be missed until the metadata changes (the general polling limitation).
- **Building for Windows from source:** `CGO_ENABLED=0 GOOS=windows
  GOARCH=amd64 go build -trimpath -o ai18n.exe ./cmd/ai18n` emits the same
  pure-Go polling watcher; this build path is cross-compiled but not
  runtime-tested on Windows.

## Ignore rules

`ignore` in the project config and directory-level ignore files keep
generated, vendored, or unrelated files out of Go source discovery (manifest
`locations` and the SQLite location index), `ai18n watch`, and `ai18n scan`.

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
- `watch_interval`, if present, must be a valid Go duration within
  `100ms..24h`.
- `go_skip_dirs` entries must be non-empty base names without `/` or `\`.
- Every `generate` entry must have a non-empty `language` and `output`.
- Precedence: `--config` > auto-discovered YAML/JSON config (candidate order
  above) > built-in defaults (`<root>/.ai18n.json` is the conventional init
  filename).
- A hand-edited `generate` target or `go_output` that is missing or stale
  makes `ai18n check` fail. Run `ai18n update` or `ai18n generate` and commit
  the result.

## Examples

### Non-Go frontend-only project

```bash
ai18n init --source-locale en-US \
  --manifest i18n/manifest.json --locales i18n/locales --go-output none
```

### YAML config

```bash
ai18n init --source-locale en-US --config ai18n.yaml
# writes ai18n.yaml; later commands auto-discover it without --config
ai18n add "Hello" --translation zh-CN="你好"
ai18n check
```

### Any primary locale

A Japanese-first project:

```bash
ai18n init --source-locale ja-JP
ai18n add "返済が完了しました" \
  --translation en-US="Repayment completed" \
  --translation fr-FR="Remboursement effectué" \
  --translation zh-CN="还款已完成"
```

A Chinese-first project:

```bash
ai18n init --source-locale zh-CN
ai18n add "保存成功" --translation en-US="Saved successfully" --translation ko-KR="저장되었습니다"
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

The seed lives in `manifest.json` as `"seed"`, not in the config file, because
persisted tags must always be checked against the seed that produced them.
Tags are a deterministic function of `(seed, slot)`. The full algorithm is in
[`technical.md`](technical.md#seed-and-tag-algorithm).

- **Built-in default:** the tool ships with the stable constant
  `ai18n.DefaultSeed = "ai18n"`. `ai18n init` stores `"seed": "ai18n"` in
  `manifest.json` unless a custom seed is requested. Every project using the
  default gets the same tags for the same slots, with no date or
  installation-day dependency.
- **Custom `--seed`:** `ai18n init --source-locale en-US --seed <custom-seed>`
  stores the explicit seed string you pass (surrounding whitespace is trimmed).
  Any seed containing non-whitespace is accepted. Use this only when you
  intentionally want a separate tag namespace (for example multiple projects
  sharing catalogs or a custom seed convention). `--seed` and `--random-seed`
  are mutually exclusive.
- **Random `--random-seed`:** `ai18n init --source-locale en-US --random-seed`
  generates a cryptographically random seed with `crypto/rand` in the form
  `ai18n-<16 hex chars>`, for example `ai18n-3f9a1c2b7d4e5f60`, and stores it
  in the manifest. It is for deliberate separate namespaces; the seed cannot
  be reconstructed from the default, so losing the manifest loses the tag
  mapping.
- **Reproducible:** the same seed and slot always produce the same tag on every
  machine. With the built-in default seed `ai18n` (shuffled alphabet
  `5DP7fe4JRTFyn3trHajh`), slots 1–4 give `m_DrFj`, `m_JF34`, `m_JehP`,
  `m_eH3P`. Custom seeds (explicit `--seed` or `--random-seed`) map slots to
  different tags; no custom-seed tags are pinned in this documentation.
- **Custom seed warning:** on any custom seed (`--seed` or `--random-seed`),
  `ai18n init` prints:
  `warning: custom seed "<seed>" controls every generated tag; changing or losing it later resets all tags (manifest entries, locale keys, generated constants and code references)`.

> **Warning — changing or losing the seed resets every tag.**
>
> The seed drives every tag mapping. Changing the seed after messages exist —
> by editing `"seed"` in `manifest.json`, restoring an older manifest,
> re-initializing with another seed, or losing a random seed and expecting the
> default to reproduce its tags — makes every existing tag invalid or
> reassigned. Existing `manifest.json` tag entries, every locale JSON key,
> generated Go `MessageKey`/constant files, React/Vue constants, code
> references, and exported tables all stop matching, and `ai18n check` fails.
>
> The built-in default `"ai18n"` is stable and appropriate for most projects;
> customize it only with `ai18n init --seed` or `--random-seed` **before
> adding messages**, when you deliberately want a separate namespace. If a
> seed must change later, do a deliberate full migration: regenerate the
> manifest, locale files (re-keyed from verified source/tag data), all
> generated interfaces, and every code reference, then commit and validate
> together. Never hand-edit the seed, `tag_prefix`, `tag_length`, or message
> tags in `manifest.json`.

### Initial manifest

`backend/i18n/manifest.json` after `ai18n init --source-locale en-US`:

```json
{
  "schema_version": 1,
  "seed": "ai18n",
  "source_locale": "en-US",
  "tag_prefix": "m_",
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
common-language table in `internal/localeid`. `ai18n check` validates every
entry and fails on invalid keys or values. See
[`technical.md`](technical.md#variable-name-derivation).

## Related documentation

- [`../README.md`](../README.md) — project overview and quick start.
- [`cli.md`](cli.md) — every command, flag, JSON report, and exit code.
- [`technical.md`](technical.md) — tag algorithm, variable naming, validation
  engine, library API, and packaging.
- [`codegen.md`](codegen.md) — generated interfaces and runtime helpers.
