# ai18n agent rules (copy to AGENTS.md or CLAUDE.md)

This project uses [ai18n](https://github.com/FachengG/ai18n) to centralize all
user-facing messages and errors across the Go backend and React/Vue frontends.
AI may draft messages and translations, but humans review and approve what
ships; keep every change traceable through the catalog, generated variables,
and exact locations.

## Non-negotiable rules

- **Follow [`docs/conventions.md`](https://github.com/FachengG/ai18n/blob/main/docs/conventions.md).** Offline CLI equivalents: `ain agent-read conventions`, `ain agent-read coding-i18n`, and per-stack `ain agent-read <stack>-standard` (for example `python-standard`, `js-standard`). Copy belongs in the
  catalog; call sites use generated constants/semantic keys through the
  stack's runtime helper (`t`, `Translate`, `I18n.t`, `I18nService.t`). Do not
  write locale-conditioned branches/maps, hand-built string concatenation, or
  exotic dynamic call shapes; if `ain scan` misses a nonstandard shape,
  refactor the code to the canonical catalog call rather than expanding the
  scanner or adding `ai18n-ignore` for real copy.
- **No hardcoded user-facing text.** Buttons, labels, headings, placeholders,
  tooltips, validation messages, API error messages, and notices must come from
  the ai18n catalog. Run `ain scan` to find suspects.
- **Use `t()` in both branches of language checks.** Do not hardcode copy in a
  JS/Vue language ternary such as `lang === 'en' ? 'Copy' : t('title')`
  (including Vue `<script>`, template `{{ ... }}` interpolations, and bound
  attributes); `ain scan` reports `js_language_ternary` warnings. Derived/alias language variables bound with simple `const`/`let`/`var` declarations (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) are recognized in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent). Conditions
  include case-insensitive locale literals (`'en'`, `'EN'`, `'EN-US'`,
  `'ZH-CN'`, script tags like `'zh-Hans'`), `.toLowerCase()`/`.toUpperCase()`/
  getter calls, other normalization chains, `String(...)`/`Number(...)`/
  `Boolean(...)` wrappers and parenthesized fallback subjects, bracket indexing
  and optional chaining/calls (`?.(`), `.startsWith()`/`.endsWith()`/
  `.includes()` language chains, Map/Set `.has()` locale checks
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
  non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent), regex checks like
  `/^zh/i.test(navigator.language)`/`(navigator.language || '').match(/^zh/i)`, plus result comparisons/combinations (`!== null`, `=== true`, `&& ...`), `.exec()`, `.search(...)`, and wrapped `(/^zh/i).test(...)`,
  and `['en', 'zh'].includes(lang)`/variable-held locale arrays such as `const arr = ['zh', 'en']` with `.includes`/`.indexOf`/`.lastIndexOf`/`.some`/`.find`/`.every`/`.findIndex` (e.g. `arr.includes(lang)`, `arr.indexOf(lang) !== -1`, `arr.find((x) => x === lang)`, `arr.findIndex((x) => x === lang) >= 0`; non-locale arrays stay silent)/`.indexOf()` integer comparisons/`.some()`/
  `.find()`/`.every()`/`.findIndex()` array checks (reversed/multi-parameter/`function`/rest/destructured/TypeScript typed callbacks,
  parenthesized arrays (including TS `as const`/`satisfies` assertions) and TypeScript typed callback parameters/return types, normalized/wrapped or extra callback arguments, callback/fromIndex `indexOf` variants);
  `.toLocaleLowerCase()`/`.toLocaleUpperCase()` (e.g. `(lang || 'en').toLocaleLowerCase() === 'zh'`) are recognized too. Do not
  use locale-keyed or language-branch object maps (`({ zh: '中文文案', en:
  'English copy' })[lang]`, `{ 'zh-CN': '...', 'en-US': '...' }`,
  `Object.fromEntries([['zh', '中文 fromEntries'], ['en', 'English
  fromEntries']])` or `Object.fromEntries(new Map(...))` (including nested
  object values; optional `Object?.fromEntries`, trailing commas, TS
  `as const`), `new Map([...])` maps read with `.get(lang)`/`.get(locale)` or
  a variable later accessed with `.get(language)`, computed keys like
  `{ [lang]: 'Computed key copy' }`,
  `lang === 'zh' ? ({ name: '中文文案', email: '邮箱' }[field] || '') : t('k')`);
  `ain scan` reports them as `js_language_map`, so add values to the catalog and
  select via `t(...)` instead. Do not hardcode copy in language-conditioned
  imperative/logical branches either: logical fallbacks
  (`(lang === 'zh' && 'Logical and copy') || 'English fallback'`),
  `switch (lang) { case 'zh': return '中文 switch 文案'; ... }`,
  `if (lang === 'zh') { return '中文 if 文案' } else { return 'English if copy' }`,
  or assignment/declaration branches like `if (lang === 'zh') { label = '中文
  assignment' } else { label = 'English assignment' }` (including unbraced
  single-statement assignments like `if (lang === 'zh') declared = '中文
  declared assignment'; else declared = 'English declared assignment'`);
  branch conditions also recognize derived/alias language variables through simple `const`/`let`/`var` bindings (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), locale Map/Set `.has(lang)` checks
  (`map.has(lang)`, `set.has(lang.toLowerCase())`, inline
  `new Map([...]).has(String(lang))` / `new Set([...]).has(...)`, optional
  `map?.has(lang)` / `map.has?.(lang)`, wrapped/normalized subjects such as
  `String(lang)` or `(lang || 'en').toLowerCase()`; receiver-aware: only
  inline or variable-bound Map/Set receivers with locale-code literal entries
  are recognized, so non-locale `new Map([['a', 'A']])` / `new Set(['read',
  'write'])` receivers and non-language `.has(role)` stay silent), and
  locale-existence checks (`(lang in labels)` / `lang in labels` with a
  locale-keyed object literal/binding like `{ zh: true, en: true }`,
  `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`, `Object.prototype.hasOwnProperty.call(labels,
  lang)`, `Object.keys(labels).includes(lang)` / `Object.keys(labels).some((k) => k === lang)` and other
  array methods over `Object.keys(labels)`, and truthy locale-map index checks like `labels[lang]`;
  non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent);
  single-letter function
  parameters used as language subjects are inferred for branch
  conditions/switch discriminants (`function byParam(l) { if (l === 'zh')
  ... }`), while non-language parameters like `action`/`role` stay skipped and
  plain `.js` assignments are not reported as `jsx_attribute`.
  `ain scan` reports them as `js_language_branch` with `ain add`/`t(...)`
  guidance (template interpolation uses `t("<tag-or-key>", { name: expr })`). Call
  `t(...)` for each branch or select the catalog key/locale through the i18n
  runtime; for an interpolated template branch, use the JavaScript suggestion
  (`ain add` with derived `{placeholder}` tokens such as `{count}`/`{total}`;
  simple identifiers reserve names, complex expressions use `value`/`value2`
  skipping reserved names, duplicates share one placeholder, and escapes are
  decoded in finding text/suggestions with escaped-only `\${...}` text treated as literal copy; then
  `t("<tag-or-key>", { name: expr })`; interpolation-only templates are
  skipped). CSS declarations and CSS-like class tokens (BEM `__`/`--`,
  snake_case/mixed underscore-hyphen tokens, including interpolated class
  templates such as `btn-${size}`/`btn-${variant}-${size}`) are skipped
  as styling (arbitrary custom class tokens like `page-title`, `dir-rtl`, and
  `step-by-step` are reported); other style literals and intentional custom
  classes can be suppressed with `scan_allowlist`/`ai18n-ignore`.
