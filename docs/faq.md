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
ain add "One item" --translation ja-JP="1 件"
ain add "{count} items" --translation ja-JP="{count} 件"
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
single-line `# ai18n key="..." context="..." namespace="..." scope="..."`
comment per entry with any metadata fields, including backend and unique-source
entries), `duplicates` (legacy alias for `compact`; it no longer limits
comments to duplicate-source entries), or `all` (multi-line fields for every
entry with metadata). Single-line comments include context/namespace/scope/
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
`angular`, `rust`, `php`, `java`, `csharp`, `ruby`, `kotlin`) append
`Translations: en-US="..."; zh-CN="...".` (primary locale first, then
`locale_order`, then remaining locales sorted; values quoted single-line), so
hovering `i18n.EN_<UNID>_<slug>` in an IDE shows the primary source and all
translations. Because comments embed locale values, `ain set`, `ain import`,
and `ain new-locale` refresh `go_output` and configured targets; `ain check`
otherwise reports them stale.

Messages with no semantic key get deterministic derived keys automatically on
`ain add`/batch, `ain update`, and `ain convert`: the romanized source slug
(for example `delivery_confirmation_time`), or the slug plus `_<8hex>` from
`SHA-256(source + "\x00" + context)` when a different message identity already
uses it. Auto-derived keys keep source-based generated variable slugs, so
existing variable names stay stable.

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
literals (view/prop metadata, ternary branches, and Vue bound-attribute
expressions). Keys built at runtime by concatenation cannot be known
statically; list them explicitly in metadata string literals or use
`ai18n-ignore` for special cases. `check` reports `frontend_usages`,
`frontend_dynamic_usages`, `frontend_used`, and `used`; `unused_threshold` /
`--max-unused` can gate dead entries.

### How do I translate `.i18n` files when many keys share the same source text?

By default (`metadata_comments: compact`) every entry with metadata (including
backend and unique-source messages) carries a generated single-line
`# ai18n key="..." context="..." namespace="..." scope="..." description="..."`
comment; `duplicates` is a legacy alias for `compact`, `all` writes multi-line
fields, and `off` disables them. This keeps duplicate-source and backend
messages distinguishable without opening `manifest.json`. `search` finds by
key/tag/source/translation, and `set --key`/`--tag` edits one exact message.

### Why does `ain scan` warn on Go error strings, and how do I suppress that noise?

Inner text of HTML/JSX `<code>` and `<pre>` elements is skipped by default
(for example `<code>POST</code>` or date/time placeholders), so code samples
are not reported as hardcoded copy, and Go files with the standard
`// Code generated ... DO NOT EDIT.` header before the package clause (such as
protobuf/Connect/sqlc outputs) are skipped automatically. Status enum labels, brand names, and
similar app-specific literals can be listed in `scan_allowlist` (exact text),
while advisory Go/Python backend error-text kinds can be suppressed with
`scan_ignore_kinds`. A starter full-stack configuration:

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
adds a hint when they differ).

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
