# FAQ: runtime behavior and integration

`ai18n` is the **catalog, generator, and validation layer**. It keeps the
primary text, translations, stable tags, readable variables, generated
frontend/backend interfaces, and references in one manifest. This page answers
the runtime questions teams ask when wiring **Go / JS / Python** backends to
**React / Vue** frontends.

## 1. Is language switching convenient?

**Yes — switching a locale is just choosing the active locale key.** Generated
React/Vue helpers look up the active locale first, then the fallback locale,
then the tag (or `{key}`). No restart or code regeneration is needed; add new
locale files with `ain new-locale xx-YY` or `ain add --translation`.

**React** — pass the active locale from state/router and change it freely:

```tsx
import { I18nProvider, useI18n, EN_r7nj_save } from "./i18n/messages";
import en from "./locales/en-US.json";
import zh from "./locales/zh-CN.json";
import ja from "./locales/ja-JP.json";
const catalogs = { "en-US": en, "zh-CN": zh, "ja-JP": ja };

function SaveButton() {
  const { t } = useI18n();
  return <button>{t(EN_r7nj_save)}</button>;
}

export function App({ locale }: { locale: string }) {
  return (
    <I18nProvider locale={locale} catalogs={catalogs} fallbackLocale="en-US">
      <SaveButton />
    </I18nProvider>
  );
}
```

**Vue** — call `provideI18n(createI18n(locale, catalogs, "en-US"))` in a parent
component; when the locale changes, recreate the provider (keying the provider
by locale is simplest) so descendant `useI18n()` consumers see the new context
(or `app.use(createI18nPlugin(i18n))` for an app-level plugin, or
`setGlobalI18n(i18n)`/`clearGlobalI18n()` as a fallback for direct mounts in
tests; `useI18n`/`useReactiveI18n`/`I18nT` check injected context, then global
fallback):

```vue
<!-- App.vue (parent) -->
<script setup lang="ts">
import { createI18n, provideI18n } from "./i18n/messages";
import SaveButton from "./SaveButton.vue";
const props = defineProps<{ locale: string }>();
provideI18n(createI18n(props.locale, catalogs, "en-US"));
</script>
<template><SaveButton /></template>
```

**Go / Python / JS backends** — select the locale per request
(`Accept-Language`, account setting, `X-UI-Locale`) and pass it to your runtime
helper (`Translate(locale, key)`); `Normalize`/locale normalization picks the
matching catalog file and falls back to the primary locale. You can also serve
the locale JSON files to frontends from one endpoint; see question 7.

## 2. Is interpolation consistent?

**Yes — `ain check` validates both kinds of placeholders in every locale:**

- Go `fmt` verbs (`%s`, `%d`, `%0.2f`, `%v`, ...) must have the **same count and
  order** as the primary source.
- Brace placeholders (`{name}`, `{count}`, `{user_name}`) must have the **same
  count and order** as the primary source.

Mismatches fail `check` / `add` / `set` / `import` with `fmt verb count/order
mismatch` or `placeholder count/order mismatch`, so a translation cannot drop
or rename `{name}` by accident. The strict placeholder-order error includes a
hint to set `placeholder_order: any` when target-language word order
legitimately reorders `{placeholders}` (the same names and counts are still
required). Ordinary percentages such as `100% complete` are treated as literal
copy, while real Go `%s`/`%d` verbs are still validated.

```text
Primary:      Welcome, {name}! You have {count} new messages.
Good zh-CN:   欢迎，{name}！你有 {count} 条新消息。
Bad  zh-CN:   欢迎！你有 {count} 条新消息。       -> placeholder count mismatch
Bad  zh-CN:   欢迎，{name}！你有 {num} 条新消息。  -> placeholder order mismatch
```

Generated React/Vue `t(tag, params)` replaces `{name}` from `params`; Python
uses `str.format(**params)`; JS uses your runtime or template interpolation;
Go typically passes formatted values into `fmt.Sprintf(translated, args...)`.
Keep the same placeholder spelling in every locale.

## 3. How are plural rules handled?

`ai18n` does **not** embed an ICU plural engine; it validates and centralizes
the message strings, and plural selection belongs to the runtime (`Intl.PluralRules`
in JS/Node, `golang.org/x/text/feature/plural`, `babel`/`gettext` in Python, or a
framework such as `vue-i18n`/`react-intl`/`i18next`). Two supported patterns:

**A. One catalog message per plural form (simple, fully validated):**

```bash
ain add "One item" --key items.one --translation ja-JP="1 件"
ain add "{count} items" --key items.other --translation ja-JP="{count} 件"
```

```ts
const tag = count === 1 ? EN_PFnj_one_item : EN_4en4_count_items;
return t(tag, { count });
```

**B. Runtime plural engine + catalog message selected by the rule:**

```ts
const rule = new Intl.PluralRules(locale).select(count); // "one" | "other" | ...
const tag = pluralTags[rule] ?? pluralTags.other;
return t(tag, { count });
```

