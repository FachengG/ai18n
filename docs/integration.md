# End-to-end integration

One catalog connects every backend and frontend: same manifest, same locale
JSON, same stable tags, and one `ai18n check` gate. The repository pairs **Go
+ Vue**, **Python + React**, and **JavaScript/Node.js + Angular** in runnable
examples under [`../examples/`](../examples/README.md). This guide shows the
complete Go runtime, Gin and `net/http` handlers, React/Vue/Angular
provider/consumer examples, and real-project workflow and CI patterns.

Tag values below come from the built-in stable default seed `ai18n`. See
[`configuration.md`](configuration.md) for config discovery and
[`codegen.md`](codegen.md) for generated file shapes.

## One config for Go + React + Vue

Use one config file (`.ai18n.json` or an auto-discovered YAML file) to connect
the backend and both frontends:

```json
{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "backend/i18n/messages_gen.go",
  "generate": [
    { "language": "react", "output": "frontend/src/i18n/messages.ts" },
    { "language": "vue", "output": "frontend/src/i18n/messages.ts" }
  ]
}
```

Add or update a message once; `ai18n add`, `ai18n update`, and `ai18n generate`
refresh the Go `MessageKey` file and both frontend modules. `ai18n check` fails
if any of them is stale. Add project `ignore` patterns or `.ai18nignore` /
`ai18nIgnore` files when generated, protocol, or vendor paths should stay out
of Go source discovery, the SQLite index, `watch`, and `scan` (see
[`configuration.md`](configuration.md#ignore-rules)).

### Go runtime glue

The default `go_output` file defines typed `MessageKey` variables in
`package i18n`. Put runtime glue in the same package, embedding the manifest
and locale JSON files next to it:

```go
// backend/i18n/i18n.go
package i18n

import (
	"embed"
	"encoding/json"
	"path/filepath"
	"strings"
)

//go:embed manifest.json locales/*.json
var catalogFS embed.FS

// MessageKey identifies a generated catalog message. Values come only from
// generated M_* variables, so raw or renamed strings fail to compile.
type MessageKey struct{ source string }

// M returns the primary-language canonical source text for a generated key.
func M(key MessageKey) string { return key.source }

type manifestDoc struct {
	SourceLocale string `json:"source_locale"`
	Messages     []struct {
		Tag    string `json:"tag"`
		Source string `json:"source"`
	} `json:"messages"`
}

var (
	sourceLocale string
	tagBySource  = map[string]string{}
	locales      = map[string]map[string]string{}
	localeNames  []string
)

func init() {
	raw, err := catalogFS.ReadFile("manifest.json")
	if err != nil {
		panic(err)
	}
	var doc manifestDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		panic(err)
	}
	sourceLocale = doc.SourceLocale
	for _, msg := range doc.Messages {
		tagBySource[msg.Source] = msg.Tag
	}
	entries, err := catalogFS.ReadDir("locales")
	if err != nil {
		panic(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".json")
		raw, err := catalogFS.ReadFile("locales/" + entry.Name())
		if err != nil {
			panic(err)
		}
		var messages map[string]string
		if err := json.Unmarshal(raw, &messages); err != nil {
			panic(err)
		}
		locales[name] = messages
		localeNames = append(localeNames, name)
	}
}

// SourceLocale returns the catalog's primary locale.
func SourceLocale() string { return sourceLocale }

// Locales returns the available locale tags.
func Locales() []string { return append([]string(nil), localeNames...) }

// Normalize maps an Accept-Language header or account locale to a catalog
// locale, falling back to the primary locale.
func Normalize(requested string) string {
	requested = strings.TrimSpace(requested)
	if comma := strings.IndexByte(requested, ','); comma >= 0 {
		requested = requested[:comma]
	}
	if semi := strings.IndexByte(requested, ';'); semi >= 0 {
		requested = requested[:semi]
	}
	requested = strings.TrimSpace(strings.ReplaceAll(requested, "_", "-"))
	if _, ok := locales[requested]; ok {
		return requested
	}
	lower := strings.ToLower(requested)
	for name := range locales {
		if strings.ToLower(name) == lower {
			return name
		}
	}
	base := strings.SplitN(lower, "-", 2)[0]
	if base != "" {
		for _, name := range localeNames {
			if strings.HasPrefix(strings.ToLower(name), base+"-") {
				return name
			}
		}
	}
	return sourceLocale
}

// Translate localizes a canonical source message for locale, typically called
// as i18n.Translate(locale, i18n.M(i18n.M_EN_...)). Unknown locales and missing
// translations fall back to the primary locale, then to the source text.
func Translate(locale, source string) string {
	locale = Normalize(locale)
	tag, ok := tagBySource[source]
	if !ok {
		return source // runtime-assembled string, not a catalog message
	}
	if text := locales[locale][tag]; text != "" {
		return text
	}
	if text := locales[sourceLocale][tag]; text != "" {
		return text
	}
	return source
}

// Catalog returns the tag -> translation map for a locale. React and Vue
// consume the same maps.
func Catalog(locale string) map[string]string {
	return locales[Normalize(locale)]
}
```

The committed reference runtime is
[`examples/vue/backend/i18n/i18n.go`](../examples/vue/backend/i18n/i18n.go)
with tests in
[`examples/vue/backend/i18n/i18n_test.go`](../examples/vue/backend/i18n/i18n_test.go).

### Gin handlers

```go
package main

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"example.com/app/backend/i18n"
)

func main() {
	r := gin.Default()

	// React and Vue fetch the same tag -> text maps the Go backend uses.
	r.GET("/api/i18n/:locale", func(c *gin.Context) {
		c.JSON(http.StatusOK, i18n.Catalog(c.Param("locale")))
	})

	r.GET("/loans/repay", func(c *gin.Context) {
		lang := c.GetHeader("Accept-Language")
		c.JSON(http.StatusOK, gin.H{
			"message": i18n.Translate(lang, i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj)),
		})
	})

	_ = r.Run()
}

func greet(lang, name string) string {
	text := i18n.Translate(lang, i18n.M(i18n.M_EN_welcome_name__JF34))
	return strings.ReplaceAll(text, "{name}", name)
}
```

### `net/http` handlers

Standard-library servers use the same glue:

```go
package main

import (
	"encoding/json"
	"net/http"
	"strings"

	"example.com/app/backend/i18n"
)

func main() {
	http.HandleFunc("/api/i18n/", func(w http.ResponseWriter, r *http.Request) {
		locale := strings.TrimPrefix(r.URL.Path, "/api/i18n/")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(i18n.Catalog(locale))
	})

	http.HandleFunc("/loans/repay", func(w http.ResponseWriter, r *http.Request) {
		lang := r.Header.Get("Accept-Language")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"message": i18n.Translate(lang, i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj)),
		})
	})

	_ = http.ListenAndServe(":8080", nil)
}
```

`ai18n check` scans `go_source_dirs` (default `backend` and `cmd`) and rejects
raw calls such as `i18n.M("Repay Shareholder Loan")` in files that import a
package whose import path is `i18n` or ends in `/i18n`. Always reference the
generated variable. Do not embed translations in Go code; edit locale JSON
through `ai18n set` or table import and the next build picks them up.

## React

`frontend/src/i18n/messages.ts` is generated with constants plus `I18nProvider`,
`useI18n`, and `LocaleCatalogs`. Locale JSON can be imported from the shared
`backend/i18n/locales` directory (adjust paths or add a path alias) or fetched
from `GET /api/i18n/{locale}` at runtime.

```tsx
// frontend/src/App.tsx
import {
  I18nProvider,
  useI18n,
  m_EN_repay_shareholder_loan__DrFj,
  m_EN_welcome_name__JF34,
} from "./i18n/messages";
import enUS from "../../backend/i18n/locales/en-US.json";
import jaJP from "../../backend/i18n/locales/ja-JP.json";
import koKR from "../../backend/i18n/locales/ko-KR.json";
import zhCN from "../../backend/i18n/locales/zh-CN.json";

const catalogs = { "en-US": enUS, "ja-JP": jaJP, "ko-KR": koKR, "zh-CN": zhCN };

function RepayButton({ name }: { name: string }) {
  const { t } = useI18n();
  return (
    <button title={t(m_EN_welcome_name__JF34, { name })}>
      {t(m_EN_repay_shareholder_loan__DrFj)}
    </button>
  );
}

export function App({ locale }: { locale: string }) {
  return (
    <I18nProvider locale={locale} catalogs={catalogs} fallbackLocale="en-US">
      <RepayButton name="Alice" />
    </I18nProvider>
  );
}
```

`t(tag, params?)` looks up the tag in the active locale, falls back to
`fallbackLocale` (default: the catalog's `source_locale`), and interpolates
`{name}` placeholders. For right-to-left locales such as `ar`, `he`, `fa`, or
`ur`, set the document direction in your app shell:

```tsx
const rtl = new Set(["ar", "he", "fa", "ur"]);
document.documentElement.lang = locale;
document.documentElement.dir = rtl.has(locale.split("-")[0]) ? "rtl" : "ltr";
```

The generated module needs `react` installed; enable `resolveJsonModule` or
use a bundler that imports JSON. If you do not want to rebuild the frontend for
every translation fix, fetch `/api/i18n/{locale}` from the Go backend and pass
the fetched map into `I18nProvider` instead of importing JSON.

The committed React usage is
[`examples/react/frontend/src/App.tsx`](../examples/react/frontend/src/App.tsx).

## Vue

`frontend/src/i18n/messages.ts` is generated with constants plus `createI18n`,
`provideI18n`, `useI18n`, and `I18nInjectionKey`. The generated context is a
plain object, so when the locale changes, recreate it by re-keying the provider
component (or wrap it in your own reactive layer).

```vue
<!-- frontend/src/AdminI18nProvider.vue -->
<script setup lang="ts">
import { createI18n, provideI18n } from "./i18n/messages";
import enUS from "../../backend/i18n/locales/en-US.json";
import jaJP from "../../backend/i18n/locales/ja-JP.json";
import koKR from "../../backend/i18n/locales/ko-KR.json";
import zhCN from "../../backend/i18n/locales/zh-CN.json";

const props = defineProps<{ locale: string }>();
const catalogs = { "en-US": enUS, "ja-JP": jaJP, "ko-KR": koKR, "zh-CN": zhCN };
provideI18n(createI18n(props.locale, catalogs, "en-US"));
</script>

<template>
  <slot />
</template>
```

```vue
<!-- frontend/src/App.vue -->
<script setup lang="ts">
import AdminI18nProvider from "./AdminI18nProvider.vue";
import RepayButton from "./RepayButton.vue";

defineProps<{ locale: string }>();
</script>

<template>
  <AdminI18nProvider :key="locale" :locale="locale">
    <RepayButton name="Alice" />
  </AdminI18nProvider>
</template>
```

```vue
<!-- frontend/src/RepayButton.vue -->
<script setup lang="ts">
import { useI18n, m_EN_repay_shareholder_loan__DrFj, m_EN_welcome_name__JF34 } from "./i18n/messages";

defineProps<{ name: string }>();
const { t } = useI18n();
</script>

<template>
  <button :title="t(m_EN_welcome_name__JF34, { name })">
    {{ t(m_EN_repay_shareholder_loan__DrFj) }}
  </button>
</template>
```

The committed Vue usage is
[`examples/vue/frontend/src/App.vue`](../examples/vue/frontend/src/App.vue) and
[`examples/vue/frontend/src/Content.vue`](../examples/vue/frontend/src/Content.vue).

## Fully linked single source of truth

- `manifest.json` owns the seed, primary locale, and tag-to-source mapping;
  `locales/<locale>.json` owns the translations. Neither frontend nor backend
  keeps a private copy.
- Go `MessageKey` variables (`M_EN_*`), React/Vue/Angular lowercase constants
  (`m_EN_*`), and the generated modules all hold the same tag (`m_DrFj`,
  `m_JF34`) and are regenerated from the same manifest.
- `ai18n add`/`ai18n update` refresh all targets from the catalog;
  `ai18n check` fails if any generated file is missing or stale, if a locale is
  incomplete, if format verbs or `{placeholders}` differ, or if a Go source file
  calls `i18n.M("literal")`.
- `ai18n update` incrementally refreshes the SQLite variable-location index
  (`backend/i18n/locations.sqlite`: files whose size and nanosecond mtime
  match `indexed_files` reuse stored rows without reading content; otherwise
  SHA-256 keeps rows for metadata-only changes or re-parses changed/new
  files), so `ai18n locations` can jump from a message to every `file:line` and
  0-based `start_byte`/`end_byte` selector range where the backend or frontend
  uses its variable. `ai18n watch` polls Go source metadata (path, size,
  nanosecond mtime) and runs the same incremental update whenever it changes.
- `ai18n scan` reports remaining raw `i18n.M("literal")` calls as errors and
  suspected hardcoded UI/error copy as warnings; `ai18n scan --strict` gates CI
  on warnings too. Reviewable artifacts (manifest, locale JSON, generated
  interfaces, tables, index) stay in one directory set for human review.
- Fix a message once in the catalog and run `ai18n update`; Go, React, Vue, and
  every locale stay in sync.

## Real-world integration patterns

These patterns match how production Go + React/Vue services use the catalog in
practice.

### Wrap the pinned binary once

Keep a repository script so every developer, CI job, and agent invokes the same
pinned version and never relies on an ambient install:

```bash
#!/usr/bin/env bash
# scripts/ai18n.sh — pinned ai18n wrapper (run from the repo root)
set -euo pipefail
VERSION="${AI18N_VERSION:-1.0.0}"
BIN="${AI18N_BIN:-$PWD/.tools/ai18n-${VERSION}}"
if [[ ! -x "$BIN" ]]; then
  mkdir -p "$(dirname "$BIN")"
  case "$(uname -s)-$(uname -m)" in
    Linux-x86_64)   asset="ai18n-linux-amd64" ;;
    Linux-aarch64)  asset="ai18n-linux-arm64" ;;
    Linux-armv7l)   asset="ai18n-linux-armv7" ;;
    Linux-i386|Linux-i686) asset="ai18n-linux-386" ;;
    Darwin-arm64)   asset="ai18n-darwin-arm64" ;;
    Darwin-x86_64)  asset="ai18n-darwin-amd64" ;;
    FreeBSD-amd64)  asset="ai18n-freebsd-amd64" ;;
    *) echo "unsupported platform; install ai18n from GitHub Releases or build from source with Go 1.27+" >&2; exit 1 ;;
  esac
  curl -fsSL -o "$BIN" "https://github.com/FachengG/ai18n/releases/download/v${VERSION}/${asset}"
  chmod +x "$BIN"
fi
exec "$BIN" "$@"
```

Use it everywhere: `scripts/ai18n.sh check`, `scripts/ai18n.sh add ...`,
`scripts/ai18n.sh export translations.csv`. Add `.tools/` to `.gitignore`.

On an uncovered CPU/OS or when policy forbids downloading binaries, compile
from source with Go 1.27+:

```bash
go install github.com/FachengG/ai18n/cmd/ai18n@v1.0.0
# or
git clone https://github.com/FachengG/ai18n.git && cd ai18n && make build
# or cross-compile
CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go build -trimpath -o ai18n ./cmd/ai18n
```

### Gate CI and builds on `check`

Production repos wire the check into fail-closed scripts (`check.sh`,
`test.sh`, `dev-build.sh`, `rebuild.sh`, `e2e.sh`) and container build stages
(`Containerfile`), so a stale locale, generated file, or raw literal fails
before compilation/packaging:

```bash
#!/usr/bin/env bash
# scripts/check.sh — fail-closed catalog gate
set -euo pipefail
scripts/ai18n.sh check
go test ./...
```

```dockerfile
# Containerfile: fail fast before building the app binary
FROM golang:1.27 AS build
WORKDIR /src
COPY . .
RUN go run github.com/FachengG/ai18n/cmd/ai18n@v1.0.0 check && go build -o /out/app ./cmd/server
```

If you ship the binary via `curl` in CI, pin a release tag and verify
`checksums.txt` when your pipeline policy requires it. For machine-readable
output, use `ai18n check --json` and `ai18n missing --json`.

A GitHub Actions step using the release binary:

```yaml
- name: Validate ai18n catalog
  run: |
    curl -fsSL -o ai18n https://github.com/FachengG/ai18n/releases/latest/download/ai18n-linux-amd64
    chmod +x ai18n
    ./ai18n check
```

Commit the config file, `manifest.json`, every `locales/<locale>.json`, and
all generated interfaces. The repository's own CI runs `gofmt -l .`,
`go vet ./...`, `go test -race -cover ./...`, a build, golangci-lint, and the
`make example-check` (which runs `ai18n check` on every example plus the Go,
Python, and Node tests).

### Translate at the backend response boundary

Go handlers should never localize inside business logic or embed translated
strings as literals. Keep generated `MessageKey` variables in domain/error
code and translate when rendering the response, choosing the locale from
`Accept-Language` or the account/user preference and falling back to the
primary locale:

```go
func LoanNotice(locale string) string {
    return i18n.Translate(locale, i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj))
}
```

The committed Go example is
[`examples/vue/backend/server/handler.go`](../examples/vue/backend/server/handler.go).
The translator normalizes the requested locale (for example
`zh-CN,zh;q=0.9`), falls back to the primary locale, then to the source text.
For placeholder strings, localize first and substitute afterward:

```go
text := i18n.Translate(locale, i18n.M(i18n.M_EN_welcome_name__JF34))
return strings.ReplaceAll(text, "{name}", name)
```

### Share the same locale JSON

Configure React and Vue targets in the YAML/JSON config; the generated modules
hold only stable tags and rendering helpers, while the locale JSON maps tags
to text. Frontends can import the shared `locales/*.json` at build time or
fetch the same maps from the Go backend (`GET /api/i18n/{locale}`). Both sides
then render the same tag with the same translation.

- React uses `I18nProvider`/`useI18n`; `fallbackLocale` defaults to the
  catalog `source_locale`.
- Vue uses `createI18n`/`provideI18n`/`useI18n`; recreate the provider (for
  example `:key="locale"`) when the locale changes.
- Protect any locale-serving API route with your normal authentication and
  caching rules; only publish the translation maps you intend clients to read.

### Daily workflow

| Goal | Command |
| --- | --- |
| Add a canonical message + translations + regenerate every configured interface | `ai18n add "Invoice overdue" --translation zh-CN="发票已逾期" --translation ja-JP="請求書の期限が切れています" --translation ko-KR="청구서가 연체되었습니다"` |
| Modify one translation by source text | `ai18n set fr-FR --source "Invoice overdue" --text "Facture en retard."` |
| Modify many translations (spreadsheet or AI agent) | `ai18n export translations.csv` → edit → `ai18n import translations.csv` |
| Refresh reference locations, incrementally refresh the SQLite location index, scaffold missing tags in existing locales, and regenerate all configured interfaces | `ai18n update` |
| Watch Go sources and run the incremental refresh automatically when metadata changes | `ai18n watch` (`--interval <duration>`, `--once`) |
| Regenerate all configured interfaces | `ai18n generate` |
| Validate everything (fail-closed) | `ai18n check` (or `ai18n check --json`) |
| Find remaining hardcoded copy (errors always fail; `--strict` fails warnings too) | `ai18n scan` (or `ai18n scan --json`) |
| Jump to every `file:line` + byte range using a message variable/source | `ai18n locations --source "<text>"` (or `--tag`/`--variable`/`--file`, `--json`) |

Local loop after adding code references or messages:

```bash
ai18n add "New message" --translation ja-JP="新しいメッセージ"   # assigns tag, scaffolds locales, refreshes generated files
# use the printed variable in source code
ai18n update                  # refresh manifest locations, SQLite index, and generated files
ai18n watch                   # optional: refresh incrementally while editing Go code
ai18n check                   # fail closed on any inconsistency
ai18n scan                    # find remaining hardcoded copy (add --strict to gate warnings)
ai18n locations --source "New message"   # jump to file:line + byte-offset references
```

Add or change source messages with `ai18n add`/`ai18n update`, translate with
`ai18n set` or export/edit/import, regenerate with `ai18n add`/`ai18n
update`/`ai18n generate`, and keep `ai18n watch` running while editing Go
sources so the index and generated files refresh incrementally (watch polls
source metadata). Commit the
catalog, locale files, and generated interfaces together. CI verifies with
`ai18n check`. When a release is cut, the same catalog and generated files are
part of the reviewed change set.

**Adding a language.** Run `ai18n new-locale es-ES` (or let
`ai18n add --translation es-ES="..."` create it), fill translations with
`ai18n set`, `ai18n export`/`import`, or the interactive prompt, then run
`ai18n update && ai18n check`. The locale file is scaffolded with every
manifest tag, so completeness is enforced immediately.

**Changing or adding statements.** New canonical text goes through `ai18n add`
so it gets a stable tag and readable variable; translations for existing
canonical text are changed with `ai18n set` (single) or a table round-trip
(bulk). Changing a source text means adding the new text (which gets a new tag
and variable) rather than mutating the old entry. Treat old tags as retired
once their references are removed (their manifest `locations` become empty and
`ai18n check` counts them under `unused_entries`).

Never edit the manifest seed, tags, or generated files by hand; edit locale
files through `ai18n set` or `ai18n import`. Use `ai18n check --json` and
`ai18n missing --json` when a script or agent needs machine-readable output.

## Reference projects

The three committed, CI-checked examples cover three frontends and three
backend families; each keeps its catalog in `backend/i18n/` and UI code in
`frontend/`, uses YAML config, the default seed `ai18n`, and six locales
(`en-US`, `fr-FR`, `it-IT`, `ja-JP`, `ko-KR`, `zh-CN`):

- [`examples/vue/`](../examples/vue/README.md) — Go backend + Vue 3 frontend
  (`MessageKey` variables, `createI18n`/`provideI18n`/`useI18n`).
- [`examples/react/`](../examples/react/README.md) — Python backend
  (Flask/FastAPI/Django adapters) + React frontend (`I18nProvider`/`useI18n`).
- [`examples/angular/`](../examples/angular/README.md) — JavaScript/Node.js
  backend (`node:http`) + Angular frontend (`@Injectable` `I18nService`).

From the repository root:

```bash
make example-check   # ai18n check on all three + Go, Python unittest, Node tests

go run ./cmd/ai18n --root examples/vue check
go test ./examples/vue/...
PYTHONPATH=examples/react/backend python3 -m unittest discover -s examples/react/backend/tests
node --test examples/angular/backend/server/test.mjs
```

`examples/vue/backend/i18n/locations.sqlite` and the other examples commit
prebuilt location indexes with `line` plus `start_byte`/`end_byte` offsets;
`ai18n --root examples/vue locations` prints them.

## Related documentation

- [`configuration.md`](configuration.md) — config discovery and schema.
- [`cli.md`](cli.md) — commands, flags, JSON reports, troubleshooting.
- [`codegen.md`](codegen.md) — generated interfaces and helpers.
- [`translation-tables.md`](translation-tables.md) — CSV/TSV workflow.
- [`technical.md`](technical.md) — algorithm, validation, library API,
  packaging.
- [`../TUTORIAL.md`](../TUTORIAL.md) — per-language walkthroughs.
- [`../README.md`](../README.md) — overview and quick start.
