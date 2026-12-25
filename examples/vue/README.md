# ai18n Vue + Go example

A standalone **Go backend + Vue 3 frontend** example using the default seed
`ai18n`, primary locale `en-US`, and translations for `fr-FR`, `it-IT`,
`ja-JP`, `ko-KR`, and `zh-CN`.

## Layout

```text
examples/vue/
  ai18n.yaml                             # auto-discovered YAML config (Go + Vue targets)
  backend/
    i18n/
      manifest.json                      # tags, sources, and seed ("ai18n")
      locales/*.json                     # translated tag maps
      locations.sqlite                   # SQLite variable-location index (line + byte offsets)
      i18n.go                            # minimal Go runtime: M(), Translate(), Normalize()
      i18n_test.go                       # Go runtime tests
      messages_gen.go                    # generated MessageKey variables (do not edit)
    server/handler.go                    # Go handler using i18n.M(i18n.M_EN_...)
  frontend/
    src/
      i18n/messages.ts                   # generated Vue module (createI18n/provideI18n/useI18n + constants)
      App.vue                            # provider component (provideI18n)
      Content.vue                        # child consumer (useI18n)
  README.md
```

## Run

```bash
# from the repository root
go run ./cmd/ai18n --root examples/vue check
go run ./cmd/ai18n --root examples/vue locations
go test ./examples/vue/...

# add a message with translations (both Go and Vue outputs refresh)
go run ./cmd/ai18n --root examples/vue add "Payment failed" \
  --translation zh-CN="支付失败" \
  --translation ja-JP="支払いに失敗しました" \
  --translation fr-FR="Le paiement a échoué"
go run ./cmd/ai18n --root examples/vue check
```

The Vue frontend imports locale JSON from `backend/i18n/locales/`; the Go
backend embeds its own copy of `manifest.json` and `locales/*.json` through
`//go:embed`. See [`../../docs/integration.md`](../../docs/integration.md),
[`../../docs/codegen.md`](../../docs/codegen.md), and
[`../../docs/frameworks.md`](../../docs/frameworks.md) (Gin, net/http, Echo,
Fiber, Chi) for production wiring.