Every variant is still a normal ai18n message (primary source + translations),
so CSV/TSV review, placeholder validation, and `check` cover all plural forms.
Go backends can use `golang.org/x/text` plural rules or return a count-bearing
message and let the frontend choose the localized variant.

## 4. How are dates, currencies, and numbers formatted?

Localize **values** with platform formatters, and keep the **sentence template**
in ai18n with placeholders:

```ts
// React/Vue/Node: Intl handles locale-specific formatting.
const amount = new Intl.NumberFormat(locale, { style: "currency", currency: "USD" }).format(1234.5);
const date = new Intl.DateTimeFormat(locale, { dateStyle: "medium" }).format(new Date());
return t(EN_H57P_paid_amount_on_date, { amount, date }); // "Paid {amount} on {date}"
```

- **JS/TS (Node or browser):** `Intl.NumberFormat`, `Intl.DateTimeFormat`,
  `Intl.RelativeTimeFormat` — zero dependencies.
- **Python backend:** `babel` (`format_currency`, `format_datetime`) or `locale`
  module; format the value, then substitute placeholders from the localized
  template.
- **Go backend:** format with `golang.org/x/text/message`/`currency` or your
  domain formatter, then `fmt.Sprintf(translatedTemplate, formattedValues...)`.
- Store **only the template** in ai18n (`Paid {amount} on {date}`), not a
  pre-formatted number/date. Currency codes, decimal separators, time zones, and
  date order stay correct for every locale and the catalog stays reviewable.

## 5. Are server-side rendering (SSR) and client hydration compatible?

**Yes, when the locale and catalogs are explicit and identical on both sides.**
The generated React and Vue helpers are deterministic pure lookups over the
catalog objects you pass in; they do not read `navigator` or the clock.

Recommended pattern:

1. Resolve the request locale on the **server** from URL/cookie/account
   setting (same `Normalize` logic as the backend), not from `navigator.language`
   during render.
2. Load the same locale JSON (or fetch the shared endpoint) on server and client,
   and pass the current locale/catalogs into `I18nProvider` (React) or
   `createI18n`/`provideI18n` (Vue).
3. Keep the initial locale in an explicit prop/store value serialized from the
   server, so hydration uses the same locale. Switch locale after hydration if
   the user changes language.
4. Vue: create the i18n context in a parent setup and consume it with
   `useI18n()` in descendants; React: `I18nProvider` memoizes context from
   `locale`/`catalogs`. Both produce identical markup on server and client when
   inputs match.
5. Avoid rendering different messages based on `Date.now()`/random values in
   the initial pass; `ain check` keeps every tag present in every locale, so
   lookups do not silently differ between environments.

## 6. What happens when a translation is missing?

There are two layers:

- **Build/CI (`ain check`, `ain missing`)** — `ain check` is **fail-closed**:
  every locale file must contain every manifest tag with a non-empty,
  validation-passing translation, so missing translations fail the build/CI
  instead of shipping. `ain missing` lists them (`locale<TAB>tag<TAB>source`),
  `ain status` shows counts per locale, and `ain export`/`import` or
  `ain set` fills them.
- **Runtime fallback** — the generated React/Vue `t()` looks up
  `activeLocale[tag]` → `fallbackLocale[tag]` (defaults to the manifest primary
  locale) → the key/tag itself, so a partially deployed catalog never throws.
  The Go/Python/JS runtime helpers in the docs follow the same order and fall
  back to the canonical primary-locale source string.

This combination means CI catches missing copy early while production degrades
gracefully to the primary language if a locale file is incomplete.

## 7. How do Go backend error messages stay in sync with the React frontend?

Both sides read the **same manifest and generated constants**, so there is one
source of truth:

- **Backend (Go):** use the generated `MessageKey` variable and translate at
  the response boundary:

  ```go
  var (
      ErrThankYou = i18n.M(i18n.EN_JehP_thank_you)
  )

  func thanksHandler(locale string) Result {
      return Result{
          Code:    "thank_you",
          Tag:     "JehP",
          Message: i18n.Translate(locale, ErrThankYou),
      }
  }
  ```

  `i18n.Translate` looks up the tag in the shared `locales/*.json` files
  (embedded with `//go:embed` or served from disk) using the primary locale as
  fallback, accepting `Accept-Language`/account locale through `Normalize`.

- **Frontend (React / Vue / Angular):** import the generated constant for the same tag
  (for example `EN_JehP_thank_you = "JehP"`) and call
  `t(EN_JehP_thank_you)` when you need client-side copy. For
  server-provided errors, you can either display the backend's localized
  `message` directly, or have the backend return the stable `tag`/`code` and let
  the frontend translate it with the same tag (`t(error.tag as MessageTag)`).

