# Framework integration guide

`ai18n` is framework-agnostic: one catalog and one `ai18n check` gate cover all
of these stacks. This guide shows the practical wiring for mainstream Go,
Python, Node and frontend frameworks. For runtime Q&A (interpolation, plurals,
dates, SSR/hydration, missing translations, shared backend errors) see
[faq.md](faq.md); for the complete cross-stack reference glue see
[integration.md](integration.md).

## Generate constants for your stack

Add the targets to `.ai18n.json` / `ai18n.yaml` (auto-discovered) and run
`ai18n generate` (also refreshed by `add`/`update`):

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
    output: frontend/src/i18n/messages.ts
  - language: angular
    output: console/src/i18n/messages.ts
```

Every target emits the same stable tag constants (for example
`m_EN_invoice_overdue__JehP = "m_JehP"` / Go `M_EN_invoice_overdue__JehP`),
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
    msg := i18n.Translate(locale, i18n.M(i18n.M_EN_welcome_name__JF34))
    return strings.ReplaceAll(msg, "{name}", name)
}
```

`ai18n check` scans `go_source_dirs` (default `backend`, `cmd`) and rejects raw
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
            "message": i18n.Translate(locale, i18n.M(i18n.M_EN_invoice_overdue__JehP)),
        })
    })
}
```

If you expose locale files to a browser SPA, add an endpoint returning the
embedded catalog JSON:

```go
r.GET("/api/i18n/:locale", func(c *gin.Context) {
    locale := c.Param("locale")
    c.Header("Cache-Control", "public, max-age=300")
    c.File(filepath.Join("backend/i18n/locales", i18n.Normalize(locale)+".json"))
})
```

### net/http (standard library)

```go
func summaryHandler(w http.ResponseWriter, r *http.Request) {
    locale := r.Header.Get("Accept-Language")
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    _ = json.NewEncoder(w).Encode(map[string]string{
        "message": i18n.Translate(locale, i18n.M(i18n.M_EN_invoice_overdue__JehP)),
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
            "message": i18n.Translate(locale, i18n.M(i18n.M_EN_invoice_overdue__JehP)),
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
            "message": i18n.Translate(locale, i18n.M(i18n.M_EN_invoice_overdue__JehP)),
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
with `ai18n add` and validate with `ai18n check`.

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
    return jsonify(message=translate(locale, messages.m_EN_invoice_overdue__JehP))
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
    return {"message": translate(accept_language, messages.m_EN_invoice_overdue__JehP)}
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
    return JsonResponse({"message": translate(locale, messages.m_EN_invoice_overdue__JehP)})
```

Django projects can use `LocaleMiddleware` for language detection, then pass
`request.LANGUAGE_CODE` to `translate`; `ai18n` validates the locale catalog
completeness and placeholders independently of Django's translation files.

## Node.js / TypeScript backends

Generate `src/i18n/messages.ts` with the `typescript` target; it exports
`m_EN_<words>__<suffix> = "m_<tag>"` constants. The runnable JavaScript/Node.js
reference is [`examples/angular/backend/`](../examples/angular/backend)
(`node:http` server, generated `messages.mjs`, `runtime.mjs`, and
`node:test` suite). Reuse a tiny runtime loader (shown in the TUTORIAL) that
reads `backend/i18n/locales/*.json` once, then:

### Express

```ts
import express from "express";
import { m_EN_invoice_overdue__JehP } from "./i18n/messages";
import { translate } from "./i18n/runtime";

const app = express();
app.get("/summary", (req, res) => {
  const locale = String(req.acceptsLanguages("en-US", "ja-JP", "zh-CN") || "en-US");
  res.json({ message: translate(locale, m_EN_invoice_overdue__JehP) });
});
```

### Fastify

```ts
import Fastify from "fastify";
import { m_EN_invoice_overdue__JehP } from "./i18n/messages";
import { translate } from "./i18n/runtime";

const app = Fastify();
app.get("/summary", async (request) => {
  const locale = String(request.headers["accept-language"] || "en-US");
  return { message: translate(locale, m_EN_invoice_overdue__JehP) };
});
```

### NestJS

```ts
import { Controller, Get, Headers } from "@nestjs/common";
import { m_EN_invoice_overdue__JehP } from "./i18n/messages";
import { translate } from "./i18n/runtime";

@Controller("summary")
export class SummaryController {
  @Get()
  get(@Headers("accept-language") acceptLanguage?: string) {
    return { message: translate(acceptLanguage ?? "en-US", m_EN_invoice_overdue__JehP) };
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
import { I18nProvider, useI18n, m_EN_invoice_overdue__JehP } from "./i18n/messages";
import en from "./locales/en-US.json";
import zh from "./locales/zh-CN.json";

function Notice() {
  const { t } = useI18n();
  return <p>{t(m_EN_invoice_overdue__JehP)}</p>;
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
import { useI18n, m_EN_invoice_overdue__JehP } from "./i18n/messages";
const { t } = useI18n();
</script>
<template><p>{{ t(m_EN_invoice_overdue__JehP) }}</p></template>
```

Nuxt/Vite SSR: key the provider by locale and use the same locale on server and
client for hydration.

### Angular

The `angular` target emits lowercase constants plus an injectable service:

```ts
import { Component } from "@angular/core";
import { I18nService, m_EN_invoice_overdue__JehP } from "./i18n/messages";
import en from "./locales/en-US.json";
import zh from "./locales/zh-CN.json";

@Component({
  selector: "app-notice",
  standalone: true,
  template: `<p>{{ i18n.t(Tag) }}</p>`,
})
export class NoticeComponent {
  readonly Tag = m_EN_invoice_overdue__JehP;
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
- [`../examples/README.md`](../examples/README.md) — overview of the three pairings

Each example is checked in CI with `make example-check` (`ai18n check` on all
three examples plus the Go, Python `unittest`, and Node `node:test` suites).
Add new framework examples under `examples/` and include them in
`make example-check`.
