# Using ai18n with AI coding agents

`ai18n` is built for the AI era: agents can add and update copy fast, while
humans still review, trace, and approve what ships. This folder contains drop-in
rules and workflows for **Claude Code**, **Cursor**, and **Codex** (or any agent
that reads a Markdown rule file), plus the scanner/translation loops that keep
agents inside the catalog instead of scattering hardcoded strings.

Before using the loop, follow [`../conventions.md`](../conventions.md) and
the practical [`../coding-i18n.md`](../coding-i18n.md) quick guide; offline from
the CLI use `ain agent-read quickstart`, `ain agent-read coding-i18n`, or a
per-stack standard such as `ain agent-read python-standard` (`ain agent-read --list --json` for all topics): catalog
copy, canonical `t(...)`/runtime calls, and no locale branching or string
concatenation. `ain scan` is best-effort for those canonical shapes; refactor
exotic hardcoded-copy shapes to the conventions instead of teaching the
scanner new special cases. Follow-up scanner rules include Vue executable
`<pre>`/`<code>` expressions counting for key usage (copy remains skipped),
subtree-scoped `v-for`/slot locals with outer-scope destructuring defaults,
escaped template static segments, multi-declarator/static-template/escaped
string `const` initializers, health/fitness and compound units (with
`mL`/`dL`/`mmHg` filtered and `HR`/`Mi`/`ML` preserved), interpolation-only Vue
template wrapper descent, and concatenated lowercase identifier fragment
filtering.

## The core loop

```text
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
agent edits code
  ├─ needs new copy  -> ain add "Source" --key domain.purpose --translation xx-YY="..."  (omitted --key auto-derives default.<source_slug>)
  ├─ changes copy    -> ain set <locale> --source "Source" --text "..."
  ├─ finds hardcoded -> ain scan          (errors + warnings, triage with ai18n-ignore)
  ├─ stale copy      -> ain check --json  (unused_tags/unused_keys -> ain remove --prune-unused --dry-run)
  └─ finishes        -> ain update && ain check && ain scan --strict
```

`ain check` is the final gate for catalog integrity, locales, generated files,
references, format verbs and `{placeholders}`. `ain scan` is the best-effort
detector for strings that never entered the catalog; `ain update` (or
`ain watch` while editing) incrementally refreshes the SQLite index
(`locations.sqlite` next to the manifest, e.g. `backend/i18n/locations.sqlite`,
reusing rows when size and nanosecond mtime
are unchanged and falling back to SHA-256), and `ain locations` returns the
exact 1-based `file:line` plus 0-based `start_byte`/`end_byte` offsets of each
`i18n.VarName` selector or semantic-key string literal for direct edits. The
`ain doctor` `locations_db` hint is informational when you use `ain locations`;
keep `locations_db` on an ignored/untracked path if you do not commit it
(`Run ain update to build the optional SQLite location index for ain locations,
or keep locations_db on an ignored/untracked path if you do not commit it
(doctor does not parse .gitignore).`). `ain watch` polls scanned Go source
metadata (path, size, nanosecond mtime) and runs the same incremental update
whenever it changes. Project `ignore` patterns and directory `.ai18nignore` /
`ai18nIgnore` files exclude paths from Go source discovery, the SQLite index,
`watch`, and `scan`; scanner-only `scan_ignore` adds more for `scan`.

