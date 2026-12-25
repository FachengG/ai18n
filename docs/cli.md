# CLI reference

`ai18n` is a single binary with the subcommands below. Flags may appear before
or after positional arguments. Global `--root <dir>` (default `.`), `--config
<path>`, and `-h`/`--help` are accepted by every subcommand.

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

`ai18n status` is informational and exits `0` even when check violations
exist; use `ai18n check` as the CI gate. `ai18n scan` exits `1` when errors are
found (or when warnings are found with `--strict`), and `ai18n locations` exits
`1` when the SQLite index has not been created yet.

## Commands

| Command | Purpose |
| --- | --- |
| `ai18n init --source-locale <locale> [--seed <seed> \| --random-seed] [--manifest path] [--locales dir] [--go-output path\|none] [--locations-db path] [--watch-interval <duration>]` | Create the config file (`.ai18n.json` by default, or YAML when `--config ai18n.yaml` / `--config .ai18n.yml` is given), the manifest (with the seed and primary locale), and the primary locale file. `--source-locale` is required; any BCP-47 locale tag is accepted. Default seed is the built-in stable `"ai18n"`; `--seed` sets an explicit custom seed and `--random-seed` generates `ai18n-<16 hex chars>` (mutually exclusive; custom seeds warn that changing or losing them resets all tags). `--watch-interval` stores the default `watch` polling interval (`100ms..24h`). The configured Go `MessageKey` file is generated on the first `ai18n add`, `ai18n update`, or `ai18n generate` (without `--language`). Fails if the manifest already exists. |
| `ai18n new-locale <xx-YY>` | Create an empty locale file containing every manifest tag. Accepts any valid BCP-47 style additional locale. Fails if the locale file already exists. |
| `ai18n add [source] [--translation <locale>=<text>]... [--file path] [--stdin] [--interactive]` | Add a primary-language source message (or return the existing tag). Assigns the next slot/tag, writes the manifest and primary locale entry, scaffolds empty entries in other locales, applies `--translation` values, and refreshes the Go output and all `generate` targets. `--translation` is repeatable; any additional locale named there is auto-created if missing; passing the primary locale is an error. Source input: positional `"Text"`, `-` or `--stdin`, `--file <path>`, or `--interactive` (prompts for the source message). On an interactive terminal, when no `--translation` is given (and not `--interactive`), `add` prompts for missing translations of existing locales; blank skips. |
| `ai18n set <locale> --source "Source" --text "translation"` | Set one translation by canonical source text. The locale must already exist. |
| `ai18n update` | Refresh manifest reference locations, regenerate the Go output and all configured `generate` targets, scaffold missing tags in existing locale files, and incrementally refresh the SQLite variable-location index (`backend/i18n/locations.sqlite` or `locations_db`): files whose `size` and nanosecond `mtime_ns` match `indexed_files` reuse stored rows without reading content; otherwise SHA-256 distinguishes metadata-only changes (rows kept) from changed/new content (re-parsed, replacing that file's rows); deleted files are removed. `ignore` patterns and `.ai18nignore`/`ai18nIgnore` files are honored. Does not change the seed or existing tags. |
| `ai18n check [--json]` | Validate everything and exit non-zero on any violation (manifest/seed/tag integrity, `locale_codes`, locale completeness, format verbs and `{placeholders}`, reference locations, generated freshness, raw literal calls). `--json` prints a machine-readable report. |
| `ai18n generate [--language <lang> --out <path> [--package pkg] [--namespace ns] [--class Name]]` | With no `--language`: refresh `go_output` (when enabled) and every configured `generate` target (fails if neither is configured). With `--language <lang> --out <path>` (or `--output <path>`): generate one interface. Supported languages: `go`, `python`, `javascript` (`js`), `typescript` (`ts`), `react`, `vue`, `angular`, `rust`, `php`, `java`, `csharp` (`cs`, `c#`), `ruby` (`rb`), `kotlin` (`kt`). Options: `--package` for Go/Java/Kotlin, `--namespace` for PHP/C#, `--class` for PHP/Java/C#/Kotlin. |
| `ai18n missing [--json]` | List untranslated or empty entries as `locale<TAB>tag<TAB>source`. `--json` prints a machine-readable list. |
| `ai18n scan [--json] [--strict]` | Scan configured source directories for definite raw `i18n.M("literal")` calls (**errors**) and suspected hardcoded user-facing text (**warnings**). Errors always exit `1`; warnings exit `0` unless `--strict` is passed. `--json` prints the `ScanReport`. Scans honor config `ignore`, directory `.ai18nignore`/`ai18nIgnore` files, scanner-only `scan_ignore`, and built-in skips. |
| `ai18n locations [--tag <tag>] [--variable <name>] [--source <text>] [--file <path>] [--json]` | Query the SQLite variable-location index maintained incrementally by `ai18n update`. Prints `file:line<TAB>start-end<TAB>tag<TAB>variable<TAB>source` rows (or a JSON array with 1-based `line` and 0-based `start_byte`/`end_byte` offsets of the `i18n.VarName` selector). Fails with `locations database not found ... (run "ai18n update" first)` until `update` has created it. |
| `ai18n watch [--interval <duration>] [--once]` | Run an initial `update`, then poll scanned Go source files' metadata (path, size, nanosecond mtime) at the interval (default `watch_interval` or `30s`; allowed `100ms..24h`) and run `update` incrementally whenever it changes; `update` reads/hashes/parses only changed files through the incremental index. Prints the update summary per run; stops cleanly on SIGINT/SIGTERM. `--once` runs one update and exits. Watch uses portable metadata polling (no OS event API), verified on macOS/Linux; Windows binaries are published but Windows watch is not yet tested. |
| `ai18n status [--json]` | Summarize the manifest path, seed, primary locale, locales, message count, missing counts per locale, and check violations. Informational only: exits `0` even when violations exist (use `ai18n check` as a CI gate). |
| `ai18n export [path]` | Export a complete translation table. Default path is configured `table_output` or `translations.csv`; use `.tsv` for tab-separated output. Columns: `tag`, `variable`, `source`, then every existing locale in sorted order. |
| `ai18n import <path>` | Import a CSV or `.tsv` translation table atomically. |
| `ai18n completion <shell>` | Print a shell completion script for `bash`, `zsh`, `fish`, or `powershell` (alias `pwsh`). |
| `ai18n version` | Print the version. |
| `ai18n help [command]` | Show general or command-specific help. |

## Command details

### `init`

Separate config file options (also see the field table in
[`configuration.md`](configuration.md)):

- `--source-locale` is mandatory; there is no default primary language.
- `--seed` and `--random-seed` are mutually exclusive; both are for deliberate
  separate tag namespaces and print a reset-all-tags warning.
- `--config ai18n.yaml` (or any `.yaml`/`.yml` path) writes YAML instead of
  the default `.ai18n.json`. If an auto-discovered config already exists,
  `init` updates it in its existing format and preserves existing `generate`
  targets and `go_source_dirs`.
- `--go-output none` (or `-`) disables the default Go `MessageKey` file.
- `--locations-db <path>` sets the SQLite variable-location index path
  (default `backend/i18n/locations.sqlite`); `ai18n update` creates/refreshes
  it.
- `--watch-interval <duration>` sets the default `ai18n watch` polling
  interval (`100ms..24h`, for example `2s`; default `30s`). Invalid or
  out-of-range values are usage errors (exit `2`).
- Relative paths are stored relative to the project root.
- The command fails if the manifest already exists.

### `new-locale`

Creates `locales/<locale>.json` with one empty entry per manifest tag. Useful
up front (so every new message is scaffolded everywhere) or before exporting a
table that should include a new locale column. Passing an existing locale or
an invalid locale tag fails.

You can skip `new-locale` and let `ai18n add --translation <locale>=<text>`
create the locale file automatically.

### `add`

Flags:

| Flag | Meaning |
| --- | --- |
| `--translation <locale>=<text>` | Set a translation for any additional locale. Repeatable. The locale file is created if missing. Passing the primary locale is an error; an empty value (`locale=`) is rejected as `translation text is required`. |
| `--file <path>` | Read the source message from a UTF-8 file (path resolved against the current working directory). |
| `--stdin` | Read the source message from standard input. Positional `-` does the same. |
| `--interactive` | Prompt for the source message on standard input. |

Exactly one input mode must be provided. `add` is idempotent by canonical
source: adding an existing source returns its existing tag and does not
allocate a new slot. A message's tag and variable name are derived from the
first addition; renaming the source text means adding a new message.

On a terminal, when no `--translation` value is supplied and the source was not
entered with `--interactive`, `add` prompts for missing translations of
existing locales; pressing enter skips a locale.

Print output:

```text
$ ai18n add "Repay Shareholder Loan" --translation zh-CN="偿还股东借款"
ai18n: added message m_DrFj "Repay Shareholder Loan" variable=M_EN_repay_shareholder_loan__DrFj
  Go usage: i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj)
ai18n: set zh-CN translation for m_DrFj
```

```text
$ ai18n add "Welcome, {name}" --translation zh-CN="欢迎，{name}"
ai18n: added message m_JF34 "Welcome, {name}" variable=M_EN_welcome_name__JF34
  Go usage: i18n.M(i18n.M_EN_welcome_name__JF34)
ai18n: set zh-CN translation for m_JF34
```

Adding an existing source prints:

```text
ai18n: existing message m_DrFj "Repay Shareholder Loan" variable=M_EN_repay_shareholder_loan__DrFj
```

Examples:

```bash
# Positional source plus repeated translations
ai18n add "Invoice overdue" \
  --translation ja-JP="請求書の期限が切れています" \
  --translation fr-FR="Facture en retard" \
  --translation it-IT="Fattura scaduta" \
  --translation de-DE="Rechnung überfällig"

# Source text from a file or stdin
ai18n add --file messages/error-copy.txt --translation es-ES="Error al guardar los cambios"
printf 'Export completed\n' | ai18n add - --translation ko-KR="내보내기 완료"

# Prompt for the source and any missing translations
ai18n add --interactive
```

Any locale passed to `--translation` is validated before anything is written.
Invalid translations (fmt verb or `{placeholder}` count/order mismatches, or
the `en*` CJK rule) fail with `invalid <locale> translation: ...`; passing the
primary locale fails with `cannot add a translation for the primary locale
<locale>`.

### `set`

```bash
ai18n set <locale> --source "Canonical source" --text "Translation"
```

Writes one entry to an existing locale file. The source must exactly match a
manifest message, the locale file must exist (`new-locale` or `add
--translation` creates it), and the translation must pass validation. For a
single missing item this is faster than a table round-trip:

```bash
ai18n missing
ai18n set fr-FR --source "Welcome, {name}" --text "Bienvenue, {name}"
ai18n check
```

### `update`

Refreshes the manifest `locations` from Go source usages, scaffolds missing
tags in existing locale files (the primary locale is filled with the canonical
source; other locales get empty strings), regenerates `go_output` plus every
configured `generate` target, and incrementally refreshes the SQLite
variable-location index (default `backend/i18n/locations.sqlite`; override
with `locations_db` or `init --locations-db`). The refresh compares each
scanned Go file's `size` and nanosecond `mtime_ns` with `indexed_files`: when
both match, the stored `message_locations` rows are reused without reading the
file. Otherwise the file is read and hashed with SHA-256: an unchanged hash is
a metadata-only change and keeps the rows while updating metadata; changed or
new content is parsed with the Go AST and replaces that file's rows. Deleted
files' rows and `indexed_files` entries are removed. Unknown variables are
validated before the database commit, so a failure never leaves a partial
index. Project `ignore` patterns and directory-level `.ai18nignore` /
`ai18nIgnore` files exclude paths from scanned Go sources. It never changes the
seed or existing tags. `ai18n add` refreshes generated files but does not sync
the SQLite index; run `update` before `ai18n locations`. Output summary
(followed by one line per generated `generate` target):

```text
ai18n: updated manifest messages=2 usages=2 vars=2 new_tags=map[]
ai18n: generated react interface -> /path/to/frontend/src/i18n/messages.ts
ai18n: generated vue interface -> /path/to/frontend/src/i18n/messages.ts
```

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
  - locale zh-CN missing tag m_DrFj ("Repay Shareholder Loan")
  - messages_gen.go is stale or missing (run "ai18n update")
hint: run 'ai18n missing' to list untranslated sources, then 'ai18n set <locale> --source "<Source>" --text "<translation>"'
```

Unused messages are counted in `unused_entries` (JSON `unused`) but do not fail
validation.

### `generate`

Without `--language`, regenerates the Go `MessageKey` output (when enabled)
and every configured `generate` target. With `--language <lang> --out <path>`
(or `--output <path>`), generates one interface at a path relative to the
project root, without editing the config. `--package`, `--namespace`, and
`--class` apply to the targets listed in the command table above. Every
generated file is deterministic and can be checked for freshness by
`ai18n check`. See [`codegen.md`](codegen.md).

```bash
ai18n generate
ai18n generate --language react --out frontend/src/i18n/messages.ts
ai18n generate --language php --out app/I18n/Messages.php \
  --namespace 'App\I18n' --class Messages
```

### `missing`

Prints one `locale<TAB>tag<TAB>source` line per untranslated or empty entry.
If nothing is missing, standard output is empty and standard error prints a
summary. `--json` prints:

```json
[
  { "locale": "zh-CN", "tag": "m_DrFj", "source": "Repay Shareholder Loan" }
]
```

The summary line on standard error is:

```text
ai18n: 1 missing translation(s); set with: ai18n set <locale> --source "<Source>" --text "<translation>"
```

### `scan`

Scans source files under `scan_dirs` (default: the project root) for
hardcoded user-facing text. Findings have one of two severities:

- **error** — a definite raw `i18n.M("literal")` call (`kind:
  raw_i18n_literal`). Errors always exit `1`.
- **warning** — suspected hardcoded user-facing text. Warnings exit `0` unless
  `--strict` is passed. Kinds: `jsx_text`, `jsx_attribute`, `js_dialog`,
  `js_toast_message`, `go_error_text`, `go_http_error`,
  `go_response_message`, `python_error_text`, `python_http_error`,
  `python_response_message`.

Text output starts with a summary line and one two-space-indented
`file:line: severity: message "text" (suggest: ai18n add "...")` line per
finding:

```text
ai18n: scan files=3 errors=1 warnings=3 ignored=0
  src/main.go:4: error: raw i18n.M("literal") call; use a generated MessageKey variable "i18n.M(\"Hello there\"" (suggest: use a generated message variable such as i18n.M(i18n.M_EN_...))
  src/App.tsx:1: warning: potential hardcoded user-facing text "Save changes" (suggest: ai18n add "Save changes")
  src/App.tsx:1: warning: potential hardcoded user-facing text "Submit now" (suggest: ai18n add "Submit now")
  src/app.py:2: warning: potential hardcoded user-facing text "Payment failed" (suggest: ai18n add "Payment failed")
```

`--json` prints the `ScanReport`:

```json
{
  "root": ".",
  "files": 3,
  "errors": [
    {
      "severity": "error",
      "file": "src/main.go",
      "line": 4,
      "kind": "raw_i18n_literal",
      "text": "i18n.M(\"Hello there\"",
      "message": "raw i18n.M(\"literal\") call; use a generated MessageKey variable",
      "suggestion": "use a generated message variable such as i18n.M(i18n.M_EN_...)"
    }
  ],
  "warnings": [],
  "ignored": 0
}
```

Supported source extensions are `.go`, `.js`, `.jsx`, `.ts`, `.tsx`, `.mjs`,
`.cjs`, `.vue`, and `.py`; test files (`*_test.go`, `*.test.*`, `*.spec.*`),
`*.min.js`, `*.min.css`, `*.d.ts`, and files containing `Code generated by
ai18n` are skipped. Directories named with a leading dot plus `node_modules`,
`vendor`, `dist`, `build`, `bin`, `tmp`, `testdata`, `tests`, `test`,
`__tests__`, `fixtures`, `coverage`, `i18n`, `locales`, `__pycache__`, `.next`,
and `.nuxt` are skipped. Paths matching project config `ignore`, layered
directory `.ai18nignore`/`ai18nIgnore` files (gitignore-like; see
[`configuration.md`](configuration.md#ignore-rules)), or scanner-only
`scan_ignore` are skipped; ignore files themselves are never scanned. To
ignore findings:

- add `ai18n-ignore` in a comment on the line (or the line immediately before);
- add `ai18n-ignore-file` anywhere in the first 2 KB of a file;
- list relative paths, directory prefixes, `path.Match` globs, or a trailing
  `/**` tree pattern in the config's `scan_ignore` (scanner-only), or use
  `ignore` / directory ignore files to exclude paths from scanning, Go source
  discovery, the SQLite index, and `watch` together.

`ignored` counts files skipped by `scan_ignore` or `ai18n-ignore-file` and
findings suppressed by `ai18n-ignore` markers. Files pruned by `ignore`,
directory ignore files, or built-in directory/file skips are not counted in
`ignored`. Warnings are heuristic (the scanner only matches known
UI/error/message patterns) and meant for human or agent triage; `ai18n check`
remains the fail-closed catalog gate.

### `locations`

Queries the SQLite variable-location index maintained incrementally by
`ai18n update` (default `backend/i18n/locations.sqlite`; config
`locations_db`). The index is limited to scanned Go sources that pass
`ignore` and directory ignore rules. Each row maps a manifest message tag,
generated variable name, and source text to a file, 1-based line number, and
exact 0-based `[start_byte, end_byte)` byte offsets of the full
`i18n.VarName` selector expression so an agent can edit the reference
directly. Text output writes rows to standard output and a count to standard
error:

```text
$ ai18n locations
backend/server/handler.go:13	374-412	m_DrFj	M_EN_repay_shareholder_loan__DrFj	Repay Shareholder Loan
backend/server/handler.go:18	583-611	m_JF34	M_EN_welcome_name__JF34	Welcome, {name}
ai18n: 2 location(s)
```

Filters (combinable): `--tag` and `--variable` match exactly; `--source` and
`--file` match substrings. Rows are ordered by `file`, `line`, `start_byte`,
then `tag`. `--json` prints an array of
`{ "tag", "variable", "source", "file", "line", "start_byte", "end_byte" }`
objects (`[]` when no rows match):

```json
[
  {
    "tag": "m_JF34",
    "variable": "M_EN_welcome_name__JF34",
    "source": "Welcome, {name}",
    "file": "backend/server/handler.go",
    "line": 18,
    "start_byte": 583,
    "end_byte": 611
  }
]
```

If `ai18n update` has not created the database yet, the command exits `1` with
`locations database not found: <path> (run "ai18n update" first)`. The index is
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
ai18n: updated manifest messages=2 usages=2 vars=2 new_tags=map[]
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
report any issues and use `ai18n update`/`ai18n check` as fallbacks. On WSL2,
prefer a native ext4 directory such as `~/project` when possible.

The command stops cleanly on SIGINT/SIGTERM. Inside `update`, unchanged files
(same size and nanosecond mtime) reuse stored rows without reading content;
changed files are read and SHA-256-checked before any re-parse, so mtime-only
changes keep rows and update metadata. Because polling compares only
metadata, an edit that preserves both file size and nanosecond mtime is not
observed until the metadata changes; `ai18n check` remains a full independent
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
locale with missing entries to its count.

### `export` and `import`

`ai18n export [path]` writes the full translation table (CSV by default; TSV
for a `.tsv` path). The default path is the configured `table_output` or
`translations.csv`. `ai18n import <path>` applies table edits atomically.
Columns, edit rules, batching, and an AI-agent prompt are in
[`translation-tables.md`](translation-tables.md).

```text
ai18n: exported table translations.csv rows=2 locales=en-US,fr-FR
ai18n: imported table translations.csv rows=2 changed=1 locales=en-US,fr-FR
```

If an imported table contains columns that are not existing locales, they are
ignored and reported: `ignored_columns=one,two`.

### `completion`

Prints a shell completion script to standard output. Supported shells:
`bash`, `zsh`, `fish`, `powershell` (alias `pwsh`).

```bash
# bash
source <(ai18n completion bash)

# zsh
ai18n completion zsh > "${fpath[1]}/_ai18n"

# fish
ai18n completion fish | source

# PowerShell
ai18n completion powershell | Out-String | Invoke-Expression
```

### `version` and `help`

`ai18n version` prints the version. `ai18n help` shows general help;
`ai18n help <command>` shows command-specific help.

## JSON reports

Machine-readable output is available for CI and agents:

- `ai18n check --json`:

  ```json
  {
    "locales": ["en-US", "zh-CN"],
    "messages": 2,
    "vars": 2,
    "usages": 0,
    "unused": 2,
    "violations": []
  }
  ```

  `violations` is always an array (`[]` when valid). The command still exits
  `1` when violations exist.

- `ai18n missing --json`: array of
  `{ "locale": "...", "tag": "...", "source": "..." }` objects (`[]` when
  nothing is missing).

- `ai18n status --json`: the status object shown above (`ok` is
  `len(violations) == 0`).

- `ai18n scan --json`: the `ScanReport` shown above (`errors` and `warnings`
  arrays of finding objects; `ignored` is a count). The command still exits
  `1` when `errors` is non-empty, or when `--strict` is passed and `warnings`
  is non-empty.

- `ai18n locations --json`: array of
  `{ "tag", "variable", "source", "file", "line", "start_byte", "end_byte" }`
  rows (`[]` when none match).

## Troubleshooting

| Symptom | Cause and fix |
| --- | --- |
| `--source-locale is required for init` / `primary locale is required` | `ai18n init` has no default primary language. Pass `--source-locale <locale>`, for example `--source-locale en-US` or `--source-locale ja-JP`. |
| `config file not found` | An explicit `--config` path does not exist, or it is relative to the wrong `--root`. Fix the path or run `ai18n init --source-locale <locale>`. Without `--config`, commands auto-discover `.ai18n.yaml`, `.ai18n.yml`, `ai18n.yaml`, `ai18n.yml`, `.ai18n.json`, then `ai18n.json`. |
| `open .../manifest.json: no such file or directory` | The project has no catalog yet. Run `ai18n init --source-locale <locale>` from the project root (or pass `--root`). |
| `manifest already exists` | `init` refuses to overwrite an existing manifest. Use `update`/`add` on the existing catalog, or remove the old manifest deliberately before re-initializing. |
| `--seed and --random-seed cannot be used together` | The two custom seed options are mutually exclusive. Pick one: `--seed <seed>` for an explicit seed, or `--random-seed` for `ai18n-<16 hex chars>`. Omit both to use the stable default `ai18n`. |
| `--seed must not be empty` | `--seed` was passed with a blank value. Provide a seed containing non-whitespace, use `--random-seed`, or omit both for the default `ai18n`. |
| `unknown field` / `field ... not found in type ai18n.Config` / invalid YAML or JSON in config | Both YAML (`.yaml`/`.yml`) and JSON configs are strict; fix the misspelled field name or syntax. Discovery order is `.ai18n.yaml`, `.ai18n.yml`, `ai18n.yaml`, `ai18n.yml`, `.ai18n.json`, `ai18n.json`; `--config` overrides it. |
| `invalid config ...` | Malformed JSON/YAML or an invalid field value (for example a bad locale tag, empty `go_source_dirs`/`scan_dirs`/`ignore`/`scan_ignore` entry, invalid or out-of-range `watch_interval`, `go_skip_dirs` entry containing `/` or `\`, or a `generate` entry missing `language`/`output`). Fix the file at the path shown. |
| `ignore[<n>]: pattern must not be empty` / `scan_ignore[<n>]: pattern must not be empty` | An entry in the config `ignore` or `scan_ignore` array is blank. Remove it or provide a non-empty pattern. |
| Ignored file still reported, or an expected file missing from `locations` / manifest locations | Check precedence: project `ignore` patterns (relative to the project root) apply first, then `.ai18nignore`/`ai18nIgnore` files from the project root down to the file's directory, with later matches and `!` rules winning. A `!` rule cannot re-include a file whose parent directory is ignored (ignored directories are skipped). `scan_ignore` affects only `ai18n scan`; built-in Go/scanner skips still apply. |
| `ai18n watch` does not notice an edit | Watch polls metadata (path, size, nanosecond mtime). An edit that preserves both size and mtime is not observed until metadata changes; run `ai18n update` or change the file again, and use `ai18n check` for full AST validation. On WSL2, prefer native ext4 paths over `/mnt/c`; Windows watch is built but not yet tested. |
| `--watch-interval must be a duration` / `--interval must be a duration in 100ms..24h` / `watch_interval: watch interval ... out of range` | A watch interval is not a valid Go duration or falls outside `100ms..24h` (for example `1ms` or `48h`). Use a value such as `500ms`, `2s`, `30s`, or `5m`. |
| `unsupported config schema_version ... (expected 1)` | The config's `schema_version` is not `1`. Set it to `1`. |
| `configured source_locale ... does not match manifest` | Config and manifest disagree. Use the primary locale recorded by `init`, or reinitialize intentionally before first use. |
| `no primary locale configured` | The manifest has no primary locale. Run `ai18n init --source-locale <locale>` first. |
| `invalid locale tag ...` | Locale tags use `-` separators: a 2–3 letter primary language subtag followed by optional 1–12 character alphanumeric subtags (`en-US`, `zh-Hans-CN`, `ar`). `_` is not part of the tag syntax. |
| `cannot add a translation for the primary locale` | You passed `--translation` for the primary locale itself. Omit that locale; the primary locale is filled with the canonical source automatically. |
| `locale <locale> does not exist (create it with "ai18n new-locale <locale>")` / `locale <locale> does not exist` | `ai18n set` only writes to an existing locale file. Create it with `ai18n new-locale <locale>`, or let `ai18n add --translation <locale>=<text>` create it. |
| `source message not found: "..."` | `ai18n set --source` must exactly match a manifest message. Check `ai18n missing` or the manifest; add new text with `ai18n add`. |
| `no generate targets configured` / `no generate targets configured in ...` | The config has no `generate` list and (where applicable) no enabled `go_output`. Add targets to the config or pass `--language <lang> --out <path>`. |
| `--out is required with --language` | When generating one interface, pass both `--language <lang>` and `--out <path>` (or `--output`). |
| `unsupported target language "..."` | Use one of `go`, `python`, `javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `angular`, `rust`, `php`, `java`, `csharp`/`cs`/`c#`, `ruby`/`rb`, `kotlin`/`kt`. |
| `manifest seed is required` / `invalid manifest seed` | The manifest's `"seed"` is missing, blank, or invalid. Restore the original seed from version control; do not invent a new one for an existing catalog, because that resets every tag. A lost random seed cannot be reconstructed from the default `ai18n`. |
| `invalid message tag ... for seed ...` / `does not match the sequential slot for seed ...` | A tag in the manifest does not decode under the manifest seed or no longer matches its slot (edited manifest, merged catalogs, or changed seed). Restore the manifest from version control or do a full migration. |
| `locale ... missing tag ...` / `empty translation` | Run `ai18n missing`, then fill with `ai18n set`, `ai18n add --translation`, an interactive prompt, or export/edit/import a table. `ai18n check` prints a `hint:` line when missing entries are detected. |
| `CJK in en* translation` | Locale tags starting with `en` reject CJK characters (including full-width punctuation). Use the correct locale or translate accordingly. |
| `source message for ... must not contain CJK characters` | The primary locale starts with `en` and the source contains CJK. Choose the correct primary locale or use non-CJK source text. |
| `fmt verb count mismatch` / `fmt verb order mismatch` | Keep `%s`, `%d`, `%0.2f`, `%v`, etc. in the same count and order as the canonical source. |
| `placeholder count mismatch` / `placeholder order mismatch` | Keep `{name}`, `{count}`, etc. in the same count and order as the canonical source; brace placeholders are validated alongside fmt verbs. |
| `invalid locale_codes key ...` / `invalid locale_codes value ...` | A `manifest.json` `locale_codes` entry has an invalid locale tag key or a value that is not 1–16 ASCII letters/digits starting with a letter (for example empty, `1BAD`, or `BAD TOKEN`). Fix or remove the entry and rerun `ai18n check`. |
| `locations database not found: ... (run "ai18n update" first)` | `ai18n update` has not created the SQLite location index yet, or `locations_db` points at a path that does not exist. Run `ai18n update`, then retry `ai18n locations`. |
| `unsupported shell "..."` / `completion requires exactly one shell` | `ai18n completion` accepts exactly one of `bash`, `zsh`, `fish`, `powershell` (or `pwsh`). |
| `source column does not match canonical source` | A table editor changed `source` or a row is stale. Re-export and retry. |
| `unknown message tag` in import | The table has a tag not in the manifest. Re-export the current table before editing. A table exported before a seed change also hits this or a manifest slot error; restore the seed or re-export. |
| `ignored_columns=...` | The imported column is not an existing locale file. Create it with `ai18n new-locale xx-YY` first. |
| `unknown message variable ...` in `update`/`check` | Go code references an `i18n.M_*` variable that no longer exists in the manifest. Use the variable printed by `ai18n add`, or remove the stale reference. |
| `messages_gen.go is stale or missing` | Run `ai18n update` (or `ai18n add`) and commit the regenerated file. Set `"go_output": "none"` if you do not want it. |
| `generated ... interface is stale or missing` | Run `ai18n generate` (or `ai18n update`/`ai18n add`) and commit the configured target file. |
| `file:line i18n.M must use a generated message variable, not a string literal` | Replace `i18n.M("literal")` with the generated `i18n.M_EN_...` variable printed by `ai18n add`. |
| `invalid <locale> translation: ...` | A `--translation` value violates a rule (for example wrong fmt verbs or the `en*` CJK rule); the error names the locale and reason. A blank value (`locale=`) is rejected as `translation text is required`. |
| `tag space exhausted` | All 4–12 character handyid segments are full; the format is capped at 12 characters. |

## Related documentation

- [`configuration.md`](configuration.md) — config discovery, schema, paths, and
  seed model.
- [`codegen.md`](codegen.md) — generated interfaces and options.
- [`translation-tables.md`](translation-tables.md) — CSV/TSV export and import.
- [`technical.md`](technical.md) — validation engine, tag algorithm, library API.
- [`../README.md`](../README.md) — project overview and quick start.
