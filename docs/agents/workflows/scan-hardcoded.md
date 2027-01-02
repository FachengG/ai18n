# Workflow: scanner -> AI triage -> `ain check`

0. Follow [`docs/conventions.md`](../../conventions.md) first: copy reads from the
   catalog via generated constants/semantic keys (`t`/`Translate`/`I18n.t`),
   never locale branches or string concatenation. The scanner covers the
   canonical patterns in [technical.md](../../technical.md); when review finds
   hardcoded copy in an exotic/unsupported shape, refactor it to the canonical
   call—do not suppress genuine UI copy with `ai18n-ignore` or rely on scan
   silence as proof. When adding catalog copy, always pass an explicit dotted
   hierarchical `--key` (for example `default_language.yes`, never bare `yes`);
   invalid explicit keys are rejected by default and scanner `ain add`
   suggestions remain shell-runnable because omitting `--key` auto-derives a
   conforming `default.<source_slug>` key.
1. Scan:
   ```bash
   ain scan                 # human summary, exit 0 for warnings, 1 for reported errors
   ain scan --json          # machine-readable ScanReport
   ain scan --strict        # warnings also fail (use in CI/agent gates)
   ```
   Source roots come from `scan_dirs` (default: project root); built-in
   directories (dot dirs, `node_modules`, `vendor`, `dist`, `build`, `bin`,
   `tmp`, `testdata`, `tests`, `test`, `__tests__`, `fixtures`, `coverage`,
   `i18n`, `locales`, ...) and test/generated files are skipped automatically.
   Project config `ignore` and directory `.ai18nignore`/`ai18nIgnore` files
   also prune paths during traversal (shared with Go source discovery, the
   SQLite index, and `watch`); ignore files themselves are never scanned.