For automation, every subcommand except `completion` supports `--json` (JSON on
stdout, diagnostics on stderr, `--json` never prompts), `ain help --json`
returns the machine-readable command catalog, `ain version --json` reports the
version/OS/architecture, and exit codes are `0` success, `1`
operation/validation failure, `2` usage error. See
[`../cli.md`](../cli.md#machine-readable-output---json) for report shapes and
examples.

## Templates (copy into your project)

| File | Use it as |
| --- | --- |
| [`templates/AGENTS.md`](templates/AGENTS.md) | `AGENTS.md` (Codex and generic agents) |
| [`templates/AGENTS.md`](templates/AGENTS.md) | `CLAUDE.md` or `.claude/CLAUDE.md` (Claude Code) |
| [`templates/cursor-ai18n.mdc`](templates/cursor-ai18n.mdc) | `.cursor/rules/ai18n.mdc` (Cursor rules, always applied) |

The generic agent rules are embedded for offline agents:
`ain agent-read agent-template` prints the `AGENTS.md` template (usable for any
coding agent), and its repository path `docs/agents/templates/AGENTS.md`
resolves through `ain agent-read` too. For example,
`ain agent-read docs/agents/workflows/scan_hardcoded.md` works the same as
`scan-hardcoded`. Only the generic `AGENTS.md` template is embedded; other
agent-vendor rule files in this folder are repository-only. Use
`ain agent-read agent-template` for offline generic guidance.

Keep the rule file committed with your project (do not confuse it with this
repository's own gitignored local `CLAUDE.md`/`AGENTS.md`).

## Claude Code guide

1. Copy the rules into your project root. There is no template file in the npm
   package; print it offline from the CLI or use a repository checkout /
   download:

   ```bash
   # Offline from the installed CLI (no repository checkout needed):
   ain agent-read agent-template > CLAUDE.md

   # From an ai18n repository checkout (substitute its path):
   cp /path/to/ai18n/docs/agents/templates/AGENTS.md CLAUDE.md

   # Or symlink it from a vendored checkout:
   ln -s /path/to/ai18n/docs/agents/templates/AGENTS.md CLAUDE.md
   ```

   Claude Code loads `CLAUDE.md` automatically for every task; `.claude/CLAUDE.md`
   also works if you keep it under `.claude/`. Keep the copied rule file
   committed with your project (do not confuse it with this repository's own
   gitignored local `CLAUDE.md`/`AGENTS.md`).
2. Optional project slash commands can wrap the same CLI calls, for example
   `.claude/commands/i18n-add.md`:

   ```markdown
   Add a message to the ai18n catalog and regenerate everything.
   Arguments: $ARGUMENTS (source text and optionally `--translation locale=text`).
   Always pass an explicit hierarchical dotted `--key` with at least two
   lowercase snake_case segments (for example `default_language.yes`, never
   bare `yes`; `common.save`), because bare keys are forbidden for new copy.
   Run: `ain add $ARGUMENTS --key <domain>.<purpose>`, then
   `ain update && ain check`. Use the generated variable name in the calling code.
   ```
3. Ask Claude Code to run `ain scan` before finishing UI work, and
   `ain scan --strict` in CI-sensitive tasks. Use `ain locations --source
   "<text>"` to jump to file:line and byte-offset references (after `ain
   update` or `ain watch` has refreshed the SQLite index), and `ain status`
   for a quick catalog summary. While editing Go files, `ain watch` polls
   source metadata and keeps manifest locations, the SQLite index, and
   generated files refreshed incrementally (default `watch_interval`/`30s`,
   allowed `100ms..24h`).
4. Keep the rule "no AI attribution" in the template: commit messages, PRs,
   tags, and docs must not add Claude/Anthropic co-author or generated-by lines.

## Cursor guide

1. Copy [`templates/cursor-ai18n.mdc`](templates/cursor-ai18n.mdc) to
   `.cursor/rules/ai18n.mdc` in your project (Project Rules, `alwaysApply: true`).
   Older Cursor setups can paste the same content into `.cursorrules`.
2. In Cursor Agent mode, prompt for behavior changes explicitly:
   "Add all new user-facing copy through `ain add` with an explicit dotted
   lowercase snake_case `--key` (`domain.feature.purpose`; `default_language.yes`,
   never bare `yes`) and translations for every configured locale; do not
   hardcode strings; invalid explicit keys are rejected by default
   (`--allow-legacy-key` only for migration); run `ain update`, `ain check`,
   and `ain scan --strict` before finishing."
3. Cursor's Agent can read the scan output and `ain locations` rows (with
   byte offsets) directly to fix hardcoded strings and update references, and
   can run `ain watch` to refresh the index incrementally while editing.

## Codex guide

1. Copy [`templates/AGENTS.md`](templates/AGENTS.md) to `AGENTS.md` at your
   repository root. Codex reads `AGENTS.md` automatically for instructions.
2. Give Codex concrete tasks:
   - "Read `ain agent-read quickstart`/`coding-i18n`; run `ain scan --json`,
     add each real user-facing warning with `ain add --key <domain>.<purpose>`
     and translations, then `ain update && ain check`."
   - "Translate all missing entries: `ain missing`, `ain export translations.csv`,
     fill the locale columns preserving tags/source/placeholders, then
     `ain import translations.csv && ain check`."
3. Because Codex often works in generated-code loops, remind it that
   `messages_gen.go`, generated React/Vue modules, `manifest.json`, and locale
   JSON are produced by ai18n — never hand-edit them; use the CLI.

## Workflows

- [`workflows/add-message.md`](workflows/add-message.md) — agent adds a message
  and wires it into code correctly.
- [`workflows/scan-hardcoded.md`](workflows/scan-hardcoded.md) — scanner tiers
  (`error` / `warning` / `ignore`), triage rules, and the closed loop.
- [`workflows/batch-translate.md`](workflows/batch-translate.md) — AI translation
  and missing-translation repair through CSV/TSV tables.

## Scanner rules (error / warning / ignore)

`ain scan` classifies findings:

- **error** — definite raw `i18n.M("literal")` calls; reported errors exit `1`
  (`scan_ignore_kinds`/`scan_allowlist` cannot suppress them; ignore markers/path rules still exclude lines/files). Replace
  with a generated `i18n.EN_...` variable.
- **warning** — suspected hardcoded user-facing text: JSX text, user-facing
  attributes (`title`, `placeholder`, `alt`, `aria-label`, ...), `alert`/`confirm`,
  toast/notification messages, JS/Vue language-condition ternaries with a
  hardcoded branch (`js_language_ternary`, covering Vue `<script>`, template
  `{{ ... }}` interpolations, and bound attributes; derived/alias language variables bound with simple `const`/`let`/`var` declarations (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) are recognized in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), case-insensitive locale
  literals, `.toLowerCase()`/`.toUpperCase()`/getter calls, normalization
  chains (`trim`, `slice`, `split`, `replace`, `padStart`, `normalize`,
  `concat`, ...), `String(...)`/`Number(...)`/`Boolean(...)` wrappers,
  parenthesized fallback subjects, bracket indexing and optional
  chaining/calls (`?.(`), `.startsWith()`/`.endsWith()`/`.includes()` language
  chains, Map/Set `.has()` locale checks (`map.has(lang)`,
  `set.has(lang.toLowerCase())`, inline `new Map([...]).has(String(lang))` /
  `new Set([...]).has(...)`, optional `map?.has(lang)` / `map.has?.(lang)`,
  wrapped/normalized subjects such as `String(lang)` or
  `(lang || 'en').toLowerCase()`; receiver-aware: only inline or
  variable-bound Map/Set receivers whose literal entries are locale codes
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
  non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent),
  regex literal checks containing a locale code token on language-ish
  subjects (`/^zh/i.test(navigator.language)`, `navigator.language.match(/^zh/i)`,
  `/^(zh|en)/i.test(String(navigator.language || ''))`,
  `(navigator.language || '').match(/^zh/i)`, plus result comparisons/combinations (`!== null`, `=== true`, `&& ...`), `.exec()`, `.search(...)`, and wrapped `(/^zh/i).test(...)`), and
  `['en', 'zh'].includes(lang)`/variable-held locale arrays such as `const arr = ['zh', 'en']` with `.includes`/`.indexOf`/`.lastIndexOf`/`.some`/`.find`/`.every`/`.findIndex` (e.g. `arr.includes(lang)`, `arr.indexOf(lang) !== -1`, `arr.find((x) => x === lang)`, `arr.findIndex((x) => x === lang) >= 0`; non-locale arrays stay silent)/`.indexOf()` integer comparisons/`.some()`/
  `.find()`/`.every()`/`.findIndex()` array checks
  (reversed/multi-parameter/`function`/rest/destructured/TypeScript typed callbacks, parenthesized arrays (including TS `as const`/`satisfies` assertions) and TypeScript typed callback parameters/return types,
  normalized/wrapped or extra arguments, callback/fromIndex `indexOf` variants) are recognized, explicitly including
  `.toLocaleLowerCase()`/`.toLocaleUpperCase()` chains such as
  `(lang || 'en').toLocaleLowerCase() === 'zh'`; interpolated template branches
  report JavaScript guidance with derived `{placeholder}` tokens (simple
  identifiers reserve names, complex expressions use `value`/`value2` skipping
  reserved names, duplicates share one placeholder, escapes are decoded in finding text and
  suggestions and escaped-only `\${...}` text is literal copy; `ain add` +
  `t("<tag-or-key>", { name: expr })`, interpolation-only templates are
  skipped), `${...}` interpolations are recursively scanned, and CSS
  declarations/CSS-like class tokens (including BEM `__`/`--` and
  underscore-hyphen tokens) are skipped as styling while arbitrary custom
  class tokens like `page-title`, `dir-rtl`, and `step-by-step` are reported),
  object-map copy (`js_language_map`: object literals keyed by >=2 locale
  codes such as `({ zh: '中文文案', en: 'English copy' })[lang]` or quoted
  `{ 'zh-CN': '...', 'en-US': '...' }`, `Object.fromEntries` locale maps from
  pair arrays or `new Map(...)` (optional `Object?.fromEntries`, trailing
  commas, TS `as const`, >=2 locale-code keys, optional `default`/`fallback`
  keys, same value filters including nested object-literal values, template
  interpolation guidance; locale-code values and non-locale key arrays stay
  silent), `new Map(...)` maps only with a language lookup (chained
  `.get(lang)`/`.get(locale)` or a variable later accessed with
  `.get(language)`; no lookup or non-language `.get(role)` stays silent),
  computed-key maps such as
  `{ [lang]: 'Computed key copy' }`, and objects inside language-condition
  ternary branches such as
  `lang === 'zh' ? ({ name: '中文文案', email: '邮箱' }[field] || '') : t('k')`;
  technical keys are skipped at field-map layers, nested locale objects are
  scanned, and values suppress only known HTTP methods/ISO currencies/timezone
  regions/direction tokens/locale codes/CSS-class tokens/code-like strings,
  while uppercase UI copy like `OK`/`CANCEL` and slash copy `Yes/No`/`N/A`
  still warn; non-language-branch objects are skipped; add values to
  the catalog and select via `t(...)`, suppressible with `scan_ignore_kinds`,
  `scan_allowlist`, or line ignore), logical/switch/if branch copy
  (`js_language_branch`: `(lang === 'zh' && 'Logical and copy') || 'English
  fallback'`, `switch (lang) { case 'zh': return '中文 switch 文案' }`,
  `if (lang === 'zh') { return '中文 if 文案' } else { return 'English if copy'
  }`, assignment/declaration branches inside `if`/`switch` blocks including
  unbraced single-statement assignments such as
  `if (lang === 'zh') { label = '中文 assignment' } else { label = 'English
  assignment' }` or `if (lang === 'zh') declared = '中文 declared assignment';
  else declared = 'English declared assignment'`; branch conditions also
  recognize derived/alias language variables through simple `const`/`let`/`var` bindings (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), locale Map/Set `.has(lang)` checks (`map.has(lang)`,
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
  non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent);
  single-letter lowercase
  identifiers (including function parameters) used as language subjects
  are inferred for branch conditions/switch discriminants, language-named
  parameters work as before, and arbitrary non-language parameters
  (`action`/`role`) stay skipped; in `.js` files plain assignments are not
  misclassified as `jsx_attribute` (JSX attributes remain in JSX/Vue/
  JSX-context `.js`); add values to the catalog and use `t(...)`, suppressible
  alike), Go
  `errors.New`/`fmt.Errorf`/`http.Error`/gin message fields/`go_html_template`
  HTML strings, Python `raise ...(...)`/`flash`/`jsonify`/`abort`, and Swift
  UI/helper/error strings (plus `swift_multiline_string` when
  `scan_swift_multiline: true`).
  Warnings exit `0` unless `--strict` is passed. Narrow suppression:
  `scan_allowlist` exact warning texts or `scan_ignore_kinds` warning kinds
  (for example `[go_error_text, go_http_error]` on a Go backend); neither
  suppresses `raw_i18n_literal` errors.