- **Never hand-edit generated or catalog source-of-truth files:**
  `manifest.json`, `locales/*.json`, `messages_gen.go`, generated React/Vue/
  Python/Go/etc. interfaces, or the SQLite location database. Always use the
  `ain` CLI (`add`, `set`, `update`, `generate`, `export`/`import`).
- **Never change the catalog seed, tag prefix, or `locale_codes` casually.**
  Tags are stable identifiers; changing the seed resets every tag and breaks
  references. Keep `manifest.json` `locale_codes` values valid (1–16 ASCII
  letters/digits starting with a letter) so `ain check` stays green.
- **Add messages with translations where possible:**
  `ain add "<primary text>" --key <domain>.<purpose> --translation
  <locale>="<text>" ...`
  Always pass an explicit hierarchical dotted `--key` with at least two
  lowercase snake_case segments (`default_language.yes`, never bare `yes`;
  `common.save`, `dialog.confirm.delete`). Bare/single-segment keys are
  forbidden for new copy. The CLI rejects invalid explicit keys and batch
  renames by default (use `--allow-legacy-key` only for migration) while
  omitting `--key` auto-derives a conforming `default.<source_slug>` key;
  existing legacy keys stay readable and `ain doctor` reports nonconforming
  key counts with migration guidance. Adding an existing source is idempotent and
  returns its existing variable.
