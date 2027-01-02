# Framework integration guide

`ai18n` is framework-agnostic: one catalog and one `ain check` gate cover all
of these stacks. Normative writing/placement rules for every supported
language and framework live in [conventions.md](conventions.md); this guide
shows the practical wiring for mainstream Go, Python, Node, Swift/macOS, and
frontend frameworks. For runtime Q&A (interpolation, plurals,
dates, SSR/hydration, missing translations, shared backend errors) see
[faq.md](faq.md); for the complete cross-stack reference glue see
[integration.md](integration.md).

## Generate constants for your stack

Add the targets to `.ai18n.json` / `ai18n.yaml` (auto-discovered) and run
`ain generate` (also refreshed by `add`/`update`):

```yaml
generate:
  - language: go_runtime
    package: i18n
    output: backend/i18n/runtime_gen.go
  - language: python
    output: app/i18n/messages.py
  - language: typescript
    output: src/i18n/messages.ts
  - language: react
    output: frontend/src/i18n/messages.ts
  - language: vue
    output: console/src/i18n/messages.ts
  - language: angular
    output: admin/src/i18n/messages.ts
  - language: swift
    output: macapp/Sources/App/I18n.swift
    message_namespace: "macapp,common"
    message_scope: shared
```

Every language target emits the same stable tag constants (for example
`EN_JehP_thank_you = "JehP"` / Go `EN_JehP_thank_you`), while runtime/resource
targets (`go_runtime`, `vue_runtime`, `locale_json`/`locale_json_keyed`,
`key_map`, `namespace_manifest`, `apple_strings`, `markdown`/`template`)
provide shared runtime helpers or locale/resource metadata, so every framework
resolves the same tag against the same `locales/*.json`.
Generated identifier slugs are capped at 8 words / 64 runes, and auto-derived
semantic key slugs are bounded by `key_max_length` (`8..64` when set; `0`/omitted selects the default 64);
explicit `--key` values are never truncated. Prefer short semantic keys (`--key`)
or lower `key_max_length` so generated constants stay readable.

Source-text lookup (`ain set --source`, `ain add`, `I18n.t("text")`) requires a
unique source text; when the catalog intentionally contains duplicate sources,
disambiguate with `--key`/`--context` (or `--tag`) and prefer stable semantic
keys or generated constants for lookups.
The repo ships runnable frontend examples:

- [`../examples/vue/`](../examples/vue/README.md) — Go backend + Vue 3 frontend
- [`../examples/react/`](../examples/react/README.md) — Python backend (Flask/FastAPI/Django) + React frontend
- [`../examples/angular/`](../examples/angular/README.md) — JavaScript/Node.js backend + Angular frontend

Each example keeps the shared catalog in `backend/i18n/` and UI code in
`frontend/`; see [`../examples/README.md`](../examples/README.md) for the
coverage matrix.

## Swift / macOS apps

The `swift` target emits message constants plus a self-contained, Foundation-only
`I18n` runtime with embedded catalogs, suitable for AppKit and SwiftUI apps and
SwiftPM command-line tools. Filter the target to native messages so web-only
copy is not embedded:

```yaml
generate:
  - language: swift
    output: macapp/Sources/App/I18n.swift
    class: Messages
    message_namespace: "macapp,common"
    message_scope: shared
```

Filters combine with AND and match the manifest: if existing messages are
`frontend`-scoped (or use different namespaces), omit `message_scope` and use
`message_namespace`/`message_keys` to pick the native subset (or migrate native
messages to `shared` first) so the target is not empty.

Generated constant names use the source-locale prefix (`Messages.CN_...` for a
`zh-CN` source catalog, `Messages.EN_...` for `en-US`; `manifest.locale_codes`
can override it):

```swift
button.title = I18n.t(Messages.CN_JehP_thank_you) // or Messages.EN_... for an en-US source
label.stringValue = I18n.t("welcome", ["name": "小明"])
I18n.setLocale("zh-CN") // prefer full tags; posts I18n.didChangeNotification on change
```

Persist the chosen locale in `UserDefaults` (or SwiftUI `@AppStorage`), call
`I18n.setLocale(...)` before building windows/menus/views, and observe
`I18n.didChangeNotification` to re-apply AppKit control copy (AppKit controls
do not auto-refresh):

```swift
// Save and apply a preference ("zh" / "en" -> full catalog tags).
func setAppLanguage(_ code: String) {
    UserDefaults.standard.set(code, forKey: "uiLanguage")
    I18n.setLocale(code == "zh" ? "zh-CN" : "en-US")
}

// Before building UI (use @AppStorage("uiLanguage") in SwiftUI views):
if let saved = UserDefaults.standard.string(forKey: "uiLanguage") {
    I18n.setLocale(saved == "zh" ? "zh-CN" : "en-US")
}

NotificationCenter.default.addObserver(forName: I18n.didChangeNotification, object: nil, queue: .main) { _ in
    reloadLocalizedControls() // re-apply AppKit titles, labels, menus, alerts
}
```