- **ignore** — lines containing `ai18n-ignore` (the next line is also ignored),
  files containing `ai18n-ignore-file`, paths matching project config
  `ignore`, layered directory `.ai18nignore`/`ai18nIgnore` files
  (gitignore-like: `*`, `**`, `?`, `[...]`, trailing `/`, trailing `/**`,
  leading `/`, `!` negation; last match wins), and scanner-only `scan_ignore`
  in `.ai18n.json`/`.ai18n.yaml` (directory prefixes, globs, trailing `/**`).
  Ignore files themselves are never scanned; as with git, `!` cannot re-include
  a file beneath an ignored parent directory. Built-in skips: dot dirs,
  `node_modules`, `vendor`, `dist`, `build`, `bin`, `tmp`, `testdata`, `tests`,
  `test`, `__tests__`, `fixtures`, `coverage`, `i18n`, `locales`, `__pycache__`;
  test/generated files are skipped. These scanner skips are separate from
  `frontend_source_dirs` usage scanning, whose built-in skips are only
  test/build/vendor/output names (`tests`, `test`, `Tests`, `__tests__`, `e2e`,
  `dist`, `build`, `node_modules`, `vendor`, `coverage`, `testdata`,
  `__pycache__`) plus dot dirs so application folders such as `web/src/rpc` and
  `web/src/db` are checked. Add base names with config `frontend_skip_dirs`
  (doctor warns if a configured entry hides frontend source files). Generated
  gRPC frontend files `*_connect.ts`/`.js`/`.mjs`/`.cjs` are skipped like
  `*_pb.ts`/`.js` (`_grpc_web_pb` already ends `_pb`); exclude other generated
  trees such as `web/src/grpc/gen/**` with `ignore` (shared by frontend
  scanning and `ain scan`) or `scan_ignore` (`ain scan` only), which support
  trailing `/**`; `generated_file_patterns` accepts base-name/root-relative
  `path.Match` globs (`*` does not cross `/`).

