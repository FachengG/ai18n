# Mini Vending — Vue 3 + Go example

A complete, runnable **Vue 3 + Go (Gin)** application demonstrating ai18n in a
real UI/backend flow. It has no database: users, sessions, stock, balances and
activity logs live in memory and reset when the Go server restarts.

## What it does

- **Landing page**: title/subtitle, feature list, literal percent/quote/mixed
  punctuation copy, CTA and footer.
- **Sign-in page**: username/password validation, demo hint, loading state,
  network/server errors and localized messages. Demo account: `demo` /
  `vending123`.
- **Vending machine page** (after sign-in): localized greeting/balance,
  insert coins (25, 50, 100, 500 cents), buy five products (one starts sold
  out), restock, return change, sign out, and a localized activity log with
  info/warning/error entries and formatted timestamps.

Four locales are included: `en-US` (source), `zh-CN`, `es-ES`, `ja-JP`.
After the catalog loads, all runtime user-facing copy, errors, success messages
and log templates come from the ai18n catalog (87 keyed messages, semantic
`key`/`namespace`/`scope` metadata, human-editable `.i18n` bundle locale source
`all.i18n` with explicit locale markers and `# ai18n key=... namespace=...
scope=...` metadata comments, plus `description=...` where present; JSON locale
output is generated). Generated Vue constants use the `EN_<UNID>_<slug>` naming
scheme and readable block/wrapped declarations. Both the Go backend and Vue
frontend import the generated `MessageKey`/`EN_*` variables; backend API
errors and logs are localized from those same catalog messages and rendered
by the frontend.

## Run

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
# From repository root: generate Go/Vue interfaces and JSON locale artifacts
go run ./cmd/ain --root examples/vue generate

# Terminal 1: Go API (Gin, default http://127.0.0.1:8080)
cd examples/vue/backend
go test ./...
go run .                # PORT=8080 by default

# Terminal 2: Vue frontend (Vite dev server proxies /api -> :8080)
cd examples/vue/frontend
npm install             # isolated inside examples/vue/frontend
npm run dev             # http://127.0.0.1:5173
npm run build           # production build check
npm run preview         # http://127.0.0.1:4173; proxies /api -> :8080
```

`npm run dev` and `npm run preview` both proxy `/api/*` to
`http://127.0.0.1:8080`.

API: `GET /api/health`, `GET /api/i18n`, `POST /api/login`, `POST /api/logout`,
`GET /api/machine`, `POST /api/coins`, `POST /api/purchase`, `POST /api/refund`,
`POST /api/restock`. Send `Accept-Language` (or `?locale=`) for one of the four
locales; errors are `{ "error": "localized message" }`.

Catalog commands (from repository root):

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
go run ./cmd/ain --root examples/vue check
go run ./cmd/ain --root examples/vue scan
go run ./cmd/ain --root examples/vue generate
go run ./cmd/ain --root examples/vue update   # refresh generated outputs + locations.sqlite
go run ./cmd/ain --root examples/vue locations
```

## Verified stack (latest stable tested)

Vue 3.5.48, Vite 8.4.6, @vitejs/plugin-vue 6.1.2, TypeScript 6.0.3,
vue-tsc 3.4.5, Go 1.27.5, Gin 1.13.0; built on Node.js 26.15.1 / npm 11.21.3;
tested in `en-US`, `zh-CN`, `es-ES`, `ja-JP`. `npm run build` runs strict
`vue-tsc --noEmit` before Vite bundling; TypeScript stays on 6.x because
`vue-tsc` 3.4.5's `@volar/typescript` requires `typescript <7`.

Generated ai18n outputs (`backend/i18n/messages_gen.go`, `frontend/src/i18n/messages.ts`, `backend/i18n/generated/locales/*.json`) are untracked; run `go run ./cmd/ain --root examples/vue generate` after cloning. The location index (`backend/i18n/locations.sqlite`) is created by `go run ./cmd/ain --root examples/vue update`.

## Cleanup after testing

The repository keeps only source files (`package.json`/`go.mod`); remove installed/built outputs before committing:

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
rm -rf examples/vue/frontend/node_modules examples/vue/frontend/dist \
  examples/vue/frontend/package-lock.json
```

`.gitignore` excludes `examples/**/node_modules/`, `examples/**/dist/`,
`.venv/`, `.angular/` and Python caches.

Generated ai18n outputs are untracked; run `go run ./cmd/ain --root examples/vue generate` after cloning.