2. Triage by severity:
   - **error** (`raw_i18n_literal`): replace `i18n.M("literal")` with a generated
     `i18n.EN_DrFj_hello_world`-style variable (`EN_<UNID>_<slug>`; run `ain add` if missing).
   - **warning** (`jsx_text`, `jsx_attribute`, `js_string_assignment`,
     `js_dialog`, `js_toast_message`, `js_language_ternary`, `js_language_map`, `js_language_branch`, `js_parse_error`, `go_error_text`,
     `go_http_error`, `go_response_message`, `go_html_template`,
     `python_error_text`, `python_http_error`, `python_response_message`,
     `swift_ui_string`, `swift_ui_property`, `swift_i18n_literal`,
     `swift_localized_error_text`, `swift_interpolated_string`,
     `swift_multiline_string`):
     decide whether it is user-facing. If yes, add it to ai18n with an explicit
     dotted `--key` and translations (`ain add` scanner suggestions are starting
     points; add `--key <domain>.<purpose>` when applying them).
     Unparseable JS/TS/JSX/TSX/Vue units (including malformed/unterminated
     mustaches) yield a suppressible `js_parse_error` warning (suppress with `scan_ignore_kinds: [js_parse_error]`,
     `scan_allowlist`, or ignore markers/paths) instead of copy findings for that
     unit; other valid units in the same Vue file can still report findings.
     `js_language_ternary` reports direct hardcoded user-facing literals in
     either branch of language-condition ternaries (including nested-ternary
     branches; non-interpolated backtick template literals are reported as
     before; interpolated template branches are reported under the same kind
     with JavaScript guidance derived from simple identifier interpolations
     (`${count}` -> `{count}` reserving names so `${value}` stays `{value}`;
     complex expressions -> `value`/`value2` skipping reserved names;
     duplicates share one placeholder; `${...}` with `}` inside
     strings/objects/nested templates is scanned; escapes are decoded in finding
     text and suggestions, `\${literal}` -> `${literal}`, and escaped-only
     `\${...}` text is literal copy) suggesting `ain add "<source with {placeholder} tokens>"` and
     `t("<tag-or-key>", { name: expr })`, while interpolation-only
     `${name}` templates and parenthesized single branch literals are skipped;
     `${...}` interpolations inside template literals are recursively scanned;
     a language-condition ternary nested inside a call is still scanned) in
     JS/TS/JSX/TSX/MJS/CJS/Vue
     files (`lang === 'en' ? 'Sports & Health Workbench' : t('nav.workbench')`,
     `effectiveLanguage.value === 'en' ? 'Copy' : t('key')`, `!==`/`==`/`!=`,
     reversed `'en' === lang ? ...`, optional parentheses/keyword grouping (`return (...)`, `await (...)`, `export default (...)`)/multi-line branches,
     Vue `<script>`, template `{{ ... }}` interpolations, and bound attribute
     expressions such as `:title="lang === 'en' ? 'Copy' : t('title')"`).
     Locale condition literals match case-insensitively (`'en'`, `'EN'`,
     `'EN-US'`, `'ZH-CN'`, script tags such as `'zh-Hans'`); bare 2-3 letter
     codes must be common language codes from the built-in list, region/script
     suffix segments (2 letters, 3 digits, 4-letter script) are accepted, and
     hyphenated class/copy tokens such as `Log-in`, `Wi-Fi`, `Pre-order`,
     `Co-op`, and `bg-red` are not locale codes (capitalized/mixed-case copy like
     `Log-in` is scanned, not skipped). Derived/alias language variables bound with simple `const`/`let`/`var` declarations (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) are recognized in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`), while non-language bindings like `other.getItem('theme')` stay silent. Normalization/method conditions are
     recognized: `.toLowerCase()`/`.toUpperCase()` and no-argument getter calls
     on the language chain (`lang?.toLowerCase() === 'en'`,
     `lang.toUpperCase() === 'EN'`, `getLang() === 'en'`,
     `getLang()?.toLowerCase() === 'en'`, `lang.trim().toLowerCase() === 'en'`),
     other normalization chains on the subject or inside method arguments
     (`.toLocaleLowerCase()`, `.toLocaleUpperCase()`, `.trimStart()`,
     `.trimEnd()`, `.slice(...)`, `.substring(...)`, `.substr(...)`,
     `.split(...)`, `.replace(...)`, `.replaceAll(...)`, `.padStart(...)`,
     `.padEnd(...)`, `.normalize()`, `.concat(...)`), `String(expr)`/
     `Number(expr)`/`Boolean(expr)` wrappers and parenthesized fallback
     subjects (`(lang || 'en').toLowerCase() === 'zh'`), bracket indexing and
     optional chaining/calls (`?.(` accepted anywhere a method call is
     recognized, e.g. `navigator.languages?.[0]?.startsWith?.('zh')`,
     `Intl.DateTimeFormat().resolvedOptions().locale?.startsWith?.('zh')`,
     `lang?.toLowerCase?.() === 'zh'`),
     `.startsWith('en')`/`.endsWith('zh')`/`.includes('en')` on language
     chains (`navigator.language?.toLowerCase?.().startsWith('zh')`,
     `lang.includes('en')`, reversed `'zh' === lang?.toLowerCase?.()`),
     Map/Set `.has()` locale checks (`map.has(lang)`,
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
     regex literal checks containing a locale code token with optional flags on
     language-ish subjects (`/^zh/i.test(navigator.language)`,
     `navigator.language.match(/^zh/i)`,
     `/^(zh|en)/i.test(String(navigator.language || ''))`,
     `(navigator.language || '').match(/^zh/i)`, plus result comparisons/combinations (`!== null`, `=== true`, `&& ...`), `.exec()`, `.search(...)`, and wrapped `(/^zh/i).test(...)`),
     and array literal checks (`['en', 'zh'].includes(lang)`,
     variable-held locale arrays such as `const arr = ['zh', 'en']` with `.includes`/`.indexOf`/`.lastIndexOf`/`.some`/`.find`/`.every`/`.findIndex` (e.g. `arr.includes(lang)`, `arr.indexOf(lang) !== -1`, `arr.find((x) => x === lang)`, `arr.findIndex((x) => x === lang) >= 0`; non-locale arrays stay silent),
     `['EN-US'].includes(lang?.toLowerCase())`, `['zh-CN', 'zh-Hans',
     'zh'].includes((lang || '').toLowerCase())`, `.indexOf()` comparisons to
     integer literals such as `['zh', 'en'].indexOf(lang) >= 0`, `!== -1`,
     `> -1`, `=== -1`, `.some()`/`.find()`/`.every()`/`.findIndex()` callbacks such as
     `['zh', 'en'].some((x) => lang.startsWith(x))`,
     `['zh', 'en'].every((x) => x !== lang)`, reversed
     `['zh', 'en'].some(x => x === lang)`, `.findIndex((x) => x === lang) >= 0`/`!== -1`/`=== -1`,
     multi-parameter/`function`/rest/destructured/TypeScript typed callbacks, parenthesized arrays (including TS `as const`/`satisfies` assertions) and TypeScript typed callback parameters/return types,
     normalized/wrapped or extra arguments such as
     `lang.startsWith(x.toLowerCase())` or
     `lang.startsWith(x, 0)`, callback/fromIndex `indexOf` variants such as
     `indexOf(lang, 0)`/`lastIndexOf(lang, 1)`/`includes(lang, 0)`, and `['zh', 'en'].find(x => lang === x)`,
     plus explicit `.toLocaleLowerCase()`/`.toLocaleUpperCase()` chains such as
     `(lang || 'en').toLocaleLowerCase() === 'zh'`);
     `foo(lang) ===
     'en'` is not a language condition, and interpolated locale-condition
     literals still do not match. Branch literals nested inside
     call arguments/arrays/objects/parentheses (`t('key')` arguments),
     comments, strings/regex/HTML comments, locale-code tokens, dotted key
     tokens, CSS declarations using known or hyphenated properties
     (`font-weight: 600`, `color: red`; arbitrary lowercase colon copy such as
     `status: Active` is still scanned), CSS-like class tokens (CSS utility
     prefixes/suffixes, digits, BEM `__`/`--`, snake_case/mixed
     underscore-hyphen tokens such as `btn-primary`, `bg-red`, `text-red-500`,
     `foo_bar`, `foo_bar-baz`, `btn__icon`, `btn--primary`; arbitrary custom
     class tokens such as `page-title`, `dir-rtl`, and `step-by-step` are
     reported), and non-language ternaries are skipped;
     JSX/Vue text nodes and
     `<pre>`/`<code>` code samples are skipped for copy findings (executable
     mustache/bound expressions inside them still count for frontend key usage).
     Further scanner details: Vue `v-for`/slot locals shadow setup bindings only
     inside their element subtree (destructuring defaults evaluate outside),
     escaped static template segments and multi-declarator/static-template/
     escaped-string `const` initializers narrow dynamic keys, interpolation-only
     Vue template wrappers descend to literal-only ternary branches,
     concatenated lowercase identifier fragments (`row-`, `-suffix`) are
     filtered, and health/fitness or compound units plus `mL`/`dL`/`mmHg` are
     filtered while `HR`/`Mi`/`ML` stay copy. Treat a literal
     branch as a primary-language bypass: keep the language condition only if
     it selects catalog keys/locales, and call `t(...)` in both branches instead
     of hardcoding one language. Interpolated template branches need the
     JavaScript suggestion (`ain add` with derived `{placeholder}` tokens such
     as `{count}`/`{total}`, then `t("<tag-or-key>", { name: expr })`);
     remaining intentional custom classes or style/non-UI literals can be
     suppressed with `scan_allowlist`, `ai18n-ignore`, or
     `scan_ignore_kinds: [js_language_ternary]`.
     `js_language_map` reports hardcoded user-facing values in object
     literals keyed by locale codes (>=2 locale-code keys, optional `default`/`fallback` keys, e.g.
     `({ zh: '中文文案', en: 'English copy' })[lang]` or quoted
     `{ 'zh-CN': '...', 'en-US': '...' }`), `Object.fromEntries` locale maps
     from pair arrays or `new Map(...)` (optional `Object?.fromEntries`,
     trailing commas, TS `as const`, >=2 locale-code keys, optional
     `default`/`fallback` keys, same value filters including nested
     object-literal values, template interpolation guidance; locale-code
     values and non-locale key arrays stay silent), `new Map(...)` maps only
     with a language lookup (chained `.get(lang)`/`.get(locale)` (including optional chaining and wrapped/normalized subjects) or a variable
     later accessed with `.get(language)`; no lookup or non-language
     `.get(role)` stays silent), computed-key maps keyed by a bare
     language subject (e.g. `const u = { [lang]: 'Computed key copy' }`,
     `{ [(lang || 'en').toLowerCase()]: 'Copy' }`), and in object literals inside
     language-condition ternary branches (e.g.
     `lang === 'zh' ? ({ name: '中文文案', email: '邮箱' }[field] || '') : t('k')`),
     including nested locale objects and interpolated template values with
     JavaScript placeholder guidance. Technical keys (HTTP/style/config keys)
     are skipped at field-map layers, nested locale objects are scanned, and
     map values suppress only known HTTP methods, ISO currency codes, timezone
     regions, direction tokens (`ltr`/`rtl`), locale codes, CSS/class tokens,
     and code-like/technical strings; plain uppercase UI copy like `OK`/`CANCEL`
     and slash copy `Yes/No`/`N/A` still warn, and non-language-branch objects
     are skipped. Add each value to
     the catalog and select it via `t(...)` instead of a locale-keyed or
     language-branch map; suppress with `scan_allowlist`, `ai18n-ignore`, or
     `scan_ignore_kinds: [js_language_map]`.
     `js_language_branch` reports hardcoded copy in language-conditioned
     imperative/logical branches without a ternary: logical fallbacks
     (`(lang === 'zh' && 'Logical and copy') || 'English fallback'`,
     `lang === 'zh' && '...'`), `switch (lang) { case 'zh': return '中文 switch
     文案'; case 'en': return 'English switch copy' }`, `if (lang === 'zh')
     { return '中文 if 文案' } else { return 'English if copy' }`,
     assignment/declaration branches inside `if`/`switch` blocks including
     unbraced single-statement assignments such as
     `if (lang === 'zh') { label = '中文 assignment' } else { label = 'English
     assignment' }` or `if (lang === 'zh') declared = '中文 declared
     assignment'; else declared = 'English declared assignment'`, or single-line
     `if (lang === 'zh') return '中文 if 单行'; return 'English fallback line'`.
     Branch conditions also recognize derived/alias language variables through simple `const`/`let`/`var` bindings (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), locale Map/Set `.has(lang)` checks
     (`map.has(lang)`, `set.has(lang.toLowerCase())`, inline
     `new Map([...]).has(String(lang))` / `new Set([...]).has(...)`, optional
     `map?.has(lang)` / `map.has?.(lang)`, wrapped/normalized subjects such as
     `String(lang)` or `(lang || 'en').toLowerCase()`; receiver-aware: only
     inline or variable-bound Map/Set receivers with locale-code literal
     entries are recognized, so non-locale `new Map([['a', 'A']])` /
     `new Set(['read', 'write'])` receivers and non-language `.has(role)`
     stay silent), and locale-existence checks (`(lang in labels)` /
     `lang in labels` with a locale-keyed object literal/binding like
     `{ zh: true, en: true }`, `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`,
     `Object.prototype.hasOwnProperty.call(labels, lang)`, `Object.keys(labels).includes(lang)` /
     `Object.keys(labels).some((k) => k === lang)` and other array methods over `Object.keys(labels)`,
     and truthy locale-map index checks like `labels[lang]`; non-locale objects
     like `{ a: true }` and non-locale `other[lang]` stay silent).
     Single-letter function parameters used as language subjects are inferred
     for branch conditions/switch discriminants (`function byParam(l) { if (l
     === 'zh') return '中文 param copy'; return 'English param fallback' }`);
     language-named parameters (`locale`, `lang`) work as before and arbitrary
     non-language parameters (`action`, `role`) stay skipped; in `.js` files
     plain assignments are not misclassified as `jsx_attribute` (JSX attributes
     remain in JSX/Vue/JSX-context `.js`).
     Add values to the catalog and call `t(...)` in every branch; template
     interpolation uses `t("<tag-or-key>", { name: expr })` with an `ain add`
     sample; suppress with `ai18n-ignore`, `scan_allowlist`, or
     `scan_ignore_kinds: [js_language_branch]`.
     `go_html_template` (Go raw/interpreted strings containing HTML markup with
     user-facing copy, e.g. Wails 503 error pages) suggests extracting visible
     text into catalog messages and rendering HTML with a template using
     translated strings — do not `ain add` the whole HTML blob.
     `swift_multiline_string` appears only when `scan_swift_multiline: true` is
     enabled; Swift multiline (`"""..."""`) and raw (`#"..."#`) strings are
     skipped by default.
     Swift heuristic boundaries: same-file String-returning helpers with >=1
     String parameter are treated as localized helpers and their top-level
     string-literal arguments report `swift_ui_string` (dictionary keys and
     nested call arguments such as `["brand": x]` inside `I18n.t(...)` are not
     flagged; skipped helper names `log`, `debug`, `print`, `trace`, `NSLog`,
     `dump`, `debugPrint`, `assert`, `precondition`, `fatalError`, `write`,
     `append`, `query`, `exec`). All same-file String/String?-returning helper
     return literals with user-facing text are reported (error-named helpers
     `describe*`/`*errorMessage*`/`*failureMessage*`/`*cleanMessage*` as
     `swift_localized_error_text`, others `swift_ui_string`; generic helper
     return scanning skips technical helper names with suffixes
     `code`/`key`/`id`/`identifier`/`token`/`status`/`state`/`path`/`url`/`uri`/`ext`/`extension`/`mime`/`format`/`date`/`time`/`timestamp`/`slug`/`hash`/`signature`/`header`/`query`/`scheme`/`host`/`port`/`version`,
     names containing `language`/`locale`/`authorization`, and short lowercase
     technical tokens such as `en`, `zh`, `authorized`; code-like and date/time
     format tokens excluded). NSError `userInfo` keys
     (`NSLocalizedDescriptionKey`, `NSLocalizedFailureReasonErrorKey`,
     `NSLocalizedRecoverySuggestionErrorKey`, `NSLocalizedFailureReason`,
     `NSLocalizedRecoveryOptions`) report `swift_localized_error_text`, and
     `LocalizedError` interpolation keeps `swift_localized_error_text` without
     an `ain add` suggestion.
     If no (log line, SQL, technical error, constant), suppress narrowly:
     - same/previous line `// ai18n-ignore` (or `# ai18n-ignore`)
     - file header `ai18n-ignore-file`
     - project config `ignore` patterns or a directory `.ai18nignore` /
       `ai18nIgnore` file (gitignore-like: `*`, `**`, `?`, `[...]`, leading
       `/`, trailing `/`, trailing `/**`, `!` negation; last match wins; later
       directory files override earlier ones)
     - scanner-only `scan_ignore` in `.ai18n.json` / `.ai18n.yaml` (path/glob,
       trailing `/**`), exact warning `scan_allowlist`, or warning-kind
       suppression `scan_ignore_kinds` (for example `[go_error_text,
       go_http_error]` for advisory Go backend error strings, or
       `[js_language_ternary]`/`[js_language_map]`/`[js_language_branch]`
       for intentional language-branch literals, locale/computed-key map
       values, or switch/if/logical branch copy; these
       two options cannot suppress errors, while line/file markers and path
       rules still exclude lines/files)

     `ScanReport` reports `ignored` as the total plus split counters
     `ignored_paths` (`scan_ignore`, `ai18n-ignore-file`, file-level ignore
     rules), `ignored_allowlist`, `ignored_kinds`, and `ignored_lines`
     (`ai18n-ignore` markers); human output prints all counters.

     Limitation (same as git): `!` cannot re-include a file beneath an ignored
     parent directory because ignored directories are skipped.
3. Re-run the loop:
   ```bash
   ain update && ain check && ain scan --strict
   ```
4. The scanner is rule-based and best-effort (parser-backed AST rules for
   JS/TS/JSX/TSX/Vue; heuristic rules for Go/Python/Swift); `ain check` remains the final
   fail-closed gate for catalog integrity, locations, generated files, format
   verbs, and `{placeholders}`. `ain update` incrementally refreshes the
   SQLite index (matching size and nanosecond mtime reuse stored rows without
   reading content; SHA-256 handles changed files; deleted files are removed,
   honoring `ignore` rules); `ain watch` polls source metadata and refreshes
   it whenever metadata changes; `ain locations` queries it for the latest
   `file:line` and 0-based `start_byte`/`end_byte` offsets of every generated
   message variable or recognized semantic-key string literal.
