# Examples

Three self-contained, fully tested full-stack examples pair each supported
frontend family with a different backend language. Every example keeps its
canonical catalog in `backend/i18n/` (`manifest.json`, `locales/*.json`,
`locations.sqlite`) and its UI code in `frontend/`, so the backend/frontend
split is easy to follow.

| Example | Backend | Frontend | Highlights |
| --- | --- | --- | --- |
| [`vue/`](vue/README.md) | Go (`backend/i18n`, `backend/server`) | Vue 3 (`frontend/src`) | `MessageKey` compile-time tags, `i18n.M(...)`, `createI18n` / `provideI18n` / `useI18n`, Go + Vue tests |
| [`react/`](react/README.md) | Python (`backend/app`, Flask/FastAPI/Django) | React (`frontend/src`) | Generated Python constants, shared `runtime.py`, Flask/FastAPI/Django adapters, `I18nProvider` / `useI18n` |
| [`angular/`](angular/README.md) | JavaScript / Node.js (`backend/server`) | Angular (`frontend/src`) | Generated ESM constants, Node HTTP backend (`node:http`), `I18nService` (`@Injectable({ providedIn: "root" })`) |

The three pairings cover all three frontend guides (Vue, React, Angular) and
three backend language families (Go, Python, JavaScript/Node.js). The SQLite
location index (`locations.sqlite`) tracks Go source references in v1.0.0, so
the Vue + Go example contains indexed rows while the Python-backend and
Node-backend examples keep an initialized index with no rows. Framework
adapters for Gin, Flask/FastAPI/Django, Express/Fastify/NestJS and more are
documented in [`../docs/frameworks.md`](../docs/frameworks.md).

All examples share the same catalog fixture (primary locale `en-US`,
translations for `fr-FR`, `it-IT`, `ja-JP`, `ko-KR`, and `zh-CN`, default seed
`ai18n`), with `m_DrFj` = `Repay Shareholder Loan` and `m_JF34` =
`Welcome, {name}`. `make example-check` runs `ai18n check` on every example and
executes the Go, Python, and Node.js tests; the same target runs in CI.
