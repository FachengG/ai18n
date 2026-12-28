# Framework integration guide

`ai18n` is framework-agnostic: one catalog and one `ain check` gate cover all
of these stacks. This guide shows the practical wiring for mainstream Go,
Python, Node and frontend frameworks. For runtime Q&A (interpolation, plurals,
dates, SSR/hydration, missing translations, shared backend errors) see
[faq.md](faq.md); for the complete cross-stack reference glue see
[integration.md](integration.md).

## Generate constants for your stack

Add the targets to `.ai18n.json` / `ai18n.yaml` (auto-discovered) and run
`ain generate` (also refreshed by `add`/`update`):

```yaml
generate:
  - language: go
    package: i18n
    output: backend/i18n/messages_gen.go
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
```

Every target emits the same stable tag constants (for example
`EN_JehP_invoice_overdue = "JehP"` / Go `EN_JehP_invoice_overdue`),
so every framework resolves the same tag against the same `locales/*.json`.
The repo ships runnable frontend examples:

- [`../examples/vue/`](../examples/vue/README.md) — Go backend + Vue 3 frontend
- [`../examples/react/`](../examples/react/README.md) — Python backend (Flask/FastAPI/Django) + React frontend
- [`../examples/angular/`](../examples/angular/README.md) — JavaScript/Node.js backend + Angular frontend

Each example keeps the shared catalog in `backend/i18n/` and UI code in
`frontend/`; see [`../examples/README.md`](../examples/README.md) for the
coverage matrix.

## Go backends

### Shared Go runtime (all Go frameworks)

The Go backend runtime in
[`examples/vue/backend/i18n/i18n.go`](../examples/vue/backend/i18n/i18n.go)
embeds `manifest.json` + `locales/*.json`, exposes `MessageKey`/`M`,
`Normalize(locale)` and `Translate(locale, source)`. Copy that glue into your
`backend/i18n` package next to the generated `messages_gen.go` (or your own
package name configured with `go_output`). Locale selection reads
`Accept-Language` or an account setting and normalizes it; unknown locales fall
back to the primary locale.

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
            "message": i18n.Translate(locale, i18n.M(i18n.EN_JehP_invoice_overdue)),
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
        "message": i18n.Translate(locale, i18n.M(i18n.EN_JehP_invoice_overdue)),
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
            "message": i18n.Translate(locale, i18n.M(i18n.EN_JehP_invoice_overdue)),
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
            "message": i18n.Translate(locale, i18n.M(i18n.EN_JehP_invoice_overdue)),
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
with `ain add` and validate with `ain check`.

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
    return jsonify(message=translate(locale, messages.EN_JehP_invoice_overdue))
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
    return {"message": translate(accept_language, messages.EN_JehP_invoice_overdue)}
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
    return JsonResponse({"message": translate(locale, messages.EN_JehP_invoice_overdue)})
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
import { EN_JehP_invoice_overdue } from "./i18n/messages";
import { translate } from "./i18n/runtime";

const app = express();
app.get("/summary", (req, res) => {
  const locale = String(req.acceptsLanguages("en-US", "ja-JP", "zh-CN") || "en-US");
  res.json({ message: translate(locale, EN_JehP_invoice_overdue) });
});
```

### Fastify

```ts
import Fastify from "fastify";
import { EN_JehP_invoice_overdue } from "./i18n/messages";
import { translate } from "./i18n/runtime";

const app = Fastify();
app.get("/summary", async (request) => {
  const locale = String(request.headers["accept-language"] || "en-US");
  return { message: translate(locale, EN_JehP_invoice_overdue) };
});
```

### NestJS

```ts
import { Controller, Get, Headers } from "@nestjs/common";
import { EN_JehP_invoice_overdue } from "./i18n/messages";
import { translate } from "./i18n/runtime";

