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
locale files with `ai18n new-locale xx-YY` or `ai18n add --translation`.

**React** — pass the active locale from state/router and change it freely:

```tsx
import { I18nProvider, useI18n, m_EN_save__r7nj } from "./i18n/messages";
import en from "./locales/en-US.json";
import zh from "./locales/zh-CN.json";
import ja from "./locales/ja-JP.json";
const catalogs = { "en-US": en, "zh-CN": zh, "ja-JP": ja };

function SaveButton() {
  const { t, locale } = useI18n();
  return <button onClick={() => setLocale(next)}>{t(m_EN_save__r7nj)}</button>;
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

**Yes — `ai18n check` validates both kinds of placeholders in every locale:**

- Go `fmt` verbs (`%s`, `%d`, `%0.2f`, `%v`, ...) must have the **same count and
  order** as the primary source.
- Brace placeholders (`{name}`, `{count}`, `{user_name}`) must have the **same
  count and order** as the primary source.

Mismatches fail `check` / `add` / `set` / `import` with `fmt verb count/order
mismatch` or `placeholder count/order mismatch`, so a translation cannot drop
or rename `{name}` by accident.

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
ai18n add "One item" --translation ja-JP="1 件"
ai18n add "{count} items" --translation ja-JP="{count} 件"
```

```ts
const tag = count === 1 ? m_EN_one_item__PFnj : m_EN_count_items__4en4;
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
return t(m_EN_paid_amount_on_date__H57P, { amount, date }); // "Paid {amount} on {date}"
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
   the initial pass; `ai18n check` keeps every tag present in every locale, so
   lookups do not silently differ between environments.

## 6. What happens when a translation is missing?

There are two layers:

- **Build/CI (`ai18n check`, `ai18n missing`)** — `ai18n check` is **fail-closed**:
  every locale file must contain every manifest tag with a non-empty,
  validation-passing translation, so missing translations fail the build/CI
  instead of shipping. `ai18n missing` lists them (`locale<TAB>tag<TAB>source`),
  `ai18n status` shows counts per locale, and `ai18n export`/`import` or
  `ai18n set` fills them.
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
      ErrInvoiceOverdue = i18n.M(i18n.M_EN_invoice_overdue__JehP)
  )

  func invoiceHandler(locale string) Result {
      return Result{
          Code:    "invoice_overdue",
          Tag:     "m_JehP",
          Message: i18n.Translate(locale, ErrInvoiceOverdue),
      }
  }
  ```

  `i18n.Translate` looks up the tag in the shared `locales/*.json` files
  (embedded with `//go:embed` or served from disk) using the primary locale as
  fallback, accepting `Accept-Language`/account locale through `Normalize`.

- **Frontend (React / Vue / Angular):** import the generated constant for the same tag
  (for example `m_EN_invoice_overdue__JehP = "m_JehP"`) and call
  `t(m_EN_invoice_overdue__JehP)` when you need client-side copy. For
  server-provided errors, you can either display the backend's localized
  `message` directly, or have the backend return the stable `tag`/`code` and let
  the frontend translate it with the same tag (`t(error.tag as MessageTag)`).

- **Shared locale delivery:** serve the same `locales/*.json` to the frontend
  from Go (for example `GET /api/i18n/{locale}`) or import them at build time;
  the frontend runtime uses the same tag -> text maps that the backend embeds,
  so wording cannot drift. `ai18n check` validates both `en-US` and every
  additional locale, plus placeholder/format-verb agreement, before either side
  ships. The SQLite location index (`ai18n locations`) shows the exact
  `file:line` and 0-based `start_byte`/`end_byte` selector range where the
  backend and frontend reference the same variable; `ai18n watch` polls Go
  source file metadata (path, size, nanosecond mtime) and refreshes the index
  incrementally when it changes. To keep generated, protocol, or vendor files
  out of Go source discovery, the index, `watch`, and `scan`, add project
  `ignore` patterns or `.ai18nignore`/`ai18nIgnore` files (see
  [`configuration.md`](configuration.md#ignore-rules)).

## Related docs

- [technical.md](technical.md) — validation rules and algorithm details
- [integration.md](integration.md) — Go + Vue, Python + React, JavaScript/Node.js + Angular runtime glue
- [faq.md](faq.md) (this page) — runtime Q&A
- [../agents/README.md](../agents/README.md) — agent rules, scanner, and
  translation workflows
