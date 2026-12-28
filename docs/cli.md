# CLI reference

`ain` is a single binary with the subcommands below (project/package name: `ai18n`). The command is named `ain` simply because it is shorter and easier to type than `ai18n` (no digits); this is only a CLI command-name convenience and changes nothing about the catalog, API, or config file names. The CLI self-identifies as `ai18n` in help, usage (`Usage: ai18n ...`), version, and error output; root help notes that the installed command is `ain`. The deprecated `cmd/ai18n` Go wrapper builds an `ai18n` compatibility binary sharing this implementation during a transition window (it shares the same `ai18n`-branded help/version/error output; only the executable name is legacy), and the npm package keeps an `ai18n` bin alias with the same behavior; new installs and scripts should use `ain`. Flags may appear before
or after positional arguments. Global `--root <dir>` (default `.`), `--config
<path>`, and `-h`/`--help` are accepted by every subcommand; `--version` before
the command prints the version and exits.

Without `--config`, commands auto-discover the first existing config file in
`<root>` from `.ai18n.yaml`, `.ai18n.yml`, `ai18n.yaml`, `ai18n.yml`,
`.ai18n.json`, `ai18n.json` (falling back to `<root>/.ai18n.json`).
`--config <path>` overrides discovery. `.yaml`/`.yml` are strict YAML; all
other extensions are strict JSON. See [`configuration.md`](configuration.md)
for the schema and discovery rules.

Exit codes for every command:

| Code | Meaning |
| --- | --- |
| `0` | Success. |
| `1` | Validation or operation failure (including missing/stale files and catalog errors). |
| `2` | Usage error (unknown command/flag, missing required argument or flag). |

`ain status` is informational and exits `0` even when check violations
exist; use `ain check` as the CI gate. `ain scan` exits `1` when reported
errors are found (or when warnings are found with `--strict`), and `ain
locations` exits `1` when the SQLite index has not been created yet or when
`locations_db` is set to `none`/`-` (disabled).

### Machine-readable output (`--json`)

Every subcommand except `completion` accepts `--json`: `init`, `new-locale`,
`add`, `set`, `search`, `update`, `check`, `generate`, `missing`, `scan`,
`locations`, `watch`, `status`, `doctor`, `migrate`, `convert`, `export`,
`import`, `version`, and `help`. On success the JSON document is written to
stdout and nothing else is mixed into stdout; diagnostics/errors stay on
stderr. Commands never prompt interactively when `--json` is passed
(`add --json` behaves like `--no-prompt`). Usage errors (exit `2`) print no JSON
on stdout; runtime/validation errors (exit `1`) print `ai18n: ...` on stderr,
except that `check --json`, `scan --json`, and `doctor --json` still print their
JSON report on stdout when they exit `1` due to findings.

`update --json` and `watch --json` include a `generated` array of resolved
output paths plus `changed`, `changed_files`, and `provenance_only` for changed
outputs; `update --quiet --json` omits `generated` for a compact structured
summary. `watch --once --json` prints one JSON object; watching without
`--once` prints one JSON object per update event (NDJSON, one object per line).
`help --json` prints a command catalog (name, version, usage, command list,
global flags, examples), and `help <command> --json` returns the selected
command help text. Paths in reports are resolved the same way as the command's
`--root` (relative to the process working directory when `--root .`, absolute
when an absolute `--root` is used).

## Commands

