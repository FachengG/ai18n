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
`locations`, `watch`, `status`, `doctor`, `migrate`, `convert`,
`set-source-locale`, `remove`, `edit-source`, `merge`, `export`, `import`,
`agent-read`, `version`, and `help`. On success the JSON document is written to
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
| `ain add [source] [--translation <locale>=<text>]... [--file path] [--stdin] [--interactive]` | Add a primary-language source message (or return the existing tag). Assigns the next slot/tag (after `max(message slot, removed slot)+1` when tombstones exist), writes the manifest and primary locale entry, scaffolds empty entries in other locales, applies `--translation` values, and refreshes the Go output and all `generate` targets. `--translation` is repeatable; any additional locale named there is auto-created if missing; passing the primary locale is an error. Source input: positional `"Text"`, `-` or `--stdin`, `--file <path>`, or `--interactive` (prompts for the source message). On an interactive terminal, when no `--translation` is given (and not `--interactive`), `add` prompts for missing translations of existing locales; blank skips. Pass `--no-prompt` for scripts/CI; prompts are also skipped when stdin is not a terminal, with `--json`, or with `--dry-run`. Source whitespace is preserved (file/stdin/`-` drop one final line ending unless `--exact`). Optional metadata: `--key`, `--strings-key <key>` (optional Apple `.strings` key override), `--usage <usage>` (empty or `resource`; resource-only messages are excluded from unused/prune), `--context`, `--description`, `--namespace`, `--scope`; `--batch-file <path|json|->`, `--dry-run`, `--no-generate` (skips configured codegen targets while still updating the manifest, locales, and Go output), `--no-prompt`, `--json`. The conventions require every new key to be a hierarchical dotted path with at least two lowercase snake_case segments (`default_language.yes`, `common.save_changes`; bare keys like `yes` are forbidden). CLI adds enforce the strict key grammar by default: invalid explicit `--key` values and tag-targeted batch renames are rejected unless `--allow-legacy-key` is passed or `strict_keys: false` is set in config. When `--key` is omitted, a deterministic conforming `default.<source_slug>` key is derived (collision-suffixed when needed) while generated variable names stay source-slug based; existing legacy keys remain readable and existing unkeyed messages are backfilled the same way on add/update. `--batch-file` accepts a file path (existing paths take precedence even if they start with `[`/`{`), inline JSON array/object/NDJSON, or `-` for stdin. |
| `ain set <locale> (--source "Source" [--context <text>] \| --key <key> \| --tag <UNID>) --text "translation" [--json]` | Set one translation by exact source text (with optional context disambiguation), semantic key, or tag; refreshes `go_output` (whose hover comments embed all locale translations) and configured codegen targets so generated outputs stay fresh. The locale must already exist. Ambiguous duplicate sources fail with the candidate keys/contexts. `--json` prints the locale, selector fields, text, and `updated: true`. |
| `ain search <query> [--locale <locale>] [--limit <n>] [--json]` | Search catalog messages by tag/UNID, generated variable, semantic key, source text or translations (case-insensitive); `--locale` restricts translation matching; `--limit` caps results. JSON rows include `match_kind` (`manifest` or `translation`). |
| `ain update [--quiet] [--json]` | Backfill missing semantic keys for unkeyed manifest messages (deterministic conforming `default.<source_slug>` keys with collision suffix), refresh manifest reference locations, regenerate the Go output and all configured `generate` targets, scaffold missing tags in existing locale files, and incrementally refresh the SQLite variable-location index (`locations_db`; default `locations.sqlite` next to the manifest, for example `backend/i18n/locations.sqlite` for the default layout): when the semantic-key/tag/source fingerprint matches, files whose `size` and nanosecond `mtime_ns` match `indexed_files` reuse stored rows without reading content; otherwise SHA-256 distinguishes metadata-only changes (rows kept) from changed/new content (re-parsed, replacing that file's rows). A missing/changed semantic-key fingerprint forces a full reparse of scanned files; deleted files are removed. `ignore` patterns and `.ai18nignore`/`ai18nIgnore` files are honored. Does not change the seed or existing tags. `--quiet` prints only the summary line and suppresses the per-target `generated ...` listing; combined with `--json` it emits a compact structured report (`{messages, usages, vars, added, changed, changed_files, provenance_only}`) without the `generated` path list. `--json` alone prints `{messages, usages, vars, added, changed, changed_files, provenance_only, generated}` where `generated` lists the resolved Go/codegen output paths, `changed`/`changed_files` report how many tracked outputs changed (manifest, locale files, Go output, configured targets), and `provenance_only` is true when every changed file differs only in its provenance version header (human summary appends `(provenance version header only)`). `added` is always a JSON object (`{}` when none). |
| `ain check [--json] [--verbose] [--max-unused <n>]` | Validate everything and exit non-zero on any violation (manifest/seed/tag integrity including `removed_slots`, `locale_codes`, locale completeness, format verbs and `{placeholders}`, reference locations, generated freshness, target-aware frontend references/dynamic keys, raw literal calls). Unused accounting treats messages with `usage: resource`, messages selected by any configured `apple_strings` target, messages explicitly selected by target `message_keys`/`message_keys_file`, and frontend keys matched by bounded template/concatenation dynamic prefixes as used, so they never appear in `unused`/`unused_tags`/`unused_keys` or trigger `unused_threshold`. `--json` prints a machine-readable report (including all per-entry violations, `missing_total`, `usage_by_language`, `used_by_language`, and non-fatal strict-key diagnostics `nonconforming_key_count`/`nonconforming_keys`; legacy keys never create violations). When more than one stale manifest location exists, human output collapses them into one `manifest has N stale location entries (run "ain update")` summary; `--verbose` prints each per-entry stale line instead. `--max-unused <n>` fails when unused messages exceed `n` (`0` fails on any unused); config `unused_threshold` provides the same gate. |
| `ain generate [--language <lang> --out <path> [--package pkg] [--namespace ns] [--class Name] [--locale locale] [--template path] [--runtime-import specifier] [--message-namespace list] [--message-scope scope] [--message-keys list \| --message-keys-file path]] [--exclude-shared] [--allow-empty] [--json]` | With no `--language`: refresh `go_output` (when enabled) and every configured `generate` target (fails if neither is configured). With `--language <lang> --out <path>` (or `--output <path>`): generate one interface. Supported languages: `go`, `go_runtime`, `namespace_manifest`, `key_map`, `locale_json`, `locale_json_keyed`, `markdown`/`template`, `python`, `javascript` (`js`), `typescript` (`ts`), `react`, `vue`, `vue_runtime` (alias `vue-runtime`), `angular`, `rust`, `php`, `java`, `csharp` (`cs`, `c#`), `ruby` (`rb`), `kotlin` (`kt`), `swift`, `apple_strings`. Options: `--package` for Go/Java/Kotlin, `--namespace` for PHP/C#, `--class` for PHP/Java/C#/Kotlin/Swift and the `apple_strings` table name (default `Localizable`; use `InfoPlist` for `InfoPlist.strings`), `--locale` for locale_json/locale_json_keyed/markdown (and to restrict `apple_strings` to one locale; default all locales), `--template` for markdown/template, `--runtime-import` for a `vue` target to re-export a shared `vue_runtime` module, and `--message-namespace` / `--message-scope` / `--message-keys` / `--message-keys-file` plus `--exclude-shared` / `--allow-empty` to filter messages before rendering (also supported as config target fields `message_namespace`, `message_scope`, `message_keys`, `message_keys_file`, `exclude_shared`, `allow_empty`, plus `locale_dirs` for `apple_strings`). `apple_strings --out` accepts a directory (`<out>/<locale-dir>.lproj/<Class>.strings`, using built-in Apple locale directory aliases by default) or a pattern containing `{locale}`/`{locale_dir}` (for example `macapp/Resources/{locale_dir}.lproj/Localizable.strings`). `--message-keys` accepts comma-separated semantic-key/tag exact values or `path.Match` globs (`*` selects all); config `message_keys` also accepts a YAML/JSON list, and `message_keys_file` (or `--message-keys-file <path>`, relative to the project root) reads one or more comma-separated patterns per line, ignoring blank lines and `#` comments. A pattern matches when it matches a message's semantic key or stable tag (not `strings_key`). `--message-keys` and `--message-keys-file` are mutually exclusive. All filters combine with AND. `--json` prints `{generated:[...]}` (plus `language` for a single-language run); multi-file targets such as `apple_strings` list every generated `.strings` path. |
| `ain missing [--json]` | List untranslated or empty entries as `locale<TAB>tag<TAB>source`. `--json` prints a machine-readable list. |
| `ain scan [--json] [--strict]` | Scan configured source directories for definite raw `i18n.M("literal")` calls (**errors**) and suspected hardcoded user-facing text (**warnings**, including `js_language_ternary` for language-condition ternaries, `js_language_map` for locale-keyed/`Object.fromEntries`/`new Map`/computed-key/language-branch object maps (including nested object values), and `js_language_branch` for language-conditioned switch/if returns, braced and unbraced single-statement assignment/declaration branches (including single-letter identifier subjects (including parameters)), and logical `&&`/`||` fallbacks in JS/TS/JSX/TSX/MJS/CJS/Vue files, `go_html_template` for Go HTML/template strings, and `swift_multiline_string` when `scan_swift_multiline` is enabled; Vue `{{ ... }}` and copy-like bound attributes with literal-only rendered expressions—including literal-only ternaries and interpolation-only template wrappers—report `jsx_text`/`jsx_attribute`, while lowercase hyphen/underscore identifier fragments in concatenation (`'row-'`, `'-suffix'`) are filtered; `<pre>`/`<code>` sample copy remains skipped). Reported errors exit `1` (they cannot be suppressed by `scan_ignore_kinds` or `scan_allowlist`; line/file ignore markers and path ignore rules still exclude lines/files); warnings exit `0` unless `--strict` is passed. `--json` prints the `ScanReport` with `ignored` plus split counters `ignored_paths`, `ignored_allowlist`, `ignored_kinds`, and `ignored_lines`. Scans honor config `ignore`, directory `.ai18nignore`/`ai18nIgnore` files, scanner-only `scan_ignore`, exact-warning `scan_allowlist`, warning-kind suppression `scan_ignore_kinds` (for example `[go_error_text, go_http_error]`; neither option suppresses errors), opt-in `scan_swift_multiline`, project vocabulary extensions (`scan_mixed_units_add`/`remove`, `scan_copy_attributes_add`/`remove`; `frontend_key_callers_add` extends static key-call detection in `check`), and built-in skips. |
| `ain locations [--tag <tag>] [--variable <name>] [--source <text>] [--file <path>] [--json]` | Query the SQLite variable-location index maintained incrementally by `ain update` (disabled with `locations_db: none`). Prints `file:line<TAB>start-end<TAB>tag<TAB>variable<TAB>source` rows (`variable` is the generated variable name or `key:<semantic-key>` for a semantic-key literal row) (or a JSON array with 1-based `line` and 0-based `start_byte`/`end_byte` offsets of the `i18n.VarName` selector or key string literal). Fails with `locations database not found ... (run "ain update" first)` until `update` has created it, or with `locations index is disabled (locations_db: none)` when the index is disabled. |
| `ain watch [--interval <duration>] [--once] [--json]` | Run an initial `update`, then poll scanned Go source files' metadata (path, size, nanosecond mtime) at the interval (default `watch_interval` or `30s`; allowed `100ms..24h`) and run `update` incrementally whenever it changes; `update` reads/hashes/parses only changed files through the incremental index. Prints the update summary per run; stops cleanly on SIGINT/SIGTERM. `--once` runs one update and exits. `--json` emits the same `{messages, usages, vars, added, changed, changed_files, provenance_only, generated}` report as `update --json` (NDJSON, one object per event while watching). Watch uses portable metadata polling (no OS event API), verified on macOS/Linux; Windows binaries are published but Windows watch is not yet tested. |
| `ain status [--json]` | Summarize the manifest path, seed, primary locale, locales, message count, missing counts per locale, and check violations. Informational only: exits `0` even when violations exist (use `ain check` as a CI gate). |
| `ain doctor [--json]` | Read-only diagnostics: manifest/seed/tag/order integrity (including `schema_version` 1/2/3, `removed_slots` tombstones, and `identifier_slug` fields), duplicate keys/sources/contexts, locale gaps, placeholder/format-verb issues, generated freshness, SQLite index status, non-fatal `warnings` (non-`apple_strings` codegen target output directories outside `scan_dirs`, frontend languages not covered by `frontend_source_dirs`, Go targets not covered by `go_source_dirs`, runtime codegen targets that include `usage=resource` messages, configured `frontend_skip_dirs` hiding frontend source subdirectories, nonconforming-key counts/warnings (`nonconforming_key_count`/`nonconforming_keys` plus migration guidance via tag-targeted batch renames), unused-message counts with pruning guidance, `removed_slots` tombstones when a pinned `generated_version` is older than `1.2.0`, and `identifier_slug`/schema-3 compatibility when it is at or before `1.2.0`; compatibility warnings require a fully valid manifest header), and actionable workflow hints. `apple_strings` targets are excluded from coverage warnings, and messages with `usage: resource` or selected by `apple_strings` targets are excluded from unused warnings. Exits `0` when healthy and `1` when violations are found (`warnings` are non-fatal and do not affect `ok`). |
| `ain migrate <legacy.json> [--dry-run] [--no-generate] [--namespace <name>] [--namespace-from <map.json>] [--scope <scope>] [--mapping-out <path>] [--json]` | Import a legacy nested JSON catalog (`{"ui":{"login":{"submit":"Sign in"}}}` → key `ui.login.submit`). Existing legacy keys are accepted during migration without `--allow-legacy-key`; strict key validation applies to new `ain add` keys and tag-targeted renames. Leaf objects may carry `source`, `translations`, `key`, `strings_key`, `usage`, `context`, `description`, `namespace`, and `scope`. `--namespace-from` maps semantic keys/globs to namespaces, `--scope` supplies a default scope, and `--mapping-out` writes `key -> tag/variable` JSON. Atomic; existing messages with the same key and source are reused. The report includes `mappings` and `source_collisions` (duplicate-source groups with aligned `tags`/`keys`/`contexts`/`namespaces`/`scopes` arrays and differing translations by locale). |
| `ain convert --to <i18n\|json> [--layout bundle\|split] [--strip-tag-prefix <prefix>] [--seed <seed>] [--scope <scope>] [--rename-map <path>] [--replace] [--dry-run] [--json]` / `ain convert --promote-locale <locale> [--dry-run] [--json]` | Convert legacy JSON/JSONC locales to `.i18n` (bundle or split) or back, preserving comments and manifest order; optionally strip a legacy tag prefix, adopt a missing legacy seed, assign a default `--scope` to messages with unset scope, and backfill missing semantic keys deterministically. `--rename-map` writes `old_tag -> new_tag/new_variable` JSON for codemods. `--promote-locale <locale>` is an alias for `set-source-locale` and cannot be combined with `--to` or other conversion flags. |
| `ain set-source-locale <locale> [--dry-run] [--mapping-out <path>] [--json]` | Promote an existing locale to the canonical source locale: that locale's translations become the new `source` messages and the old source locale's text is demoted to its translation. Preserves tags, slots, semantic keys, contexts, descriptions, namespaces, scopes, and non-primary translations; updates `manifest.json` `source_locale` and config `source_locale`. Validates missing/blank translations, placeholder/format-verb compatibility, and CJK rules for `en*` sources up front and reports every rejected message (`tag`, `key`, `source`, `reason`) before writing. Generated variable names embed the primary locale code (`EN_` → `CN_`, etc.) and reserved `default.*` messages capture/preserve their `identifier_slug` across the source change; `--mapping-out <path>` writes `{schema_version, from, to, old_variable_prefix, new_variable_prefix, mappings:[{tag, key, source, old_variable, new_variable}]}` for updating code references, then run `ain update`. `--json` prints `{from, to, messages, dry_run, changed, old_variable_prefix, new_variable_prefix, renamed_variables, mapping_out, rejected:[{tag,key,source,reason}]}`. `ain convert --promote-locale <locale>` is an alias. |
| `ain remove <tag\|key> [--keep-slots] [--dry-run] [--json]` / `ain remove --prune-unused [--compact] [--dry-run] [--json]` | Remove one message by exact tag/UNID or semantic key from the manifest and every locale. By default sequential slots are compacted, so messages after the removed slot receive new tags and generated variables: review `mappings` and update code references (including generated `EN_*` variables/identifiers) before/after committing; when retagged > 0, human output prints a tip to use `--keep-slots`. With `--keep-slots`, the removed slot is tombstoned in manifest `removed_slots`, no remaining message is retagged, and `keep_slots`/`tombstoned_slots` are reported. `--prune-unused` requires a clean `ain check` (any Check violation such as missing scan/translation/generated state refuses the prune; an `unused_threshold` gate violation alone does not) and removes every message currently reported unused by Check (`unused_tags`) in one batch (no selector argument); messages with `usage: resource`, messages selected by configured `apple_strings` targets, messages explicitly listed by a target `message_keys`/`message_keys_file`, and keys matched by frontend template/concat dynamic prefixes are never reported unused and are protected from pruning. Stable tombstoned slots are the default, while `--compact` compacts remaining messages once and reports `retagged`/`mappings` (`--compact` and `--keep-slots` are incompatible). Tombstones make the manifest `schema_version: 2` (or `3` when `identifier_slug` fields are present); older ai18n binaries (before `1.2.0`) reject schema 2, and binaries predating schema 3 support reject schema 3, at the header, so upgrade before pruning. `--json` prints `{dry_run, removed_tag, removed_key, removed_source, remaining, retagged, keep_slots, tombstoned_slots, removed_translations, removed_tags, removed_keys, mappings:[{old_tag, new_tag, key, source, old_variable, new_variable}]}` (batch fields where applicable; `omitempty` for empty values). |
| `ain edit-source (--tag <tag> \| --key <key>) [--source <text>] [--strings-key <key>] [--usage <usage>] [--dry-run] [--json]` | Update one message's canonical source text, Apple `.strings` key override, and/or usage metadata while preserving its tag, slot, semantic key, metadata, and translations; at least one of `--source`, `--strings-key`, or `--usage` is required. Validates CJK source rules and checks every non-empty translation for placeholder/format-verb compatibility before writing; `strings_key` must be unique across the manifest; `usage` accepts `resource` or an empty value to clear (`--usage ""`). The semantic key and reserved `default.*` `identifier_slug` are preserved (the field is captured before the source change), so generated identifiers stay stable across `edit-source`; rename a key with a tag-targeted batch item instead: `ain add --batch-file '[{"tag":"DrFj","key":"common.hello"}]' --no-generate` (inline JSON, a batch file, and stdin `-` are accepted). The report includes `old_variable`/`new_variable`/`variable_changed`, `old_strings_key`/`new_strings_key`/`strings_key_changed`, `old_usage`/`new_usage`/`usage_changed`, and `translations_checked`; human output includes `strings_key_changed`, `usage_changed`, `old_strings_key`, `new_strings_key`, `old_usage`, and `new_usage`. `--json` prints `{tag, key, old_source, new_source, old_strings_key, new_strings_key, strings_key_changed, old_usage, new_usage, usage_changed, old_variable, new_variable, variable_changed, translations_checked, dry_run, changed}`. |
| `ain merge <manifest.json\|dir> [--dry-run] [--no-generate] [--json]` | Merge another catalog with the same seed and source locale. Existing messages are reused by semantic key, tag, or source+context (with conflicts rejected on mismatched sources/keys); new messages are appended in sequential slot order, preserving the source tag only when its slot is the next free slot. Translations are copied from the source catalog's sibling `locales/` directory for existing target locales and fill empty target translations. `--json` prints `{source, dry_run, added, reused, remapped, translations, tag_map, changes:[{old_tag, new_tag, key, source, context, action}]}` where `action` is `reused`, `added`, or `remapped`. |
| `ain export [path] [--json]` | Export a complete translation table. Default path is configured `table_output` or `translations.csv`; use `.tsv` for tab-separated output. Columns: `tag`, `variable`, `source`, then every existing locale in sorted order. `--json` prints `{path, rows, locales}`. |
| `ain import <path> [--json]` | Import a CSV or `.tsv` translation table atomically; when translations change, refreshes `go_output` and configured codegen targets so generated comments/outputs stay fresh. `--json` prints `{path, rows, changed, locales, ignored_columns}`. |
| `ain agent-read [--list] [--json] [topic]` | Print embedded, offline i18n standards/reference docs for coding agents (alias `agent_read`). No project config or network is required. With no topic (or pseudo topics `index`/`list`/`help`/`agent-docs`) prints the topic index and quick CLI workflow; with a topic prints Markdown to stdout. Topics include `<stack>-standard` (`python-standard`, `js-standard`, `go-standard`, `react-standard`, `vue-standard`, `angular-standard`, `swift-standard`, `rust-standard`, `php-standard`, `java-standard`, `csharp-standard`, `ruby-standard`, `kotlin-standard`, `resource-standard`), `quickstart`, `config`, `configuration`, `coding-i18n`, `conventions`, `frameworks`, `technical`, `faq`, `integration`, `codegen`, `cli`, `translation-tables`, `agents`, `agent-template`, `add-message`, `batch-translate`, `scan-hardcoded`. Topic names are case-insensitive; `_` matches `-`; trailing `/`, `.md`, a leading `docs/`, and relative `./`/`.\\` prefixes, interior `./`/`..` path segments, and embedded doc paths (for example `docs/agents/README.md`, `docs/agents/templates/AGENTS.md`, `docs/agents/workflows/add-message.md`, and underscore variants such as `docs/agents/workflows/scan_hardcoded.md`) are resolved before lookup; the generic `AGENTS.md` template is the only embedded agent template (other vendor-specific rule files are repository-only). `--list` prints topic names/titles; `--json` prints `{usage, topics}` (index/list) or `{topic, title, summary, kind, targets, aliases, source, content}` (document). Unknown/empty/multiple topics are usage errors (exit 2). |
| `ain completion <shell>` | Print a shell completion script for `bash`, `zsh`, `fish`, or `powershell` (alias `pwsh`). |
| `ain version [--json]` | Print the version (`--json`: `{name, version, os, arch}`). |
| `ain help [command] [--json]` | Show general or command-specific help. `--json` without a command prints the machine-readable command catalog; with a command it prints `{command, help}`. |

Locale source files can be legacy JSON/JSONC or human-editable `.i18n` (opt in with `--locale-format i18n` / `locale_format: i18n`; existing `.i18n` files auto-detect). Within `.i18n`, the default layout is bundle `all.i18n` (`--locale-layout split` for `<locale>.i18n`). Bundle entries look like `"UNID":` then `  en-US:` / `    "value"` indented syntax with `#` review comments; primary locale is always first and `locale_order` configures the remaining order, while entry/UNID order is deterministic shuffled (SHA-256 of the tag, same across locales) rather than lexicographic or source order. Generated metadata comments default to `metadata_comments: compact`, emitting one single-line `# ai18n key="..." strings_key="..." usage="..." context="..." namespace="..." scope="..." description="..."` comment for every entry carrying any metadata (including backend and unique-source entries); `duplicates` is a legacy alias for `compact` (it no longer limits comments to duplicate-source entries), `all` emits multi-line fields for every metadata entry, and `off` disables them. Generated lines are refreshed from the manifest and filtered when user comments are preserved. `.i18n` strings keep `&`/`<`/`>` literal (no HTML escaping) for human review. Legacy JSON/JSONC locales remain supported; `locale_json` targets emit comment-free JSON runtime artifacts and `locale_json_keyed` emits semantic-key-keyed JSON. Convert existing projects with `ain convert --to i18n --layout bundle --replace`.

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
  (default `locations.sqlite` next to the manifest, for example
  `backend/i18n/locations.sqlite` for the default layout or
  `i18n/locations.sqlite` when the manifest is `i18n/manifest.json`);
  `ain update` creates/refreshes it.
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
| `--strings-key <key>` | Optional per-message Apple `.strings` key override used by `apple_strings` rendering (for example `CFBundleDisplayName` or `NSCameraUsageDescription`); must be unique across the manifest. |
| `--usage <usage>` | Optional usage metadata: `resource` marks a resource-only message kept without static code references and excluded from unused/prune checks (empty default means normal messages; other values are rejected with `invalid message usage ... (expected resource or empty)`). |
| `--key <key>` | Explicit semantic key. Strict CLI mode requires at least two dot-separated lowercase snake_case segments (`[a-z][a-z0-9_]*`) with no word+digits glued final segment (`label1`/`trailing1`; underscore numbers like `step_2` are fine; for example `default_language.yes`); invalid values fail with an actionable error unless `--allow-legacy-key` is passed. |
| `--allow-legacy-key` | Migration/compatibility escape hatch: bypass strict semantic-key validation for this add or batch rename (existing legacy keys remain readable without it). |
| `--batch-file <path\|json\|->` | Add/update many messages from a JSON array or NDJSON file, an inline JSON array/object/NDJSON argument, or `-` for stdin. Existing files are read as files even when their path starts with `[` or `{`; otherwise arguments starting with `[`/`{` are parsed as inline JSON. |
| `--dry-run` | Preview additions/reuse without writing files. |
| `--no-generate` | Skip refreshing configured codegen targets after updating manifest/locales/Go output. |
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
$ ain add "Hello World" --key common.hello_world --translation zh-CN="你好世界"
ai18n: added message DrFj "Hello World" variable=EN_DrFj_common_hello_world
  Go usage: i18n.M(i18n.EN_DrFj_common_hello_world)
  metadata: key="common.hello_world"
ai18n: set zh-CN translation for DrFj
```

```text
$ ain add "Welcome, {name}" --key common.welcome_name --translation zh-CN="欢迎，{name}"
ai18n: added message JF34 "Welcome, {name}" variable=EN_JF34_common_welcome_name
  Go usage: i18n.M(i18n.EN_JF34_common_welcome_name)
  metadata: key="common.welcome_name"
ai18n: set zh-CN translation for JF34
```

Adding an existing source prints:

```text
ai18n: existing message DrFj "Hello World" variable=EN_DrFj_common_hello_world
```

Examples:

```bash
# Positional source plus repeated translations (always pass an explicit dotted --key for new copy)
ain add "Thank you" --key common.thank_you \
  --translation ja-JP="ありがとう" \
  --translation fr-FR="Merci" \
  --translation it-IT="Grazie" \
  --translation de-DE="Danke"

# Source text from a file or stdin
ain add --file messages/error-copy.txt --key common.error_save --translation es-ES="Error al guardar los cambios"
printf 'Export completed\n' | ain add - --key common.export_completed --translation ko-KR="내보내기 완료"

# Prompt for the source and any missing translations (provide a dotted --key)
ain add --interactive --key common.greeting

# Apple .strings Info.plist key override
ain add "MyApp" --key app.display_name --strings-key CFBundleDisplayName --translation zh-CN="我的应用"

# Resource-only message with no static code references (excluded from unused/prune)
ain add "Daily digest" --key digest.title --usage resource --translation zh-CN="每日摘要"
```

Source text is preserved exactly: positional arguments keep leading/trailing whitespace; `--file`, `--stdin`, and `-` drop one trailing line ending added by editors/pipes unless `--exact` is passed. Semantic metadata flags: `--key` (legacy-compatible token charset `A-Za-z0-9_.:/-`; used for variable names and key maps; CLI strict mode requires new keys to be hierarchical dotted paths with at least two lowercase snake_case segments and rejects nonconforming explicit values unless `--allow-legacy-key` is passed, for example `default_language.yes` or `common.save_changes`), `--strings-key <key>` (optional Apple `.strings` key override: 1–128 characters starting with an ASCII letter or digit followed by letters/digits/`_ . : / -`, unique across the manifest; emitted in `apple_strings` before the semantic key/tag; a blank value is rejected), `--usage <usage>` (empty or `resource`; messages with `usage: resource` are excluded from `unused` counts/`unused_tags`/`unused_keys`, count as used, do not trigger doctor unused warnings, and are protected from `ain remove --prune-unused`; invalid values fail with `invalid message usage ... (expected resource or empty)`), `--context` (disambiguates identical source text), `--description`, `--namespace`, and `--scope` (`frontend`, `backend`, or `shared`). Duplicate source text requires a distinct `--key` or `--context`; ambiguity errors list existing choices. `MessageInfo` JSON includes `strings_key` and `usage` when set; human output and metadata comments include `strings_key=...`/`strings_key="..."` and `usage=...`/`usage="..."`. Message selection filters (`message_keys`) match semantic keys/tags, not `strings_key`.

Batch items may also select an existing message by `tag`/`unid` (or `tag` in NDJSON) to update translations/metadata without repeating source/key; a tag-targeted item with an explicit `"key"` renames the semantic key while preserving the tag, slot, source, and translations (rejecting collisions with another message's key; a key rename may change the generated variable name, for example `EN_DrFj_hello` → `EN_DrFj_common_hello`, so update code references from the `--json` report). Batch and preview flags: `--batch-file <path|json|->` accepts a file path (existing files win over inline detection), inline JSON argument, or `-` stdin containing a strict JSON array, JSON object, or NDJSON of `{source, key, strings_key, usage, context, description, namespace, scope, translations}` objects (existing-message updates may use `tag`/`unid`, or `key` together with the matching `source`/`context`, with only the fields to change) and writes manifest/locales/codegen once (atomic on any error); `--dry-run` previews tags/variables without writing; `--no-generate` skips configured codegen targets while still updating the manifest, locales, and Go output; `--no-prompt` disables interactive translation prompts; `--json` prints `MessageInfo`/`AddBatchReport` JSON (items include `strings_key` and `usage` when set).

Any locale passed to `--translation` is validated before anything is written.
Invalid translations (fmt verb or `{placeholder}` count/order mismatches, or
the `en*` CJK rule) fail with `invalid <locale> translation: ...`; passing the
primary locale fails with `cannot add a translation for the primary locale
<locale>`. CJK validation errors identify the offending character, for example
`CJK in en* translation (U+FF08 '（', full-width character at rune 5)` or
`source message for en-US must not contain CJK characters (U+4F60 '你', CJK
ideograph at rune 1)`. `--batch-file` errors include the 1-based item index
plus key/source context when available (for example
`item 3: ... (key "common.save_changes", source "Save changes")`). For `--batch-file`
migrations (for example converting legacy JSON/tables), omit the
primary/source locale from each item's `translations` map (or strip the
source-locale column): the manifest source itself fills the primary locale, and
including it fails the whole atomic batch.

**Two-step metadata migration (namespace/scope/key changes).** The empty-target
guard rejects a batch atomically when a metadata change makes an existing
target filter select zero messages (for example moving the last messages
matched by `message_namespace: macapp` to `macapp_resources`). The error
appends migration guidance and `allow_empty: true` is only a temporary escape
hatch. Migrate in two steps:

1. Update metadata with `--no-generate` so codegen targets are not re-rendered
   against the old filters: `ain add --batch-file moves.json --no-generate`.
   Batch items select existing messages by `tag`/`unid`, or by `key` together
   with the matching `source`/`context`, and set the new fields, for example
   `[{"tag":"DrFj","namespace":"macapp_resources","usage":"resource"}]` or
   `[{"tag":"DrFj","key":"common.hello"}]` to rename a legacy key while keeping
   the same tag/slot/translations (key-targeted items keep their key and update
   other metadata; update code references when the key rename changes the
   generated variable name reported in the `--json` batch report).
   `--no-generate` skips configured codegen targets while still updating the
   manifest, locales, and Go output.
2. Update the affected target's `message_namespace`, `message_scope`, and/or
   `message_keys` to match the new metadata, then run `ain update` (or
   `ain generate`) to regenerate the targets. If `go_output` is also affected,
   disable it with `go_output: none` before step 1 or update its
   `go_output_scope`/`go_output_namespace` first, because `--no-generate` still
   refreshes Go output and `go_output` has no `allow_empty` bypass.

A one-step batch with codegen enabled fails because the old target filter
matches zero messages after the metadata change and the empty-target guard
rejects the whole batch. See the concrete Apple `.strings` example in
[`integration.md`](integration.md#apple-strings--infopliststrings).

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
the translation must pass validation. Source-text lookup requires a unique
source text: when the catalog already contains duplicate sources, pass `--key`
or `--context` (or `--tag`) to disambiguate; ambiguity errors list the matching
keys/contexts/tags. Prefer stable semantic keys (`--key`) or generated
constants for reliable lookups across duplicates and source edits. For a
single missing item this is faster than a table round-trip:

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

Human-oriented read-only diagnostics: manifest metadata, catalog counts, locale list, SQLite index presence, violations, warnings, and hints. Useful before/after migration or when an agent hits a confusing catalog state.

Human output adds a `warnings:` section when present; `--json` adds a `warnings` array (`omitempty`). Warnings are non-fatal: `ok` is still based only on violations (`violations` empty), and warnings do not change the exit code. They flag configuration gaps that hide code from scanning or usage discovery:

- codegen target output directories outside configured `scan_dirs` (`apple_strings` targets are excluded: generated `.strings` outputs are resources, not scan roots with code references);
- frontend languages (`swift`, `ts`/`typescript`, `js`/`javascript`, `react`, `vue`, `vue_runtime` (alias `vue-runtime`), `angular`) whose target output directories are not covered by `frontend_source_dirs` (`apple_strings` is excluded here too; do not add `macapp/Resources` to `frontend_source_dirs` for `.strings` outputs, freshness is checked by `ain check`);
- Go/`go_runtime` target output directories not covered by `go_source_dirs` (default `backend`, `cmd`);
- configured `frontend_skip_dirs` entries that match a subdirectory under `frontend_source_dirs` containing frontend source files (for example `frontend_source_dirs entry "web/src" skips subdirectory web/src/skipme via frontend_skip_dirs (skipme) containing N frontend source file(s); references there are not scanned`);
- unused messages (`N unused message(s): inspect unused_tags/unused_keys in ain check --json, verify dynamic template/concat key usage first, then consider ain remove --prune-unused --dry-run (stable tombstoned slots avoid code churn)`), with a matching hint pointing at the pruning workflow (messages with `usage: resource`, messages selected by any configured `apple_strings` target, and messages explicitly selected by `message_keys`/`message_keys_file` are excluded from this count; the hint recommends verifying dynamic keys before pruning);
- runtime codegen targets (`go`, `go_runtime` (alias `go-runtime`), `python`, `javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `vue_runtime` (alias `vue-runtime`), `angular`, `rust`, `php`, `java`, `csharp`/`cs`/`c#`, `ruby`/`rb`, `kotlin`/`kt`, `swift`, plus built-in `go_output` when enabled) that include `usage=resource` messages: `generate target <lang> (<output>) includes N usage=resource message(s) (<tags>); resource-only messages usually belong in resource targets such as apple_strings — use a dedicated namespace or message_namespace/message_scope/message_keys filters to keep them out of runtime output`. Resource/data targets (`apple_strings`, `markdown`, `template`, `locale_json`, `locale_json_keyed`, `namespace_manifest`, `key_map`) do not trigger this warning; keep resource-only entries in a dedicated namespace (for example `macapp_resources`) or filter runtime targets so they are excluded;
- manifests with `removed_slots` tombstones and a pinned `generated_version` base semver older than `1.2.0`: `manifest uses removed_slots tombstones (schema_version=<2 or 3>); ai18n binaries before 1.2.0 cannot read it; bump generated_version and upgrade ai18n before editing with older binaries` (the field reports the manifest's actual schema version; for schema 3 the message appends `; schema_version 3 also requires a binary with schema_version 3 support (schema 3 was added after ai18n 1.2.0)`; pinned `1.2.0` or later emits no such tombstone warning);
- manifests using `identifier_slug`/`schema_version: 3` with a pinned `generated_version` base semver at or before `1.2.0` (the published `1.2.0` predates schema 3): `manifest uses identifier_slug (schema_version=<actual>); ai18n releases up to 1.2.0 predate schema_version 3 support and cannot read schema_version 3 manifests or may silently drop identifier_slug; bump generated_version to a schema_version 3 release and upgrade ai18n before editing with older binaries` (a pinned version above `1.2.0` or unpinned emits no such warning; base-semver comparison strips `-`/`+`, so a pinned `1.2.0-<dev>` string warns conservatively; compatibility warnings require a fully valid manifest header).

When the optional SQLite location index is absent, doctor hints: `Run ain update to build the optional SQLite location index for ain locations, or keep locations_db on an ignored/untracked path if you do not commit it (doctor does not parse .gitignore).` This hint is informational when you use `ain locations`; doctor does not parse `.gitignore`, so point `locations_db` at an ignored/untracked path if you do not commit the index.

`frontend_source_dirs` scans TS/TSX/JS/JSX/MJS/CJS/Vue/Swift sources only; Go usage discovery requires `go_source_dirs`. Doctor's generated-version hint compares the base semver before `-`/`+`/leading `v`, so a pinned `generated_version` matching the CLI's release line (for example `1.2.0` with CLI `v1.2.0-0.20261231052257-e8ed7c53f4d3` or `+dirty`) does not emit the bump hint; genuinely different versions still do.

### `migrate`

```bash
ain migrate legacy-en.json --namespace legacy --dry-run
ain migrate legacy-en.json --namespace legacy
ain migrate legacy-en.json \
  --namespace-from namespaces.json --scope frontend \
  --mapping-out migration-map.json --json
```

Nested JSON keys become dotted semantic keys; existing same-key/same-source messages are reused, making reruns idempotent. The migration is atomic and validates all entries before writing. Leaf objects may include `strings_key` for Apple `.strings` key overrides and `usage` (`resource` for resource-only messages). `--namespace-from <map.json>` accepts a JSON object mapping exact semantic keys or `path.Match` globs to namespaces (for example `{"admin.*":"admin","common.*":"common"}`); explicit leaf namespaces win. `--scope frontend|backend|shared` applies to entries without an explicit leaf scope. `--mapping-out <path>` writes a machine-readable `{schema_version, key_to_tag, key_to_variable, mappings}` file for codemods; `--json` includes `mappings` and `source_collisions` in the `AddBatchReport` (`source_collisions` groups duplicate source strings—including existing catalog messages that collide with migrated keys—with `tags` sorted and parallel `keys`/`contexts`/`namespaces`/`scopes` arrays aligned to `tags`, plus per-locale `conflicts` carrying distinct translation values). Use `ain add --batch-file` with NDJSON leaf objects (`namespace`/`scope`/`context`/`strings_key`/`usage`/`translations`) when per-module metadata is available directly.

### `convert`

```bash
ain convert --to i18n --layout bundle --seed legacySeed --strip-tag-prefix m_ --replace
ain convert --to i18n --layout split --replace --rename-map rename-map.json
ain convert --to json --replace
ain convert --promote-locale en-US --dry-run --json
```

Converts locale sources losslessly while preserving JSONC/`.i18n` comments and manifest order, optionally strips a legacy tag prefix (`--strip-tag-prefix` defaults to the manifest `tag_prefix`), adopts a missing legacy seed (`--seed`), assigns a default `--scope` (`frontend`/`backend`/`shared`) to messages with unset scope, backfills missing semantic keys (deterministic conforming `default.<source_slug>` keys with collision suffix), and updates the project config/generated outputs. `--rename-map <path>` (relative to the project root) writes `{schema_version, source_locale, stripped_tag_prefix, tag_map, mappings:[{old_tag,new_tag,key,source,new_variable}]}` after a non-dry-run conversion for mechanical identifier codemods. `--promote-locale <locale>` is an alias for `set-source-locale` and cannot be combined with `--to` or any other conversion flag.

### `set-source-locale`

```bash
ain set-source-locale en-US --dry-run --json
ain set-source-locale en-US --mapping-out locale-migration.json
```

Promotes an existing locale to the canonical source locale. The promoted locale's translations become the new canonical `source` texts; the old source locale's text is demoted to its translation for that locale. Tags, slots, semantic keys, contexts, descriptions, namespaces, scopes, and other locale translations are preserved. The manifest and config `source_locale` are updated, `go_output` plus configured codegen targets are regenerated (constant prefixes such as `CN_*` → `EN_*` may change), and `--dry-run` validates and reports without writing.

Because generated variable names embed the primary locale code (for example `EN_<tag>_<slug>` → `CN_<tag>_<slug>`), promotion can rename variables even though tags and keys stay the same. `--mapping-out <path>` (relative to the project root) writes a machine-readable mapping file on a non-dry-run promotion:

```json
{
  "schema_version": 1,
  "from": "zh-CN",
  "to": "en-US",
  "old_variable_prefix": "CN",
  "new_variable_prefix": "EN",
  "mappings": [
    { "tag": "JehP", "key": "default.thank_you", "source": "Thank you", "old_variable": "CN_JehP_thank_you", "new_variable": "EN_JehP_thank_you" }
  ]
}
```

Use the mapping to update code references, then run `ain update` to refresh manifest locations and the SQLite index. Human output notes `variable_prefix <old> -> <new>; renamed_variables=<n>` and `mapping_out=<path>` when applicable; `--json` includes `old_variable_prefix`, `new_variable_prefix`, `renamed_variables` (`omitempty`), and `mapping_out` (`omitempty`).

Validation runs up front and collects every rejected message: missing/blank translations in the promoted locale, CJK rules when the new source locale starts with `en`, and placeholder/format-verb incompatibilities between the new source and any existing non-empty translation. Any rejection fails the command before writing and reports the offending `tag`, `key`, `source`, and `reason` (the JSON `rejected` array always lists all of them, including on validation failure). `--json` prints `{from, to, messages, dry_run, changed, old_variable_prefix, new_variable_prefix, renamed_variables, mapping_out, rejected}`. `ain convert --promote-locale <locale>` is the same operation (without `--mapping-out`).

### `remove`

```bash
ain remove DrFj --dry-run --json
ain remove sync.readiness.title --json
ain remove DrFj --keep-slots --json
ain remove --prune-unused --dry-run --json
ain remove --prune-unused --compact --dry-run --json
```

Removes one message selected by exact tag/UNID or semantic key from the manifest and from every locale file. By default, tags are derived from `(seed, slot)`, so removal compacts sequential slots: every later message receives a new tag (and therefore a new generated variable identifier). The report lists the complete `mappings` (`{old_tag, new_tag, key, source, old_variable, new_variable}`), counts (`remaining`, `retagged`, `removed_translations`), and the removed message identity (`removed_tag`, `removed_key`, `removed_source`). When `retagged > 0`, human output prints a tip recommending `--keep-slots` (or `--prune-unused`). Review `--dry-run` first and update code references (Go `i18n.EN_*`, frontend identifiers/constants, `NSLocalizedString` keys, etc.) to the new tags/variables; generated outputs are refreshed on a real run.

With `--keep-slots`, the removed slot is tombstoned in the manifest's sorted `removed_slots` list instead of compacting later messages, so no remaining tag or generated variable changes (`retagged: 0`). The report includes `keep_slots: true` and `tombstoned_slots`; tombstoned slots are never reused, and new messages allocate after `max(message slot, removed slot) + 1`. A manifest with tombstones is written as `schema_version: 2` (or `schema_version: 3` when `identifier_slug` fields are present).

`ain remove --prune-unused` requires `ain check` to report no violations other than `unused_threshold` (unreliable unused detection from scan/generated/translation errors refuses the prune) and removes every message currently reported unused by Check (`unused_tags`) in one batch with no tag/key selector argument. Messages with `usage: resource`, messages selected by any configured `apple_strings` target (after message filters), and messages explicitly selected by a target's `message_keys`/`message_keys_file` count as used and are protected from pruning; frontend template/concat dynamic prefixes also protect matching keys. Stable tombstoned slots are the default; pass `--compact` to compact remaining messages once (reporting `retagged` and `mappings`). `--compact` is only valid with `--prune-unused`, and `--compact` + `--keep-slots` are incompatible. The report fields are `dry_run`, `keep_slots`, `remaining`, `retagged`, `tombstoned_slots`, `removed_translations`, `removed_tags`, `removed_keys`, and `mappings`. Recommended workflow: run `ain check --json` and review `unused_tags`/`unused_keys`, try `ain remove --prune-unused --dry-run` first, then run without `--dry-run`. List outputs are truncated in human mode (use `--json` for the full lists). Older ai18n binaries (before `1.2.0`) reject a schema_version 2 manifest at the header with an `unsupported manifest header` error instead of an opaque slot error; bump `generated_version` and upgrade before editing with older binaries, and upgrade before pruning with stable slots (or use `--compact` to clear tombstones; the resulting schema_version is `1`/`2`/`3` depending on remaining `removed_slots`/`identifier_slug`, and a no-op prune with zero unused messages leaves files unchanged).

### `edit-source`

```bash
ain edit-source --key sync.readiness.title --source "Sync status" --dry-run --json
ain edit-source --key app.display_name --strings-key CFBundleDisplayName --json
ain edit-source --tag DrFj --source "New source" --strings-key CFBundleName
ain edit-source --key digest.title --usage resource --json
ain edit-source --key digest.title --usage "" --json
```

Updates one message's canonical source text, Apple `.strings` key override, and/or usage metadata while preserving its stable tag, slot, semantic key, metadata, and all translations; at least one of `--source`, `--strings-key`, or `--usage` is required. The new source is validated (including CJK rules for `en*` source locales) and checked against every non-empty translation for placeholder/format-verb compatibility before writing. `strings_key` (1–128 characters starting with an ASCII letter or digit followed by letters/digits/`_ . : / -`) must be unique across the manifest; a blank `--strings-key` is rejected. `--usage` accepts `resource` or an empty value (`--usage ""`) to clear usage; other values fail with `invalid message usage ... (expected resource or empty)`. The semantic key and reserved `default.*` `identifier_slug` are preserved (captured before the source change), so generated identifiers stay stable across `edit-source`; key renames recompute the slug. The report includes `old_variable`, `new_variable`, `variable_changed`, `old_strings_key`, `new_strings_key`, `strings_key_changed`, `old_usage`, `new_usage`, `usage_changed`, and `translations_checked`; human output prints `strings_key_changed`, `usage_changed`, `old_strings_key`, `new_strings_key`, `old_usage`, and `new_usage`. `--json` prints `{tag, key, old_source, new_source, old_strings_key, new_strings_key, strings_key_changed, old_usage, new_usage, usage_changed, old_variable, new_variable, variable_changed, translations_checked, dry_run, changed}`.

### `merge`

```bash
ain merge ../wrapper/i18n/manifest.json --dry-run --json
ain merge ../other-catalog
```

Merges another catalog with the same seed and source locale into the current project. `<manifest.json|dir>` accepts a manifest path or a directory containing `manifest.json` (checked at the directory root, `i18n/`, and `backend/i18n/`). Existing target messages are reused by semantic key (source must match), by tag (source must match), or by source+context (when uniquely matching); conflicting keys or duplicate matches fail the merge with details. New messages are appended in sequential slot order; a source tag is preserved only when its slot is the next free slot, otherwise the message is remapped. Translations are copied from the source catalog's sibling `locales/` directory for target locales and fill only empty target translations (validation failures reject the merge). `--no-generate` skips refreshing configured codegen targets after the merge; `--dry-run` previews without writing. `--json` prints `{source, dry_run, added, reused, remapped, translations, tag_map, changes:[{old_tag, new_tag, key, source, context, action}]}` where `action` is `reused`, `added`, or `remapped`.

**Single canonical catalog recipe:** keep one canonical catalog as the source of truth, sync the canonical copy into derived/wrapper projects first, then add wrapper-specific messages after it with semantic keys (`--key`). Parallel divergent slot allocation shifts all later tags because tags are derived from `(seed, slot)`; merging still reuses matching messages by key/tag/source+context and reports every tag change in `tag_map`/`changes`, so update code references from the mapping. Prefer semantic keys for lookup and stable cross-project identity.

### `update`

Refreshes the manifest `locations` from Go source usages, scaffolds missing
tags in existing locale files (the primary locale is filled with the canonical
source; other locales get empty strings), regenerates `go_output` plus every
configured `generate` target, and incrementally refreshes the SQLite
variable-location index (default `locations.sqlite` next to the manifest: `backend/i18n/locations.sqlite` for the default layout, or e.g. `i18n/locations.sqlite` when the manifest is `i18n/manifest.json`; override with `locations_db` or `init --locations-db`). `--json` reports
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
violation exists. Manifest header validation accepts `schema_version` 1, 2, or 3
(2 when `removed_slots` tombstones are present, 3 when any message has
`identifier_slug`; older-schema manifests with newer fields are readable and
upgrade on the next write), and rejects any other version with `unsupported
manifest header`. On success it
prints one summary line:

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
validation unless `unused_threshold` / `--max-unused` is configured. Messages
with `usage: resource` and messages selected by any configured `apple_strings`
target (after `message_scope`/`message_namespace`/`message_keys` filters) count
as used and are excluded from `unused`/`unused_tags`/`unused_keys`, do not
trigger `unused_threshold`, and are protected from `ain remove --prune-unused`;
this lets resource-only entries (InfoPlist strings, markdown/template/manual
`.strings` keys) avoid fake code references. CJK
violations in `add`/`check` errors name the offending code point, category, and
rune index (for example `U+FF08 '（', full-width character at rune 5`); batch
`add` errors include the 1-based item index plus key/source context. When
`frontend_source_dirs` is configured, the summary also prints
`frontend_usages=... frontend_dynamic_usages=... frontend_used=... used=...`;
exact known semantic keys inside ordinary string literals (dynamic metadata)
mark messages used without producing unknown-key violations. Configured
generated output paths are skipped by Go source discovery and frontend usage
scanning automatically (so generated files under source directories do not
self-scan), while generated-file freshness is still verified separately.
`frontend_source_dirs` skips only test/build/vendor/output directories
(`tests`, `test`, `Tests`, `__tests__`, `e2e`, `dist`, `build`, `node_modules`,
`vendor`, `coverage`, `testdata`, `__pycache__`, dot dirs) so application
folders such as `web/src/rpc` and `web/src/db` are scanned; add base names with
`frontend_skip_dirs`. Generated `_pb.ts`/`_pb.js` and
`*_connect.ts`/`.js`/`.mjs`/`.cjs` files are skipped; exclude other generated
trees (for example `web/src/grpc/gen/**`) with `ignore` (shared by frontend
scanning and `ain scan`) or `scan_ignore` (`ain scan` only), which support
trailing `/**`; `generated_file_patterns` adds base-name/root-relative
`path.Match` globs (`*` does not cross `/`).

**Target-aware frontend validation.** When web codegen targets are configured
(`javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `angular`, `key_map`,
`locale_json`, `locale_json_keyed`, `namespace_manifest`; runtime-only
`vue_runtime` does not count), or `swift` targets for Swift files, the frontend scanner
validates each static reference against the union of messages included by the
relevant configured targets after their `message_scope`, `message_namespace`,
`message_keys`/`message_keys_file`, and `exclude_shared` filters. A static
reference in a web TS/JS/Vue file to a frontend-visible message not included in
any configured web target is a fail-closed violation naming the key or
identifier, tag, scope, category (`web` or `swift`), and target labels/filters
(for example `frontend message key "common.ok" ... (tag ..., scope shared) is not
included in any configured web target (vue web/src/i18n/messages.gen.ts
[message_scope=frontend, exclude_shared=true])`). Swift files validate the same
way against configured `swift` targets (`swift message ... not included in any
configured swift target (...)`). Dynamic key string literals (metadata) for
excluded messages do not raise violations and do not mark them used; allowed
dynamic literals still mark messages used. When no relevant targets are
configured for a category, the previous visible-scope behavior applies.
Backend-scope messages remain unavailable as before.

Concrete example: a shared message `common.ok` is included by a Swift target
(`message_scope: shared`) but excluded from every web target (for example `vue
web/src/i18n/messages.gen.ts [message_scope=frontend, exclude_shared=true]`).
A web `t("common.ok")` now fails Check with a web-target exclusion violation,
while Swift usage remains valid and marks the message used. Adjust the target
filters to include the message (for example drop `exclude_shared` or add a
`key_map`/target covering it), stop referencing it from web code, or add an
`ai18n-ignore` marker when the reference is intentional.

`--json` includes `missing_total` (count of missing or blank translations across
all locales, matching the length of `ain missing --json`), `usage_by_language`
(static recognized references per language: `go`, `ts`, `tsx`, `js`, `jsx`,
`mjs`, `cjs`, `vue`, `swift`; frontend dynamic-key literals are excluded from
`usage_by_language` counts), and `used_by_language` (distinct messages
referenced per language, including frontend dynamic-key recognition). Both
maps are omitted when empty. For scripts that only need missing translations,
`ain missing --json` prints a flat array; do not look for `missing_total` in
`ain missing --json` (it is a `check --json` field). See the full field list in
[JSON reports](#json-reports).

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
`--message-scope` (`frontend`, `backend`, `shared`; `frontend` keeps `frontend`
and `shared`, `backend` keeps `backend` and `shared`, `shared` keeps only
`shared`, unset scope is excluded),
`--message-keys` (comma-separated semantic-key/tag exact values or
`path.Match` globs; `*` = all) or `--message-keys-file <path>` (UTF-8 text file
relative to the project root; one or more comma-separated patterns per line,
trimmed, with blank and `#` lines ignored; an empty pattern list fails with
`message_keys_file <path> contains no patterns`) filter messages before
rendering. `--exclude-shared` additionally drops `shared`-scoped messages so
`--message-scope frontend --exclude-shared` produces strictly frontend-only
output (no native/shared copy leaking into web bundles); `--allow-empty`
permits a filtered target that selects zero messages (otherwise generation and
`ain check` fail with `target <lang> (<output>) filter selected 0 messages;
check message_scope/message_namespace/message_keys/exclude_shared or set
allow_empty: true (--allow-empty); if a message namespace/scope/key change
emptied this target, update the target's
message_namespace/message_scope/message_keys accordingly (empty-target guard
triggered by this batch) — migrate in two steps with ain add --batch-file ...
--no-generate, update the target config, then run ain update`).
`allow_empty: true` is only a temporary escape hatch; for metadata migrations
use the two-step workflow under [`add`](#add) (update metadata with
`--no-generate`, update target filters, then `ain update`). `--message-keys`
and `--message-keys-file` are mutually exclusive (passing both is a usage error,
exit `2`); config targets use `message_keys` (comma-separated string or
YAML/JSON string list) or `message_keys_file`, also mutually exclusive, plus
`exclude_shared` / `allow_empty` booleans. Filters combine with AND; a key
pattern matches a message's semantic key or its stable tag. For example,
`locale_json_keyed` with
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

**`apple_strings` target:** `ain generate --language apple_strings --out <dir|pattern> [--class Localizable|InfoPlist] [--locale <locale>]` writes Apple `.strings` files. With a directory `--out`, files go to `<out>/<locale-dir>.lproj/<Class>.strings` using built-in Apple locale directory aliases (for example `en-US` → `en.lproj`, `zh-CN`/`zh-SG` → `zh-Hans.lproj`, `zh-TW`/`zh-HK` → `zh-Hant.lproj`, `ja-JP` → `ja.lproj`, `ko-KR` → `ko.lproj`, `es-ES` → `es.lproj`, `fr-FR` → `fr.lproj`, `sr-Latn-RS` → `sr-Latn.lproj`; other locales fall back to the language subtag or language-script). Pattern `--out` values replace `{locale}` with the raw locale tag and `{locale_dir}` with the mapped directory alias. Config targets may set `locale_dirs` (locale tag → safe directory name) to override aliases; if two locales resolve to the same output path, generation fails and asks you to set `locale_dirs`. `--class` is the table name (default `Localizable`; use `InfoPlist` for `InfoPlist.strings`), and `--locale` restricts output to one locale. All locales are generated in deterministic order (primary first, then `locale_order`, then sorted) unless restricted. Keys use the per-message `strings_key` when set, then the semantic key, then the generated tag (`strings_key` → `key` → `tag`); `message_keys` selection filters still match semantic keys/tags, not `strings_key`. Values are the locale translation with canonical source fallback when missing/empty; duplicate keys are an error; and values use `.strings` escaping for backslash, double quote, newline, CR, and tab with generated provenance comments. `ain check` validates every generated `.strings` file for freshness, and `ain generate --json` lists every generated path. The same `message_keys`/`message_scope`/`message_namespace`/`exclude_shared`/`allow_empty` filters apply; if a metadata change empties the filtered set, the target fails with the empty-target migration hint, so keep InfoPlist/resource entries in a dedicated namespace (for example `macapp_resources`) and update the target filter in the same two-step migration described under [`add`](#add).

```bash
ain generate
ain generate --language react --out frontend/src/i18n/messages.ts
ain generate --language php --out app/I18n/Messages.php \
  --namespace 'App\I18n' --class Messages
ain generate --language apple_strings --out macapp/Resources
ain generate --language apple_strings \
  --out 'macapp/Resources/{locale}.lproj/Localizable.strings'
ain generate --language apple_strings \
  --out 'macapp/Resources/{locale_dir}.lproj/InfoPlist.strings' --class InfoPlist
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
  `js_string_assignment`, `js_dialog`, `js_toast_message`,
  `js_language_ternary`, `js_language_map`, `js_language_branch` (including
receiver-aware Map/Set `.has(lang)`, `in`/`Object.hasOwn`/`labels.hasOwnProperty(lang)`/`Object.prototype.hasOwnProperty.call`/`Object.keys(labels).includes`/`Object.keys(labels).some` and truthy `labels[lang]` locale-existence conditions), `js_parse_error`, `go_error_text`,
  `go_http_error`, `go_response_message`, `go_html_template`,
  `python_error_text`, `python_http_error`, `python_response_message`,
  `swift_ui_string`, `swift_ui_property`, `swift_i18n_literal`,
  `swift_localized_error_text`, `swift_interpolated_string`,
  `swift_multiline_string`. Project extensions in config adjust scanner vocabulary: `scan_mixed_units_add`/`scan_mixed_units_remove` (lowercase unit tokens; remove wins), `scan_copy_attributes_add`/`scan_copy_attributes_remove` (copy-like JSX/Vue attribute names), and `frontend_key_callers_add` (exact identifier/dotted static key callees for `check` frontend usage). See [`coding-i18n.md`](coding-i18n.md#8-project-vocabulary-extensions-when-built-ins-do-not-fit). `js_language_ternary` reports direct hardcoded
  user-facing string literals in either branch of language-condition ternaries
  (including nested-ternary branches; non-interpolated backtick template
  literals are reported as before; interpolated template branches are reported
  under the same kind with JavaScript guidance: simple identifier
  interpolations become placeholders and reserve their names (`${count}` ->
  `{count}`; `${value}` stays `{value}` even after complex expressions),
  complex expressions use `value`/`value2` skipping reserved names, duplicate
  expressions share one placeholder, `${...}` with `}` inside
  strings/objects/nested templates is scanned, and template escapes are
  decoded in finding text/suggestions (`\u00e9` -> `é`, `\'` -> `'`,
  `\${literal}` -> `${literal}`; escaped-only `\${...}` text is literal
  copy), and the suggestion is `ain add
  "<source with {placeholder} tokens>"` followed by
  `t("<tag-or-key>", { name: expr })` (for example
  `t("<tag-or-key>", { count: count, total: total })`), while
  interpolation-only `${name}` templates and parenthesized single branch
  literals are skipped; a language-condition ternary nested inside a call is
  still scanned)
  in `.js`/`.jsx`/`.ts`/`.tsx`/`.mjs`/`.cjs`/`.vue` files (for example
  `lang === 'en' ? 'Sports & Health Workbench' : t('nav.workbench')` or
  `effectiveLanguage.value === 'en' ? 'Copy' : t('key')`), including `===`,
  `!==`, `==`, `!=`, reversed comparisons (`'en' === lang ? ...`), optional
  parentheses, multi-line branches, Vue `<script>`, template `{{ ... }}`
  interpolations, and bound attribute expressions (for example
  `:title="lang === 'en' ? 'Copy' : t('title')"`). Locale condition literals
  are matched case-insensitively (`'en'`, `'EN'`, `'en-US'`, `'EN-US'`,
  `'ZH-CN'`, script tags such as `'zh-Hans'`); bare 2-3 letter codes must be
  common language codes from the built-in list, region/script suffix segments
  (2 letters, 3 digits, 4-letter script) are accepted, and hyphenated
  class/copy tokens such as `Log-in`, `Wi-Fi`, `Pre-order`, `Co-op`, and
  `bg-red` are not locale codes (capitalized/mixed-case copy like `Log-in` is scanned,
  not skipped). Derived/alias language variables bound with simple `const`/`let`/`var` declarations (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) are recognized in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`), while non-language bindings like `other.getItem('theme')` stay silent. Normalization/method conditions are recognized too:
  `.toLowerCase()`/`.toUpperCase()` and no-argument getter calls on the
  language chain (`lang?.toLowerCase() === 'en'`, `lang.toUpperCase() === 'EN'`,
  `getLang() === 'en'`, `getLang()?.toLowerCase() === 'en'`,
  `lang.trim().toLowerCase() === 'en'`), `String(expr)`/`Number(expr)`/
  `Boolean(expr)` wrappers and parenthesized fallback subjects such as
  `(lang || 'en').toLowerCase() === 'zh'` or
  `(lang || 'en').toLocaleLowerCase() === 'zh'`, other normalization chains on
  the subject or inside method arguments (`.toLocaleLowerCase()`,
  `.toLocaleUpperCase()`, `.trimStart()`, `.trimEnd()`, `.slice(...)`,
  `.substring(...)`, `.substr(...)`, `.split(...)`, `.replace(...)`,
  `.replaceAll(...)`, `.padStart(...)`, `.padEnd(...)`, `.normalize()`,
  `.concat(...)`), bracket indexing and optional chaining/calls (`?.(`
  accepted anywhere a method call is recognized, e.g.
  `navigator.languages?.[0]?.startsWith?.('zh')`,
  `Intl.DateTimeFormat().resolvedOptions().locale?.startsWith?.('zh')`,
  `lang?.toLowerCase?.() === 'zh'`), Map/Set `.has()` locale checks
  (`map.has(lang)`, `set.has(lang.toLowerCase())`, inline
  `new Map([...]).has(String(lang))` / `new Set([...]).has(...)`, optional
  `map?.has(lang)` / `map.has?.(lang)`, wrapped/normalized subjects such as
  `String(lang)` or `(lang || 'en').toLowerCase()`; receiver-aware: only
  inline or variable-bound Map/Set receivers whose literal entries are locale
  codes are recognized, such as `new Map([['zh', 'zh'], ['en', 'en']])`,
  `new Set(['zh', 'en'])`, `const map = new Map(...)` / `const set = new Set(...)`,
  and parenthesized/asserted equivalents, while non-locale receivers like
  `new Map([['a', 'A']])`/`new Set(['read', 'write'])` and non-language
  `.has(role)` stay silent), locale-existence checks (`(lang in labels)` /
  `lang in labels` with a locale-keyed object literal/binding like
  `{ zh: true, en: true }`, `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`,
  `Object.prototype.hasOwnProperty.call(labels, lang)`, `Object.keys(labels).includes(lang)` /
  `Object.keys(labels).some((k) => k === lang)` and other array methods over `Object.keys(labels)`,
  and truthy locale-map index checks like `labels[lang] ? ... : ...` (`{ zh: true, en: true }`);
  non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent), `.startsWith('en')`/`.endsWith('zh')`/`.includes('en')`
  on language chains (`navigator.language?.toLowerCase?.().startsWith('zh')`,
  `lang.includes('en')`), regex literal checks containing a locale code token
  with optional flags on language-ish subjects (`/^zh/i.test(navigator.language)`,
  `navigator.language.match(/^zh/i)`, `/^(zh|en)/i.test(String(navigator.language || ''))`,
  `(navigator.language || '').match(/^zh/i)`, plus result comparisons/combinations (`!== null`, `=== true`, `&& ...`), `.exec()`, `.search(...)`, and wrapped `(/^zh/i).test(...)`), and array literal checks
  (`['en', 'zh'].includes(lang)` / `['EN-US'].includes(lang?.toLowerCase())`,
  variable-held locale arrays such as `const arr = ['zh', 'en']` with `.includes`/`.indexOf`/`.lastIndexOf`/`.some`/`.find`/`.every`/`.findIndex` (e.g. `arr.includes(lang)`, `arr.indexOf(lang) !== -1`, `arr.find((x) => x === lang)`, `arr.findIndex((x) => x === lang) >= 0`; non-locale arrays stay silent),
  `.indexOf()` comparisons to integer literals such as
  `['zh', 'en'].indexOf(lang) >= 0`, `!== -1`, `> -1`, `=== -1`, reversed `0 <= ['zh', 'en'].indexOf(lang)` / `-1 !== ...`, parenthesized `(['zh', 'en'].indexOf(lang)) >= 0`, string `lang.indexOf('zh') >= 0`, and callback `lang.toLowerCase().indexOf(x) >= 0`, and
  `.some()`/`.find()`/`.every()`/`.findIndex()` callbacks such as
  `['zh', 'en'].some((x) => lang.startsWith(x))`,
  `['zh', 'en'].every((x) => x !== lang)`, reversed
  `['zh', 'en'].some(x => x === lang)`, `.findIndex((x) => x === lang) >= 0`/`!== -1`/`=== -1`,
  multi-parameter/`function`/rest/destructured/TypeScript typed callbacks,
  parenthesized arrays (including TS `as const`/`satisfies` assertions) and TypeScript typed callback parameters/return types `(['zh', 'en']).some(...)`, normalized/wrapped or extra
  callback arguments such as `lang.startsWith(x.toLowerCase())` or
  `lang.startsWith(x, 0)`, callback/fromIndex `indexOf` variants such as
  `(x) => lang.startsWith(x)`, `indexOf(lang, 0)`, `lastIndexOf(lang, 1)`, `includes(lang, 0)`, and `['zh', 'en'].find(x => lang === x)`);
  `foo(lang) === 'en'` is not treated as a language condition, and interpolated
  locale-condition literals still do not match. Branch literals
  nested inside call arguments/arrays/objects/parentheses (such as `t('key')`
  arguments), comments, strings/regex/HTML comments, locale-code tokens, dotted
  key tokens, and non-language ternaries are skipped; `${...}` interpolations
  inside template literals are recursively scanned, and literals matching CSS
  declarations using known or hyphenated properties (`font-weight: 600`,
  `color: red`; `status: Active` still warns) or CSS-like class tokens
  (`btn-primary`, `bg-red`, `text-red-500`, `foo_bar`, `foo_bar-baz`,
  BEM `__`/`--` names like `btn__icon`/`btn--primary`; arbitrary custom class
  tokens such as `page-title`, `dir-rtl`, and `step-by-step` are reported) are
  skipped as styling rather than user copy; JSX/Vue text nodes and
  `<pre>`/`<code>` code samples are skipped for this rule. Put both branches in
  the catalog with `t(...)`; suppress intentional custom class names or
  remaining style literals with `ai18n-ignore`, `scan_allowlist`, or
  `scan_ignore_kinds: [js_language_ternary]`. `js_language_map` reports
  hardcoded user-facing values in object literals keyed by locale codes
  (>=2 locale-code keys, optional `default`/`fallback` keys, e.g. `({ zh: '中文文案', en: 'English copy' })[lang]`
  or quoted keys `{ 'zh-CN': '...', 'en-US': '...' }`), in
  `Object.fromEntries` locale maps from pair arrays or `new Map(...)`
  (optional `Object?.fromEntries`, trailing commas, TS `as const`, >=2
  locale-code keys, optional `default`/`fallback` keys, same
  technical/CSS/placeholder value filters including nested object-literal
  values, template interpolation with placeholder guidance; locale-code values
  such as `zh-CN`/`en-US` and non-locale key arrays stay silent),
  `new Map([['zh', '中文 new Map'], ['en', 'English new Map']])` maps only when
  used with a language lookup (chained `.get(lang)`/`.get(locale)` or a
  variable later accessed with `.get(language)`; maps without a lookup and
  non-language `.get(role)` stay silent), computed-key maps keyed
  by a bare language subject (e.g. `const u = { [lang]: 'Computed key copy' }`
  or `{ [(lang || 'en').toLowerCase()]: 'Copy' }`), and object literals
  inside language-condition ternary branches (e.g.
  `lang === 'zh' ? ({ name: '中文文案', email: '邮箱' }[field] || '') : t('k')`);
  including nested locale objects and interpolated template values with
  JavaScript placeholder guidance. Technical keys (HTTP/style/config keys)
  are skipped at field-map layers, nested locale objects are scanned, and map
  values suppress only known HTTP methods, ISO currency codes, timezone
  regions, direction tokens (`ltr`/`rtl`), locale codes, CSS/class tokens,
  and code-like/technical strings; plain uppercase UI copy like `OK`/`CANCEL`
  and slash copy `Yes/No`/`N/A` still warn, and non-language-branch objects
  are skipped. Its suggestion tells you to add the values to the catalog and
  select them via `t(...)` instead of locale-keyed or language-branch maps;
  suppress with `ai18n-ignore`, `scan_allowlist`, or
  `scan_ignore_kinds: [js_language_map]`. JS/TS/JSX/TSX/Vue files that cannot be parsed yield a `js_parse_error` warning at the real error offset with file-relative message coordinates (including malformed/unterminated mustaches with unbalanced brackets, missing `}}`, or unterminated literals; suppressible via `scan_ignore_kinds`). `js_language_branch` reports
  hardcoded copy in language-conditioned imperative/logical branches without a
  ternary: logical fallbacks (`(lang === 'zh' && 'Logical and copy') ||
  'English fallback'`, `lang === 'zh' && '...'`), `switch (lang) { case 'zh':
  return '中文 switch 文案'; case 'en': return 'English switch copy' }`, and
  `if (lang === 'zh') { return '中文 if 文案' } else { return 'English if
  copy' }`, assignment/declaration branches inside `if`/`switch` blocks such as
  `if (lang === 'zh') { label = '中文 assignment' } else { label = 'English
  assignment' }` or unbraced single-statement assignments like
  `if (lang === 'zh') declared = '中文 declared assignment'; else declared =
  'English declared assignment'`, or single-line `if (lang === 'zh') return
  '中文 if 单行'; return 'English fallback line'` returns. Branch conditions
  also recognize derived/alias language variables through simple `const`/`let`/`var` bindings (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), locale Map/Set `.has(lang)` checks (`map.has(lang)`,
  `set.has(lang.toLowerCase())`, inline `new Map([...]).has(String(lang))` /
  `new Set([...]).has(...)`, optional `map?.has(lang)` / `map.has?.(lang)`,
  wrapped/normalized subjects such as `String(lang)` or
  `(lang || 'en').toLowerCase()`; receiver-aware: only inline or
  variable-bound Map/Set receivers with locale-code literal entries are
  recognized, so non-locale `new Map([['a', 'A']])` / `new Set(['read',
  'write'])` receivers and non-language `.has(role)` stay silent), and
  locale-existence checks (`(lang in labels)` / `lang in labels` with a
  locale-keyed object literal/binding like `{ zh: true, en: true }`,
  `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`, `Object.prototype.hasOwnProperty.call(labels,
  lang)`, `Object.keys(labels).includes(lang)` / `Object.keys(labels).some((k) => k === lang)` and other
  array methods over `Object.keys(labels)`, and truthy locale-map index checks like `labels[lang]`;
  non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent).
  Single-letter function parameters
  used as language subjects are inferred for branch conditions and switch
  discriminants (`function byParam(l) { if (l === 'zh') return '中文 param
  copy'; return 'English param fallback' }`); language-named parameters
  (`locale`, `lang`) work as before and arbitrary non-language parameters
  (`action`, `role`) stay skipped. In `.js` files plain assignments are no
  longer misclassified as `jsx_attribute` (JSX attributes remain reported in
  JSX/Vue/JSX-context `.js`, including `.js`/`.mjs`/`.cjs` parsed via JSX/TS grammar fallback and Vue `<script lang="jsx">`/`"tsx"`; nested non-language ternary literals inside a language-conditioned ternary report as `js_language_ternary`; either `||`/`??` operand counts as a locale subject; assigned/reassigned Map/Set bindings are tracked; mixed JSX/Vue text runs adjacent to `{...}`/`{{ ... }}` interpolations report as `jsx_text`; literal-only rendered results (including literal-only ternaries, plus template literals that are only interpolation wrappers such as `` `${cond ? 'Yes' : 'No'}` ``) in Vue copy-like bound attributes (`:text`, `:title`, `:aria-label`, ...) and `{{ ... }}` interpolations report as `jsx_attribute`/`jsx_text`, while technical `:id`/`:class`/`:key` attributes, `t(...)` calls, generated constants, and lowercase hyphen/underscore identifier fragments in concatenation (`'row-'`, `'-suffix'`) stay silent; health/fitness units (`min`, `hr`, `bpm`, `kcal`, `mi`, `ft`, `ml`, `spm`, `mg`, `yd`, `lb`, `oz`, `mmHg`, `rpm`, `spO2`, `mmol`, `reps`, `sets`, ...) and compound ratio units (`min/km`, `mL/kg/min`, `mmol/L`) are filtered from mixed text; unambiguous mixed-case spellings starting lowercase (`mL`, `dL`, `mmHg`) are filtered while ambiguous uppercase/title-case short variants (`HR`, `Mi`, `ML`) are preserved as copy; `v-pre` on an HTML void element (`<img v-pre>`, `<input v-pre>`, `<br v-pre>`, ...) skips only that tag; self-closing `<script ... />`/`<style ... />` Vue blocks do not swallow following blocks). Guidance adds values to the catalog and
  uses `t(...)`; template interpolation uses `t("<tag-or-key>", { name: expr
  })` with an `ain add` suggestion like ternary; suppress with
  `ai18n-ignore`, `scan_allowlist`, or
  `scan_ignore_kinds: [js_language_branch]`. `go_html_template` reports Go raw/interpreted
  strings containing HTML markup with visible user-facing copy (for example
  Wails 503 error pages); its suggestion is to extract visible text into
  catalog messages and render HTML with a template using translated strings
  (no `ain add` whole-HTML suggestion). Swift scanning masks comments and
  checks SwiftUI text constructors/modifiers (`swift_ui_string`),
  AppKit/SwiftUI UI string arguments and property assignments
  (`swift_ui_string` / `swift_ui_property`, including `localizedReason` labels
  and `LAContext` `localizedCancelTitle`/`localizedFallbackTitle`),
  `withTitles: [...]` arrays, and literal user-facing copy passed to
  `I18n.t`/`I18n.translate` (`swift_i18n_literal`; semantic keys and generated
  tags are not flagged). It also reports NSError `userInfo` localized keys
  (`NSLocalizedDescriptionKey`, `NSLocalizedFailureReasonErrorKey`,
  `NSLocalizedRecoverySuggestionErrorKey`, `NSLocalizedFailureReason`,
  `NSLocalizedRecoveryOptions`) as `swift_localized_error_text`, strings
  returned from `LocalizedError` `errorDescription` / `failureReason` /
  `recoverySuggestion` implementations, error-named String/String?-returning
  helpers (`describe*`, `*errorMessage*`, `*failureMessage*`, `*cleanMessage*`),
  and string literals passed as associated values to `LocalizedError` cases
  (`VaultError.commandFailed("…")`) (`swift_localized_error_text`; suppress
  internal non-UI helpers with `scan_ignore_kinds` or `ai18n-ignore`). Ternary
  property assignments (`label.stringValue = en ? "a" : "b"`, including
  multi-line branches) are reported as `swift_ui_property`.

  Swift helper boundaries: same-file `String`-returning helpers with at least
  one `String` parameter are treated as localized helpers, and their top-level
  string-literal arguments are reported as `swift_ui_string` (dictionary keys
  and nested call arguments such as `["brand": x]` inside `I18n.t(...)` are not
  flagged; skipped helper names: `log`, `debug`, `print`, `trace`, `NSLog`,
  `dump`, `debugPrint`, `assert`, `precondition`, `fatalError`, `write`,
  `append`, `query`, `exec`). All same-file `String`/`String?`-returning helper
  return literals with user-facing text are reported: error-named helpers
  (`describe*`, `*errorMessage*`, `*failureMessage*`, `*cleanMessage*`) as
  `swift_localized_error_text`, others as `swift_ui_string`. Generic helper
  return scanning skips technical helper names (suffixes `code`, `key`, `id`,
  `identifier`, `token`, `status`, `state`, `path`, `url`, `uri`, `ext`,
  `extension`, `mime`, `format`, `date`, `time`, `timestamp`, `slug`, `hash`,
  `signature`, `header`, `query`, `scheme`, `host`, `port`, `version`, and
  names containing `language`, `locale`, or `authorization`) plus short
  lowercase technical tokens (for example `en`, `zh`, `authorized`); code-like
  and date/time format tokens are also excluded. Dictionary keys inside
  `I18n.t` parameter dictionaries or `LocalizedError` dictionaries are not
  flagged. Matched literals containing interpolation (`\(...)`) are emitted as
  `swift_interpolated_string` instead of the domain kind with no `ain add`
  suggestion, except `LocalizedError`-context strings which keep
  `swift_localized_error_text` with the same no-`ain add` interpolation
  guidance; convert them to catalog placeholders (`"…{name}"`) and
  `I18n.t(..., ["name": expr])`. Multiline Swift strings (`"""..."""`) and raw
  string literals (`#"..."#`) are skipped by default; set config
  `scan_swift_multiline: true` to opt in and report user-facing multiline/raw
  strings as `swift_multiline_string` (suppressible via `scan_ignore_kinds`).
  Inner text of HTML/JSX `<code>`/`<pre>` elements and Vue `v-pre` subtrees (including `v-pre` on HTML void elements, which skips only that tag) are skipped by default (for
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
ai18n: scan files=3 errors=1 warnings=3 ignored=0 (paths=0 allowlist=0 kinds=0 lines=0)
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
  "ignored": 0,
  "ignored_paths": 0,
  "ignored_allowlist": 0,
  "ignored_kinds": 0,
  "ignored_lines": 0
}
```

Supported source extensions are `.go`, `.js`, `.jsx`, `.ts`, `.tsx`, `.mjs`,
`.cjs`, `.vue`, `.swift`, and `.py`; test files (`*_test.go`, `*.test.*`, `*.spec.*`),
`*.min.js`, `*.min.css`, `*.d.ts`, files containing `Code generated by
ai18n` in the first 2 KiB, `_pb.ts`/`_pb.js` generated protocol files, Go files
with the standard `// Code generated ... DO NOT EDIT.` header before the
package clause (for example protobuf, Connect, or sqlc outputs), and configured
generated output paths (`go_output` plus every `generate[].output`) are
skipped. Config `generated_file_patterns` adds `path.Match` globs (base name or
root-relative path) skipped by both `ain scan` and `frontend_source_dirs`
scanning for other generated outputs; generated gRPC frontend files
`*_connect.ts`/`.js`/`.mjs`/`.cjs` are skipped by `frontend_source_dirs` like
`*_pb.ts`/`.js` (`_grpc_web_pb` already ends `_pb`). For generated trees such as
`web/src/grpc/gen/**`, add an `ignore` entry (shared with frontend scanning) or
a `scan_ignore` entry (`ain scan` only), which support trailing `/**`;
`generated_file_patterns` accepts base-name/root-relative `path.Match` globs
where `*` does not cross `/`. Date/time placeholder tokens (`YYYY-MM-DD`, `MM/YY`, `HH:mm`,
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

`ignored` is the total number of skipped files/findings and always equals the
sum of the split counters: `ignored_paths` (files skipped by `scan_ignore`,
`ai18n-ignore-file`, or file-level ignore rules), `ignored_allowlist` (exact
`scan_allowlist` text matches), `ignored_kinds` (`scan_ignore_kinds`
suppressions), and `ignored_lines` (`ai18n-ignore` line markers). Human output
prints all counters on the summary line as
`ignored=<total> (paths=<n> allowlist=<n> kinds=<n> lines=<n>)` (for example
`ai18n: scan files=3 errors=0 warnings=0 ignored=2 (paths=1 allowlist=0 kinds=0 lines=1)`). Files pruned by
`ignore`, directory ignore files, or built-in directory/file skips are not
counted in `ignored`. Warnings are heuristic (the scanner only matches known
UI/error/message patterns) and meant for human or agent triage; `ain check`
remains the fail-closed catalog gate.

### `locations`

Queries the SQLite variable-location index maintained incrementally by
`ain update` (default `locations.sqlite` next to the manifest, for example
`backend/i18n/locations.sqlite`; config `locations_db`). The index is limited to scanned Go sources that pass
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
  "generator_version": "v1.2.0",
  "generator_version_source": "cli",
  "cli_version": "v1.2.0",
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

### `agent-read`

```text
ain agent-read [--list] [--json] [topic]
ain agent_read ...             # underscore alias accepted for agent prompts
```

Prints embedded, offline i18n documentation for coding agents without needing
project config or network access. The embedded Markdown comes from the same
`docs/` sources shipped with the repository (`conventions.md`,
`coding-i18n.md`, `configuration.md`, `frameworks.md`, `technical.md`,
`faq.md`, `integration.md`, `codegen.md`, `cli.md`, `translation-tables.md`,
agent guides/workflows; the generic `AGENTS.md` template is embedded as
`agent-template`, while other vendor-specific rule files remain repository-only).
`ain agent-read` / `ain agent-read <topic>` / `--list --json` work without a project config; no-argument or pseudo topics `index`, `list`, `help`, `agent-docs` print the index. Normalization is case-insensitive, treats `_` as `-` before embedded path lookup, cleans relative paths (backslashes, leading `./`/`.\\`, and interior `./`/`..` segments), strips trailing `/` and `.md` and a leading `docs/`, and maps embedded doc paths such as `docs/agents/README.md`, `docs/agents/templates/AGENTS.md`, and `docs/agents/workflows/add-message.md` to their topics (for example `./docs/coding-i18n.md` and `docs/./coding-i18n.md` both resolve to `coding-i18n`, and `docs/agents/workflows/scan_hardcoded.md` resolves to `scan-hardcoded`). Common starts:

```sh
ain agent-read                       # index + quick CLI loop + topic list
ain agent-read --list                # one line per topic
ain agent-read --list --json         # machine-readable topic catalog
ain agent-read python-standard       # Flask/FastAPI/Django standard
ain agent-read js-standard           # Express/Fastify/NestJS TS/JS backend standard
ain agent-read vue-standard          # Vue 3/Nuxt/Vite standard
ain agent-read quickstart            # contract + minimal .ai18n.json + commands
ain agent-read config                # concise config reference
ain agent-read agent-template        # generic AGENTS.md rules template
ain agent-read coding-i18n --json    # structured {topic,...,content}
```

Standard topics (`<stack>-standard`, with framework aliases such as `flask`,
`express`, `gin`, `nextjs`, `nuxt`, `laravel`, `rails`, `ktor`) render a focused
document from the normative conventions: non-negotiable rules, target
Where/How/Forbidden rules, rejected patterns, review checklist, the everyday
CLI loop (`ain status/add/update/check/scan`, prune dry-run), bounded dynamic
keys/project extensions, a minimal valid config example, and related topics.
General topics print the embedded reference document directly. `--json` returns
`{usage, topics}` for the index/list (usage `ain agent-read [--list] [--json]
[topic]`) or `{topic, title, summary, kind, targets, aliases, source, content}`
for a document; `--list --json` returns `{usage, topics}` with `name`, `title`,
`summary`, `kind`, `targets`, and `aliases`.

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
  `AddBatchReport` (`MessageInfo` includes `strings_key` when set and `usage`
  when set; batch items accept `usage`).
- `ain set --json`: `{locale, key?, tag?, source?, context?, text, updated}`.
- `ain update --json`: `{messages, usages, vars, added, changed, changed_files, provenance_only, generated}`; with `--quiet --json`, the same object without `generated`.

- `ain generate --json`: `{generated: [...], language?}`.

- `ain check --json`: full field list `ok`, `locales`, `messages`, `vars`,
  `usages`, `go_usages`, `used`, `frontend_usages`, `frontend_dynamic_usages`,
  `frontend_used`, `unused`, `unused_tags`, `unused_keys`, `missing_total`,
  `nonconforming_key_count` (always present, `0` when clean),
  `nonconforming_keys` (always present, `[]` when clean), `usage_by_language`,
  `used_by_language`, `generator_version`, `violations`, `stale_locations`,
  and `conflict_counts`:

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
    "nonconforming_key_count": 0,
    "nonconforming_keys": [],
    "stale_locations": 0,
    "generator_version": "v1.2.0",
    "violations": []
  }
  ```

  `ok` is `true` exactly when `violations` is empty; `violations` is always an
  array (`[]` when valid). `usages` is the legacy name for Go usage locations
  and equals `go_usages` (frontend counts are reported separately as
  `frontend_usages`/`frontend_dynamic_usages`/`frontend_used`; do not treat
  `usages` as total frontend+backend usage). `stale_locations` is always present
  and counts stale manifest location violations (`0` when none).
  `generator_version` reports the effective provenance version used for
  generated headers. Freshness checking intentionally compares generated files
  after masking the provenance `version=` token, so generated files carrying a
  different generator version pass `check` while any body change still fails.
  `used` counts messages referenced by Go locations or frontend scanning;
  `frontend_usages`, `frontend_dynamic_usages`, and `frontend_used` are omitted
  when zero (`omitempty`). `frontend_used` counts distinct frontend-visible
  messages (`frontend`, `shared`, or unset scope) referenced in frontend
  sources (including dynamic string metadata); `frontend_dynamic_usages` counts
  exact known frontend-visible semantic-key string literal occurrences outside
  static calls (including Vue template expression ranges and static key metadata
  attributes such as `I18nT keypath`) plus catalog keys matched by bounded
  template-literal/`+` concatenation dynamic prefixes—including parenthesized
  operands/groups and single-character static segments—narrowed by inline
  literal-union annotations, unannotated `const` literal/ternary initializers,
  and literal-only ternaries where possible. Backend-only messages are excluded from the frontend
  identifier/key maps, so they neither count as frontend usages nor mask
  violations; a static call such as `t("backend.only.key")` still reports
  `unknown frontend message key`. `unused_tags` and `unused_keys` list the
  exact sorted tags and semantic keys counted by `unused` (omitted when zero;
  messages without a semantic key appear only in `unused_tags`), making triage
  possible from `--json` without re-running `ain missing`. Messages with
  `usage: resource`, messages selected by configured `apple_strings` targets,
  and messages explicitly selected by target `message_keys`/`message_keys_file`
  are counted in `used`, not `unused`, and omitted from both unused lists.
  `missing_total` is the count of missing or blank translations across locales
  (matching the length of `ain missing --json`; `ain missing --json` itself
  returns the array, not an object with `missing_total`).
  `usage_by_language` maps each language with static recognized references
  (`go`, `ts`, `tsx`, `js`, `jsx`, `mjs`, `cjs`, `vue`, `swift`) to its usage
  count (frontend dynamic-key literals are excluded); `used_by_language` maps
  each language to the number of distinct messages referenced, including
  frontend dynamic-key recognition. Both maps are omitted when empty. Usage
  counts are global across all configured `frontend_source_dirs`/`go_source_dirs`,
  so shared messages referenced from native Swift/Go code still count as
  frontend-visible usage for web bundles. `conflict_counts` is included when
  conflicts exist, with keys `duplicate_key`, `duplicate_source_or_context`,
  `placeholder_mismatch`, and `fmt_verb_mismatch`. The command still exits `1`
  when violations exist.

  For scripts: use `ain missing --json` for the missing-translation list, and
  `ain check --json` for `missing_total` plus usage/validation fields.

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
- `ain doctor --json`: the `DoctorReport` object including
  `nonconforming_key_count`/`nonconforming_keys` (always present, `0`/`[]` when
  clean) and a non-fatal strict-key warning with migration guidance (`ok`, metadata counts
  including `schema_version`, locale list, violations, optional `warnings`
  array (`omitempty`, non-fatal; see `doctor` above, including unused-message,
  `frontend_skip_dirs`, runtime-target `usage=resource`, `removed_slots`
  tombstone/generated_version, and `identifier_slug`/schema-3
  compatibility warnings; `apple_strings` targets are excluded from coverage
  warnings), hints,
  full `seed`, short `seed_display`, the same
  decoded seed diagnostics, and version provenance fields
  `generator_version`, `generator_version_source`, `cli_version`,
  `generated_version_pinned`; fields are always present, even for short
  seeds). `ok` is based only on `violations`; warnings never change `ok` or the
  exit code. When `generated_version` is pinned to a version whose base semver
  (before `-`/`+` and a leading `v`) differs from the running CLI binary
  version, `hints` includes a reminder to bump the pin on release upgrades;
  matching base versions (including pseudo-versions and `+dirty`) do not warn.
  Human `doctor` shows `profile=<profile>` on its schema line
  and prints a `warnings:` section when warnings are present.
- `ain init` human output includes `profile=basic` after the concise seed
  display; all catalog seeds use handyid Basic mode.

- `ain scan --json`: the `ScanReport` shown above (`errors` and `warnings`
  arrays of finding objects; `ignored` is the total plus split counters
  `ignored_paths`, `ignored_allowlist`, `ignored_kinds`, and `ignored_lines`).
  The command still exits `1` when `errors` is non-empty, or when `--strict` is
  passed and `warnings` is non-empty.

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
- `ain agent-read --json` / `--list --json`: `{usage, topics}` (usage
  `ain agent-read [--list] [--json] [topic]`); `ain agent-read <topic> --json`:
  `{topic, title, summary, kind, targets, aliases, source, content}`.

- `ain search --json`: array of `SearchResult` rows (`tag`, `unid`,
  `variable`, `source`, optional `key`/`context`/`namespace`, `match_kind`
  (`manifest` or `translation`), plus `locale` and `text` for translation
  matches).
- `ain convert --json`: conversion report (`to`, optional `layout`, `dry_run`,
  `messages`, `locales`, optional `stripped_tag_prefix`, `adopted_seed`,
  `seed`, `assigned_scope`, `rename_map` path, `outputs`, and `removed`). The
  tag map itself is written to the file passed to `--rename-map`.
  `convert --promote-locale` prints the `set-source-locale` report instead.
- `ain set-source-locale --json` (and `ain convert --promote-locale --json`):
  `{from, to, messages, dry_run, changed, old_variable_prefix,
  new_variable_prefix, renamed_variables, mapping_out, rejected}` where
  `rejected` is an array of `{tag, key, source, reason}` objects (omitted when
  empty); `renamed_variables`, `mapping_out`, and the prefix fields are
  `omitempty`. `--mapping-out <path>` writes
  `{schema_version, from, to, old_variable_prefix, new_variable_prefix,
  mappings:[{tag, key, source, old_variable, new_variable}]}` on a real
  (non-dry-run) promotion; the resolved path is reported as `mapping_out`.
- `ain remove --json`: `{dry_run, removed_tag, removed_key, removed_source,
  remaining, retagged, keep_slots, tombstoned_slots, removed_translations,
  removed_tags, removed_keys, mappings:[{old_tag, new_tag, key, source,
  old_variable, new_variable}]}` (`mappings` lists every message whose tag
  changed; omitted when none; single-message fields and `removed_tags`/
  `removed_keys` are omitted where not applicable; `--prune-unused` reports the
  batch fields with `keep_slots` true by default and never removes messages
  with `usage: resource` or selected by configured `apple_strings` targets;
  with `--compact` the `omitempty` field is omitted (false)). Tombstones
  written by `--keep-slots`/`--prune-unused` set manifest `schema_version: 2` (or `3` when `identifier_slug` fields are present).
- `ain edit-source --json`: `{tag, key, old_source, new_source,
  old_strings_key, new_strings_key, strings_key_changed, old_usage, new_usage,
  usage_changed, old_variable, new_variable, variable_changed,
  translations_checked, dry_run, changed}`.
- `ain merge --json`: `{source, dry_run, added, reused, remapped,
  translations, tag_map, changes:[{old_tag, new_tag, key, source, context,
  action}]}` where `action` is `reused`, `added`, or `remapped`. `tag_map` maps
  every source-catalog tag to its target-catalog tag.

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
printf 'Save changes\n' | ain add - --key common.save_changes --no-prompt --json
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
| `unknown field` / `field ... not found in type config.Config` / invalid YAML or JSON in config | Both YAML (`.yaml`/`.yml`) and JSON configs are strict; fix the misspelled field name or syntax. Discovery order is `.ai18n.yaml`, `.ai18n.yml`, `ai18n.yaml`, `ai18n.yml`, `.ai18n.json`, `ai18n.json`; `--config` overrides it. |
| `invalid config ...` | Malformed JSON/YAML or an invalid field value (for example a bad locale tag, empty `go_source_dirs`/`scan_dirs`/`ignore`/`scan_ignore` entry, invalid or out-of-range `watch_interval`, `go_skip_dirs`/`frontend_skip_dirs` entry containing `/` or `\`, invalid `generate[].locale_dirs` key/value or use on a non-`apple_strings` target, or a `generate` entry missing `language`/`output`). Fix the file at the path shown. |
| `js_language_ternary` warning on a language-check ternary | A language branch hardcodes copy such as `lang === 'en' ? 'Copy' : t('title')` (or Vue template/bound-attribute equivalent; derived/alias language variables bound with simple `const`/`let`/`var` declarations (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) are recognized in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), case-insensitive locale literals, `.toLowerCase()`/`.toUpperCase()`/getter calls, `String(...)`/`Number(...)`/`Boolean(...)` wrappers and parenthesized fallback subjects, other normalization chains, bracket indexing and optional chaining/calls (`?.(`), `.startsWith()`/`.endsWith()`/`.includes()` language chains, receiver-aware Map/Set `.has(lang)` checks (`map.has(lang)`, `set.has(lang.toLowerCase())`, inline `new Map([...]).has(String(lang))`/`new Set([...]).has(...)`, optional `map?.has(lang)`/`map.has?.(lang)`, wrapped/normalized subjects; only inline or variable-bound Map/Set receivers with locale-code literal entries are recognized, so non-locale `new Map([['a', 'A']])`/`new Set(['read', 'write'])` receivers and non-language `.has(role)` stay silent), locale-existence checks (`(lang in labels)`/`lang in labels`, `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`, `Object.prototype.hasOwnProperty.call(labels, lang)`, `Object.keys(labels).includes(lang)`/`Object.keys(labels).some((k) => k === lang)` and other array methods over `Object.keys(labels)`, and truthy `labels[lang]` on locale-keyed objects like `{ zh: true, en: true }`; non-locale `{ a: true }` and non-locale `other[lang]` stay silent), and `['en', 'zh'].includes(lang)`/variable-held locale arrays such as `const arr = ['zh', 'en']` with `.includes`/`.indexOf`/`.lastIndexOf`/`.some`/`.find`/`.every`/`.findIndex` (e.g. `arr.includes(lang)`, `arr.indexOf(lang) !== -1`, `arr.find((x) => x === lang)`, `arr.findIndex((x) => x === lang) >= 0`; non-locale arrays stay silent)/`.indexOf()` integer comparisons/`.some()`/`.find()`/`.every()`/`.findIndex()` array checks (reversed/multi-parameter/`function`/rest/destructured/TypeScript typed callbacks, parenthesized arrays (including TS `as const`/`satisfies` assertions) and TypeScript typed callback parameters/return types, normalized/wrapped or extra callback arguments, callback/fromIndex `indexOf` variants such as `indexOf(lang, 0)`), `.toLocaleLowerCase()`/`.toLocaleUpperCase()` (e.g. `(lang || 'en').toLocaleLowerCase() === 'zh'`), and regex checks like `/^zh/i.test(navigator.language)`/`(navigator.language || '').match(/^zh/i)`, plus result comparisons/combinations (`!== null`, `=== true`, `&& ...`), `.exec()`, `.search(...)`, and wrapped `(/^zh/i).test(...)` are recognized). Put both branches in the catalog and call `t(...)` for each; for an interpolated template branch, use the JavaScript suggestion (`ain add` with derived `{placeholder}` tokens such as `{count}`/`{total}`; simple identifiers reserve names, complex expressions use `value`/`value2` skipping reserved names, duplicates share one placeholder, and escapes are decoded in finding text and suggestions, with escaped-only `\${...}` text treated as literal copy; then `t("<tag-or-key>", { name: expr })`). CSS declarations (known or hyphenated properties) and CSS-like class tokens (CSS utility prefixes/suffixes, digits, BEM `__`/`--`, snake_case/mixed underscore-hyphen; arbitrary custom class tokens like `page-title`, `dir-rtl`, `step-by-step` are reported), including interpolated class templates such as `btn-${size}`/`btn-${variant}-${size}`, are skipped as styling; for intentional custom classes or other non-UI/style literals use `ai18n-ignore` (same or preceding line), `scan_allowlist` for the exact text, or `scan_ignore_kinds: [js_language_ternary]` for the kind. `scan_ignore_kinds`/`scan_allowlist` never suppress `raw_i18n_literal` errors. |
| `js_language_map` warning on a locale-keyed or language-branch object map | An object literal maps locale codes to hardcoded copy (`({ zh: '中文文案', en: 'English copy' })[lang]`, quoted `{ 'zh-CN': '...', 'en-US': '...' }`), `Object.fromEntries` pair-array or `new Map(...)` locale maps (nested object-literal values included; `Object?.fromEntries`, trailing commas and TS `as const` accepted), `new Map(...)` maps used with a language lookup (`.get(lang)`/`.get(locale)` or a variable later accessed with `.get(language)`; no lookup or `.get(role)` stays silent), uses a computed language key (`{ [lang]: 'Computed key copy' }`, `{ [(lang || 'en').toLowerCase()]: 'Copy' }`), or an object literal inside a language-condition ternary branch holds hardcoded user-facing values (`lang === 'zh' ? ({ name: '中文文案', email: '邮箱' }[field] || '') : t('k')`). Technical keys (HTTP/style/config keys) are skipped at field-map layers, nested locale objects are scanned, and values suppress only known HTTP methods, ISO currency codes, timezone regions, direction tokens (`ltr`/`rtl`), locale codes, CSS/class tokens, and code-like/technical strings; uppercase UI copy like `OK`/`CANCEL` and slash copy `Yes/No`/`N/A` still warn, and non-language-branch objects are skipped. Add each value to the catalog with `ain add` and select it via `t(...)` instead of a locale-keyed/language-branch map; suppress intentional technical maps with `ai18n-ignore`, `scan_allowlist`, or `scan_ignore_kinds: [js_language_map]`. `scan_ignore_kinds`/`scan_allowlist` never suppress `raw_i18n_literal` errors. |
| `js_language_branch` warning on a language-conditioned branch | A language condition selects hardcoded copy without a ternary: logical fallback (`(lang === 'zh' && 'Logical and copy') || 'English fallback'`, `lang === 'zh' && '...'`), `switch (lang) { case 'zh': return '中文 switch 文案'; ... }`, or `if (lang === 'zh') { return '中文 if 文案' } else { return 'English if copy' }` / `if (...) return '...'; return '...'`, braced or unbraced single-statement assignment/declaration branches (`if (lang === 'zh') declared = '中文 declared assignment'; else declared = 'English declared assignment'`). Conditions also include derived/alias language variables through simple `const`/`let`/`var` bindings (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), receiver-aware locale Map/Set `.has(lang)` checks (`map.has(lang)`, `set.has(lang.toLowerCase())`, inline `new Map([...]).has(String(lang))`/`new Set([...]).has(...)`, optional `map?.has(lang)`/`map.has?.(lang)`, wrapped/normalized subjects; only inline or variable-bound Map/Set receivers with locale-code literal entries are recognized, so non-locale `new Map([['a', 'A']])`/`new Set(['read', 'write'])` receivers and non-language `.has(role)` stay silent), and locale-existence checks (`(lang in labels)`/`lang in labels`, `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`, `Object.prototype.hasOwnProperty.call(labels, lang)`, `Object.keys(labels).includes(lang)`/`Object.keys(labels).some((k) => k === lang)` and other array methods over `Object.keys(labels)`, and truthy `labels[lang]` on locale-keyed objects like `{ zh: true, en: true }`; non-locale `{ a: true }` and non-locale `other[lang]` stay silent). Add each value to the catalog with `ain add` and call `t(...)` in every branch; for template interpolation use `t("<tag-or-key>", { name: expr })` with the generated `ain add` sample. Suppress intentional branch literals with `ai18n-ignore`, `scan_allowlist`, or `scan_ignore_kinds: [js_language_branch]`; these never suppress `raw_i18n_literal` errors. |
| `ignore[<n>]: pattern must not be empty` / `scan_ignore[<n>]: pattern must not be empty` | An entry in the config `ignore` or `scan_ignore` array is blank. Remove it or provide a non-empty pattern. |
| Ignored file still reported, or an expected file missing from `locations` / manifest locations | Configured generated output paths (`go_output` + every `generate[].output`) are always excluded from Go source discovery, frontend scanning, `ain scan`, and the location index/watch, even under scanned source directories; freshness checks still verify them. For other paths, check precedence: project `ignore` patterns (relative to the project root) apply first, then `.ai18nignore`/`ai18nIgnore` files from the project root down to the file's directory, with later matches and `!` rules winning. A `!` rule cannot re-include a file whose parent directory is ignored (ignored directories are skipped). `scan_ignore` affects only `ain scan`; built-in Go/scanner skips still apply. For frontend usage scanning, built-in skips are limited to test/build/vendor/output directories (plus dot dirs); use `frontend_skip_dirs` for additional base names. Generated `*_connect.ts`/`.js`/`.mjs`/`.cjs` and `*_pb.ts`/`.js` files are skipped by the frontend scanner; exclude other generated trees (for example `web/src/grpc/gen/**`) with `ignore` (shared with frontend scanning) or `scan_ignore` (`ain scan` only), both supporting trailing `/**`, or one-level/base-name `generated_file_patterns` `path.Match` globs (`*` does not cross `/`). |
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
| `unsupported target language "..."` | Use one of `go`, `go_runtime`, `namespace_manifest`, `key_map`, `locale_json`, `locale_json_keyed`, `markdown`/`template`, `python`, `javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `vue_runtime` (alias `vue-runtime`), `angular`, `rust`, `php`, `java`, `csharp`/`cs`/`c#`, `ruby`/`rb`, `kotlin`/`kt`, `swift`, `apple_strings`. |
| `manifest seed is required` / `invalid manifest seed` / `unsupported catalog seed` | The manifest's `"seed"` is missing, blank, invalid, or a handyid structured seed value (serialized `...HIDSEED1...` form). ai18n supports plain string seeds with handyid Basic mode only. Restore the original seed from version control; do not invent a new one for an existing catalog, because that resets every tag. |
| `configured seed ... does not match manifest seed ...` | Config `seed` and `manifest.json` seed disagree. Use the seed stored in the manifest/config pair from version control; never hand-edit one side. |
| `invalid metadata_comments` / `go_output_scope` / `runtime_import` | Fix the config value: `metadata_comments` is `off`/`compact`/`duplicates`/`all` (`duplicates` is a legacy alias for `compact`); `go_output_scope` is `frontend`/`backend`/`shared`; `runtime_import` is only allowed on `vue` targets. |
| `invalid message tag ... for seed ...` / `does not match the sequential slot for seed ...` | A tag in the manifest does not decode under the manifest seed or no longer matches its slot (edited manifest, merged catalogs, or changed seed). Restore the manifest from version control or do a full migration. |
| `locale ... missing tag ...` / `empty translation` | Run `ain missing`, then fill with `ain set`, `ain add --translation`, an interactive prompt, or export/edit/import a table. `ain check` prints a `hint:` line when missing entries are detected. |
| `CJK in en* translation` | Locale tags starting with `en` reject CJK characters (including full-width punctuation). The error names the offending code point, category, and rune index (for example `U+FF08 '（', full-width character at rune 5`). Use the correct locale or translate accordingly. |
| `source message for ... must not contain CJK characters` | The primary locale starts with `en` and the source contains CJK. The error names the offending code point/category/rune index (for example `U+4F60 '你', CJK ideograph at rune 1`). Choose the correct primary locale or use non-CJK source text. |
| `fmt verb count mismatch` / `fmt verb order mismatch` | Keep `%s`, `%d`, `%0.2f`, `%v`, etc. in the same count and order as the canonical source. |
| `placeholder count mismatch` / `placeholder order mismatch` | Keep `{name}`, `{count}`, etc. in the same count and order as the canonical source; brace placeholders are validated alongside fmt verbs. To allow natural-language reordering (same names/count, different order), set `placeholder_order: any` in config; the strict-order error prints a hint with that option. |
| `invalid locale_codes key ...` / `invalid locale_codes value ...` | A `manifest.json` `locale_codes` entry has an invalid locale tag key or a value that is not 1–16 ASCII letters/digits starting with a letter (for example empty, `1BAD`, or `BAD TOKEN`). Fix or remove the entry and rerun `ain check`. |
| `locations database not found: ... (run "ain update" first)` / `locations index is disabled (locations_db: none)` | `ain update` has not created the SQLite location index yet, `locations_db` points at a path that does not exist, or the index is disabled with `locations_db: none`/`-`. By default the index lives next to the manifest (`<manifest dir>/locations.sqlite`, e.g. `backend/i18n/locations.sqlite`). Run `ain update`, configure an index path, or use `ain check`/`locations` as appropriate. If you do not commit the index, keep `locations_db` on an ignored/untracked path; this hint is informational when you use `ain locations`, and `ain doctor` hints: `Run ain update to build the optional SQLite location index for ain locations, or keep locations_db on an ignored/untracked path if you do not commit it (doctor does not parse .gitignore).` |
| `unsupported shell "..."` / `completion requires exactly one shell` | `ain completion` accepts exactly one of `bash`, `zsh`, `fish`, `powershell` (or `pwsh`). |
| `source column does not match canonical source` | A table editor changed `source` or a row is stale. Re-export and retry. |
| `unknown message tag` in import | The table has a tag not in the manifest. Re-export the current table before editing. A table exported before a seed change also hits this or a manifest slot error; restore the seed or re-export. |
| `ignored_columns=...` | The imported column is not an existing locale file. Create it with `ain new-locale xx-YY` first. |
| `unknown message variable ...` / `unknown message key ...` / `unknown message references` / `unknown message keys ...` in `update`/`check` | Go code references an `i18n.EN_*` generated variable, a direct `TranslateKey(locale, "literal")` call uses a semantic key not present in the manifest, or a persisted SQLite row references a removed key. Use the variable/key printed by `ain add`, remove/fix the stale reference, or rerun `update` (a changed key/tag/source fingerprint clears or refreshes cached key rows). Keep the fail-closed error; when a stale `EN_<old-tag>_<slug>` variable has the same locale-code prefix and slug as a manifest message (for example after a seed/tag change), the message line appends ` (did you mean EN_<new-tag>_<slug>? the catalog seed changed; generated variable names use the new tag)`; multiple candidates use `(did you mean one of A, B, C, ...? the catalog seed changed; generated variable names use the new tag)` with sorted candidates up to three shown, then `...`. Unknown ordinary string literals are ignored. |
| `messages_gen.go is stale or missing` | Run `ain update` (or `ain add`/`ain set`/`ain import`/`ain new-locale`) and commit the regenerated file. Generated hover comments embed every locale translation, so translation/locale changes also stale this file. Set `"go_output": "none"` if you do not want it. |
| `generated ... interface is stale or missing` | Run `ain generate` (or `ain update`/`ain add`) and commit the configured target file. |
| `file:line i18n.M must use a generated message variable, not a string literal` | Replace `i18n.M("literal")` with the generated `i18n.EN_...` variable printed by `ain add`. |
| `invalid <locale> translation: ...` | A `--translation` value violates a rule (for example wrong fmt verbs or the `en*` CJK rule); the error names the locale, reason, and message key/source. CJK errors include the offending code point, category, and rune index (e.g. `U+FF08 '（', full-width character at rune 5`). Batch errors include the 1-based item index plus key/source context. A blank value (`locale=`) is rejected as `translation text is required`. |
| `unknown frontend message variable ...` / `unknown frontend message key ...` | `frontend_source_dirs` scanning found a stale generated identifier or literal semantic key. Fix the reference or add an `ai18n-ignore` line / file marker. Stale `EN_<old-tag>_<slug>` identifiers with a matching manifest message prefix/slug include a candidate hint ` (did you mean EN_<new-tag>_<slug>? the catalog seed changed; generated variable names use the new tag)` (sorted; up to three shown, then `...`); unrelated identifiers get no hint. Unknown `t("key")`/`te("key")` call keys are reported only when namespaced (containing `.`); unknown `messageKeys["key"]` keys are always reported. Exact known semantic keys in metadata string literals, ternary branches, Vue template expression ranges (`{{ ... }}`/bound attributes), and static key metadata attributes (for example `I18nT keypath`) are treated as dynamic usage, not violations; unknown dotted strings inside ordinary literals and object property keys are ignored. |
| `frontend message ... is not included in any configured web target` / `swift message ... is not included in any configured swift target` | A static reference targets a frontend-visible message excluded by every relevant configured target's filters (for example a shared message excluded by all web targets with `exclude_shared: true`, or a frontend message excluded by a Swift target's `message_scope`). The violation names the key/identifier, tag, scope, category, and target labels/filters. Adjust the target filters to include the message, stop referencing it from that category, or mark the line with `ai18n-ignore` when intentional. Excluded dynamic-key string literals do not violate and do not mark messages used. |
| `frontend_source_dirs entry ...` | A configured frontend source directory does not exist or is not a directory. Fix the path or remove the entry. |
| `doctor` warns `frontend_source_dirs entry ... skips subdirectory ... via frontend_skip_dirs (...)` | A configured `frontend_skip_dirs` base name matches a subdirectory containing frontend source files, so references there are not scanned. Remove the name from `frontend_skip_dirs` if those files should be checked, or ensure skipping is intentional. |
| `unused message count ... exceeds unused_threshold ...` | Unused messages exceed the configured `unused_threshold` or `check --max-unused`. Inspect `unused_tags`/`unused_keys` in `ain check --json`, verify references and scan directories, try `ain remove --prune-unused --dry-run` (stable tombstones avoid retagging), or relax the threshold. Messages with `usage: resource`, messages selected by configured `apple_strings` targets, and messages explicitly selected by target `message_keys`/`message_keys_file` are excluded from unused counts; verify opaque dynamic keys and dynamic prefix matches before pruning. |
| `tag space exhausted` | All handyid tag segments are full; Basic seeds cap at 12 characters. |
| `message_keys contains an empty entry` / `invalid message_keys pattern "..."` | A `message_keys` filter (string, YAML/JSON list, or `message_keys_file` contents) has a blank entry or an invalid glob. Use non-empty semantic-key/tag values or valid `path.Match` patterns (or `*` for all). In config validation the error is prefixed `generate[<n>]:`. |
| `message_keys and message_keys_file cannot be used together` / `--message-keys and --message-keys-file cannot be used together` | A target or one-off `generate` sets both inline keys and a key file. Pick one (config: `generate[<n>]:` prefix; CLI is a usage error, exit `2`). |
| `message_keys must not be an empty list` / `message_keys must be a string or list of strings` | A config `message_keys` value is an explicit empty YAML/JSON list (`[]`) or has the wrong type. Use a comma-separated string, a non-empty list of semantic-key/tag strings/globs, or omit the field for no filter. |
| `message_keys_file <path> contains no patterns` / `message_keys_file <path>: ...` | The key allowlist file has no non-comment patterns, or cannot be read. Add at least one pattern or fix the path relative to the project root. |
| `target ... filter selected 0 messages` | A target's `message_scope` / `message_namespace` / `message_keys` / `message_keys_file` / `exclude_shared` combination selected no messages (for example `message_scope: shared` on a catalog with only frontend messages, or `frontend` + `exclude_shared` when no frontend messages exist). The error appends migration guidance: if a message namespace/scope/key change emptied this target, update the target's `message_namespace`/`message_scope`/`message_keys` accordingly (`empty-target guard triggered by this batch`); migrate in two steps with `ain add --batch-file moves.json --no-generate`, update the target config, then run `ain update`. Fix the filter (check manifest scopes with `ain check --json` / `export`) or set `allow_empty: true` / `--allow-empty` only as a temporary escape hatch for intentionally empty output. |
| `go_output filter selected 0 messages (go_output_scope=..., go_output_namespace=...)` | `go_output_scope` / `go_output_namespace` (or a message namespace/scope change) selected no messages. Check the filter; if a message namespace/scope change emptied `go_output`, update `go_output_scope`/`go_output_namespace` accordingly (`empty-target guard triggered by this batch`) or disable `go_output` with `go_output: none`. `go_output` has no `allow_empty` bypass; migrate metadata in two steps with `ain add --batch-file moves.json --no-generate`, update the config filters, then run `ain update`. |
| `cannot promote ... to source locale: N message(s) rejected: ...` | `set-source-locale`/`--promote-locale` found missing/blank translations in the promoted locale, CJK characters for an `en*` source, or placeholder/format-verb mismatches with existing non-empty translations. Fix each listed `tag`/`key`/`source`/`reason` (use `--json` for the full `rejected` array) and rerun; nothing is written until all messages validate. After a successful promotion, variable names embed the new primary locale prefix (`EN_` → `CN_`): update code references using `--mapping-out <path>` (or the JSON `old_variable_prefix`/`new_variable_prefix`/`renamed_variables`), then run `ain update`. |
| `locale ... is already the canonical source locale` / `locale ... does not exist` (set-source-locale) | The target locale must be an existing non-primary locale. Create it with `ain new-locale` and fill translations first. |
| `message tag ... not found` / `message key ... not found` (edit-source) / `message tag or key ... not found` (remove) | The selector must exactly match a manifest tag/UNID or semantic key. List keys/tags with `ain export` or `ain search`; `remove` accepts either a tag/UNID or a semantic key. |
| `--prune-unused does not take a tag/key selector` / `--compact is only valid with --prune-unused` / `--compact and --keep-slots cannot be used together` | Fix `ain remove` flags: `--prune-unused` takes no selector argument, `--compact` requires `--prune-unused`, and `--compact`/`--keep-slots` are mutually exclusive. `--prune-unused` never removes messages with `usage: resource`, selected by configured `apple_strings` targets, explicitly selected by target `message_keys`/`message_keys_file`, or matched by frontend template/concat dynamic prefixes. |
| `invalid or duplicate removed slot ...` / `removed slot ... exceeds manifest message/slot total ...` / `does not match the sequential slot` with tombstones | The manifest `removed_slots` list is corrupt or overlaps message slots. Restore the manifest from version control. Manifests with tombstones are written as `schema_version: 2` (or `3` when `identifier_slug` fields are present); upgrade ai18n before letting older binaries edit them, since older binaries reject `schema_version: 2`/`3` at the header with `unsupported manifest header` instead of an opaque slot error or silent field loss. |
| `unsupported manifest header: got schema_version=...` | The manifest `schema_version` must be `1`, `2` (with `removed_slots` tombstones), or `3` (with `identifier_slug` fields); other versions fail. Older ai18n binaries (before `1.2.0`) reject `schema_version: 2`, and binaries predating schema 3 support reject `schema_version: 3` this way, so upgrade ai18n and bump `generated_version` before using newer manifests with older binaries. |
| `invalid message usage ... (expected resource or empty)` | `--usage`, batch JSON `usage`, `ain edit-source --usage`, or manifest metadata used a value other than `resource` or empty. Omit it (or pass `--usage ""` to clear) for normal messages, or use `resource` for resource-only messages excluded from unused/prune. |
| `merge requires the same catalog seed` / `merge requires the same source locale` | `ain merge` only merges catalogs that share the manifest seed and `source_locale`. Convert or migrate the other catalog first, or run `set-source-locale` on the target/source so they match. |
| `merge rejected: ...` | The merge found a key mapped to a different source, a source+context matching multiple target messages, or an incompatible translation. Resolve the listed messages/keys and rerun `ain merge --dry-run --json`. |
| `apple_strings: duplicate key "..."` | The filtered message set maps two messages to the same `.strings` key (`strings_key` when set, else semantic key, else fallback tag). Make `strings_key` values unique or narrow the filter before generating. |
| `apple_strings: locales ... map to the same output path ...` / `invalid locale_dirs` errors | Two locales resolve to the same locale directory (for example `en-US` and `en-GB` both aliasing `en`). Set `locale_dirs` on the `apple_strings` target to give them distinct safe directory names, or use a `{locale}` pattern when raw locale directories are desired. `locale_dirs` keys must be valid locale tags, values safe directory names without path separators, and it is only valid on `apple_strings` targets. |
| `invalid apple_strings table name "..."` | `--class`/`class` for `apple_strings` must be a table name using letters, digits, `_`, `.`, or `-` (default `Localizable`; use `InfoPlist` for `InfoPlist.strings`). |
| `invalid message strings_key ...` | A message `strings_key` is too long, starts with an invalid character, or (when explicitly passed to the CLI) is empty. `strings_key` is optional and omitted/empty is valid; use 1–128 characters starting with an ASCII letter or digit followed by letters, digits, `_`, `.`, `:`, `/`, or `-`, and keep it unique across the manifest. Update it with `ain edit-source --tag\|--key ... --strings-key <key>`. |
| `key_max_length must be between 8 and 64` | Set `key_max_length` to an integer in `8..64`, or `0`/omit for the default 64. It only bounds auto-derived semantic key slugs; explicit `--key` values are never truncated. |
| `duplicate .strings key "..."` / `duplicate manifest message strings_key "..."` | Two messages resolve to the same `.strings` key (`strings_key` → semantic key → tag) or share `strings_key`. Use distinct semantic keys/strings_key values; catalog mutations validate this before writing (atomic add/edit/remove/prune/merge/promote preflight codegen/Go-output rendering). |
| `refusing to prune: ain check reports ... violation(s)` | `ain remove --prune-unused` refuses when Check violations make unused detection unreliable (for example missing `frontend_source_dirs`, unknown references, stale generated files, or translation errors; an `unused_threshold` violation alone is ignored). Run `ain check --json`, fix the violations, then retry with `--dry-run`. |
| `locale_dirs keys "..." and "..." normalize to the same locale` / `locale_dirs value ... is not a valid locale directory name` | `apple_strings` `locale_dirs` keys are compared case/underscore-insensitively; keep one key per locale and use safe directory names without path separators. |
| `removed_slots must be sorted ascending` | Manifest `removed_slots` tombstones are written sorted ascending; repair hand-edited manifests by sorting the list (normally created by `ain remove --keep-slots`/`--prune-unused`). |
| `doctor` shows output-directory, runtime-resource, or unused warnings | Non-fatal `warnings` flag codegen target directories outside `scan_dirs`, frontend-language target directories not covered by `frontend_source_dirs` (`swift`, `ts`/`typescript`, `js`/`javascript`, `react`, `vue`, `vue_runtime` (alias `vue-runtime`), `angular`), Go targets not covered by `go_source_dirs`, configured `frontend_skip_dirs` entries hiding frontend source subdirectories, runtime codegen targets (`go`, `go_runtime` (alias `go-runtime`), `python`, `javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `vue_runtime` (alias `vue-runtime`), `angular`, `rust`, `php`, `java`, `csharp`/`cs`/`c#`, `ruby`/`rb`, `kotlin`/`kt`, `swift`, plus built-in `go_output` when enabled) that include `usage=resource` messages (`generate target <lang> (<output>) includes N usage=resource message(s) (<tags>); resource-only messages usually belong in resource targets such as apple_strings — use a dedicated namespace or message_namespace/message_scope/message_keys filters to keep them out of runtime output`), or unused messages with pruning guidance. Resource/data targets (`apple_strings`, `markdown`, `template`, `locale_json`, `locale_json_keyed`, `namespace_manifest`, `key_map`) do not trigger the `usage=resource` warning. `apple_strings` targets are excluded from `scan_dirs` and `frontend_source_dirs` coverage warnings: generated `.strings` outputs are resources, not scan roots, and freshness is checked by `ain check`, so do not add `macapp/Resources` to those lists for them. Add other target directories to the relevant scan list (`scan_dirs`, `frontend_source_dirs`, or `go_source_dirs`) so `ain scan`/usage discovery can see sources there; keep resource-only entries in a dedicated namespace or filter runtime targets so they exclude them; remove an unintended `frontend_skip_dirs` entry; review `unused_tags`/`unused_keys` in `ain check --json` before pruning. `frontend_source_dirs` scans TS/TSX/JS/JSX/MJS/CJS/Vue/Swift only; Go requires `go_source_dirs`. |
| `doctor` warns `manifest uses removed_slots tombstones ...` | The manifest has `removed_slots` tombstones (`schema_version` 2, or 3 with `identifier_slug`) and the pinned `generated_version` base semver is older than `1.2.0`. Older ai18n binaries (before `1.2.0`) reject schema_version 2 at the header with `unsupported manifest header`; schema 3 adds `; schema_version 3 also requires a binary with schema_version 3 support (schema 3 was added after ai18n 1.2.0)`. Bump `generated_version` to at least `1.2.0` and upgrade ai18n before editing with older binaries. A pinned `1.2.0` or later emits no such tombstone warning. |
| `doctor` warns `manifest uses identifier_slug (schema_version=...)` | The manifest uses `identifier_slug`/`schema_version: 3` and the pinned `generated_version` base semver is at or before `1.2.0` (published `1.2.0` predates schema 3). Older binaries reject schema 3 at the header or may silently drop `identifier_slug` on older-schema manifests; bump `generated_version` to a schema_version 3 release and upgrade ai18n before editing with older binaries. A pinned version above `1.2.0` or unpinned emits no such warning; base-semver comparison strips `-`/`+`, so a pinned `1.2.0-<dev>` string warns conservatively. Compatibility warnings require a fully valid manifest header. |
| `doctor` still hints `bump generated_version` | The pinned `generated_version` base semver (before `-`/`+`/leading `v`) differs from the running CLI's base version. Pseudo-versions or `+dirty` builds on the same release line (for example CLI `v1.2.0-0.2026...` with pin `1.2.0`) no longer emit this hint; update genuinely different pins when upgrading releases. |

## Related documentation

- [`configuration.md`](configuration.md) — config discovery, schema, paths, and
  seed model.
- [`codegen.md`](codegen.md) — generated interfaces and options.
- [`translation-tables.md`](translation-tables.md) — CSV/TSV export and import.
- [`technical.md`](technical.md) — validation engine, tag algorithm, library API.
- [`../README.md`](../README.md) — project overview and quick start.