@Controller("summary")
export class SummaryController {
  @Get()
  get(@Headers("accept-language") acceptLanguage?: string) {
    return { message: translate(acceptLanguage ?? "en-US", EN_JehP_invoice_overdue) };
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
import { I18nProvider, useI18n, EN_JehP_invoice_overdue } from "./i18n/messages";
import en from "./locales/en-US.json";
import zh from "./locales/zh-CN.json";

function Notice() {
  const { t } = useI18n();
  return <p>{t(EN_JehP_invoice_overdue)}</p>;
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
import { useI18n, EN_JehP_invoice_overdue } from "./i18n/messages";
const { t } = useI18n();
</script>
<template><p>{{ t(EN_JehP_invoice_overdue) }}</p></template>
```

Nuxt/Vite SSR: key the provider by locale and use the same locale on server and
client for hydration.

For reactive locale switching use `createReactiveI18n`, `provideReactiveI18n`, and
`useReactiveI18n`; `I18nT` supports the vue-i18n migration alias `keypath`, and
`createVueI18nCompat` wraps a reactive context in a `i18n.global`-like facade
(`locale` Ref, flat `getLocaleMessage`). The runtime accepts both tag-keyed and
semantic-key-keyed catalogs.

### Angular

The `angular` target emits lowercase constants plus an injectable service:

```ts
import { Component } from "@angular/core";
import { I18nService, EN_JehP_invoice_overdue } from "./i18n/messages";
import en from "./locales/en-US.json";
import zh from "./locales/zh-CN.json";

@Component({
  selector: "app-notice",
  standalone: true,
  template: `<p>{{ i18n.t(Tag) }}</p>`,
})
export class NoticeComponent {
  readonly Tag = EN_JehP_invoice_overdue;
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
2. Export/convert legacy key -> text catalogs to nested JSON (`{"ui":{"login":{"submit":"Sign in"}}}`) or leaf objects with `source`, `translations`, and optional `context`/`description`/`namespace`/`scope` (or NDJSON for `ain add --batch-file`).
3. Preview with `ain migrate legacy.json --dry-run --json`. The report includes `mappings` (semantic key -> tag/variable) and `source_collisions` (duplicate-source groups plus per-locale differing translation values). No collision is silently discarded: distinct keys keep distinct tags and translations.
4. Import with `ain migrate legacy.json --namespace <name> --scope frontend` (or `--namespace-from mapping.json` for per-module namespace globs and `--mapping-out migration-map.json` for a ready-to-use mapping file). Reruns reuse keys+source and are idempotent.
5. For reordered named placeholders (for example `{month}/{day}/{year}` → `{year}-{month}-{day}`), set `placeholder_order: any` in config; counts and placeholder names are still strictly validated. Translation errors name the key/source and locale.
6. Add `frontend_source_dirs` so `ain check` verifies generated frontend identifiers and semantic calls; exact known semantic keys in metadata string literals, ternary branches, and Vue bound-attribute expressions count as dynamic usage, and `unused_threshold`/`--max-unused` can gate dead entries. Use `ain doctor` before/after migration.
7. For large Vue apps, configure per-namespace `vue` targets with `message_namespace`/`message_scope`, a shared `key_map`, per-namespace `locale_json_keyed` slices, and `namespace_manifest` (with per-namespace locale slices and portable `ai18n-cjson-v1` SHA-256 hashes) for lazy authorized delivery. Add a `vue_runtime` target plus `runtime_import: ./runtime.js` on namespace targets to share one runtime (TS/Vite also accepts extensionless `./runtime`, but raw Node ESM needs the explicit `.js`/`.ts` extension) (or rely on shared `Symbol.for` injection keys with self-contained modules). `go_runtime` with `message_scope: backend` and `go_output_scope: backend` keeps frontend copy out of Go artifacts. `.i18n` metadata comments default to `metadata_comments: compact`, which emits a single-line `# ai18n key="..." ...` comment for every entry with metadata (frontend, backend, unique, and duplicate sources); `duplicates` is a legacy alias for `compact`, `all` emits multi-line fields, and `off` disables them. `set` auto-refreshes configured codegen targets.