| Command | Purpose |
| --- | --- |
| `ain init --source-locale <locale> [--seed <seed> \| --random-seed] [--manifest path] [--locales dir] [--go-output path\|none] [--go-output-scope scope] [--go-output-namespace list] [--locations-db path] [--watch-interval <duration>] [--locale-format json\|i18n] [--locale-layout bundle\|split] [--locale-order a,b] [--metadata-comments mode] [--json]` | Create the config file (`.ai18n.json` by default, or YAML when `--config ai18n.yaml` / `--config .ai18n.yml` is given), the manifest (with the seed and primary locale), and the primary locale file. `--source-locale` is required; any BCP-47 locale tag is accepted. Default seed is the built-in stable `"ai18n"`; `--seed` sets an explicit plain seed string used with handyid Basic mode (4–12-character tags; surrounding whitespace is trimmed; control characters and handyid structured seed values (serialized `...HIDSEED1...` form) are rejected) and `--random-seed` generates a random plain seed string (32 lowercase hex characters) for handyid Basic mode; it is written to both the config `seed` field and `manifest.json` (mutually exclusive with `--seed`; custom seeds warn that changing or losing them resets all tags; the warning is omitted on stderr with `--json`, where `custom_seed` and the seed metadata are reported instead). `--metadata-comments` selects `off`/`compact` (default: single-line comment for every entry with metadata), `duplicates` (legacy alias for `compact`), or `all` (multi-line) `.i18n` metadata comments; `--go-output-scope`/`--go-output-namespace` optionally filter the default Go output. `--watch-interval` stores the default `watch` polling interval (`100ms..24h`). `--locale-format` selects `json` (legacy default) or `i18n`; `--locale-layout` selects `bundle` (default `all.i18n`) or `split`; `--locale-order` sets the non-primary locale order. `--json` prints the init report (paths, seed diagnostics, `custom_seed`). The configured Go `MessageKey` file is scaffolded immediately by `init` when enabled (so `init` then `check` passes for JSON/split layouts and an initialized empty `.i18n` bundle), and refreshed by `ain add`, `ain update`, or `ain generate`. Fails if the manifest already exists. |
| `ain new-locale <locale> [--json]` | Create an empty locale file containing every manifest tag. Accepts any valid BCP-47 style additional locale. Fails if the locale file already exists. A bundle `.i18n` file cannot represent a locale with zero messages, so when the manifest has no messages and the project uses bundle layout, `new-locale` fails with a clear error instead of reporting a locale that would not persist; add a message first or use split layout. `--json` prints `{locale, path, format, layout}`. When messages exist, creating a locale refreshes `go_output` and configured `generate` targets so hover comments with all translations stay fresh. |
| `ain add [source] [--translation <locale>=<text>]... [--file path] [--stdin] [--interactive]` | Add a primary-language source message (or return the existing tag). Assigns the next slot/tag, writes the manifest and primary locale entry, scaffolds empty entries in other locales, applies `--translation` values, and refreshes the Go output and all `generate` targets. `--translation` is repeatable; any additional locale named there is auto-created if missing; passing the primary locale is an error. Source input: positional `"Text"`, `-` or `--stdin`, `--file <path>`, or `--interactive` (prompts for the source message). On an interactive terminal, when no `--translation` is given (and not `--interactive`), `add` prompts for missing translations of existing locales; blank skips. Pass `--no-prompt` for scripts/CI; prompts are also skipped when stdin is not a terminal, with `--json`, or with `--dry-run`. Source whitespace is preserved (file/stdin/`-` drop one final line ending unless `--exact`). Optional metadata: `--key`, `--context`, `--description`, `--namespace`, `--scope`; `--batch-file <json|ndjson>`, `--dry-run`, `--no-generate`, `--no-prompt`, `--json`. When `--key` is omitted, a deterministic semantic key is derived from the source slug (collision-suffixed when needed) and written to the manifest; existing unkeyed messages in the manifest are also backfilled on add/update. |
| `ain set <locale> (--source "Source" [--context <text>] \| --key <key> \| --tag <UNID>) --text "translation" [--json]` | Set one translation by exact source text (with optional context disambiguation), semantic key, or tag; refreshes `go_output` (whose hover comments embed all locale translations) and configured codegen targets so generated outputs stay fresh. The locale must already exist. Ambiguous duplicate sources fail with the candidate keys/contexts. `--json` prints the locale, selector fields, text, and `updated: true`. |
| `ain search <query> [--locale <locale>] [--limit <n>] [--json]` | Search catalog messages by tag/UNID, generated variable, semantic key, source text or translations (case-insensitive); `--locale` restricts translation matching; `--limit` caps results. JSON rows include `match_kind` (`manifest` or `translation`). |
| `ain update [--quiet] [--json]` | Backfill missing semantic keys for unkeyed manifest messages (deterministic source-slug keys with collision suffix), refresh manifest reference locations, regenerate the Go output and all configured `generate` targets, scaffold missing tags in existing locale files, and incrementally refresh the SQLite variable-location index (`backend/i18n/locations.sqlite` or `locations_db`): when the semantic-key/tag/source fingerprint matches, files whose `size` and nanosecond `mtime_ns` match `indexed_files` reuse stored rows without reading content; otherwise SHA-256 distinguishes metadata-only changes (rows kept) from changed/new content (re-parsed, replacing that file's rows). A missing/changed semantic-key fingerprint forces a full reparse of scanned files; deleted files are removed. `ignore` patterns and `.ai18nignore`/`ai18nIgnore` files are honored. Does not change the seed or existing tags. `--quiet` prints only the summary line and suppresses the per-target `generated ...` listing; combined with `--json` it emits a compact structured report (`{messages, usages, vars, added, changed, changed_files, provenance_only}`) without the `generated` path list. `--json` alone prints `{messages, usages, vars, added, changed, changed_files, provenance_only, generated}` where `generated` lists the resolved Go/codegen output paths, `changed`/`changed_files` report how many tracked outputs changed (manifest, locale files, Go output, configured targets), and `provenance_only` is true when every changed file differs only in its provenance version header (human summary appends `(provenance version header only)`). `added` is always a JSON object (`{}` when none). |
| `ain check [--json] [--verbose] [--max-unused <n>]` | Validate everything and exit non-zero on any violation (manifest/seed/tag integrity, `locale_codes`, locale completeness, format verbs and `{placeholders}`, reference locations, generated freshness, frontend references/dynamic keys, raw literal calls). `--json` prints a machine-readable report (including all per-entry violations). When more than one stale manifest location exists, human output collapses them into one `manifest has N stale location entries (run "ain update")` summary; `--verbose` prints each per-entry stale line instead. `--max-unused <n>` fails when unused messages exceed `n` (`0` fails on any unused); config `unused_threshold` provides the same gate. |
| `ain generate [--language <lang> --out <path> [--package pkg] [--namespace ns] [--class Name] [--locale locale] [--template path] [--runtime-import specifier] [--message-namespace list] [--message-scope scope] [--message-keys list \| --message-keys-file path]] [--json]` | With no `--language`: refresh `go_output` (when enabled) and every configured `generate` target (fails if neither is configured). With `--language <lang> --out <path>` (or `--output <path>`): generate one interface. Supported languages: `go`, `go_runtime`, `namespace_manifest`, `key_map`, `locale_json`, `locale_json_keyed`, `markdown`/`template`, `python`, `javascript` (`js`), `typescript` (`ts`), `react`, `vue`, `vue_runtime`, `angular`, `rust`, `php`, `java`, `csharp` (`cs`, `c#`), `ruby` (`rb`), `kotlin` (`kt`). Options: `--package` for Go/Java/Kotlin, `--namespace` for PHP/C#, `--class` for PHP/Java/C#/Kotlin, `--locale` for locale_json/locale_json_keyed/markdown, `--template` for markdown/template, `--runtime-import` for a `vue` target to re-export a shared `vue_runtime` module, and `--message-namespace` / `--message-scope` / `--message-keys` / `--message-keys-file` to filter messages before rendering (also supported as config target fields `message_namespace`, `message_scope`, `message_keys`, `message_keys_file`). `--message-keys` accepts comma-separated semantic-key/tag exact values or `path.Match` globs (`*` selects all); config `message_keys` also accepts a YAML/JSON list, and `message_keys_file` (or `--message-keys-file <path>`, relative to the project root) reads one or more comma-separated patterns per line, ignoring blank lines and `#` comments. A pattern matches when it matches a message's semantic key or stable tag. `--message-keys` and `--message-keys-file` are mutually exclusive. All filters combine with AND. `--json` prints `{generated:[...]}` (plus `language` for a single-language run). |
| `ain missing [--json]` | List untranslated or empty entries as `locale<TAB>tag<TAB>source`. `--json` prints a machine-readable list. |
| `ain scan [--json] [--strict]` | Scan configured source directories for definite raw `i18n.M("literal")` calls (**errors**) and suspected hardcoded user-facing text (**warnings**). Reported errors exit `1` (they cannot be suppressed by `scan_ignore_kinds` or `scan_allowlist`; line/file ignore markers and path ignore rules still exclude lines/files); warnings exit `0` unless `--strict` is passed. `--json` prints the `ScanReport`. Scans honor config `ignore`, directory `.ai18nignore`/`ai18nIgnore` files, scanner-only `scan_ignore`, exact-warning `scan_allowlist`, warning-kind suppression `scan_ignore_kinds` (for example `[go_error_text, go_http_error]`; neither option suppresses errors), and built-in skips. |
| `ain locations [--tag <tag>] [--variable <name>] [--source <text>] [--file <path>] [--json]` | Query the SQLite variable-location index maintained incrementally by `ain update` (disabled with `locations_db: none`). Prints `file:line<TAB>start-end<TAB>tag<TAB>variable<TAB>source` rows (`variable` is the generated variable name or `key:<semantic-key>` for a semantic-key literal row) (or a JSON array with 1-based `line` and 0-based `start_byte`/`end_byte` offsets of the `i18n.VarName` selector or key string literal). Fails with `locations database not found ... (run "ain update" first)` until `update` has created it, or with `locations index is disabled (locations_db: none)` when the index is disabled. |
| `ain watch [--interval <duration>] [--once] [--json]` | Run an initial `update`, then poll scanned Go source files' metadata (path, size, nanosecond mtime) at the interval (default `watch_interval` or `30s`; allowed `100ms..24h`) and run `update` incrementally whenever it changes; `update` reads/hashes/parses only changed files through the incremental index. Prints the update summary per run; stops cleanly on SIGINT/SIGTERM. `--once` runs one update and exits. `--json` emits the same `{messages, usages, vars, added, changed, changed_files, provenance_only, generated}` report as `update --json` (NDJSON, one object per event while watching). Watch uses portable metadata polling (no OS event API), verified on macOS/Linux; Windows binaries are published but Windows watch is not yet tested. |
| `ain status [--json]` | Summarize the manifest path, seed, primary locale, locales, message count, missing counts per locale, and check violations. Informational only: exits `0` even when violations exist (use `ain check` as a CI gate). |
| `ain doctor [--json]` | Read-only diagnostics: manifest/seed/tag/order integrity, duplicate keys/sources/contexts, locale gaps, placeholder/format-verb issues, generated freshness, SQLite index status, and actionable workflow hints. Exits `0` when healthy and `1` when issues are found. |
| `ain migrate <legacy.json> [--dry-run] [--no-generate] [--namespace <name>] [--namespace-from <map.json>] [--scope <scope>] [--mapping-out <path>] [--json]` | Import a legacy nested JSON catalog (`{"ui":{"login":{"submit":"Sign in"}}}` → key `ui.login.submit`). Leaf objects may carry `source`, `translations`, `key`, `context`, `description`, `namespace`, and `scope`. `--namespace-from` maps semantic keys/globs to namespaces, `--scope` supplies a default scope, and `--mapping-out` writes `key -> tag/variable` JSON. Atomic; existing messages with the same key and source are reused. The report includes `mappings` and `source_collisions` (duplicate-source groups with aligned `tags`/`keys`/`contexts`/`namespaces`/`scopes` arrays and differing translations by locale). |
| `ain convert --to <i18n\|json> [--layout bundle\|split] [--strip-tag-prefix <prefix>] [--seed <seed>] [--scope <scope>] [--rename-map <path>] [--replace] [--dry-run] [--json]` | Convert legacy JSON/JSONC locales to `.i18n` (bundle or split) or back, preserving comments and manifest order; optionally strip a legacy tag prefix, adopt a missing legacy seed, assign a default `--scope` to messages with unset scope, and backfill missing semantic keys deterministically. `--rename-map` writes `old_tag -> new_tag/new_variable` JSON for codemods. |
| `ain export [path] [--json]` | Export a complete translation table. Default path is configured `table_output` or `translations.csv`; use `.tsv` for tab-separated output. Columns: `tag`, `variable`, `source`, then every existing locale in sorted order. `--json` prints `{path, rows, locales}`. |
| `ain import <path> [--json]` | Import a CSV or `.tsv` translation table atomically; when translations change, refreshes `go_output` and configured codegen targets so generated comments/outputs stay fresh. `--json` prints `{path, rows, changed, locales, ignored_columns}`. |
| `ain completion <shell>` | Print a shell completion script for `bash`, `zsh`, `fish`, or `powershell` (alias `pwsh`). |
| `ain version [--json]` | Print the version (`--json`: `{name, version, os, arch}`). |
| `ain help [command] [--json]` | Show general or command-specific help. `--json` without a command prints the machine-readable command catalog; with a command it prints `{command, help}`. |

Locale source files can be legacy JSON/JSONC or human-editable `.i18n` (opt in with `--locale-format i18n` / `locale_format: i18n`; existing `.i18n` files auto-detect). Within `.i18n`, the default layout is bundle `all.i18n` (`--locale-layout split` for `<locale>.i18n`). Bundle entries look like `"UNID":` then `  en-US:` / `    "value"` indented syntax with `#` review comments; primary locale is always first and `locale_order` configures the remaining order, while entry/UNID order is deterministic shuffled (SHA-256 of the tag, same across locales) rather than lexicographic or source order. Generated metadata comments default to `metadata_comments: compact`, emitting one single-line `# ai18n key="..." context="..." namespace="..." scope="..." description="..."` comment for every entry carrying any metadata (including backend and unique-source entries); `duplicates` is a legacy alias for `compact` (it no longer limits comments to duplicate-source entries), `all` emits multi-line fields for every metadata entry, and `off` disables them. Generated lines are refreshed from the manifest and filtered when user comments are preserved. `.i18n` strings keep `&`/`<`/`>` literal (no HTML escaping) for human review. Legacy JSON/JSONC locales remain supported; `locale_json` targets emit comment-free JSON runtime artifacts and `locale_json_keyed` emits semantic-key-keyed JSON. Convert existing projects with `ain convert --to i18n --layout bundle --replace`.

## Command details

### `init`

Separate config file options (also see the field table in
[`configuration.md`](configuration.md)):

- `--source-locale` is mandatory; there is no default primary language.
- `--seed` and `--random-seed` are mutually exclusive; both are for deliberate
  separate tag namespaces and print a reset-all-tags warning in human mode
  (`--json` reports `custom_seed` and seed metadata instead). `--seed`
  accepts any non-blank plain seed string without control characters used with handyid Basic mode (surrounding whitespace is trimmed);
  handyid structured seed values (serialized `...HIDSEED1...` form) are rejected. `--random-seed`
  generates a random plain seed string (32 lowercase hex characters) for
  handyid Basic mode. The resolved seed (default, custom, or generated) is
  written to both the config `seed` field and `manifest.json`.
- `--config ai18n.yaml` (or any `.yaml`/`.yml` path) writes YAML instead of
  the default `.ai18n.json`. If an auto-discovered config already exists,
  `init` updates it in its existing format and preserves existing `generate`
  targets and `go_source_dirs`.
- `--go-output none` (or `-`) disables the default Go `MessageKey` file.
- `--locations-db <path>` sets the SQLite variable-location index path
  (default `backend/i18n/locations.sqlite`); `ain update` creates/refreshes
  it.
- `--watch-interval <duration>` sets the default `ain watch` polling
  interval (`100ms..24h`, for example `2s`; default `30s`). Invalid or
  out-of-range values are usage errors (exit `2`).
- Relative paths are stored relative to the project root.
- The command fails if the manifest already exists.

### `new-locale`

Creates `locales/<locale>.json` (or the matching `.i18n` entry/file) with one
empty entry per manifest tag. Useful up front (so every new message is
scaffolded everywhere) or before exporting a table that should include a new
locale column. Passing an existing locale or an invalid locale tag fails.
With `.i18n` bundle layout and a manifest that has no messages yet, there are no
tags to scaffold and the bundle cannot encode a zero-message locale, so the
command fails with a clear error; add a message first or use split layout.
`--json` reports `{locale, path, format, layout}`.

You can skip `new-locale` and let `ain add --translation <locale>=<text>`
create the locale file automatically.

### `add`

Flags:

| Flag | Meaning |
| --- | --- |
| `--translation <locale>=<text>` | Set a translation for any additional locale. Repeatable. The locale file is created if missing. Passing the primary locale is an error; an empty value (`locale=`) is rejected as `translation text is required`. |
| `--file <path>` | Read the source message from a UTF-8 file (path resolved against the current working directory). |
| `--stdin` | Read the source message from standard input. Positional `-` does the same. |
| `--interactive` | Prompt for the source message on standard input. |
| `--no-prompt` | Never prompt for missing translations after adding (for scripts, CI, and terminal sessions that do not pass `--translation`). |

Exactly one input mode must be provided. `add` is idempotent by canonical
source: adding an existing source returns its existing tag and does not
allocate a new slot. A message's tag and variable name are derived from the
first addition; renaming the source text means adding a new message.

On a terminal, when no `--translation` value is supplied and the source was not
entered with `--interactive`, `add` prompts for missing translations of
existing locales; pressing enter skips a locale. Pass `--no-prompt` to never
prompt; stdout/stderr that are not a terminal, `--json`, and `--dry-run` also
never prompt.

Print output:

```text
$ ain add "Hello World" --translation zh-CN="你好世界"
ai18n: added message DrFj "Hello World" variable=EN_DrFj_hello_world
  Go usage: i18n.M(i18n.EN_DrFj_hello_world)
  metadata: key="hello_world"
ai18n: set zh-CN translation for DrFj
```

```text
$ ain add "Welcome, {name}" --translation zh-CN="欢迎，{name}"
ai18n: added message JF34 "Welcome, {name}" variable=EN_JF34_welcome_name
  Go usage: i18n.M(i18n.EN_JF34_welcome_name)
  metadata: key="welcome_name"
ai18n: set zh-CN translation for JF34
```

Adding an existing source prints:

```text
ai18n: existing message DrFj "Hello World" variable=EN_DrFj_hello_world
```

Examples:

```bash
# Positional source plus repeated translations
ain add "Thank you" \
  --translation ja-JP="ありがとう" \
  --translation fr-FR="Merci" \
  --translation it-IT="Grazie" \
  --translation de-DE="Danke"

# Source text from a file or stdin
ain add --file messages/error-copy.txt --translation es-ES="Error al guardar los cambios"
printf 'Export completed\n' | ain add - --translation ko-KR="내보내기 완료"

# Prompt for the source and any missing translations
ain add --interactive
```

Source text is preserved exactly: positional arguments keep leading/trailing whitespace; `--file`, `--stdin`, and `-` drop one trailing line ending added by editors/pipes unless `--exact` is passed. Semantic metadata flags: `--key` (stable unique key from `A-Za-z0-9_.:/-`; used for variable names and key maps), `--context` (disambiguates identical source text), `--description`, `--namespace`, and `--scope` (`frontend`, `backend`, or `shared`). Duplicate source text requires a distinct `--key` or `--context`; ambiguity errors list existing choices.

Batch items may also select an existing message by `tag`/`unid` (or `tag` in NDJSON) to update translations/metadata without repeating source/key. Batch and preview flags: `--batch-file <path>` accepts a strict JSON array or NDJSON of `{source, key, context, description, namespace, scope, translations}` objects and writes manifest/locales/codegen once (atomic on any error); `--dry-run` previews tags/variables without writing; `--no-generate` skips configured codegen targets; `--no-prompt` disables interactive translation prompts; `--json` prints `MessageInfo`/`AddBatchReport` JSON.

Any locale passed to `--translation` is validated before anything is written.
Invalid translations (fmt verb or `{placeholder}` count/order mismatches, or
the `en*` CJK rule) fail with `invalid <locale> translation: ...`; passing the
primary locale fails with `cannot add a translation for the primary locale
<locale>`. For `--batch-file` migrations (for example converting legacy
JSON/tables), omit the primary/source locale from each item's `translations`
map (or strip the source-locale column): the manifest source itself fills the
primary locale, and including it fails the whole atomic batch.

### `set`

```bash
ain set <locale> --source "Canonical source" --text "Translation"
ain set <locale> --source "Month" --context "budget table" --text "预算月"
ain set <locale> --key budgets.month --text "预算月" --json
```

Writes one entry to an existing locale file and refreshes configured codegen
targets (`locale_json`, runtime/markdown outputs, etc.) so generated freshness
stays valid immediately. The source must exactly match a manifest message, the
locale file must exist (`new-locale` or `add --translation` creates it), and
the translation must pass validation. For a single missing item this is faster
than a table round-trip:

```bash
ain missing
ain set fr-FR --source "Welcome, {name}" --text "Bienvenue, {name}"
ain check
```

### `doctor`

```bash
ain doctor
ain doctor --json
```

Human-oriented read-only diagnostics: manifest metadata, catalog counts, locale list, SQLite index presence, violations, and hints. Useful before/after migration or when an agent hits a confusing catalog state.

### `migrate`

```bash
ain migrate legacy-en.json --namespace legacy --dry-run
ain migrate legacy-en.json --namespace legacy
ain migrate legacy-en.json \
  --namespace-from namespaces.json --scope frontend \
  --mapping-out migration-map.json --json
```

Nested JSON keys become dotted semantic keys; existing same-key/same-source messages are reused, making reruns idempotent. The migration is atomic and validates all entries before writing. `--namespace-from <map.json>` accepts a JSON object mapping exact semantic keys or `path.Match` globs to namespaces (for example `{"admin.*":"admin","common.*":"common"}`); explicit leaf namespaces win. `--scope frontend|backend|shared` applies to entries without an explicit leaf scope. `--mapping-out <path>` writes a machine-readable `{schema_version, key_to_tag, key_to_variable, mappings}` file for codemods; `--json` includes `mappings` and `source_collisions` in the `AddBatchReport` (`source_collisions` groups duplicate source strings—including existing catalog messages that collide with migrated keys—with `tags` sorted and parallel `keys`/`contexts`/`namespaces`/`scopes` arrays aligned to `tags`, plus per-locale `conflicts` carrying distinct translation values). Use `ain add --batch-file` with NDJSON leaf objects (`namespace`/`scope`/`context`/`translations`) when per-module metadata is available directly.

### `convert`

```bash
ain convert --to i18n --layout bundle --seed legacySeed --strip-tag-prefix m_ --replace
ain convert --to i18n --layout split --replace --rename-map rename-map.json
ain convert --to json --replace
```

Converts locale sources losslessly while preserving JSONC/`.i18n` comments and manifest order, optionally strips a legacy tag prefix (`--strip-tag-prefix` defaults to the manifest `tag_prefix`), adopts a missing legacy seed (`--seed`), assigns a default `--scope` (`frontend`/`backend`/`shared`) to messages with unset scope, backfills missing semantic keys (deterministic source-slug keys with collision suffix), and updates the project config/generated outputs. `--rename-map <path>` (relative to the project root) writes `{schema_version, source_locale, stripped_tag_prefix, tag_map, mappings:[{old_tag,new_tag,key,source,new_variable}]}` after a non-dry-run conversion for mechanical identifier codemods.

### `update`

Refreshes the manifest `locations` from Go source usages, scaffolds missing
tags in existing locale files (the primary locale is filled with the canonical
source; other locales get empty strings), regenerates `go_output` plus every
configured `generate` target, and incrementally refreshes the SQLite
variable-location index (default `backend/i18n/locations.sqlite`; override
with `locations_db` or `init --locations-db`). `--json` reports
`{messages, usages, vars, added, changed, changed_files, provenance_only, generated}`; `generated` lists the resolved
output paths written by this update. The refresh compares each
scanned Go file's `size` and nanosecond `mtime_ns` with `indexed_files`: when
both match, the stored `message_locations` rows are reused without reading the
file—unless the `index_meta.semantic_keys` fingerprint (manifest semantic
keys + tag/source mapping + extraction version) is missing or changed, which
forces one full reparse of all scanned files. Otherwise the file is read and
hashed with SHA-256: an unchanged hash is a metadata-only change and keeps the
rows while updating metadata; changed or new content is parsed with the Go AST
and replaces that file's rows. Deleted files' rows and `indexed_files` entries
are removed. Unknown variables/keys are validated before the database commit,
so a failure never leaves a partial index. Project `ignore` patterns and directory-level `.ai18nignore` /
`ai18nIgnore` files exclude paths from scanned Go sources, and configured
generated output paths (`go_output` + every `generate[].output`) are always
excluded automatically. It never changes the seed or existing tags. `ain add` refreshes generated files but does not sync
the SQLite index; run `update` before `ain locations`. Output summary
(followed by one line per generated `generate` target):

```text
ai18n: updated manifest messages=2 usages=2 vars=2 new_tags=map[] changed=1
ai18n: generated react interface -> /path/to/frontend/src/i18n/messages.ts
ai18n: generated vue interface -> /path/to/frontend/src/i18n/messages.ts
```

Pass `--quiet` to print only the summary line (useful when many per-namespace
targets would otherwise produce a long target listing):

```text
ai18n: updated manifest messages=2 usages=2 vars=2 new_tags=map[] changed=1
```

`--quiet --json` is supported and emits the compact structured report
(`messages`, `usages`, `vars`, `added`, `changed`, `changed_files`,
`provenance_only`) without the `generated` array. `--json` alone emits
`{messages, usages, vars, added, changed, changed_files, provenance_only, generated}`.
When every changed file differs only in its provenance version header, the
human summary appends ` (provenance version header only)`.

### `check`

Runs the full validation pipeline (see
[`technical.md`](technical.md#validation-engine)) and exits `1` when any
violation exists. On success it prints one summary line:

```text
ai18n: ok locales=en-US,fr-FR,it-IT,ja-JP,ko-KR,zh-CN messages=2 vars=2 usages=2 unused_entries=0
```

On failure it prints up to 80 violations to standard error:

```text
ai18n: FAIL (2)
  - locale zh-CN missing tag DrFj ("Hello World")
  - messages_gen.go is stale or missing (run "ain update")
hint: run 'ain missing' to list untranslated sources, then 'ain set <locale> --source "<Source>" --text "<translation>"'
```

Unused messages are counted in `unused_entries` (JSON `unused`) but do not fail
validation unless `unused_threshold` / `--max-unused` is configured. When
`frontend_source_dirs` is configured, the summary also prints
`frontend_usages=... frontend_dynamic_usages=... frontend_used=... used=...`;
exact known semantic keys inside ordinary string literals (dynamic metadata)
mark messages used without producing unknown-key violations. Configured
generated output paths are skipped by Go source discovery and frontend usage
scanning automatically (so generated files under source directories do not
self-scan), while generated-file freshness is still verified separately.

### `generate`

Without `--language`, regenerates the Go `MessageKey` output (when enabled)
and every configured `generate` target. With `--language <lang> --out <path>`
(or `--output <path>`), generates one interface at a path relative to the
project root, without editing the config. The default `go_output`
`messages_gen.go` emits a minimal `MessageKey` type automatically when no
`go_runtime` target and no other non-test `.go` file in the same package (a
handwritten or already-generated runtime) defines one; pairing it with
`go_runtime` provides `M`/`Text`/`Source`/translation helpers without duplicate
type declarations. `--package`, `--namespace`,
`--class`, `--locale`, and `--template` apply to the targets listed in the
command table above; `--message-namespace` (comma-separated names/globs),
`--message-scope` (`frontend`, `backend`, `shared`; keeps messages with that scope or `shared`, unset excluded),
and `--message-keys` (comma-separated semantic-key/tag exact values or
`path.Match` globs; `*` = all) or `--message-keys-file <path>` (UTF-8 text file
relative to the project root; one or more comma-separated patterns per line,
trimmed, with blank and `#` lines ignored; an empty pattern list fails with
`message_keys_file <path> contains no patterns`) filter messages before
rendering. `--message-keys` and `--message-keys-file` are mutually exclusive
(passing both is a usage error, exit `2`); config targets use `message_keys`
(comma-separated string or YAML/JSON string list) or `message_keys_file`, also
mutually exclusive. Filters combine with AND; a key pattern matches a message's
semantic key or its stable tag. For example, `locale_json_keyed` with
`--message-namespace core --message-scope frontend --message-keys "entry.*,core.login"`
emits an entry subset of `core` without moving keys out of the namespace; long
exact allowlists can use `message_keys_file` (editing it marks generated
outputs stale until `update`/`generate`).
Every generated file is deterministic and can be checked for freshness by
`ain check`. Generated message order is deterministic shuffled (SHA-256 of the
stable tag), not lexicographic or source-sorted: the same catalog entries keep
the same relative order across all languages/locales and across regenerations
(`manifest.json` slot order and `messages_gen.go` variable order remain
manifest order). `locale_json`/`locale_json_keyed` JSON objects and
`namespace_manifest` nested locale maps use this shuffled order; `locale_hashes`
remain canonical sorted bytes. Generated message comments for `go_output` and
every target that emits comments include a `Translations: en-US="...";
zh-CN="..."` suffix listing the primary source and every locale translation
(locale order: primary, `locale_order`, then sorted) so IDE hover shows all
languages. See [`codegen.md`](codegen.md) for namespace/scope/key filters,
`key_map`, `namespace_manifest` locale slices, `locale_json_keyed`, and
runtime helpers. Generated JSON targets
(`locale_json`, `locale_json_keyed`, `namespace_manifest`) keep `&`, `<`, `>`
literal (no HTML escaping), consistent with canonical `ai18n-cjson-v1` inputs.
A YAML/JSON `message_keys` list must be non-empty (`message_keys must not be an
empty list`); omit it or use an empty string for no filter.

```bash
ain generate
ain generate --language react --out frontend/src/i18n/messages.ts
ain generate --language php --out app/I18n/Messages.php \
  --namespace 'App\I18n' --class Messages
```

### `missing`

Prints one `locale<TAB>tag<TAB>source` line per untranslated or empty entry.
If nothing is missing, standard output is empty and standard error prints a
summary. `--json` prints:

```json
[
  { "locale": "zh-CN", "tag": "DrFj", "source": "Hello World" }
]
```

The summary line on standard error is:

```text
ai18n: 1 missing translation(s); set with: ain set <locale> --source "<Source>" --text "<translation>"
```

### `scan`

Scans source files under `scan_dirs` (default: the project root) for
hardcoded user-facing text. Findings have one of two severities:

- **error** — a definite raw `i18n.M("literal")` call (`kind:
  raw_i18n_literal`). Reported errors exit `1`; `scan_ignore_kinds` and
  `scan_allowlist` cannot suppress them (line/file ignore markers and path
  ignore rules still exclude lines/files as usual).
- **warning** — suspected hardcoded user-facing text. Warnings exit `0` unless
  `--strict` is passed. Kinds: `jsx_text`, `jsx_attribute`,
  `js_string_assignment`, `js_dialog`, `js_toast_message`, `go_error_text`,
  `go_http_error`, `go_response_message`, `python_error_text`,
  `python_http_error`, `python_response_message`.
  Inner text of HTML/JSX `<code>`/`<pre>` elements is skipped by default (for
  example `<code>POST</code>` is treated as code, not copy). Use config
  `scan_ignore_kinds` to suppress selected warning kinds (for example Go
  backend error-text noise during `--strict`) and `scan_allowlist` for exact
  app-specific labels (status enums, brand names); errors cannot be suppressed
  by `scan_ignore_kinds`/`scan_allowlist` (ignore markers/path rules can still
  exclude lines/files).

Text output starts with a summary line and one two-space-indented
`file:line: severity: [kind] message "text" (bytes start-end) (suggest: ...)`
line per finding:

```text
ai18n: scan files=3 errors=1 warnings=3 ignored=0
  src/main.go:4: error: [raw_i18n_literal] raw i18n.M("literal") call; use a generated MessageKey variable "i18n.M(\"Hello there\")" (bytes 29-53) (suggest: use a generated message variable such as i18n.M(i18n.EN_...))
  src/App.tsx:1: warning: [jsx_attribute] potential hardcoded user-facing text "Save changes" (bytes 17-29) (suggest: ain add "Save changes")
  src/App.tsx:1: warning: [jsx_text] potential hardcoded user-facing text "Submit now" (bytes 36-46) (suggest: ain add "Submit now")
  src/app.py:2: warning: [python_error_text] potential hardcoded user-facing text "Payment failed" (bytes 22-36) (suggest: ain add "Payment failed")
```

`--json` prints the `ScanReport` (`start_byte`/`end_byte` are 0-based byte
offsets of the captured value in the file):

```json
{
  "root": ".",
  "files": 3,
  "errors": [
    {
      "severity": "error",
      "file": "src/main.go",
      "line": 4,
      "start_byte": 29,
      "end_byte": 53,
      "kind": "raw_i18n_literal",
      "text": "i18n.M(\"Hello there\")",
      "message": "raw i18n.M(\"literal\") call; use a generated MessageKey variable",
      "suggestion": "use a generated message variable such as i18n.M(i18n.EN_...)"
    }
  ],
  "warnings": [],
  "ignored": 0
}
```

Supported source extensions are `.go`, `.js`, `.jsx`, `.ts`, `.tsx`, `.mjs`,
`.cjs`, `.vue`, and `.py`; test files (`*_test.go`, `*.test.*`, `*.spec.*`),
`*.min.js`, `*.min.css`, `*.d.ts`, files containing `Code generated by
ai18n` in the first 2 KiB, `_pb.ts`/`_pb.js` generated protocol files, Go files
with the standard `// Code generated ... DO NOT EDIT.` header before the
package clause (for example protobuf, Connect, or sqlc outputs), and configured
generated output paths (`go_output` plus every `generate[].output`) are
skipped. Config `generated_file_patterns` adds `path.Match` globs (base name or
root-relative path) skipped by both `ain scan` and `frontend_source_dirs`
scanning for other generated outputs. Date/time placeholder tokens (`YYYY-MM-DD`, `MM/YY`, `HH:mm`,
`YYYY年MM月`, and similar) in JSX/Vue text or string attributes are not
reported as hardcoded copy. Directories named with a leading dot plus
`node_modules`, `vendor`, `dist`, `build`, `bin`, `tmp`, `testdata`, `tests`,
`test`, `__tests__`, `fixtures`, `coverage`, `i18n`, `locales`, `__pycache__`,
`.next`, and `.nuxt` are skipped. Configured generated outputs are excluded
automatically before header/ignore rules, so generated Vue runtime/key_map/
locale JSON or template outputs under a source directory never self-scan. Paths
matching project config `ignore`, layered directory
`.ai18nignore`/`ai18nIgnore` files (gitignore-like; see
[`configuration.md`](configuration.md#ignore-rules)), or scanner-only
`scan_ignore` are skipped; ignore files themselves are never scanned. To
ignore findings:

- add `ai18n-ignore` in a comment on the line (or the line immediately before);
- add `ai18n-ignore-file` anywhere in the first 2 KB of a file;
- list relative paths, directory prefixes, `path.Match` globs, or a trailing
  `/**` tree pattern in the config's `scan_ignore` (scanner-only), or use
  `ignore` / directory ignore files to exclude paths from scanning, Go source
  discovery, the SQLite index, and `watch` together. An optional
  `frontend/src/i18n/**` ignore entry can exclude broader ad-hoc generated
  trees; configured `generate` outputs are already skipped automatically.

`ignored` counts files skipped by `scan_ignore` or `ai18n-ignore-file` and
findings suppressed by `ai18n-ignore` markers, `scan_allowlist` exact texts,
or `scan_ignore_kinds` warning kinds. Files pruned by `ignore`, directory
ignore files, or built-in directory/file skips are not counted in `ignored`. Warnings are heuristic (the scanner only matches known
UI/error/message patterns) and meant for human or agent triage; `ain check`
remains the fail-closed catalog gate.

### `locations`

Queries the SQLite variable-location index maintained incrementally by
`ain update` (default `backend/i18n/locations.sqlite`; config
`locations_db`). The index is limited to scanned Go sources that pass
`ignore` and directory ignore rules and automatically excludes configured
generated output paths (`go_output` plus every `generate[].output`). Each row
maps a manifest message tag,
generated variable name (or `key:<semantic-key>` for a recognized semantic
key string literal; distinctive dotted/delimited keys match anywhere in
i18n-importing Go files, while simple-word keys need lookup-call or key-field
context), and source text to a file, 1-based line number, and
exact 0-based `[start_byte, end_byte)` byte offsets of the full
`i18n.VarName` selector expression or key literal so an agent can edit the
reference directly. Text output writes rows to standard output and a count to standard
error:

```text
$ ain locations
backend/server/handler.go:13	374-412	DrFj	EN_DrFj_hello_world	Hello World
backend/server/handler.go:18	583-611	JF34	EN_JF34_welcome_name	Welcome, {name}
ai18n: 2 location(s)
```

Filters (combinable): `--tag` and `--variable` match exactly (for a semantic-key
row pass its `variable` label `key:<semantic-key>`); `--source` and `--file`
match substrings. Rows are ordered by `file`, `line`, `start_byte`,
then `tag`. `--json` prints an array of
`{ "tag", "variable", "source", "file", "line", "start_byte", "end_byte" }`
objects (`[]` when no rows match):

```json
[
  {
    "tag": "JF34",
    "variable": "EN_JF34_welcome_name",
    "source": "Welcome, {name}",
    "file": "backend/server/handler.go",
    "line": 18,
    "start_byte": 583,
    "end_byte": 611
  }
]
```

If `ain update` has not created the database yet, the command exits `1` with
`locations database not found: <path> (run "ain update" first)`. The index is
not available in WebAssembly builds.

### `watch`

Polls scanned Go source files for metadata changes and runs `update` whenever
the metadata changes. The first update runs immediately; each tick fingerprints
the scanned files by path, size, and nanosecond modification time without
reading file content (respecting `ignore` and directory ignore files). When
the fingerprint changes, `update` runs again (incrementally refreshing the
SQLite index for changed files, manifest locations, and all generated files)
and prints:

```text
ai18n: updated manifest messages=2 usages=2 vars=2 new_tags=map[] changed=1
```

- `--interval <duration>` overrides the polling interval (default: config
  `watch_interval` or `30s`; allowed `100ms..24h`). Invalid or out-of-range
  values are usage errors (exit `2`).
- `--once` runs one update and exits instead of watching.

Platform behavior: `watch` uses metadata polling rather than fsnotify/inotify
events (like air's `poll = true` fallback), so it does not depend on OS event
propagation across Docker Desktop or WSL2 `/mnt/c` boundaries. macOS and Linux
are verified; **Windows is not yet tested** — Windows binaries are built and
published, and the same polling code path is expected to work, but please
report any issues and use `ain update`/`ain check` as fallbacks. On WSL2,
prefer a native ext4 directory such as `~/project` when possible.

The command stops cleanly on SIGINT/SIGTERM. `--json` emits the
`{messages, usages, vars, added, changed, changed_files, provenance_only, generated}` object for `--once`, or one JSON
object per update line (NDJSON) while watching. Inside `update`, unchanged files
(same size and nanosecond mtime) reuse stored rows without reading content
when the semantic-key/tag/source fingerprint matches; a missing/changed
fingerprint forces a full reparse. Changed files are read and SHA-256-checked
before any re-parse, so mtime-only changes keep rows and update metadata. Because polling compares only
metadata, an edit that preserves both file size and nanosecond mtime is not
observed until the metadata changes; `ain check` remains a full independent
AST scan.

### `status`

Prints catalog health: manifest path, seed, primary locale, available locales,
message count, missing counts per locale, and the check result. It is
informational and exits `0` even with violations. `--json` emits:

```json
{
  "root": ".",
  "config": ".ai18n.json",
  "manifest": "backend/i18n/manifest.json",
  "seed": "ai18n",
  "seed_display": "ai18n",
  "seed_kind": "plain",
  "seed_profile": "basic",
  "seed_min_length": 4,
  "seed_max_length": 12,
  "seed_checksum": false,
  "seed_readability": false,
  "seed_cryptographic": false,
  "generator_version": "v1.1.1",
  "generator_version_source": "cli",
  "cli_version": "v1.1.1",
  "generated_version_pinned": false,
  "primary_locale": "en-US",
  "locales": ["en-US", "zh-CN"],
  "messages": 2,
  "missing": {},
  "missing_total": 0,
  "violations": [],
  "ok": true
}
```

`config` is omitted when the config file does not exist; `missing` maps each
locale with missing entries to its count. `generator_version` is the effective
provenance version written to generated headers, `generator_version_source` is
`config:generated_version`, `cli`, or `default`, `cli_version` is the running
CLI binary version, and `generated_version_pinned` is true when the version is
pinned by config.

### `export` and `import`

`ain export [path]` writes the full translation table (CSV by default; TSV
for a `.tsv` path). The default path is the configured `table_output` or
`translations.csv`. `ain import <path>` applies table edits atomically.
Columns, edit rules, batching, and an AI-agent prompt are in
[`translation-tables.md`](translation-tables.md).

```text
ai18n: exported table translations.csv rows=2 locales=en-US,fr-FR
ai18n: imported table translations.csv rows=2 changed=1 locales=en-US,fr-FR
```

If an imported table contains columns that are not existing locales, they are
ignored and reported: `ignored_columns=one,two`.

With `--json`, `export` prints `{"path": "...", "rows": 2, "locales": [...]}`
and `import` prints
`{"path": "...", "rows": 2, "changed": 1, "locales": [...], "ignored_columns": [...]}`
with empty arrays serialized as `[]`.

### `completion`

Prints a shell completion script to standard output. Supported shells:
`bash`, `zsh`, `fish`, `powershell` (alias `pwsh`).

```bash
# bash
source <(ain completion bash)

# zsh
ain completion zsh > "${fpath[1]}/_ain"

# fish
ain completion fish | source

# PowerShell
ain completion powershell | Out-String | Invoke-Expression
```

### `version` and `help`

`ain version` prints the version; `ain version --json` prints
`{"name":"ai18n","version":"...","os":"...","arch":"..."}`. `ain help` shows
general help; `ain help <command>` shows command-specific help. Both the root
help and command help include concise runnable examples. `ain help --json`
prints the machine-readable command catalog:

```json
{
  "name": "ai18n",
  "version": "...",
  "usage": "ai18n <command> [flags] [args]",
  "commands": [{"name": "init", "summary": "..."}],
  "global_flags": ["--root <dir>", "--config <path>", "-h, --help", "--version"],
  "examples": ["ain init --source-locale en-US --locale-format i18n --locale-layout bundle"]
}
```

`ain help <command> --json` prints `{"command":"<name>","help":"..."}`.

## JSON reports

Machine-readable output is available for every subcommand except `completion`
(see [Machine-readable output](#machine-readable-output---json) for stream,
prompt, and error conventions):

- `ain init --json`: init report with `source_locale`, `config`, `manifest`,
  `locales`, `go_output` (resolved path or `none`), full `seed`, `seed_display`,
  `seed_kind`, `seed_profile`, `seed_min_length`, `seed_max_length`,
  `seed_checksum`, `seed_readability`, `seed_cryptographic`, and `custom_seed`.
- `ain new-locale --json`: `{locale, path, format, layout}`.
- `ain add --json` / `add --batch-file ... --json`: `MessageInfo` or
  `AddBatchReport`.
- `ain set --json`: `{locale, key?, tag?, source?, context?, text, updated}`.
- `ain update --json`: `{messages, usages, vars, added, changed, changed_files, provenance_only, generated}`; with `--quiet --json`, the same object without `generated`.

- `ain generate --json`: `{generated: [...], language?}`.

- `ain check --json`:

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
    "stale_locations": 0,
    "generator_version": "v1.1.1",
    "violations": []
  }
  ```

  `ok` is `true` exactly when `violations` is empty; `violations` is always an
  array (`[]` when valid). `usages` is the legacy name for Go usage locations
  and equals `go_usages` (frontend counts are reported separately as
  `frontend_usages`/`frontend_dynamic_usages`/`frontend_used`; do not treat
  `usages` as total frontend+backend usage). `stale_locations` is always present and counts stale
  manifest location violations (`0` when none). `generator_version` reports the
  effective provenance version used for generated headers. Freshness checking
  intentionally compares generated files after masking the provenance
  `version=` token, so generated files carrying a different generator version
  pass `check` while any body change still fails. `used` counts messages
  referenced by Go locations or frontend scanning; `frontend_usages`,
  `frontend_dynamic_usages`, and `frontend_used` are omitted when zero
  (`omitempty`). `frontend_used` counts distinct frontend-visible messages
  (`frontend`, `shared`, or unset scope) referenced in frontend sources
  (including dynamic string metadata); `frontend_dynamic_usages` counts exact
  known frontend-visible semantic-key string literal occurrences outside
  static calls. Backend-only messages are excluded from the frontend
  identifier/key maps, so they neither count as frontend usages nor mask
  violations; a static call such as `t("backend.only.key")` still reports
  `unknown frontend message key`. `conflict_counts` is included when conflicts
  exist, with keys `duplicate_key`, `duplicate_source_or_context`,
  `placeholder_mismatch`, and `fmt_verb_mismatch`. The command still
  exits `1` when violations exist.

- `ain migrate --json`: `AddBatchReport` with `total`, `added`, `existing`,
  `translations`, `items`, `mappings`, and `source_collisions` (each group has
  `source`, `count`, sorted `tags`, parallel `keys`/`contexts`/`namespaces`/
  `scopes` arrays aligned to `tags` with `""` for empty values, and `conflicts`
  with locale, values, tags).

- `ain missing --json`: array of
  `{ "locale": "...", "tag": "...", "source": "..." }` objects (`[]` when
  nothing is missing).

- `ain status --json`: the status object shown above (`ok` is
  `len(violations) == 0`); always includes full `seed`, short `seed_display`,
  and decoded `seed_kind`/`seed_profile`/`seed_min_length`/`seed_max_length`/
  `seed_checksum`/`seed_readability`/`seed_cryptographic` (always false in
  Basic mode; default short seed `"ai18n"`: plain/basic/4–12). Human
  `status` shows `profile=<profile>` (`basic` for valid seeds; `invalid` when
  the seed is invalid) on its manifest/seed line.
- `ain doctor --json`: the `DoctorReport` object (`ok`, metadata counts,
  locale list, violations, hints, full `seed`, short `seed_display`, the same
  decoded seed diagnostics, and version provenance fields `generator_version`,
  `generator_version_source`, `cli_version`, `generated_version_pinned`; fields
  are always present, even for short seeds). When `generated_version` is pinned
  to a value differing from the running CLI binary version, `hints` includes a
  reminder to bump the pin on release upgrades. Human `doctor` shows
  `profile=<profile>` on its schema line.
- `ain init` human output includes `profile=basic` after the concise seed
  display; all catalog seeds use handyid Basic mode.

- `ain scan --json`: the `ScanReport` shown above (`errors` and `warnings`
  arrays of finding objects; `ignored` is a count). The command still exits
  `1` when `errors` is non-empty, or when `--strict` is passed and `warnings`
  is non-empty.

- `ain locations --json`: array of
  `{ "tag", "variable", "source", "file", "line", "start_byte", "end_byte" }`
  rows (`[]` when none match).

- `ain export --json`: `{path, rows, locales}`;
  `ain import --json`: `{path, rows, changed, locales, ignored_columns}`.

- `ain watch --json` (and `--once --json`): update report
  `{messages, usages, vars, added, changed, changed_files, provenance_only, generated}` per event (NDJSON while
  watching).

- `ain version --json`: `{name, version, os, arch}`;
  `ain help --json`: command catalog; `ain help <command> --json`:
  `{command, help}`.

- `ain search --json`: array of `SearchResult` rows (`tag`, `unid`,
  `variable`, `source`, optional `key`/`context`/`namespace`, `match_kind`
  (`manifest` or `translation`), plus `locale` and `text` for translation
  matches).
- `ain convert --json`: conversion report (`to`, optional `layout`, `dry_run`,
  `messages`, `locales`, optional `stripped_tag_prefix`, `adopted_seed`,
  `seed`, `assigned_scope`, `rename_map` path, `outputs`, and `removed`). The
  tag map itself is written to the file passed to `--rename-map`.

## Agent and automation workflows

The CLI is designed for both humans and coding agents: explicit commands,
predictable exit codes (`0` success, `1` operation/validation failure, `2` usage
error), JSON output on stdout with diagnostics on stderr, and no interactive
prompts when `--json` is used or stdin is not a terminal. Concise examples:

```bash
# Discover commands and flags without parsing prose.
ain help --json
ain help scan --json

# Initialize, add messages from a file/stdin/batch, and update outputs.
ain init --source-locale en-US --locale-format i18n --locale-layout bundle --json
printf 'Save changes\n' | ain add - --key save_changes --no-prompt --json
ain add --batch-file messages.json --json
ain update --json

# Inspect and gate work in scripts.
ain missing --json
ain check --json          # exits 1 on violations; stdout is still JSON
ain scan --strict --json  # exits 1 on reported errors or warnings
ain doctor --json

# Export/import tables and run one-shot watch updates.
ain export translations.csv --json
ain import translations.csv --json
ain watch --once --json

# Generate one interface or all configured targets.
ain generate --language typescript --out frontend/src/i18n/messages.ts --json
ain generate --json

# Pipe JSON into another tool (for example jq) and inspect version/platform.
ain version --json
ain status --json | jq '.missing_total'
```

## Troubleshooting

| Symptom | Cause and fix |
| --- | --- |
| `--source-locale is required for init` / `primary locale is required` | `ain init` has no default primary language. Pass `--source-locale <locale>`, for example `--source-locale en-US` or `--source-locale ja-JP`. |
| `config file not found` | An explicit `--config` path does not exist, or it is relative to the wrong `--root`. Fix the path or run `ain init --source-locale <locale>`. Without `--config`, commands auto-discover `.ai18n.yaml`, `.ai18n.yml`, `ai18n.yaml`, `ai18n.yml`, `.ai18n.json`, then `ai18n.json`. |
| `open .../manifest.json: no such file or directory` | The project has no catalog yet. Run `ain init --source-locale <locale>` from the project root (or pass `--root`). |
| `manifest already exists` | `init` refuses to overwrite an existing manifest. Use `update`/`add` on the existing catalog, or remove the old manifest deliberately before re-initializing. |
| `--seed and --random-seed cannot be used together` | The two custom seed options are mutually exclusive. Pick one: `--seed <seed>` for an explicit plain seed, or `--random-seed` for a generated random plain seed. Omit both to use the stable default `ai18n`. |
| `--seed must not be empty` | `--seed` was passed with a blank value. Provide a seed containing non-whitespace, use `--random-seed`, or omit both for the default `ai18n`. |
| `unknown field` / `field ... not found in type core.Config` / invalid YAML or JSON in config | Both YAML (`.yaml`/`.yml`) and JSON configs are strict; fix the misspelled field name or syntax. Discovery order is `.ai18n.yaml`, `.ai18n.yml`, `ai18n.yaml`, `ai18n.yml`, `.ai18n.json`, `ai18n.json`; `--config` overrides it. |
| `invalid config ...` | Malformed JSON/YAML or an invalid field value (for example a bad locale tag, empty `go_source_dirs`/`scan_dirs`/`ignore`/`scan_ignore` entry, invalid or out-of-range `watch_interval`, `go_skip_dirs` entry containing `/` or `\`, or a `generate` entry missing `language`/`output`). Fix the file at the path shown. |
| `ignore[<n>]: pattern must not be empty` / `scan_ignore[<n>]: pattern must not be empty` | An entry in the config `ignore` or `scan_ignore` array is blank. Remove it or provide a non-empty pattern. |
| Ignored file still reported, or an expected file missing from `locations` / manifest locations | Configured generated output paths (`go_output` + every `generate[].output`) are always excluded from Go source discovery, frontend scanning, `ain scan`, and the location index/watch, even under scanned source directories; freshness checks still verify them. For other paths, check precedence: project `ignore` patterns (relative to the project root) apply first, then `.ai18nignore`/`ai18nIgnore` files from the project root down to the file's directory, with later matches and `!` rules winning. A `!` rule cannot re-include a file whose parent directory is ignored (ignored directories are skipped). `scan_ignore` affects only `ain scan`; built-in Go/scanner skips still apply. |
| `ain watch` does not notice an edit | Watch polls metadata (path, size, nanosecond mtime). An edit that preserves both size and mtime is not observed until metadata changes; run `ain update` or change the file again, and use `ain check` for full AST validation. On WSL2, prefer native ext4 paths over `/mnt/c`; Windows watch is built but not yet tested. |
| `--watch-interval must be a duration` / `--interval must be a duration in 100ms..24h` / `watch_interval: watch interval ... out of range` | A watch interval is not a valid Go duration or falls outside `100ms..24h` (for example `1ms` or `48h`). Use a value such as `500ms`, `2s`, `30s`, or `5m`. |
| `unsupported config schema_version ... (expected 1)` | The config's `schema_version` is not `1`. Set it to `1`. |
| `configured source_locale ... does not match manifest` | Config and manifest disagree. Use the primary locale recorded by `init`, or reinitialize intentionally before first use. |
| `no primary locale configured` | The manifest has no primary locale. Run `ain init --source-locale <locale>` first. |
| `invalid locale tag ...` | Locale tags use `-` separators: a 2–3 letter primary language subtag followed by optional 1–12 character alphanumeric subtags (`en-US`, `zh-Hans-CN`, `ar`). `_` is not part of the tag syntax. |
| `cannot add a translation for the primary locale` | You passed `--translation` for the primary locale itself. Omit that locale; the primary locale is filled with the canonical source automatically. |
| `locale <locale> does not exist (create it with "ain new-locale <locale>")` / `locale <locale> does not exist` | `ain set` only writes to an existing locale file. Create it with `ain new-locale <locale>`, or let `ain add --translation <locale>=<text>` create it. |
| `source message not found: "..."` | `ain set --source` must exactly match a manifest message. Check `ain missing` or the manifest; the error prints a copy-pastable `ain add "..."` command. |
| `no generate targets configured` / `no generate targets configured in ...` | The config has no `generate` list and (where applicable) no enabled `go_output`. Add targets to the config or pass `--language <lang> --out <path>`. |
| `--out is required with --language` | When generating one interface, pass both `--language <lang>` (including `locale_json`/`locale_json_keyed` with `--locale`) and `--out <path>` (or `--output`). |
| `unsupported target language "..."` | Use one of `go`, `go_runtime`, `namespace_manifest`, `key_map`, `locale_json`, `locale_json_keyed`, `markdown`/`template`, `python`, `javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `vue_runtime`, `angular`, `rust`, `php`, `java`, `csharp`/`cs`/`c#`, `ruby`/`rb`, `kotlin`/`kt`. |
| `manifest seed is required` / `invalid manifest seed` / `unsupported catalog seed` | The manifest's `"seed"` is missing, blank, invalid, or a handyid structured seed value (serialized `...HIDSEED1...` form). ai18n supports plain string seeds with handyid Basic mode only. Restore the original seed from version control; do not invent a new one for an existing catalog, because that resets every tag. |
| `configured seed ... does not match manifest seed ...` | Config `seed` and `manifest.json` seed disagree. Use the seed stored in the manifest/config pair from version control; never hand-edit one side. |
| `invalid metadata_comments` / `go_output_scope` / `runtime_import` | Fix the config value: `metadata_comments` is `off`/`compact`/`duplicates`/`all` (`duplicates` is a legacy alias for `compact`); `go_output_scope` is `frontend`/`backend`/`shared`; `runtime_import` is only allowed on `vue` targets. |
| `invalid message tag ... for seed ...` / `does not match the sequential slot for seed ...` | A tag in the manifest does not decode under the manifest seed or no longer matches its slot (edited manifest, merged catalogs, or changed seed). Restore the manifest from version control or do a full migration. |
| `locale ... missing tag ...` / `empty translation` | Run `ain missing`, then fill with `ain set`, `ain add --translation`, an interactive prompt, or export/edit/import a table. `ain check` prints a `hint:` line when missing entries are detected. |
| `CJK in en* translation` | Locale tags starting with `en` reject CJK characters (including full-width punctuation). Use the correct locale or translate accordingly. |
| `source message for ... must not contain CJK characters` | The primary locale starts with `en` and the source contains CJK. Choose the correct primary locale or use non-CJK source text. |
| `fmt verb count mismatch` / `fmt verb order mismatch` | Keep `%s`, `%d`, `%0.2f`, `%v`, etc. in the same count and order as the canonical source. |
| `placeholder count mismatch` / `placeholder order mismatch` | Keep `{name}`, `{count}`, etc. in the same count and order as the canonical source; brace placeholders are validated alongside fmt verbs. To allow natural-language reordering (same names/count, different order), set `placeholder_order: any` in config; the strict-order error prints a hint with that option. |
| `invalid locale_codes key ...` / `invalid locale_codes value ...` | A `manifest.json` `locale_codes` entry has an invalid locale tag key or a value that is not 1–16 ASCII letters/digits starting with a letter (for example empty, `1BAD`, or `BAD TOKEN`). Fix or remove the entry and rerun `ain check`. |
| `locations database not found: ... (run "ain update" first)` / `locations index is disabled (locations_db: none)` | `ain update` has not created the SQLite location index yet, `locations_db` points at a path that does not exist, or the index is disabled with `locations_db: none`/`-`. Run `ain update`, configure an index path, or use `ain check`/`locations` as appropriate. |
| `unsupported shell "..."` / `completion requires exactly one shell` | `ain completion` accepts exactly one of `bash`, `zsh`, `fish`, `powershell` (or `pwsh`). |
| `source column does not match canonical source` | A table editor changed `source` or a row is stale. Re-export and retry. |
| `unknown message tag` in import | The table has a tag not in the manifest. Re-export the current table before editing. A table exported before a seed change also hits this or a manifest slot error; restore the seed or re-export. |
| `ignored_columns=...` | The imported column is not an existing locale file. Create it with `ain new-locale xx-YY` first. |
| `unknown message variable ...` / `unknown message key ...` / `unknown message references` / `unknown message keys ...` in `update`/`check` | Go code references an `i18n.EN_*` generated variable, a direct `TranslateKey(locale, "literal")` call uses a semantic key not present in the manifest, or a persisted SQLite row references a removed key. Use the variable/key printed by `ain add`, remove/fix the stale reference, or rerun `update` (a changed key/tag/source fingerprint clears or refreshes cached key rows). Keep the fail-closed error; when a stale `EN_<old-tag>_<slug>` variable has the same locale-code prefix and slug as a manifest message (for example after a seed/tag change), the message line appends ` (did you mean EN_<new-tag>_<slug>? the catalog seed changed; generated variable names use the new tag)`; multiple candidates use `(did you mean one of A, B, C, ...? the catalog seed changed; generated variable names use the new tag)` with sorted candidates up to three shown, then `...`. Unknown ordinary string literals are ignored. |
| `messages_gen.go is stale or missing` | Run `ain update` (or `ain add`/`ain set`/`ain import`/`ain new-locale`) and commit the regenerated file. Generated hover comments embed every locale translation, so translation/locale changes also stale this file. Set `"go_output": "none"` if you do not want it. |
| `generated ... interface is stale or missing` | Run `ain generate` (or `ain update`/`ain add`) and commit the configured target file. |
| `file:line i18n.M must use a generated message variable, not a string literal` | Replace `i18n.M("literal")` with the generated `i18n.EN_...` variable printed by `ain add`. |
| `invalid <locale> translation: ...` | A `--translation` value violates a rule (for example wrong fmt verbs or the `en*` CJK rule); the error names the locale, reason, and message key/source. A blank value (`locale=`) is rejected as `translation text is required`. |
| `unknown frontend message variable ...` / `unknown frontend message key ...` | `frontend_source_dirs` scanning found a stale generated identifier or literal semantic key. Fix the reference or add an `ai18n-ignore` line / file marker. Stale `EN_<old-tag>_<slug>` identifiers with a matching manifest message prefix/slug include a candidate hint ` (did you mean EN_<new-tag>_<slug>? the catalog seed changed; generated variable names use the new tag)` (sorted; up to three shown, then `...`); unrelated identifiers get no hint. Unknown `t("key")`/`te("key")` call keys are reported only when namespaced (containing `.`); unknown `messageKeys["key"]` keys are always reported. Exact known semantic keys in metadata string literals, ternary branches, and Vue bound-attribute expressions are treated as dynamic usage, not violations; unknown dotted strings inside ordinary literals and object property keys are ignored. |
| `frontend_source_dirs entry ...` | A configured frontend source directory does not exist or is not a directory. Fix the path or remove the entry. |
| `unused message count ... exceeds unused_threshold ...` | Unused messages exceed the configured `unused_threshold` or `check --max-unused`. Reference/remove unused entries, update `frontend_source_dirs`/`go_source_dirs`, or relax the threshold. |
| `tag space exhausted` | All handyid tag segments are full; Basic seeds cap at 12 characters. |
| `message_keys contains an empty entry` / `invalid message_keys pattern "..."` | A `message_keys` filter (string, YAML/JSON list, or `message_keys_file` contents) has a blank entry or an invalid glob. Use non-empty semantic-key/tag values or valid `path.Match` patterns (or `*` for all). In config validation the error is prefixed `generate[<n>]:`. |
| `message_keys and message_keys_file cannot be used together` / `--message-keys and --message-keys-file cannot be used together` | A target or one-off `generate` sets both inline keys and a key file. Pick one (config: `generate[<n>]:` prefix; CLI is a usage error, exit `2`). |
| `message_keys must not be an empty list` / `message_keys must be a string or list of strings` | A config `message_keys` value is an explicit empty YAML/JSON list (`[]`) or has the wrong type. Use a comma-separated string, a non-empty list of semantic-key/tag strings/globs, or omit the field for no filter. |
| `message_keys_file <path> contains no patterns` / `message_keys_file <path>: ...` | The key allowlist file has no non-comment patterns, or cannot be read. Add at least one pattern or fix the path relative to the project root. |

## Related documentation

- [`configuration.md`](configuration.md) — config discovery, schema, paths, and
  seed model.
- [`codegen.md`](codegen.md) — generated interfaces and options.
- [`translation-tables.md`](translation-tables.md) — CSV/TSV export and import.
- [`technical.md`](technical.md) — validation engine, tag algorithm, library API.
- [`../README.md`](../README.md) — project overview and quick start.