`Localizable.strings` / `InfoPlist.strings` can be generated with the
`apple_strings` target (see
[codegen.md](codegen.md#apple-strings-apple_strings) and
[integration.md](integration.md#apple-strings--infopliststrings));
`InfoPlist.strings` still needs matching `Info.plist` keys and declared
localizations. Directory output now uses Apple-standard locale directories by
default (`en-US` → `en.lproj`, `zh-CN` → `zh-Hans.lproj`, `zh-TW` → `zh-Hant.lproj`,
`ja-JP` → `ja.lproj`); patterns can use `{locale}` (raw tag) or `{locale_dir}`
(mapped alias), and target config `locale_dirs` overrides aliases when needed
(for example to distinguish `en-US`/`en-GB`). Use per-message
`strings_key` metadata (`ain add --strings-key CFBundleDisplayName`, batch
JSON `strings_key`, or `ain edit-source --strings-key ...`) for
`CFBundleDisplayName`, `NSCameraUsageDescription`, etc.; `.strings` keys
prefer `strings_key` → semantic `key` → `tag`, while `message_keys` filters
still match semantic keys/tags. Messages selected by configured
`apple_strings` targets automatically count as used and are excluded from
`unused`/`unused_tags`/`unused_keys` and `ain remove --prune-unused`, because
generated `.strings` resources have no static code references; InfoPlist
strings do not need fake Swift references. Mark other resource-only entries
with `usage: resource` via `ain add --usage resource` or `ain edit-source
--usage resource` (empty clears). Keep resource-only InfoPlist entries in a
dedicated namespace (for example `macapp_resources`) so the Swift runtime
target's `message_namespace` filter (`macapp,common`) excludes them; `ain
doctor` warns when a runtime codegen target includes `usage: resource` messages:
`generate target <lang> (<output>) includes N usage=resource message(s) (<tags>); resource-only messages usually belong in resource targets such as apple_strings — use a dedicated namespace or message_namespace/message_scope/message_keys filters to keep them out of runtime output`.
Resource/data targets (`apple_strings`, `markdown`, `template`, `locale_json`,
`locale_json_keyed`, `namespace_manifest`, `key_map`) do not trigger this
warning. If a batch changes message namespaces/scopes/keys so an existing target
filter selects zero messages, the empty-target guard rejects the batch
atomically; migrate in two steps with `ain add --batch-file moves.json
--no-generate` (batch items select existing messages by `tag`/`unid`, or by `key` with matching `source`/`context`;
`--no-generate` skips codegen targets while still updating the manifest,
locales, and Go output), update the target's
`message_namespace`/`message_scope`/`message_keys`, then run `ain update`.
`allow_empty: true` is only a temporary escape hatch. `ain doctor` excludes `apple_strings`
targets from `scan_dirs`/`frontend_source_dirs` coverage warnings, so do not
add `macapp/Resources` to those lists for generated `.strings` outputs
(freshness is checked by `ain check`).

See
[integration.md](integration.md#swift--macos-apps-appkit-and-swiftui) for the
full runtime API, language-switching pattern, `ain scan` Swift warning kinds
and heuristic boundaries (NSError localized keys, LocalizedError, same-file
localized helper calls with top-level string-literal arguments only,
String/String?-returning helper returns excluding technical names/tokens,
interpolated-string warnings, and opt-in `scan_swift_multiline` for multiline
and raw strings), `InfoPlist.strings`/`.lproj` caveats, and
`frontend_source_dirs` usage tracking. Swift sources are scanned by
`frontend_source_dirs` (TS/TSX/JS/JSX/MJS/CJS/Vue/Swift only); Go usage
requires `go_source_dirs`. Frontend scanning skips only test/build/vendor/output
directories plus optional `frontend_skip_dirs` (application folders like
`web/src/rpc`/`web/src/db` are scanned), and skips generated `_pb.ts`/`.js` and
`*_connect.ts`/`.js`/`.mjs`/`.cjs` files; exclude other generated trees with
`ignore` (shared by frontend scanning and `ain scan`) or `scan_ignore` (`ain
scan` only), which support trailing `/**`, or base-name/one-level
`generated_file_patterns` `path.Match` globs (`*` does not cross `/`). When `swift` targets are
configured, static Swift references are validated against the union of their
included messages (for example a `frontend`-scoped key fails against
`message_scope: shared`). Multiline (`"""..."""`) and raw (`#"..."#`) Swift
strings are skipped by default; set `scan_swift_multiline: true` to report
user-facing ones as `swift_multiline_string`.

## Go backends

### Shared Go runtime (all Go frameworks)

Generate the shared Go runtime with the `go_runtime` target (for example
`backend/i18n/runtime_gen.go` in the same package as the default
`go_output` `messages_gen.go`); it supplies `MessageKey`/`M`, `Normalize` and
`Translate` helpers alongside the generated constants. Alternatively, for a
handwritten runtime, copy
[`examples/vue/backend/i18n/i18n.go`](../examples/vue/backend/i18n/i18n.go)
into your `backend/i18n` package next to `messages_gen.go` and omit
`go_runtime`—copying that glue alongside generated `runtime_gen.go` would
duplicate package-level symbols such as `MessageKey` and `Translate`.
Locale selection reads `Accept-Language` or an account setting and normalizes
it; unknown locales fall back to the primary locale.

```go
import "example.com/app/backend/i18n"

func greeting(locale, name string) string {
    msg := i18n.Translate(locale, i18n.M(i18n.EN_JF34_welcome_name))
    return strings.ReplaceAll(msg, "{name}", name)
}
```

`ain check` scans `go_source_dirs` (default `backend`, `cmd`) and rejects raw
`i18n.M("literal")` calls, so every backend handler must use generated
variables.

### Gin

```go
import (
    "net/http"

    "github.com/gin-gonic/gin"
    "example.com/app/backend/i18n"
)

func RegisterRoutes(r *gin.Engine) {
    r.GET("/summary", func(c *gin.Context) {
        locale := c.GetHeader("Accept-Language")
        c.JSON(http.StatusOK, gin.H{
            "message": i18n.Translate(locale, i18n.M(i18n.EN_JehP_thank_you)),
        })
    })
}
```

If you expose locale files to a browser SPA, add an endpoint returning the
embedded catalog JSON:

```go
r.GET("/api/i18n/:locale", func(c *gin.Context) {
    locale := i18n.Normalize(c.Param("locale"))
    c.Header("Cache-Control", "public, max-age=300")
    c.JSON(http.StatusOK, i18n.Catalog(locale))
})
```

### net/http (standard library)

```go
func summaryHandler(w http.ResponseWriter, r *http.Request) {
    locale := r.Header.Get("Accept-Language")
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    _ = json.NewEncoder(w).Encode(map[string]string{
        "message": i18n.Translate(locale, i18n.M(i18n.EN_JehP_thank_you)),
    })
}
```

### Echo

```go
import "github.com/labstack/echo/v4"

func register(e *echo.Echo) {
    e.GET("/summary", func(c echo.Context) error {
        locale := c.Request().Header.Get("Accept-Language")
        return c.JSON(http.StatusOK, map[string]string{
            "message": i18n.Translate(locale, i18n.M(i18n.EN_JehP_thank_you)),
        })
    })
}
```

### Fiber

```go
import "github.com/gofiber/fiber/v2"

func register(app *fiber.App) {
    app.Get("/summary", func(c *fiber.Ctx) error {
        locale := c.Get("Accept-Language")
        return c.JSON(fiber.Map{
            "message": i18n.Translate(locale, i18n.M(i18n.EN_JehP_thank_you)),
        })
    })
}
```

### Chi

```go
import "github.com/go-chi/chi/v5"

func register(r chi.Router) {
    r.Get("/summary", summaryHandler) // same net/http handler as above
}
```

In every Go framework, translate **at the response boundary** from the
generated variable/source so handlers stay locale-independent; add new copy
with `ain add` and validate with `ain check`. For a desktop Wails shell or
separate Go module sharing the catalog, see the
[Wails recipe](integration.md#separate-go-module--wails-style-shell)
(`go_output` + `go_runtime` in the same package, namespace/scope filters, and
`go_source_dirs`).

## Python backends

Generate `backend/app/i18n/messages.py` with `{ "language": "python", ... }` and
keep locale JSON in `backend/i18n/locales/`. The runnable reference is
[`examples/react/backend/`](../examples/react/backend) (Flask, FastAPI, and
Django adapters plus `tests/test_runtime.py`). A small shared runtime works
for all three frameworks:

```python
# backend/app/i18n/runtime.py
import json
from pathlib import Path

SOURCE_LOCALE = "en-US"
# parents[2] is backend/; catalogs live in backend/i18n/locales/.
LOCALES_DIR = Path(__file__).resolve().parents[2] / "i18n" / "locales"


def _load():
    catalogs = {}
    for path in LOCALES_DIR.glob("*.json"):
        catalogs[path.stem] = json.loads(path.read_text(encoding="utf-8"))
    return catalogs


CATALOGS = _load()


def normalize(locale: str | None) -> str:
    if not locale:
        return SOURCE_LOCALE
    raw = locale.split(",", 1)[0].split(";", 1)[0].strip().replace("_", "-")
    if raw in CATALOGS:
        return raw
    for name in CATALOGS:
        if name.lower() == raw.lower():
            return name
    base = raw.split("-", 1)[0].lower()
    for name in CATALOGS:
        if name.lower().split("-", 1)[0] == base:
            return name
    return SOURCE_LOCALE


def translate(locale: str | None, tag: str) -> str:
    active = normalize(locale)
    return CATALOGS.get(active, {}).get(tag) or CATALOGS[SOURCE_LOCALE].get(tag, tag)
```

### Flask

```python
from flask import Flask, jsonify, request

from app.i18n import messages
from app.i18n.runtime import translate

app = Flask(__name__)


@app.get("/summary")
def summary():
    locale = request.accept_languages.best_match(["en-US", "ja-JP", "zh-CN"])
    return jsonify(message=translate(locale, messages.EN_JehP_thank_you))
```

For Flask-Babel style apps, resolve the request locale with your existing
extension and pass that locale string into `translate`.

### FastAPI

```python
from fastapi import FastAPI, Header

from app.i18n import messages
from app.i18n.runtime import translate

app = FastAPI()


@app.get("/summary")
def summary(accept_language: str | None = Header(default=None)):
    return {"message": translate(accept_language, messages.EN_JehP_thank_you)}
```

You can also wrap locale resolution in a `Depends` provider shared by all
routes.

### Django

```python
# views.py
from django.http import JsonResponse
from django.utils.translation import get_language

from app.i18n import messages
from app.i18n.runtime import translate


def summary(request):
    locale = request.headers.get("Accept-Language") or get_language()
    return JsonResponse({"message": translate(locale, messages.EN_JehP_thank_you)})
```

Django projects can use `LocaleMiddleware` for language detection, then pass
`request.LANGUAGE_CODE` to `translate`; `ai18n` validates the locale catalog
completeness and placeholders independently of Django's translation files.

## Node.js / TypeScript backends

Generate `src/i18n/messages.ts` with the `typescript` target; it exports
`EN_<UNID>_<slug> = "<UNID>"` constants. The runnable JavaScript/Node.js
reference is [`examples/angular/backend/`](../examples/angular/backend)
(`node:http` server, generated `messages.mjs`, `runtime.mjs`, and
`node:test` suite). Reuse a tiny runtime loader (shown in the TUTORIAL) that
reads `backend/i18n/locales/*.json` once, then:

### Express

```ts
import express from "express";
import { EN_JehP_thank_you } from "./i18n/messages";
import { translate } from "./i18n/runtime";

const app = express();
app.get("/summary", (req, res) => {
  const locale = String(req.acceptsLanguages("en-US", "ja-JP", "zh-CN") || "en-US");
  res.json({ message: translate(locale, EN_JehP_thank_you) });
});
```

### Fastify

```ts
import Fastify from "fastify";
import { EN_JehP_thank_you } from "./i18n/messages";
import { translate } from "./i18n/runtime";

const app = Fastify();
app.get("/summary", async (request) => {
  const locale = String(request.headers["accept-language"] || "en-US");
  return { message: translate(locale, EN_JehP_thank_you) };
});
```

### NestJS

```ts
import { Controller, Get, Headers } from "@nestjs/common";
import { EN_JehP_thank_you } from "./i18n/messages";
import { translate } from "./i18n/runtime";

@Controller("summary")
export class SummaryController {
  @Get()
  get(@Headers("accept-language") acceptLanguage?: string) {
    return { message: translate(acceptLanguage ?? "en-US", EN_JehP_thank_you) };
  }
}
```

## React, Vue and Angular frontends

All three generated frontends use the same locale JSON (`Record<locale,
Record<tag, text>>`) and expose the same `t(tag, params?)` behavior: active
locale → fallback locale (default primary locale) → tag, interpolating
`{name}` placeholders. Locale switching and SSR/hydration details are covered
in [faq.md](faq.md).

### React

```tsx
import { I18nProvider, useI18n, EN_JehP_thank_you } from "./i18n/messages";
import en from "./locales/en-US.json";
import zh from "./locales/zh-CN.json";

function Notice() {
  const { t } = useI18n();
  return <p>{t(EN_JehP_thank_you)}</p>;
}

export function App({ locale }: { locale: string }) {
  return (
    <I18nProvider locale={locale} catalogs={{ "en-US": en, "zh-CN": zh }} fallbackLocale="en-US">
      <Notice />
    </I18nProvider>
  );
}
```

Next.js / Remix: resolve locale on the server from route params/cookies and
pass the same locale + catalogs to the provider on the server and during
hydration (see [faq.md §5](faq.md#5-are-server-side-rendering-ssr-and-client-hydration-compatible)).

### Vue 3

```vue
<!-- App.vue (provider) -->
<script setup lang="ts">
import { createI18n, provideI18n } from "./i18n/messages";
import Content from "./Content.vue";
import en from "./locales/en-US.json";
import zh from "./locales/zh-CN.json";
const props = defineProps<{ locale: string }>();
provideI18n(createI18n(props.locale, { "en-US": en, "zh-CN": zh }, "en-US"));
</script>
<template><Content /></template>
```

```vue
<!-- Content.vue (consumer) -->
<script setup lang="ts">
import { useI18n, EN_JehP_thank_you } from "./i18n/messages";
const { t } = useI18n();
</script>
<template><p>{{ t(EN_JehP_thank_you) }}</p></template>
```

Nuxt/Vite SSR: key the provider by locale and use the same locale on server and
client for hydration.

For reactive locale switching use `createReactiveI18n`, `provideReactiveI18n`, and
`useReactiveI18n`; `I18nT` supports the vue-i18n migration alias `keypath`, and
`createVueI18nCompat` wraps a reactive context in a `i18n.global`-like facade
(`locale` Ref, flat `getLocaleMessage`). The runtime accepts both tag-keyed and
semantic-key-keyed catalogs.

**Module-scope `t()` freeze pitfall:** calling `t()` at module scope or storing
its result in a plain (non-computed) constant captures the locale active when
the module loaded. Language switching only updates reactive consumers, so
module-level objects keep the initial language. Use inline template calls,
`computed()`, or getters:

```ts
// Good: recomputes when the reactive locale changes.
const labels = computed(() => ({
  home: t("nav.home"),
  settings: t("nav.settings"),
}));
// Or: const homeLabel = () => t("nav.home");
// Or read directly in the template: {{ t("nav.home") }}
// Avoid: const labels = { home: t("nav.home") }; // frozen at module load
```

**Language-branch ternaries:** do not hardcode copy in one language branch of a
JS/Vue ternary such as `lang === 'en' ? 'Sports & Health Workbench' :
t('nav.workbench')`, `effectiveLanguage.value === 'en' ? 'Copy' : t('key')`, or
`:title="lang === 'en' ? 'Copy' : t('title')"`. `ain scan` reports these as
`js_language_ternary` warnings across JS/TS/JSX/TSX/MJS/CJS/Vue files,
including Vue `<script>`, template `{{ ... }}` interpolations, and bound
attribute expressions. Locale literals match case-insensitively (`'en'`,
`'EN'`, `'en-US'`, `'EN-US'`, `'ZH-CN'`, script tags such as `'zh-Hans'`) with
bare 2-3 letter codes restricted to the built-in common list and
region/script suffix segments; hyphenated class/copy tokens such as `Log-in`,
`Wi-Fi`, `Pre-order`, `Co-op`, and `bg-red` are not locale codes (raised or
lowered copy like `Log-in` is scanned, not skipped). Derived/alias language variables bound with simple `const`/`let`/`var` declarations (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) are recognized in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`), while non-language bindings like `other.getItem('theme')` stay silent.
Normalization/method conditions are recognized too: `.toLowerCase()`/`.toUpperCase()`,
no-argument getter calls, `String(expr)`/`Number(expr)`/`Boolean(expr)`
wrappers, and parenthesized subjects (`lang?.toLowerCase() === 'en'`,
`getLang() === 'en'`, `getLang()?.toLowerCase() === 'en'`,
`lang.trim().toLowerCase() === 'en'`, `String(navigator.language ||
'').toLowerCase().startsWith('zh')`, `(lang || 'en').toLowerCase() === 'zh'`,
`(lang || 'en').toLocaleLowerCase() === 'zh'`),
other normalization chains on the subject or inside method arguments
(`.toLocaleLowerCase()`, `.toLocaleUpperCase()`, `.trimStart()`, `.trimEnd()`,
`.slice(...)`, `.substring(...)`, `.substr(...)`, `.split(...)`,
`.replace(...)`, `.replaceAll(...)`, `.padStart(...)`, `.padEnd(...)`,
`.normalize()`, `.concat(...)`), bracket indexing and optional
chaining/calls (`?.(` accepted anywhere a method call is recognized, e.g.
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
non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent), `.startsWith()`/`.endsWith()`/`.includes()`
on language chains (`navigator.language?.toLowerCase?.().startsWith('zh')`,
and reversed comparisons such as `'zh' === lang?.toLowerCase?.()`), regex
literal checks containing a locale code token with optional flags on
language-ish subjects (`/^zh/i.test(navigator.language)`,
`navigator.language.match(/^zh/i)`,
`/^(zh|en)/i.test(String(navigator.language || ''))`,
`(navigator.language || '').match(/^zh/i)`, plus result comparisons/combinations (`!== null`, `=== true`, `&& ...`), `.exec()`, `.search(...)`, and wrapped `(/^zh/i).test(...)`), and array
literal checks (`['en', 'zh'].includes(lang)`, variable-held locale arrays such as `const arr = ['zh', 'en']` with `.includes`/`.indexOf`/`.lastIndexOf`/`.some`/`.find`/`.every`/`.findIndex` (e.g. `arr.includes(lang)`, `arr.indexOf(lang) !== -1`, `arr.find((x) => x === lang)`, `arr.findIndex((x) => x === lang) >= 0`; non-locale arrays stay silent),
`.indexOf()` comparisons to integer literals such as
`['zh', 'en'].indexOf(lang) >= 0`, `!== -1`, `> -1`, `=== -1`, reversed `0 <= ['zh', 'en'].indexOf(lang)` / `-1 !== ...`, parenthesized `(['zh', 'en'].indexOf(lang)) >= 0`, string `lang.indexOf('zh') >= 0`, and callback `lang.toLowerCase().indexOf(x) >= 0`,
`['zh', 'en'].some((x) => lang.startsWith(x))`,
`['zh', 'en'].every((x) => x !== lang)`, reversed
`['zh', 'en'].some(x => x === lang)`, `.findIndex((x) => x === lang) >= 0`/`!== -1`/`=== -1`,
multi-parameter, `function (x) { ... }`, rest/destructured, and TypeScript typed callbacks,
parenthesized arrays (including TS `as const`/`satisfies` assertions) and TypeScript typed callback parameters/return types
`(['zh', 'en']).some(...)`, and normalized/wrapped or extra arguments such as
`lang.startsWith(x.toLowerCase())` or `lang.startsWith(x, 0)`, plus callback/fromIndex `indexOf` variants such as `(x) => lang.startsWith(x)`, `indexOf(lang, 0)`, `lastIndexOf(lang, 1)`, `includes(lang, 0)`); `foo(lang) ===
'en'` is not. Non-interpolated backtick template branches are reported as
before; interpolated template branches are reported under the same kind with
JavaScript guidance derived from simple identifier interpolations (`${count}`,
`${total}` -> `{count}`, `{total}`, reserving those names so `${value}` stays
`{value}` even when a complex expression appears earlier; complex expressions
use `value`/`value2` skipping reserved names; duplicate expressions share one
placeholder; `${...}` with `}` inside strings/objects/nested templates is
scanned correctly; escapes are decoded in finding text and suggestions/samples,
`\${literal}` -> `${literal}`, and escaped-only `\${...}` text is treated as
literal copy; literal braces in such a sample still match catalog placeholder
syntax, so edit the sample if they are literal text), suggesting `ain add "<source with {placeholder} tokens>"`
and `t("<tag-or-key>", { name: name })` (for example
`t("<tag-or-key>", { count: count, total: total })`), while interpolation-only
templates are skipped and `${...}` interpolations inside template literals are
recursively scanned. Literals inside `t(...)` arguments, comments, locale-code
tokens, dotted key tokens, CSS declarations using known or hyphenated
properties (`font-weight: 600`, `color: red`; `status: Active` still warns),
CSS-like class tokens (`btn-primary`, `bg-red`, `text-red-500`, `foo_bar`,
`foo_bar-baz`, BEM `__`/`--` names like `btn__icon`/`btn--primary`; arbitrary
custom class tokens such as `page-title`, `dir-rtl`, and `step-by-step` are
reported), and non-language ternaries are skipped. Put both branches in the
catalog and call `t(...)` in each (or select the catalog key/locale through
the reactive i18n runtime) so language switching and added locales never
bypass translations. Use `ai18n-ignore`, `scan_allowlist`, or
`scan_ignore_kinds: [js_language_ternary]` only for intentional custom class
names, non-UI or remaining style literals. Locale-keyed and language-branch
object maps are reported separately as `js_language_map`, for example
`({ zh: '中文文案', en: 'English copy' })[lang]`,
`{ 'zh-CN': '...', 'en-US': '...' }`, `Object.fromEntries` locale maps from a
pair array or `new Map(...)` (`Object?.fromEntries` optional; >=2 locale-code
keys, optional `default`/`fallback` keys, trailing commas, TS `as const`,
nested object-literal values with technical keys/values filtered, interpolated
templates giving JavaScript placeholder guidance), `new Map([['zh', '...'],
['en', '...']])` maps only with a language lookup (chained `.get(lang)`/
`.get(locale)` or a variable later accessed with `.get(language)`; maps without
a lookup and non-language `.get(role)` stay silent), computed-key maps such as
`const u = { [lang]: 'Computed key copy' }` or
`{ [(lang || 'en').toLowerCase()]: 'Copy' }`, or
`lang === 'zh' ? ({ name: '中文文案', email: '邮箱' }[field] || '') : t('k')`,
including nested locale objects and interpolated template values with
JavaScript placeholder guidance; technical keys (HTTP/style/config keys) are
skipped at field-map layers, nested locale objects are scanned, and map values
suppress only known HTTP methods, ISO currency codes, timezone regions,
direction tokens (`ltr`/`rtl`), locale codes, CSS/class tokens, and
code-like/technical strings while plain uppercase UI copy like `OK`/`CANCEL`
and slash copy `Yes/No`/`N/A` still warn; non-language-branch objects are
skipped. Add values to the catalog and select them via `t(...)`; suppress
with `ai18n-ignore`, `scan_allowlist`, or
`scan_ignore_kinds: [js_language_map]`. Language-conditioned imperative/logical
branches without a ternary are reported as `js_language_branch`, for example
logical fallbacks `(lang === 'zh' && 'Logical and copy') || 'English
fallback'` / `lang === 'zh' && '...'`, `switch (lang) { case 'zh': return
'中文 switch 文案'; case 'en': return 'English switch copy' }`,
`if (lang === 'zh') { return '中文 if 文案' } else { return 'English if copy'
}`, assignment/declaration branches inside `if`/`switch` blocks such as
`if (lang === 'zh') { label = '中文 assignment' } else { label = 'English
assignment' }` or unbraced single-statement assignment branches
`if (lang === 'zh') declared = '中文 declared assignment'; else declared =
'English declared assignment'`, or `if (lang === 'zh') return '中文 if 单行';
return 'English fallback line'`. Branch conditions also recognize derived/alias language variables through simple `const`/`let`/`var` bindings (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent),
locale Map/Set `.has(lang)` checks (`map.has(lang)`, `set.has(lang.toLowerCase())`,
inline `new Map([...]).has(String(lang))` / `new Set([...]).has(...)`, optional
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
non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent). Single-letter function parameters used as language subjects
are inferred for branch conditions and switch discriminants
(`function byParam(l) { if (l === 'zh') return '中文 param copy'; return
'English param fallback' }`); language-named parameters (`locale`, `lang`)
work as before and arbitrary non-language parameters (`action`, `role`) stay
skipped. In `.js` files plain assignments are not reported as `jsx_attribute`
(JSX attributes remain reported in JSX/Vue/JSX-context `.js`). Add values to
the catalog and call `t(...)` in every branch
(template interpolation uses `t("<tag-or-key>", { name: expr })` with an
`ain add` sample), and suppress intentional branch copy with
`ai18n-ignore`, `scan_allowlist`, or
`scan_ignore_kinds: [js_language_branch]`.

### Angular

The `angular` target emits lowercase constants plus an injectable service:

```ts
import { Component } from "@angular/core";
import { I18nService, EN_JehP_thank_you } from "./i18n/messages";
import en from "./locales/en-US.json";
import zh from "./locales/zh-CN.json";

@Component({
  selector: "app-notice",
  standalone: true,
  template: `<p>{{ i18n.t(Tag) }}</p>`,
})
export class NoticeComponent {
  readonly Tag = EN_JehP_thank_you;
  constructor(readonly i18n: I18nService) {
    i18n.configure("zh-CN", { "en-US": en, "zh-CN": zh }, "en-US");
  }
}
```

`I18nService` is `@Injectable({ providedIn: "root" })` with
`configure(locale, catalogs, fallbackLocale?)` and `t(tag, params?)`. In a
router app, call `configure` when the active locale changes; use
`TransferState`/server-provided locale for Angular Universal SSR so server and
client render the same language.

**Frontend validation:** see [`coding-i18n.md`](coding-i18n.md) for the
practical coding quick reference and project vocabulary extension settings.
Add `frontend_source_dirs` (for example
`frontend/src`) so `ain check` verifies generated identifiers and semantic
calls and marks dynamic metadata keys used. Template-interpolation expressions
are scanned recursively; bounded template-literal/simple `+` concatenation
dynamic key prefixes (including parenthesized operands/groups, single-character
static segments, helper returns, and Vue template expressions) protect matching
catalog keys, narrowed by inline literal-union annotations, unannotated `const`
literal/ternary initializers, and literal-only ternaries (`let`/`var`/typed
non-literal initializers, `defineProps`/`ref` generics, type aliases,
cross-file/optional annotations, and mixed ternaries fall back to the full
static-segment wildcard, which also protects dead keys under that prefix).
Runtime-prefix helpers such as `knownKey(prefix, value)` are opaque and protect
no keys even when call sites pass literal prefixes—refactor them to inline
bounded templates or an explicit key map. Vue template prose, HTML comments,
static text/attributes inside `<pre>`/`<code>` samples, and `v-pre` subtrees do not protect dynamic keys (executable mustache/bound expressions inside `<pre>`/`<code>` still count as usage);
static template attributes protect only exact known semantic-key metadata
literals (for example `I18nT keypath="..."`), not dynamic prefixes. Built-in frontend skips are only
test/build/vendor/output directories plus dot directories, so application
folders such as `web/src/rpc` and `web/src/db` are scanned; add base names with
`frontend_skip_dirs` (doctor warns if a configured skip hides frontend sources).
`ain scan` checks the same TS/JS/Vue files for hardcoded copy, including
`js_language_ternary` warnings for hardcoded branches in language-condition
ternaries (case-insensitive locale literals, normalization/method, wrapped,
optional-chain/call, receiver-aware Map/Set `.has(lang)` checks on inline or
variable-bound locale literals, locale-existence `in`/`Object.hasOwn`/`labels.hasOwnProperty(lang)`/`Object.prototype.hasOwnProperty.call`/`Object.keys(labels).includes`/`Object.keys(labels).some` checks and truthy `labels[lang]` locale-map checks on locale-keyed objects, array
`includes`/`indexOf`/`lastIndexOf`/`some`/`find`/`every`/`findIndex` checks including
variable-bound locale arrays, regex `.test`/`.match` conditions, and
interpolated template branches with
JavaScript placeholder/`ain add` guidance are covered; CSS declarations and
CSS-like class tokens are skipped as styling; replace hardcoded branches with
`t(...)` in both branches), `js_language_map` warnings for locale-keyed,
`Object.fromEntries` (array/`new Map`) and `new Map(...).get(lang)` locale maps
with nested object-literal values, computed-key (`{ [lang]: 'Computed key copy' }`),
and language-branch object literals/objects (add values to the catalog and
select with `t(...)`), and
`js_language_branch` warnings for language-conditioned switch/if returns,
braced and unbraced single-statement assignment/declaration branches (including single-letter identifier subjects (including parameters))
and logical `&&`/`||` fallbacks (add values to the catalog and call `t(...)`),
and `jsx_attribute`/`jsx_text` warnings for literal-only rendered copy (including
literal-only ternaries) in Vue copy-like bound attributes and `{{ ... }}`
interpolations (technical `:id`/`:class`/`:key` attributes, `t(...)` calls,
and generated constants stay silent).
Generated gRPC
`*_connect.ts`/`.js`/`.mjs`/`.cjs` files are skipped like
`*_pb.ts`/`.js`; exclude other generated trees (for example
`web/src/grpc/gen/**`) with `ignore` (shared by frontend scanning and `ain
scan`) or `scan_ignore` (`ain scan` only), which support trailing `/**`, or
base-name/one-level `generated_file_patterns` `path.Match` globs (`*` does not
cross `/`). When web codegen targets are configured, static
references in TS/JS/Vue files are validated against the union of messages
included by those target filters: a static reference to a visible message
excluded by every web target (for example a shared message excluded by all
`exclude_shared: true` targets) fails Check with target labels/filters, while
excluded dynamic-key literals do not violate and do not mark messages used.
When no relevant targets are configured, visible-scope behavior applies.

## Real examples and CI

- [`../examples/vue/README.md`](../examples/vue/README.md) — Go + Vue 3
- [`../examples/react/README.md`](../examples/react/README.md) — Python + React
- [`../examples/angular/README.md`](../examples/angular/README.md) — JavaScript/Node.js + Angular
- [`../examples/README.md`](../examples/README.md) — overview of all four examples (three pairings + README)

All four examples are checked in CI with `make example-check` (`ain` generate/
check plus backend unit tests), `make example-matrix` (adds `scan --strict`
and README relative-link validation), and `make example-matrix-upgrade` (adds npm/pip dependency
installs, Vue/React/Angular frontend builds, full Flask/Express HTTP tests,
and Go module self-upgrade with rollback-on-failure; cleans temporary
artifacts afterward). Add new framework examples under `examples/` and include
them in those targets (`scripts/ai/example_matrix.sh`).


## Migrating an existing catalog

1. For an existing tagged ai18n catalog, run `ain convert --to i18n --layout bundle --seed <legacy-seed> --strip-tag-prefix m_ --replace --rename-map rename-map.json` (omit flags that do not apply). It preserves comments and values, updates config/outputs, and writes old-tag -> new-tag/new-variable mappings for codemods.
2. Export/convert legacy key -> text catalogs to nested JSON (`{"ui":{"login":{"submit":"Sign in"}}}`) for `ain migrate`—which derives dotted keys from JSON paths and accepts existing legacy keys without `--allow-legacy-key`—or leaf objects with `source`, `translations`, and optional `key`/`strings_key`/`usage`/`context`/`description`/`namespace`/`scope` (or JS array/object/NDJSON inline/file/stdin input for `ain add --batch-file`, where new/renamed explicit keys are strict-validated).
3. Preview with `ain migrate legacy.json --dry-run --json`. The report includes `mappings` (semantic key -> tag/variable) and `source_collisions` (duplicate-source groups plus per-locale differing translation values). No collision is silently discarded: distinct keys keep distinct tags and translations.
4. Import with `ain migrate legacy.json --namespace <name> --scope frontend` (or `--namespace-from mapping.json` for per-module namespace globs and `--mapping-out migration-map.json` for a ready-to-use mapping file). Reruns reuse keys+source and are idempotent.
5. For reordered named placeholders (for example `{month}/{day}/{year}` → `{year}-{month}-{day}`), set `placeholder_order: any` in config; counts and placeholder names are still strictly validated. Translation errors name the key/source and locale.
6. Add `frontend_source_dirs` so `ain check` verifies generated frontend identifiers and semantic calls; exact known semantic keys in metadata string literals, ternary branches, template-interpolation expressions, and Vue template expression ranges, plus bounded template-literal/`+` concatenation dynamic key prefixes (including parenthesized operands/groups and single-character static segments; narrowed by inline literal-union annotations, unannotated `const` literal/ternary initializers (multi-declarator, static template literal, decoded escaped string), and literal-only ternaries; escaped template static segments decode JS escapes; Vue `v-for`/slot locals shadow setup bindings only inside their element subtree with defaults evaluated in outer scope; other shapes protect the full static pattern), count as dynamic usage and are protected from prune; Vue template prose/comments/static `<pre>`/`<code>` samples/`v-pre` are excluded (executable expressions inside `<pre>`/`<code>` still count; static template attributes only count exact known semantic-key metadata such as `I18nT keypath`/`i18nKey` or `data-key`), and `unused_threshold`/`--max-unused` can gate dead entries. Copy scanning also filters concatenated lowercase identifier fragments (`row-`, `-suffix`), descends interpolation-only Vue template wrappers such as `` `${cond ? 'Yes' : 'No'}` ``, filters health/fitness/compound units and lowercase-starting mixed-case spellings (`mL`/`dL`/`mmHg`, preserving `HR`/`Mi`/`ML`), and keeps static `<pre>`/`<code>` copy skipped while executable expressions still count for usage. Built-in frontend skips cover only test/build/vendor/output directories plus dot dirs (application folders like `web/src/rpc`/`web/src/db` are scanned); add base names with `frontend_skip_dirs`, skip generated `*_connect.ts`/`.js`/`.mjs`/`.cjs` like `*_pb`, and exclude generated trees such as `web/src/grpc/gen/**` with `ignore` (shared by frontend scanning and `ain scan`) or `scan_ignore` (`ain scan` only), both supporting trailing `/**`, or base-name/one-level `generated_file_patterns` `path.Match` globs (`*` does not cross `/`). When web or Swift targets are configured, static frontend references are validated against the union of messages included by those targets (for example a shared message excluded from every web target fails web Check while Swift usage stays valid); excluded dynamic-key literals do not violate and do not mark messages used. Use `ain doctor` before/after migration (non-fatal `warnings` flag non-`apple_strings` target output directories outside `scan_dirs`/`frontend_source_dirs`/`go_source_dirs`, `frontend_skip_dirs` hiding frontend sources, runtime codegen targets (including `go-runtime`/`vue-runtime` aliases and built-in `go_output`) that include `usage: resource` messages (`generate target <lang> (<output>) includes N usage=resource message(s) (<tags>); resource-only messages usually belong in resource targets such as apple_strings — use a dedicated namespace or message_namespace/message_scope/message_keys filters to keep them out of runtime output`; resource/data targets `apple_strings`, `markdown`, `template`, `locale_json`, `locale_json_keyed`, `namespace_manifest`, and `key_map` do not trigger it), unused-message pruning guidance, tombstoned manifests whose pinned `generated_version` is older than `1.2.0`, and `identifier_slug`/schema-3 manifests whose pinned `generated_version` is at or before `1.2.0`). Messages with `usage: resource` and messages selected by `apple_strings` targets are excluded from unused warnings; `apple_strings` targets are excluded from coverage warnings (`macapp/Resources` does not need to be in `scan_dirs`/`frontend_source_dirs`).
7. Follow-up maintenance: `ain set-source-locale <locale>` (`ain convert --promote-locale <locale>` alias) promotes an existing locale to source; `ain edit-source --key <key> --source "<text>" [--strings-key <key>] [--usage <usage>]` updates source text, an Apple `.strings` key override, and/or `usage` (`resource`, or empty to clear) preserving the tag, with reports adding `old_usage`/`new_usage`/`usage_changed`; `ain remove <tag|key> [--keep-slots]` removes a message and reports tag/variable remapping after slot compaction, while `--keep-slots` tombstones the slot in `removed_slots` so no remaining tag/variable changes; `ain remove --prune-unused [--compact] --dry-run` removes all messages reported unused by Check in one batch (stable tombstones are the default; inspect `unused_tags`/`unused_keys` in `ain check --json` first; messages with `usage: resource` and messages selected by configured `apple_strings` targets are treated as used and protected from pruning; manifests with tombstones are written as `schema_version: 2` (or `3` with `identifier_slug` fields), and older ai18n binaries reject schema versions they do not know at the header with `unsupported manifest header`, so bump `generated_version` and upgrade before editing with older binaries/pruning); `ain merge <manifest.json|dir>` merges a catalog with the same seed/source locale. Keep one canonical catalog, sync it before adding wrapper-specific messages with semantic keys, because parallel divergent slot allocation shifts tags.
8. For large Vue apps, configure per-namespace `vue` targets with `message_namespace`/`message_scope`, a shared `key_map`, per-namespace `locale_json_keyed` slices, and `namespace_manifest` (with per-namespace locale slices and portable `ai18n-cjson-v1` SHA-256 hashes) for lazy authorized delivery. Add a `vue_runtime` target plus `runtime_import: ./runtime.js` on namespace targets to share one runtime (TS/Vite also accepts extensionless `./runtime`, but raw Node ESM needs the explicit `.js`/`.ts` extension) (or rely on shared `Symbol.for` injection keys with self-contained modules). `go_runtime` with `message_scope: backend` and `go_output_scope: backend` keeps frontend copy out of Go artifacts. `.i18n` metadata comments default to `metadata_comments: compact`, which emits a single-line `# ai18n key="..." ...` comment for every entry with metadata (frontend, backend, unique, and duplicate sources); `duplicates` is a legacy alias for `compact`, `all` emits multi-line fields, and `off` disables them. `set` auto-refreshes configured codegen targets.
9. For Swift/macOS resources, use the built-in `apple_strings` target for `Localizable.strings`/`InfoPlist.strings`: directory output writes Apple-standard `<locale-dir>.lproj` folders by default (`en.lproj`, `zh-Hans.lproj`, `zh-Hant.lproj`, ...), patterns may use `{locale}` or `{locale_dir}`, and `locale_dirs` overrides aliases when two locales would collide. Store Info.plist keys (`CFBundleDisplayName`, `NSCameraUsageDescription`, ...) in per-message `strings_key` via `ain add --strings-key` or `ain edit-source --strings-key`; `.strings` keys prefer `strings_key` → semantic `key` → `tag`, and `message_keys` filters still match semantic keys/tags. Messages selected by configured `apple_strings` targets automatically count as used and are excluded from unused/prune, so InfoPlist strings do not need fake Swift references; use explicit `usage: resource` (`ain add --usage resource` / `ain edit-source --usage resource`) for other resource-only entries and keep them in a dedicated namespace (for example `macapp_resources`) so the Swift runtime target does not embed them—`ain doctor` warns when a runtime target includes `usage: resource` messages, while `apple_strings` and other resource/data targets (`markdown`, `template`, `locale_json`, `locale_json_keyed`, `namespace_manifest`, `key_map`) do not trigger that warning. Migrate messages to a dedicated namespace in two steps (`ain add --batch-file moves.json --no-generate`, update target filters, then `ain update`); `allow_empty: true` is only a temporary escape hatch because the empty-target guard rejects a one-step batch atomically when the old target filter selects zero messages. `ain doctor` skips `apple_strings` targets in `scan_dirs`/`frontend_source_dirs` coverage warnings, so generated `.strings` directories do not need to be added to those scan lists.