## Frontend checks, pruning, and Apple strings

- **Target-aware frontend validation:** with web codegen targets configured
  (`javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `angular`, `key_map`,
  `locale_json`, `locale_json_keyed`, `namespace_manifest`; runtime-only
  `vue_runtime` does not count), static TS/JS/Vue references must be included by the
  union of those targets after `message_scope`/`message_namespace`/
  `message_keys`/`message_keys_file`/`exclude_shared` filtering; Swift files
  check against configured `swift` targets. A visible message excluded by every
  relevant target (for example shared `common.ok` used by a Swift target but
  excluded from all web targets via `exclude_shared: true`) fails Check for a
  web `t("common.ok")` while Swift usage remains valid. Excluded dynamic-key
  string literals do not violate and do not mark messages used; allowed ones
  do. Without relevant targets, the previous visible-scope behavior applies.
- **Prune unused messages safely:** review `unused_tags`/`unused_keys` from
  `ain check --json` (and `.ai18nignore`/`ignore` plus `frontend_source_dirs`/
  `go_source_dirs` coverage), run `ain remove --prune-unused --dry-run --json`,
  then rerun without `--dry-run`. Messages with `usage: resource` and messages
  selected by any configured `apple_strings` target (after message filters)
  count as used and are protected from pruning; mark resource-only messages
  with `ain add --usage resource` or `ain edit-source --usage resource` (empty
  clears; invalid values fail with `invalid message usage ... (expected
  resource or empty)`). Stable tombstones (`removed_slots`) are the
  default so no remaining tag or generated variable changes; `--compact`
  compacts slots and reports retag mappings. For one message,
  `ain remove <tag|key> --keep-slots` tombstones its slot (default `ain remove`
  compacts and reports retagged variables with a `--keep-slots` tip). Tombstones
  make the manifest `schema_version: 2` (or `3` when `identifier_slug` fields
  are present); without newer fields it stays/normalizes to lower versions.
  Older ai18n binaries reject schema versions they do not know at the header
  with `unsupported manifest header`, so bump `generated_version` and upgrade
  before editing with older binaries/pruning.
  `ain doctor` warns on non-zero unused counts with this workflow (excluding
  `usage: resource` and `apple_strings`-selected messages), warns when a
  tombstoned manifest's pinned `generated_version` base semver is older than
  `1.2.0` or a schema-3/`identifier_slug` manifest's is at or before `1.2.0`
  (published `1.2.0` predates schema 3; compatibility warnings require a
  fully valid manifest header), and compares `generated_version` by base semver
  so same-release pseudo-versions do not trigger bump hints (schema-3
  compatibility warnings still treat 1.2.0 dev pins conservatively as <=1.2.0). It also warns when a runtime
  codegen target (`go`, `go_runtime` (alias `go-runtime`), `python`, `javascript`/`js`,
  `typescript`/`ts`, `react`, `vue`, `vue_runtime` (alias `vue-runtime`), `angular`, `rust`, `php`,
  `java`, `csharp`/`cs`/`c#`, `ruby`/`rb`, `kotlin`/`kt`, `swift`, and built-in `go_output`) includes
  `usage=resource` messages: `generate target <lang> (<output>) includes N
  usage=resource message(s) (<tags>); resource-only messages usually belong in
  resource targets such as apple_strings — use a dedicated namespace or
  message_namespace/message_scope/message_keys filters to keep them out of
  runtime output`. Resource/data targets (`apple_strings`, `markdown`,
  `template`, `locale_json`, `locale_json_keyed`, `namespace_manifest`,
  `key_map`) do not trigger it. `apple_strings` targets are
  excluded from doctor `scan_dirs`/`frontend_source_dirs` coverage warnings, so
  generated `.strings` directories do not need to be added to those lists.
- **Migrating namespaces/scopes without tripping the empty-target guard:** a
  filtered target that selects zero messages fails with `target <lang>
  (<output>) filter selected 0 messages` and migration guidance. Do not change
  metadata and target filters in one batch (the empty-target guard rejects
  atomically); `allow_empty: true` is only a temporary escape hatch. Instead
  migrate in two steps: `ain add --batch-file moves.json --no-generate` (batch
  items select existing messages by `tag`/`unid`, or by `key` with matching
  `source`/`context`, for example
  `{"tag":"...","namespace":"macapp_resources","usage":"resource"}`;
  `--no-generate` skips codegen targets while still updating
  manifest/locales/Go output), update the target's
  `message_namespace`/`message_scope`/`message_keys`, then run `ain update`.
  `go_output` has the same empty-target guard and no `allow_empty` bypass; if
  it is affected, disable it with `go_output: none` before step 1 or update
  `go_output_scope`/`go_output_namespace` first because `--no-generate` still
  refreshes Go output.
- **Apple strings:** use `ain add --strings-key CFBundleDisplayName` (or batch
  JSON `strings_key`, `ain edit-source --strings-key ...`) for Apple
  `InfoPlist` keys; `.strings` keys prefer `strings_key` → semantic `key` →
  `tag`, while `message_keys` filters match semantic keys/tags. Messages
  selected by configured `apple_strings` targets automatically count as used
  and are excluded from unused/prune (freshness is checked by `ain check`), so
  InfoPlist strings do not need fake Swift references; `usage: resource` covers
  other resource-only entries. Keep InfoPlist/resource entries in a dedicated
  namespace (for example `macapp_resources`) so the Swift/runtime target's
  namespace filter excludes them; moving them there uses the two-step migration
  above (`ain add --batch-file moves.json --no-generate`, update the
  `apple_strings` target filter, then `ain update`), not a one-step batch with
  codegen enabled. Directory output
  writes standard `<locale-dir>.lproj` directories by default (`en.lproj`,
  `zh-Hans.lproj`, ...); patterns accept `{locale}` and `{locale_dir}`, and
  target `locale_dirs` resolves colliding aliases.

Not every string is user-facing (`logger.Info("payment completed")`,
`db.Where("user_id = ?", id)`, `http.MethodPost`); the scanner only matches
known UI/error/message patterns so warnings stay reviewable. When in doubt,
let the AI agent triage the warning and add `ai18n-ignore` with a reason rather
than weakening the rule globally.

## Suggested agent prompt

```text
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
You are working in an ai18n project.
- Never hardcode user-facing text. Find it with `ain scan`.
- Add new copy with `ain add "<primary text>" --key <domain>.<purpose> --translation <locale>="<text>" ...`; every key must be a dotted hierarchical lowercase snake_case path (`default_language.yes`, not bare `yes`). Invalid explicit keys and tag-targeted batch renames are rejected by default (`--allow-legacy-key` or config `strict_keys: false` is for legacy migration/compatibility); omitting `--key` auto-derives `default.<source_slug>`; existing legacy keys stay readable and `ain doctor`/`ain check --json` report `nonconforming_key_count`/`nonconforming_keys`. Batch JSON may be an inline argument or `-` stdin as well as a file.
- Keep all locales complete; edit translations with `ain set` or
  `ain export`/`ain import` tables. Never hand-edit manifest.json, locale
  JSON, messages_gen.go, or generated interfaces.
- Preserve format verbs (%s, %d, ...) and {placeholders} exactly.
- Run `ain update && ain check && ain scan --strict` before finishing.
  Use `ain watch` for incremental metadata-driven refresh while editing, and
  `ain locations --json` (byte offsets) to patch references precisely.
- Respect `ignore` in project config and `.ai18nignore`/`ai18nIgnore` files;
  do not weaken them to hide real user-facing copy.
- Do not add AI attribution lines to commits, PRs, tags, or docs.
```
