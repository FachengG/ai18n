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
  const { t, locale } = useI18n();
  return <button onClick={() => setLocale(next)}>{t(EN_r7nj_save)}</button>;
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
by locale is simplest) so descendant `useI18n()` consumers see the new context:

```vue
<!-- App.vue (parent) -->
<script setup lang="ts">
import { createI18n, provideI18n } from "./i18n/messages";
import SaveButton from "./SaveButton.vue";
defineProps<{ locale: string }>();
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
      ErrInvoiceOverdue = i18n.M(i18n.EN_JehP_invoice_overdue)
  )

  func invoiceHandler(locale string) Result {
      return Result{
          Code:    "invoice_overdue",
          Tag:     "JehP",
          Message: i18n.Translate(locale, ErrInvoiceOverdue),
      }
  }
  ```

  `i18n.Translate` looks up the tag in the shared `locales/*.json` files
  (embedded with `//go:embed` or served from disk) using the primary locale as
  fallback, accepting `Accept-Language`/account locale through `Normalize`.

- **Frontend (React / Vue / Angular):** import the generated constant for the same tag
  (for example `EN_JehP_invoice_overdue = "JehP"`) and call
  `t(EN_JehP_invoice_overdue)` when you need client-side copy. For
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
  incrementally when it changes. To keep generated, protocol, or vendor files
  out of Go source discovery, the index, `watch`, and `scan`, add project
  `ignore` patterns or `.ai18nignore`/`ai18nIgnore` files (see
  [`configuration.md`](configuration.md#ignore-rules)).

## Migrating an existing catalog

See [`frameworks.md#migrating-an-existing-catalog`](frameworks.md#migrating-an-existing-catalog) for `convert`, `migrate` (collision/conflict reports, `--scope`, `--namespace-from`, `--mapping-out`), `add --batch-file`, `placeholder_order`, `frontend_source_dirs`, `unused_threshold`, and `doctor` workflows.

### How are catalog seeds generated and persisted?

The built-in default remains the stable deterministic seed `ai18n`.
`ain init --random-seed` generates a cryptographically random, high-entropy
handyid **Structured Seed** (128-bit CSPRNG Master Seed, HKDF-SHA-256 encoding
seed, canonical config, SHA-256 integrity digest) and writes it to both the
config `seed` field and `manifest.json`, so it is not lost. By default it uses
Basic encoding + no-adjacent-identical readability (no checksum, 4–12 chars);
add `--seed-profile enhanced` to opt into the Enhanced profile (checksum +
readability, 4–16 chars). Unsigned handyid Structured Seeds are accepted via
`--seed`; handyid v1.0.8 producer-signature-enabled Structured Seeds are
rejected because catalog tags are unsigned. `ain check` fails if config `seed`
and manifest seed disagree.

### How do I control `.i18n` translator metadata comments?

Set `metadata_comments` in config: `off` (none), `duplicates` (default:
duplicate-source or context/description entries), `compact` (one single-line
`# ai18n key="..." context="..." namespace="..." scope="..." description="..."`
comment per entry with populated metadata fields), or `all` (multi-line fields
for every entry with metadata). Both single-line modes include
context/namespace/scope/description when populated and do not HTML-escape.
Generated comments are refreshed from the manifest and filtered when user
comments are preserved.

### How do I ship only some namespaces or keep frontend copy out of the Go binary?

Use per-target filters: `message_namespace` (comma-separated names/globs) and
`message_scope` (`frontend`, `backend`, or `shared`; strict, unset excluded).
Generate one `vue` target per namespace plus a shared `key_map` target; use
`locale_json_keyed` or `locale_json` for per-namespace locale slices;
`namespace_manifest` includes per-namespace locale maps and SHA-256 hashes for
server authorization/signing; `go_runtime` with `message_scope: backend`
embeds only backend/shared messages and locale data; `go_output_scope` /
`go_output_namespace` apply the same filtering to the default Go `MessageKey`
file. Per-namespace Vue modules can share one runtime via `vue_runtime` +
`runtime_import`, and `namespace_manifest` carries portable
`ai18n-cjson-v1` locale hashes. See
[`configuration.md`](configuration.md#generate-entries) and
[`codegen.md`](codegen.md#runtime-targets-namespaces-and-provenance).

### Why does `check` show unused messages that are actually used dynamically?

Static scanning sees `t("key")` / `messageKeys["key"]`, generated identifiers,
and exact known semantic keys appearing as ordinary string literals (view/prop
metadata, ternary branches, and Vue bound-attribute expressions). Keys built at runtime by concatenation cannot be known
statically; list them explicitly in metadata string literals or use
`ai18n-ignore` for special cases. `check` reports `frontend_usages`,
`frontend_dynamic_usages`, `frontend_used`, and `used`; `unused_threshold` /
`--max-unused` can gate dead entries.

### How do I translate `.i18n` files when many keys share the same source text?

By default (`metadata_comments: duplicates`) entries in duplicate-source
groups or with context/description carry generated `# ai18n key: ...` (and
context/namespace/scope/description) comments; set `metadata_comments: all` to
annotate every entry, `compact` for single-line comments, or `off` to disable.
This keeps duplicate-source messages distinguishable without opening
`manifest.json`. `search` finds by key/tag/
source/translation, and `set --key`/`--tag` edits one exact message.

### Why does `ain scan` warn on Go error strings, and how do I suppress that noise?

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

### Why is the CLI command named `ain` instead of `ai18n`?

`ain` is simply shorter and easier to type than `ai18n` (no digits needed);
that is the only reason for the CLI command name. It is a command-name
convenience only: the project/package/Go module/API name `ai18n`, config
filename patterns (`.ai18n.*`, `ai18n.yaml`), default seed `ai18n`, generated
headers/metadata, and WASM global `__ai18n` are unchanged. The legacy
`cmd/ai18n` wrapper (and npm `ai18n` bin alias) still invokes the same CLI and
prints `ain`-branded help/version/errors for a transition window.

## Related docs

- [technical.md](technical.md) — validation rules and algorithm details
- [integration.md](integration.md) — Go + Vue, Python + React, JavaScript/Node.js + Angular runtime glue
- [faq.md](faq.md) (this page) — runtime Q&A
- [`agents/README.md`](agents/README.md) — agent rules, scanner, and
  translation workflows