- **Shared locale delivery:** serve the same `locales/*.json` to the frontend
  from Go (for example `GET /api/i18n/{locale}`) or import them at build time;
  the frontend runtime uses the same tag -> text maps that the backend embeds,
  so wording cannot drift. `ain check` validates both `en-US` and every
  additional locale, plus placeholder/format-verb agreement, before either side
  ships. The SQLite location index (`ain locations`) shows the exact
  `file:line` and 0-based `start_byte`/`end_byte` range of each generated
  variable selector or recognized semantic-key literal; `ain watch` polls Go
  source file metadata (path, size, nanosecond mtime) and refreshes the index
  incrementally when it changes. Configured generated output paths
  (`go_output` and every `generate[].output`) are excluded from Go source
  discovery, frontend scanning, the index/`watch`, and `scan` automatically; for
  other generated, protocol, or vendor files add project `ignore` patterns or
  `.ai18nignore`/`ai18nIgnore` files (for example an optional
  `frontend/src/i18n/**`; see
  [`configuration.md`](configuration.md#ignore-rules)).

## Migrating an existing catalog

See [`frameworks.md#migrating-an-existing-catalog`](frameworks.md#migrating-an-existing-catalog) for `convert`, `migrate` (collision/conflict reports, `--scope`, `--namespace-from`, `--mapping-out`), `add --batch-file`, `placeholder_order`, `frontend_source_dirs`, `unused_threshold`, and `doctor` workflows.

### How are catalog seeds generated and persisted?

The built-in default remains the stable deterministic seed `ai18n`. Seeds are
plain strings used with handyid Basic mode (4–12-character tags; no
checksum/readability profiles, cryptographic mode, or signatures). `ain init
--seed <string>` uses a user-provided plain seed; handyid structured seed
values (serialized `...HIDSEED1...` form) and seeds containing control characters are rejected. `ain init --random-seed` generates a random plain seed string (32
lowercase hex characters) and writes it to both the config `seed` field and
`manifest.json`, so it is not lost. `ain check` fails if config `seed` and
manifest seed disagree.

### How do I control `.i18n` translator metadata comments?

Set `metadata_comments` in config: `off` (none), `compact` (default: one
single-line `# ai18n key="..." strings_key="..." usage="..." context="..." namespace="..." scope="..."`
comment per entry with any metadata fields, including backend and unique-source
entries), `duplicates` (legacy alias for `compact`; it no longer limits
comments to duplicate-source entries), or `all` (multi-line fields for every
entry with metadata). Single-line comments include strings_key/usage/context/namespace/scope/
description when populated and do not HTML-escape. Generated comments are
refreshed from the manifest and filtered when user comments are preserved.

### Why is generated output order not alphabetical, and why do hover comments show every language?

Generated catalog outputs intentionally use a deterministic pseudo-random
order (`SHA-256` of the stable tag/key) instead of lexicographic or
source-text sorting, so large catalogs do not cluster similar keys and cause
visual fatigue. Every locale/language output sharing the same catalog keys
keeps the same relative order, and regeneration is byte-for-byte deterministic
(adding new keys does not reorder existing keys relative to each other).
`manifest.json` slot order and `messages_gen.go` variable order remain manifest
order. `locale_hashes` remain canonical sorted bytes.

Generated message comments for `go_output` and every target that emits
message comments (`go`, `python`, `javascript`, `typescript`, `react`, `vue`,
`angular`, `rust`, `php`, `java`, `csharp`, `ruby`, `kotlin`, `swift`) append
`Translations: en-US="..."; zh-CN="...".` (primary locale first, then
`locale_order`, then remaining locales sorted; values quoted single-line), so
hovering `i18n.EN_<UNID>_<slug>` in an IDE shows the primary source and all
translations. Because comments embed locale values, `ain set`, `ain import`,
and `ain new-locale` refresh `go_output` and configured targets; `ain check`
otherwise reports them stale.

Auto-derived keys: messages with no semantic key get deterministic conforming
keys automatically on `ain add`/batch, `ain update`, and `ain convert`:
`default.<romanized source slug>` (for example `default.delivery_confirmation_time`),
or the slug plus a suffix from `SHA-256(source + "\x00" + context)` when a
different message identity already uses it: 8 lowercase hex chars (for
`key_max_length` 8/9 shortened to 6/7 hex with a one-rune base so the key
fits), rehashed with `#n` until the suffix mixes digits and lowercase `a`–`f`
letters and the key is unused. Reserved `default.*` messages persist an
optional manifest `identifier_slug` (1–64 lowercase Unicode letters/digits/underscore runes,
≤8 non-empty underscore-separated words, no leading/trailing/double
underscores, reserved `default.*` keys only) capturing the generated identifier
slug; manifests containing `identifier_slug` use `schema_version: 3` so older
binaries reject them instead of silently dropping the field (the `ain doctor`
schema-3 compatibility warning fires when `generated_version` is pinned at or
before `1.2.0`, including `1.2.0-<dev>` pins because base-semver comparison
strips `-`/`+`; pin a post-1.2.0 release version or omit the pin during
schema-3 development); generated identifiers use it directly
for targets accepting original Unicode (all built-in identifier-generating targets), so variable
names stay stable across `ain edit-source`, `key_max_length` changes, collision
hash transitions, and original Unicode source slugs (for example
`CN_<tag>_保存更改`). `ain add`/`update`/`convert`/`merge` backfill
`identifier_slug`; `ain edit-source` and `ain set-source-locale` capture it
before source changes; key renames clear/recompute it. Legacy manifests without
`identifier_slug` use the documented structural fallback on non-source-matching
`default.*` remainders (mixed digit/letter collision hash suffix stripped—8-hex
at any limit, 6-hex only at configured limit 8, 7-hex only at 9—leading
`item_` sanitization prefix stripped—`item_dat` at limit 8 becomes `dat`—and
non-sanitized source-matching truncated keys or date/pure-letter endings kept); those structural edge cases disappear once
`ain update` or `ain edit-source` backfills `identifier_slug`. Prefer explicit
semantic keys outside `default.` and migrate explicit legacy `default.*` keys.
Legacy bare source-slug keys remain readable. The CLI enforces the strict key
grammar by default for explicit `--key` values and tag-targeted renames (use
`--allow-legacy-key` or config `strict_keys: false` for compatibility),
`ain check --json`/`ain doctor --json` always expose
`nonconforming_key_count`/`nonconforming_keys` (`0`/`[]` when clean; read-only
diagnostics validate grammar only, while the reserved `default.` namespace is
enforced at write time for new/renamed explicit keys), and `ain doctor` warns
with migration guidance.

### How do I ship only some namespaces or keep frontend copy out of the Go binary?

Use per-target filters: `message_namespace` (comma-separated names/globs),
`message_scope` (`frontend`, `backend`, or `shared`; keeps that scope or `shared`, unset excluded),
and `message_keys` (semantic-key/tag exact values or globs for entry subsets;
accepts a comma-separated string or a non-empty YAML/JSON string list; an
explicit empty list `[]` fails with `message_keys must not be an empty list`). For long exact
allowlists, put the keys in a root-relative `message_keys_file` (one or more
comma-separated patterns per line, `#` comments and blank lines ignored;
mutually exclusive with `message_keys`); editing it marks generated outputs
stale until regenerated.
A filtered target that selects zero messages fails with `target <lang>
(<output>) filter selected 0 messages` plus migration guidance. To move
messages to a new namespace/scope, migrate in two steps
(`ain add --batch-file moves.json --no-generate`, update the target's
`message_namespace`/`message_scope`/`message_keys`, then `ain update`);
`allow_empty: true` is only a temporary escape hatch because the empty-target
guard rejects a one-step batch atomically. `go_output` has the same guard
(`go_output_scope`/`go_output_namespace`); if it is affected, disable it with
`go_output: none` before the metadata batch or update its filter first, since
`--no-generate` still refreshes Go output.
A `vue` target already emits `messageKeys`/`resolveMessageKey`; for legacy
semantic-key apps prefer `vue_runtime` + `key_map` + per-namespace
`locale_json_keyed`/`locale_json` without a `vue` constants target to avoid
duplicating that map. Use `locale_json_keyed` or `locale_json` for
per-namespace locale slices;
`namespace_manifest` includes per-namespace locale maps and SHA-256 hashes for
server authorization/caching/integrity checks; `go_runtime` with `message_scope: backend`
embeds only backend/shared messages and locale data; `go_output_scope` /
`go_output_namespace` apply the same filtering to the default Go `MessageKey`
file. Per-namespace Vue modules can share one runtime via `vue_runtime` +
`runtime_import`, and `namespace_manifest` carries portable
`ai18n-cjson-v1` locale hashes. See
[`configuration.md`](configuration.md#generate-entries) and
[`codegen.md`](codegen.md#runtime-targets-namespaces-and-provenance).

### Why does `check` show unused messages that are actually used dynamically?

Static scanning sees `t("key")` / `messageKeys["key"]`, generated identifiers,
and exact known frontend-visible semantic keys (`frontend`, `shared`, or
unset scope; backend-only keys are excluded) appearing as ordinary string
literals (view/prop metadata, ternary branches, template interpolation
expressions, and Vue template expression ranges `{{ ... }}`/bound attributes). It also recognizes bounded
dynamic key prefixes via template literals and simple string concatenation
(`` t(`sync.lifecycle.${state}`) ``, `t("views.report." + period)`, including
parenthesized operands/groups `t(("views.report.") + period)` and
single-character static prefixes `` t(`x.${v}`) ``), including
helpers returning those shapes, plus Vue template expressions; escaped static
template segments (`\xHH`, `\uHHHH`, `\u{...}`, line continuations) decode
before matching. Inline literal-union parameter/variable annotations,
unannotated `const` literal/ternary initializers (`const period = "week"`,
`const period = flag ? "week" : "month"`, including multiple declarators,
static no-substitution template literals, and escaped string literals), and
literal-only ternaries narrow the match to those literal keys, while
`let`/`var` initializers, non-literal typed initializers
(`const period: string = "week"`), `defineProps`/`ref` generic calls, type
aliases, cross-file/optional or complex/destructured annotations, ambiguous
arrow/type positions, and mixed ternaries fall back to the full static-segment
wildcard (which protects every matching key, including dead keys under that
prefix); shadowing declarations (including decorated/destructured parameters,
catch/`using`/loop bindings) block outer narrowing, Vue normal `<script>`
top-level bindings do not narrow template uses, generic type-parameter defaults
are type-only, and `undefined`/`null` union members are ignored. Template-local
bindings (`v-for` aliases, slot props, arrow/local declarations inside a
template expression) shadow `<script setup>` declarations: annotated/literal
template-expression locals narrow locally, while `v-for`/slot names fall back to
the wildcard only inside their element subtree (sibling nodes after the element
keep setup/script narrowing) and destructuring defaults are evaluated in the
outer scope without shadowing sibling setup variables. Project-specific vocabulary can be extended in config with
`scan_mixed_units_add`/`scan_mixed_units_remove`,
`scan_copy_attributes_add`/`scan_copy_attributes_remove`, and
`frontend_key_callers_add` (see [`coding-i18n.md`](coding-i18n.md#8-project-vocabulary-extensions-when-built-ins-do-not-fit));
these vocabulary extensions do not allow unbounded dynamic helpers or parallel
catalogs. Runtime-prefix
helpers such as `knownKey(prefix, value)` are opaque and protect no keys even
when call sites pass literal prefixes—refactor them to inline bounded templates
or an explicit key map. Vue template
prose, HTML comments, static text/attributes inside `<pre>`/`<code>` samples,
and `v-pre` subtrees are not executable key usage; executable `{{ ... }}`/
bound expressions inside `<pre>`/`<code>` still count as usage (copy findings
there remain suppressed as code samples), and scripts/template expression
ranges supply calls and dynamic patterns. Static template attributes contribute
only exact known semantic-key literals as metadata usage (for example generated
`I18nT keypath="..."` or `data-key="..."`). Frontend `*.test.*`/`*.spec.*` files are skipped, so keys
referenced only from tests are unused—reference them in production or list
them in a target's `message_keys`/`message_keys_file`. Matching catalog keys
are protected from unused/prune. Opaque dynamic keys (built from arbitrary
variables or without a visible template/concatenation shape) cannot be known
statically; use generated constants, exact key metadata literals, or a target
`message_keys` / `message_keys_file` list, and verify
`remove --prune-unused --dry-run` first. Resource-only messages with no static code
references (for example InfoPlist strings, markdown/template keys, or manual
`.strings` entries) should be selected by an `apple_strings` target or marked
with `usage: resource` (`ain add --usage resource` / `ain edit-source --usage
resource`); they count as used and are excluded from `unused`/`unused_tags`/
`unused_keys`, doctor unused warnings, and `ain remove --prune-unused`. Keep
resource-only entries in a dedicated namespace (for example
`macapp_resources`) or filter runtime targets to exclude them: `ain doctor`
warns non-fatally when a runtime codegen target includes `usage: resource`
messages (`generate target <lang> (<output>) includes N usage=resource
message(s) (<tags>); resource-only messages usually belong in resource targets
such as apple_strings — use a dedicated namespace or
message_namespace/message_scope/message_keys filters to keep them out of
runtime output`), while resource/data targets (`apple_strings`, `markdown`,
`template`, `locale_json`, `locale_json_keyed`, `namespace_manifest`,
`key_map`) do not trigger that warning. `check` reports `frontend_usages`,
`frontend_dynamic_usages`, `frontend_used`, and `used`; `unused_threshold` /
`--max-unused` can gate dead entries.

### How do I translate `.i18n` files when many keys share the same source text?

By default (`metadata_comments: compact`) every entry with metadata (including
backend and unique-source messages) carries a generated single-line
`# ai18n key="..." strings_key="..." usage="..." context="..." namespace="..." scope="..." description="..."`
comment; `duplicates` is a legacy alias for `compact`, `all` writes multi-line
fields, and `off` disables them. This keeps duplicate-source and backend
messages distinguishable without opening `manifest.json`. `search` finds by
key/tag/source/translation, and `set --key`/`--tag` edits one exact message.

### Why does `ain scan` warn on Go error strings, and how do I suppress that noise?

Inner text of HTML/JSX `<code>` and `<pre>` elements and Vue `v-pre`
subtrees (including `v-pre` on HTML void elements such as `<img v-pre>`, which
skips only that tag) are skipped by default
(for example `<code>POST</code>` or date/time placeholders), so code samples
are not reported as hardcoded copy. Vue copy-like bound attributes
(`:text`, `:title`, `:aria-label`, ...) and `{{ ... }}` interpolations report
literal-only rendered copy (including literal-only ternaries) as
`jsx_attribute`/`jsx_text` (including interpolation-only template wrappers
such as `` `${cond ? 'Yes' : 'No'}` `` descending into nested literal-only
ternary branches), while `:id`/`:class`/`:key`, `t(...)` calls, generated
constants, and concatenated lowercase hyphen/underscore identifier fragments
(`'row-'`, `'-suffix'`) stay silent; technical mixed-text fragments include common
health/fitness units (`min`, `hr`, `bpm`, `kcal`, `mi`, `ft`, `ml`, `spm`,
`mg`, `yd`, `lb`, `oz`, `mmHg`, `rpm`, `spO2`, `mmol`, `reps`, `sets`, ...) and
compound ratio units (`min/km`, `mL/kg/min`, `mmol/L`); unambiguous mixed-case
spellings starting lowercase (`mL`, `dL`, `mmHg`) are filtered while ambiguous
uppercase/title-case short variants (`HR`, `Mi`, `ML`) stay copy, and projects can add/remove unit tokens with
`scan_mixed_units_add`/`scan_mixed_units_remove` (as well as extend copy-like
attributes with `scan_copy_attributes_add`/`remove`). Go files with the standard
`// Code generated ... DO NOT EDIT.` header before the package clause (such as
protobuf/Connect/sqlc outputs) are skipped automatically. Status enum labels, brand names, and
similar app-specific literals can be listed in `scan_allowlist` (exact text),
while advisory Go/Python backend error-text kinds can be suppressed with
`scan_ignore_kinds`. Frontend language-branch ternaries such as
`lang === 'en' ? 'Sports & Health Workbench' : t('nav.workbench')`,
`effectiveLanguage.value === 'en' ? 'Copy' : t('key')`, or Vue
`:title="lang === 'en' ? 'Copy' : t('title')"` are reported as
`js_language_ternary` warnings; replace hardcoded branches with `t(...)` in
both branches (derived/alias language variables bound with simple `const`/`let`/`var` declarations (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) are recognized in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent); conditions match case-insensitive locale literals such as
`'en'`/`'EN'`/`'EN-US'`/`'ZH-CN'`/`'zh-Hans'`, `.toLowerCase()`/`.toUpperCase()`
and no-argument getter calls on language chains, other normalization chains
such as `.toLocaleLowerCase()`/`.trim()`/`.slice(...)`/`.split(...)`/
`.replace(...)`/`.padStart(...)`/`.normalize()`/`.concat(...)`,
`String(...)`/`Number(...)`/`Boolean(...)` wrappers and parenthesized fallback
subjects like `(lang || 'en').toLowerCase() === 'zh'` or
`(lang || 'en').toLocaleLowerCase() === 'zh'`, bracket indexing and
optional chaining/calls (`?.(` anywhere a method call is recognized, e.g.
`navigator.languages?.[0]?.startsWith?.('zh')`,
`Intl.DateTimeFormat().resolvedOptions().locale?.startsWith?.('zh')`,
`lang?.toLowerCase?.() === 'zh'`),
`.startsWith()`/`.endsWith()`/`.includes()` language chains, Map/Set `.has()`
locale checks (`map.has(lang)`, `set.has(lang.toLowerCase())`, inline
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
non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent), regex literal
checks containing a locale code token with optional flags on language-ish
subjects (`/^zh/i.test(navigator.language)`,
`navigator.language.match(/^zh/i)`,
`/^(zh|en)/i.test(String(navigator.language || ''))`,
`(navigator.language || '').match(/^zh/i)`, plus result comparisons/combinations (`!== null`, `=== true`, `&& ...`), `.exec()`, `.search(...)`, and wrapped `(/^zh/i).test(...)`), and array checks
`['en', 'zh'].includes(lang)`/variable-held locale arrays such as `const arr = ['zh', 'en']` with `.includes`/`.indexOf`/`.lastIndexOf`/`.some`/`.find`/`.every`/`.findIndex` (e.g. `arr.includes(lang)`, `arr.indexOf(lang) !== -1`, `arr.find((x) => x === lang)`, `arr.findIndex((x) => x === lang) >= 0`; non-locale arrays stay silent)/`.indexOf()` integer comparisons
(`['zh', 'en'].indexOf(lang) >= 0`, `!== -1`, `> -1`, `=== -1`, reversed `0 <= ['zh', 'en'].indexOf(lang)` / `-1 !== ...`, parenthesized `(['zh', 'en'].indexOf(lang)) >= 0`, string `lang.indexOf('zh') >= 0`, and callback `lang.toLowerCase().indexOf(x) >= 0`)/
`.some()`/`.find()`/`.every()`/`.findIndex()` callbacks such as
`['zh', 'en'].some((x) => lang.startsWith(x))`,
`['zh', 'en'].every((x) => x !== lang)`, reversed
`['zh', 'en'].some(x => x === lang)`, `.findIndex((x) => x === lang) >= 0`/`!== -1`/`=== -1`,
multi-parameter/`function`/rest/destructured/TypeScript typed callbacks,
parenthesized arrays (including TS `as const`/`satisfies` assertions) and TypeScript typed callback parameters/return types, normalized/wrapped or extra arguments like
`lang.startsWith(x.toLowerCase())`, and callback/fromIndex `indexOf` variants
like `(x) => lang.startsWith(x)`, `indexOf(lang, 0)`, `lastIndexOf(lang, 1)`, `includes(lang, 0)` (`foo(lang) === 'en'` is not a
condition and interpolated locale-condition literals still do not match));
interpolated template branches are reported with JavaScript guidance: derived
placeholders (`${count}` -> `{count}`; simple identifiers reserve names so
`${value}` stays `{value}`; complex expressions use `value`/`value2` skipping
reserved names; duplicates share one placeholder; `${...}` with `}` inside
strings/objects/nested templates is scanned; escapes are decoded in finding text and suggestions,
`\${literal}` -> `${literal}`, with escaped-only `\${...}` text treated as
literal copy), `ain add` for the catalog source sample, and
`t("<tag-or-key>", { name: expr })` (interpolation-only templates like
`` `${name}` `` are skipped), and `${...}` interpolations inside
templates are recursively scanned; literals inside `t('key')` calls, comments,
locale-code tokens, hyphenated class/copy tokens like `Log-in`/`Wi-Fi`/
`Pre-order`/`Co-op`/`bg-red` as locale-code checks (`Log-in`-style copy in a branch
is still scanned, not skipped), dotted key tokens, CSS
declarations, CSS-like class tokens (`btn__icon`, `btn--primary`,
`foo_bar-baz`; arbitrary custom class tokens like `page-title`, `dir-rtl`, and
`step-by-step` are reported; suppress intentional classes with
`ai18n-ignore`/`scan_allowlist`/`scan_ignore_kinds`), and non-language
ternaries are
skipped), or suppress intentional or remaining style literals with
`ai18n-ignore`, `scan_allowlist`, or
`scan_ignore_kinds: [js_language_ternary]`. Locale-keyed and language-branch
object maps are reported separately as `js_language_map`: object literals
with >=2 locale-code keys (`({ zh: '中文文案', en: 'English copy' })[lang]`,
`{ 'zh-CN': '...', 'en-US': '...' }`), `Object.fromEntries` locale maps from
pair arrays or `new Map(...)` (`['zh', '中文 fromEntries'], ...`; optional
`Object?.fromEntries`, trailing commas, TS `as const`, >=2 locale-code keys,
optional `default`/`fallback` keys, same technical/CSS/placeholder value
filters including nested object-literal values, template interpolation with
placeholder guidance; locale-code values and non-locale key arrays stay
silent), `new Map([['zh', '...'], ['en', '...']])` maps only with a language
lookup (chained `.get(lang)`/`.get(locale)` (including optional chaining and wrapped/normalized subjects) or a variable later accessed with
`.get(language)`; maps without a lookup and non-language `.get(role)` stay
silent), computed-key maps keyed by a bare
language subject (`const u = { [lang]: 'Computed key copy' }`,
`{ [(lang || 'en').toLowerCase()]: 'Copy' }`), and objects inside
language-condition ternary branches (`lang === 'zh' ? ({ name: '中文文案',
email: '邮箱' }[field] || '') : t('k')`); including nested locale objects and interpolated template map values with JavaScript placeholder guidance.
Technical keys (HTTP/style/config keys) are skipped at field-map layers,
nested locale objects are scanned, and map values suppress only known HTTP
methods, ISO currency codes, timezone regions, direction tokens (`ltr`/`rtl`),
locale codes, CSS/class tokens, and code-like/technical strings; plain
uppercase UI copy like `OK`/`CANCEL` and slash copy `Yes/No`/`N/A` still warn,
and non-language-branch objects are skipped. Add
the values to the catalog and select via `t(...)`; suppress with
`ai18n-ignore`, `scan_allowlist`, or `scan_ignore_kinds: [js_language_map]`.
Language-conditioned imperative/logical branches without a ternary are reported
as `js_language_branch`: logical fallbacks such as
`(lang === 'zh' && 'Logical and copy') || 'English fallback'` or
`lang === 'zh' && '...'`, `switch (lang) { case 'zh': return '中文 switch 文案';
case 'en': return 'English switch copy' }`, `if (lang === 'zh') { return
'中文 if 文案' } else { return 'English if copy' }`, assignment/declaration
branches inside `if`/`switch` blocks (`if (lang === 'zh') { label = '中文
assignment' } else { label = 'English assignment' }`), unbraced single-statement
assignments (`if (lang === 'zh') declared = '中文 declared assignment'; else
declared = 'English declared assignment'`), or single-line
`if (lang === 'zh') return '中文 if 单行'; return 'English fallback line'`.
Branch conditions also recognize derived/alias language variables through simple `const`/`let`/`var` bindings (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), locale Map/Set `.has(lang)` checks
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
non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent).
Single-letter function parameters used as language subjects are inferred for
branch conditions and switch discriminants (`function byParam(l) { if (l ===
'zh') return '中文 param copy'; return 'English param fallback' }`);
language-named parameters (`locale`, `lang`) work as before and arbitrary
non-language parameters (`action`, `role`) stay skipped. In `.js` files plain
assignments are not misclassified as `jsx_attribute` (JSX attributes remain
reported in JSX/Vue/JSX-context `.js`).
Add values to the catalog and call `t(...)` in every branch (template
interpolation uses `t("<tag-or-key>", { name: expr })` with an `ain add`
sample); suppress with `ai18n-ignore`, `scan_allowlist`, or
`scan_ignore_kinds: [js_language_branch]`.
A starter full-stack configuration:

The hardcoded-copy scanner reports pattern-matched Go error text as advisory
warnings (`go_error_text` for `errors.New`/`fmt.Errorf`, `go_http_error` for
`http.Error`). That is useful for catalogs that translate backend errors, but
noisy for a Go backend whose error strings are internal/log-only. Keep those
paths scanned (to catch `raw_i18n_literal` errors and actual UI copy) and
suppress only the advisory warning kinds:

```yaml
# ai18n.yaml (or .ai18n.json)
scan_dirs:
  - backend
  - cmd
  - frontend/src
scan_allowlist:
  - Acme
scan_ignore_kinds:
  - go_error_text
  - go_http_error
```

For example, a backend containing `errors.New("load environment")`,
`http.Error(w, "bad request", 400)`, and `i18n.M("raw literal")` reports the
`raw_i18n_literal` error (exit `1`) plus the two warnings normally; with the
config above it reports only the error (`warnings=0`, `ignored=2`). Remove the
raw literal and `ain scan --strict` exits `0` with zero warnings. `raw_i18n_literal`
errors cannot be suppressed by `scan_ignore_kinds` or `scan_allowlist`; line/file
`ai18n-ignore*` markers and path ignore rules still exclude lines/files as
usual. Invalid/unknown `scan_ignore_kinds` values fail validation. Use
`scan_dirs`/`scan_ignore` when whole backend paths should not be scanned at all.

### Why does `check` pass when generated files have a different provenance version?

Generated files carry a second header line `ai18n schema=1 seed=<seed> version=<version>`.
Freshness comparison masks only the `version=` token (so local/dev binaries and
tagged releases accept the same generated files), while every other byte of the
generated body and the seed are compared. To keep generated headers stable
across local/private rebuilds set config `generated_version: vX.Y.Z` (a single
non-empty token without whitespace); `ain check --json` reports the effective
value as `generator_version`. This is also why a git-diff freshness gate (for
example `ain generate` followed by `git diff --exit-code`) may report
header-only diffs while `ain check` stays green; `ain update` marks such a run
as `changed=N (provenance version header only)` / `provenance_only: true`.
`doctor --json` and `status --json` expose `generator_version`,
`generator_version_source`, `cli_version`, and `generated_version_pinned` so a
pinned version can be distinguished from the running binary version (doctor
adds a hint when their base semver before `-`/`+`/leading `v` differs, so
same-release pseudo-versions or `+dirty` builds do not emit the bump hint;
schema-3 manifest compatibility warnings are separate and conservatively
treat any pinned base semver at or before `1.2.0`, including `1.2.0` dev
builds, as pre-schema-3).

### Why does check/update still fail after a seed or tag change, and what is the `did you mean` hint?

Generated Go/frontend variable names embed the tag (`EN_<tag>_<slug>`). Changing
the seed or tags rotates those names, and validation stays fail-closed: stale
Go references remain `unknown message variables` (or `unknown message variable
...` violations) and stale frontend identifiers remain `unknown frontend
message variable ...`. When an unknown `EN_<old-tag>_<slug>` has the same
locale-code prefix and slug as a manifest message, the message appends a
concise `(did you mean EN_<new-tag>_<slug>? the catalog seed changed; generated
variable names use the new tag)` candidate hint (sorted; multiple candidates
are listed as `(did you mean one of A, B, C, ...? the catalog seed changed;
generated variable names use the new tag)`) so you can rename the references
and rerun `ain update`.
Unrelated unknown identifiers get no hint.

### Why is the CLI command named `ain` instead of `ai18n`?

`ain` is simply shorter and easier to type than `ai18n` (no digits needed);
that is the only reason for the CLI command name. It is a command-name
convenience only: the project/package/Go module/API name `ai18n`, config
filename patterns (`.ai18n.*`, `ai18n.yaml`), default seed `ai18n`, generated
headers/metadata, and WASM global `__ai18n` are unchanged. The legacy
`cmd/ai18n` wrapper (and npm `ai18n` bin alias) still invokes the same CLI and
prints the same `ai18n`-branded help/version/errors; only the executable name is
legacy.

## Related docs

- [technical.md](technical.md) — validation rules and algorithm details
- [integration.md](integration.md) — Go + Vue, Python + React, JavaScript/Node.js + Angular runtime glue
- [faq.md](faq.md) (this page) — runtime Q&A
- [`agents/README.md`](agents/README.md) — agent rules, scanner, and
  translation workflows
