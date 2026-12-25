# ai18n Angular + JavaScript (Node.js) example

A standalone **JavaScript/Node.js backend + Angular frontend** example using
the default seed `ai18n`, primary locale `en-US`, and translations for
`fr-FR`, `it-IT`, `ja-JP`, `ko-KR`, and `zh-CN`.

## Layout

```text
examples/angular/
  ai18n.yaml                             # auto-discovered YAML config (JavaScript + Angular targets)
  backend/
    i18n/
      manifest.json                      # tags, sources, and seed ("ai18n")
      locales/*.json                     # translated tag maps
      locations.sqlite                   # SQLite variable-location index (line + byte offsets)
    server/
      messages.mjs                       # generated ESM constants (do not edit)
      runtime.mjs                        # shared loader/translator: normalizeLocale(), translate()
      app.mjs                            # Node.js HTTP backend (node:http) using generated constants
      test.mjs                           # Node.js runtime + HTTP handler tests (node:test)
  frontend/
    src/
      i18n/messages.ts                   # generated Angular module (@Injectable I18nService + constants)
      app.component.ts                   # Angular standalone component using I18nService
  README.md
```

## Run

```bash
# from the repository root
go run ./cmd/ai18n --root examples/angular check
go run ./cmd/ai18n --root examples/angular locations
node --test examples/angular/backend/server/test.mjs

# optional: start the Node.js backend on http://localhost:3000
PORT=3000 node examples/angular/backend/server/app.mjs
curl -H 'Accept-Language: zh-CN' 'http://localhost:3000/api/summary?name=Ada'

# add a message with translations (JavaScript and Angular outputs refresh)
go run ./cmd/ai18n --root examples/angular add "Payment failed" \
  --translation zh-CN="支付失败" \
  --translation ja-JP="支払いに失敗しました" \
  --translation fr-FR="Le paiement a échoué"
go run ./cmd/ai18n --root examples/angular check
```

`locations.sqlite` is the SQLite location index; because v1.0.0 populates it
from Go source references and this example has a Node.js backend, it contains
no rows (the file is still initialized and refreshed by `ai18n update`).
`app.mjs` uses only Node.js built-ins (`node:http`, `node:fs`, `node:path`) so
the example runs without installing dependencies. Express, Fastify, and NestJS
mount the same generated `messages.mjs` constants and `translate()` helper in
their route handlers; see [`../../docs/frameworks.md`](../../docs/frameworks.md)
for drop-in adapter snippets. The Angular frontend imports locale JSON from
`backend/i18n/locales/` and configures the generated `I18nService`. See
[`../../docs/codegen.md`](../../docs/codegen.md) and
[`../../docs/integration.md`](../../docs/integration.md) for details.
