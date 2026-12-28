# Examples

Runnable full-stack **Mini Vending** applications (landing page, sign-in,
post-login in-memory vending machine) plus a multilingual **Markdown README**
template example. No database: state lives in memory and resets on restart.
Each app uses the default seed `ai18n` and the same four locales: `en-US`
(source), `zh-CN`, `es-ES`, `ja-JP`.

| Example | Backend | Frontend / output | Highlights |
| --- | --- | --- | --- |
| [`vue/`](vue/README.md) | Go 1.27 + Gin 1.13 | Vue 3.5 + Vite 8 | Mini Vending app, generated `MessageKey` variables in Go and Vue (`EN_<UNID>_<slug>`), `go_runtime`-style catalog, 87 keyed messages, localized errors/logs |
| [`react/`](react/README.md) | Python 3.14 + Flask 3.1 | React 19 + Vite 8 | Mini Vending app, generated Python/TS constants on both sides, shared `runtime.py`, `.i18n` locale sources + generated JSON, localized errors/logs |
| [`angular/`](angular/README.md) | Node.js 26 + Express 5.3 | Angular 22 | Mini Vending app, generated ESM/Angular constants on both sides, `I18nService`, `.i18n` locale sources + generated JSON, localized errors/logs |
| [`readme/`](readme/README.md) | — (Markdown templates) | Markdown files | Dogfoods ai18n on the repository READMEs themselves: five locales, granular plain-text catalog + glossary terms, full Markdown/HTML templates (root + localized), generated actual `README.md` + `docs/readme/README.*.md` |

The three app examples share the same product/API/catalog specification,
four locales, and text coverage (headings, labels, placeholders, quotes,
literal `%`, error paths, info/warn logs, empty states, accessibility labels).
Backend and frontend both import the generated message variables/constants and
resolve the same catalog keys; API errors and success messages are localized
by the backend from those generated identifiers and rendered by the frontend.
After the catalog loads, all runtime UI copy comes from the catalog; the
pre-catalog bootstrap/load-error fallback strings in `vue/frontend/src/main.ts`,
`react/frontend/src/main.tsx`, and `angular/frontend/src/app/app.ts` are
hardcoded English marked `// ai18n-ignore`.
Exact tested library versions are recorded in each example README and in
[`../docs/design.md`](../docs/design.md) (plus localized design docs).

## Checks and tests

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
# from the repository root
make example-check          # generate/check + backend unit tests
make example-matrix         # + scan --strict, README links
make example-matrix-full    # + npm/pip dependency installs + frontend builds + HTTP tests
make example-matrix-upgrade # same as full + refreshes Vue Go module pins (rollback on failure)
# or individually
go run ./cmd/ain --root examples/vue check
go run ./cmd/ain --root examples/react check
go run ./cmd/ain --root examples/angular check
(cd examples/vue/backend && go test ./...)
PYTHONPATH=examples/react/backend python3 -m unittest discover -s examples/react/backend/tests
node --test examples/angular/backend/server/test.mjs
```

`make example-matrix-full` (`scripts/ai/example_matrix.sh --with-deps`) installs
dependencies inside each example only for the run (isolated `node_modules` /
`.venv`), runs Vue/React/Angular production builds and full Flask/Express test
suites, then removes the temporary dependency/build paths.
`make example-matrix-upgrade` additionally runs `--upgrade` to refresh the Vue
backend Go module pins first (restored on failure); see the script header for
flags. For the app and readme examples, source, config, locale, manifest, and
README files (for example `package.json`, `requirements.txt`, `go.mod`,
`go.sum`, `ai18n.yaml`, `manifest.json`, `locales/all.i18n`, `preview.mjs`,
and backend/frontend sources) are committed; installed dependencies and build
caches (`node_modules/`, `.venv/`, `.angular/`, `.vite/`, `dist/`,
`__pycache__/`), lockfiles (`package-lock.json`), and generated outputs
(ai18n interfaces, JSON locales, and `locations.sqlite`) are ignored.
The `examples/readme` generated README files are tracked products and verified
by `check` before regeneration. See each example README for install/build/
cleanup commands.
