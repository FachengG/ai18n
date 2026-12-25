# ai18n React + Python example

A standalone **Python backend + React frontend** example using the default seed
`ai18n`, primary locale `en-US`, and translations for `fr-FR`, `it-IT`,
`ja-JP`, `ko-KR`, and `zh-CN`.

## Layout

```text
examples/react/
  ai18n.yaml                             # auto-discovered YAML config (Python + React targets)
  backend/
    i18n/
      manifest.json                      # tags, sources, and seed ("ai18n")
      locales/*.json                     # translated tag maps
      locations.sqlite                   # SQLite variable-location index (line + byte offsets)
    app/i18n/
      messages.py                        # generated Python constants (do not edit)
      runtime.py                         # shared loader/translator: normalize(), translate()
    flask_app.py                         # Flask adapter using generated m_EN_* constants
    fastapi_app.py                       # FastAPI adapter using generated m_EN_* constants
    django_views.py                      # Django view adapter using generated m_EN_* constants
    tests/test_runtime.py                # Python runtime + generated constants tests
  frontend/
    src/
      i18n/messages.ts                   # generated React module (I18nProvider/useI18n + constants)
      App.tsx                            # React provider + consumer example
  README.md
```

## Run

```bash
# from the repository root
go run ./cmd/ai18n --root examples/react check
go run ./cmd/ai18n --root examples/react locations
PYTHONPATH=examples/react/backend python3 -m unittest discover \
  -s examples/react/backend/tests -v

# add a message with translations (Python and React outputs refresh)
go run ./cmd/ai18n --root examples/react add "Payment failed" \
  --translation zh-CN="支付失败" \
  --translation ja-JP="支払いに失敗しました" \
  --translation fr-FR="Le paiement a échoué"
go run ./cmd/ai18n --root examples/react check
```

`locations.sqlite` is the SQLite location index; because v1.0.x populates it
from Go source references and this example has a Python backend, it contains
no rows (the file is still initialized and refreshed by `ai18n update`).
`runtime.py` reads `backend/i18n/locales/{locale}.json`, normalizes
`Accept-Language` values (e.g. `zh-CN,zh;q=0.9` → `zh-CN`), falls back to the
primary locale for unsupported locales, and then to the tag itself. The Flask,
FastAPI, and Django adapter files show how to pass the request locale and
generated message constant at the HTTP boundary; install the corresponding
framework package only when you run those adapters. The React frontend imports
locale JSON from `backend/i18n/locales/` (or fetches the same payload from the
Python backend). See [`../../docs/frameworks.md`](../../docs/frameworks.md),
[`../../docs/integration.md`](../../docs/integration.md), and
[`../../docs/codegen.md`](../../docs/codegen.md).