- **Modify translations** with `ain set <locale> --source "<primary text>" --text "<translation>"`
  or batch edit via `ain export` → edit table → `ain import`.
- **Preserve placeholders and format verbs exactly**: `{name}`, `{count}` and
  `%s`, `%d`, `%v` must keep the same count, order, and spelling in every locale.
- **Use the generated variable** printed by `ain add` (for example
  `i18n.M(i18n.EN_DrFj_hello_world)` in Go, or
  `EN_DrFj_hello_world` in React/Vue). Never call `i18n.M("literal")`.
- **Respect ignore rules:** `ignore` in the project config and directory
  `.ai18nignore`/`ai18nIgnore` files exclude paths from Go source discovery,
  the SQLite index, `ain watch`, and `ain scan` (`scan_ignore` is
  scanner-only). Do not weaken them to hide real user-facing copy.
- **Do not add AI attribution:** no `Co-Authored-By: Claude`, `Generated with
  Claude Code`, or tool/model attribution lines in commits, tags, PRs, release
  notes, code comments, or documentation.
- **Do not add personal contact details** beyond the project's existing
  maintainer contact; never add personal email addresses.

## Required workflow

1. Search/find copy: `ain scan` (triage warnings; `ain scan --strict` treats
   warnings as failures).
2. Add or update messages through the CLI; provide translations for every
   configured locale or fill them next.
3. Wire the generated variable into code.
4. Refresh the catalog and indexes, then validate (use `ain watch` for
   incremental metadata-driven refresh while editing Go files):

   ```bash
   ain update
   ain check
   ain scan --strict
   ```

   `ain update` reuses SQLite location rows when file size and nanosecond
   mtime are unchanged and falls back to SHA-256 for changed files; `ain
   watch` polls those metadata values and triggers the same incremental
   update when they change. `ain locations` returns 1-based `file:line` plus
   0-based `start_byte`/`end_byte` offsets of each `i18n.VarName` selector or
   semantic-key string literal (`variable` is the generated name or
   `key:<semantic-key>`; use `--json` for structured rows) so references can
   be edited in place.

5. If translating in bulk: `ain missing`, `ain export translations.csv`
   (or `.tsv`), edit only locale columns while preserving `tag`/`source`, then
   `ain import translations.csv && ain check`.
6. Report what changed (tags/variables/locales) and any ignored scan warnings
   with reasons (`ai18n-ignore` comments).

For scripts and automation, every subcommand except `completion` accepts
`--json` (JSON on stdout, diagnostics on stderr, never prompts); use
`ain help --json` to discover commands and `ain version --json` for runtime
metadata. Exit codes: `0` success, `1` operation/validation failure, `2` usage
error. `ain check --json` still prints its report on stdout when it exits `1`.

## Ignoring false positives and unrelated paths

Only suppress real non-UI strings (logs, SQL, constants, technical IDs) with:

- same-line or preceding-line comment: `// ai18n-ignore` (or `# ai18n-ignore`)
- file-level: `ai18n-ignore-file` in the first 2 KB
- project config `ignore` patterns (gitignore-like; shared by Go source
  discovery, the SQLite index, `watch`, and `scan`)
- directory `.ai18nignore` or `ai18nIgnore` files: one pattern per line,
  relative to the containing directory; blank lines and `#` comments ignored;
  nested files layer root → deeper and later matches win; `*`, `**`, `?`,
  `[...]`, leading `/`, trailing `/`, trailing `/**`, and `!` negation are
  supported; ignore files themselves are never scanned
- scanner-only `scan_ignore` patterns in `.ai18n.json`/`.ai18n.yaml` for
  additional directories/globs
- exact warning texts `scan_allowlist`, or warning kinds `scan_ignore_kinds`
  (for example `[go_error_text, go_http_error]` for advisory Go backend errors);
  neither suppresses `raw_i18n_literal` errors

Limitation (same as git): `!` cannot re-include a file beneath an ignored
parent directory because ignored directories are skipped. Never suppress a
genuine user-facing string; add it to the catalog instead.
