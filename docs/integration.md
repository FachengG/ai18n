# End-to-end integration

One catalog connects every backend and frontend: same manifest, same locale
JSON, same stable tags, and one `ain check` gate. The repository pairs **Go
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

Add or update a message once; `ain add`, `ain set`, `ain update`, and
`ain generate` refresh the Go `MessageKey` file and configured frontend
modules. `ain check` fails
if any of them is stale. Add project `ignore` patterns or `.ai18nignore` /
`ai18nIgnore` files when generated, protocol, or vendor paths should stay out
of Go source discovery, the SQLite index, `watch`, and `scan` (see
[`configuration.md`](configuration.md#ignore-rules)).

### Go runtime glue

Two supported patterns:

1. **Generated `go_runtime` target (recommended for new/refactored projects).**
   Configure it in `.ai18n.yaml`/JSON and let ai18n emit a self-contained
   package with inline manifest/locale data:

   ```yaml
   generate:
     - language: go_runtime
       output: backend/i18n/runtime_gen.go
       package: i18n
       message_scope: backend   # optional strict filter: only backend/shared data is embedded
   ```

   The generated package exports `SourceLocale`, `Locales`, `Messages`,
   `Normalize`, `MessageKey`, `M`, `Text`, `TKey`, `TranslateMessage`,
   `Translate`, `TranslateTag`, `TranslateKey`, `TranslateForScope`,
   `Catalog`, `CatalogForScope`, `CatalogKeyed`, `CatalogSHA256`,
   `CatalogForScopeSHA256`, `ServerContractVersion`/`ContractVersion`,
   `Interpolate`, and `T`. Use `i18n.Translate(locale,
   i18n.M(i18n.EN_DrFj_repay_shareholder_loan))` or `TranslateKey` /
   `TKey`; `M(...)` returns the exact stable tag so duplicate source texts
   never collide. `CatalogForScope(locale, "backend")` is strict (unset scope
   excluded); `TranslateForScope(locale, "backend", value)` resolves a
   duplicate source/key/tag against backend/shared messages first.
   `ServerContractVersion("backend")` / `CatalogSHA256(locale)` provide stable
   hashes for server contract/signing checks.

2. **Manual glue over `go_output` (for custom pattern/fragment/label runtimes).**
   The default `go_output` file defines typed `MessageKey{source, tag}`
   variables in `package i18n`; set `go_output_scope` / `go_output_namespace`
   in the config to emit only backend (or another filtered) subset if you do
   not want frontend variables in the Go file. Keep custom translators as a
   thin adapter over the generated catalog instead of rewriting them in the
   generator:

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
   // generated EN_<UNID>_<slug> variables, so raw or renamed strings fail to compile.
   type MessageKey struct {
   	source string
   	tag    string
   }

   // M returns the stable tag for a generated key (duplicate-source safe).
   func M(key MessageKey) string { return key.tag }

   // Text returns the primary-language canonical source text for a generated key.
   func Text(key MessageKey) string { return key.source }

   type manifestDoc struct {
   	SourceLocale string `json:"source_locale"`
   	Messages     []struct {
   		Tag    string `json:"tag"`
   		Source string `json:"source"`
   		Key    string `json:"key"`
   		Scope  string `json:"scope"`
   	} `json:"messages"`
   }

   var (
   	sourceLocale string
   	tagByKey     = map[string]string{}
   	tagBySource  = map[string]string{}
   	sourceByTag  = map[string]string{}
   	scopeByTag   = map[string]string{}
   	knownTags    = map[string]bool{}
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
   		knownTags[msg.Tag] = true
   		sourceByTag[msg.Tag] = msg.Source
   		scopeByTag[msg.Tag] = msg.Scope
   		if msg.Key != "" {
   			tagByKey[msg.Key] = msg.Tag
   		}
   		if prev, ok := tagBySource[msg.Source]; ok && prev != msg.Tag {
   			tagBySource[msg.Source] = "" // ambiguous duplicate source
   		} else if !ok {
   			tagBySource[msg.Source] = msg.Tag
   		}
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

   func SourceLocale() string { return sourceLocale }
   func Locales() []string    { return append([]string(nil), localeNames...) }

   // Normalize maps an Accept-Language/account locale to a catalog locale.
   func Normalize(requested string) string {
   	raw := strings.TrimSpace(strings.SplitN(strings.SplitN(requested, ",", 2)[0], ";", 2)[0])
   	raw = strings.TrimSpace(strings.ReplaceAll(raw, "_", "-"))
   	if _, ok := locales[raw]; ok {
   		return raw
   	}
   	lower := strings.ToLower(raw)
   	for _, name := range localeNames {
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

   func lookup(locale, tag string) string {
   	active := Normalize(locale)
   	if text := locales[active][tag]; text != "" {
   		return text
   	}
   	return locales[sourceLocale][tag]
   }

   // TranslateTag localizes an exact stable tag; missing entries fall back to source.
   func TranslateTag(locale, tag string) string {
   	if !knownTags[tag] {
   		return tag
   	}
   	if text := lookup(locale, tag); text != "" {
   		return text
   	}
   	return tag
   }

   // TranslateKey localizes a semantic key; unknown keys return the key.
   func TranslateKey(locale, key string) string {
   	if tag, ok := tagByKey[key]; ok {
   		return TranslateTag(locale, tag)
   	}
   	return key
   }

   // Translate localizes a tag, semantic key, or unique source text for locale,
   // typically called as i18n.Translate(locale, i18n.M(i18n.EN_...)).
   func Translate(locale, value string) string {
   	tag := ""
   	switch {
   	case knownTags[value]:
   		tag = value
   	case tagByKey[value] != "":
   		tag = tagByKey[value]
   	case tagBySource[value] != "":
   		tag = tagBySource[value]
   	default:
   		return value
   	}
   	if text := lookup(locale, tag); text != "" {
   		return text
   	}
   	return value
   }

   func inScope(tag, scope string) bool {
   	if scope == "" {
   		return true
   	}
   	return scopeByTag[tag] == scope || scopeByTag[tag] == "shared"
   }

   // TranslateForScope resolves a tag, semantic key, or unique source text
   // preferring messages whose scope matches scope or is "shared"; unset-scope
   // messages are excluded when scope is non-empty.
   func TranslateForScope(locale, scope, value string) string {
   	if scope == "" {
   		return Translate(locale, value)
   	}
   	tag := ""
   	if knownTags[value] {
   		tag = value
   	} else if t := tagByKey[value]; t != "" {
   		tag = t
   	}
   	if tag != "" {
   		if !inScope(tag, scope) {
   			return value
   		}
   		if text := lookup(locale, tag); text != "" {
   			return text
   		}
   		return value
   	}
   	match := ""
   	for candidate, source := range sourceByTag {
   		if source != value || !inScope(candidate, scope) {
   			continue
   		}
   		if match != "" && match != candidate {
   			return value // ambiguous duplicate source within scope
   		}
   		match = candidate
   	}
   	if match == "" {
   		return value
   	}
   	if text := lookup(locale, match); text != "" {
   		return text
   	}
   	return value
   }

   // Catalog returns a tag -> translation map for locale (empty active values
   // fall back to the primary locale). React and Vue consume the same maps.
   func Catalog(locale string) map[string]string {
   	out := map[string]string{}
   	for tag, text := range locales[sourceLocale] {
   		out[tag] = text
   	}
   	for tag, text := range locales[Normalize(locale)] {
   		if text != "" {
   			out[tag] = text
   		}
   	}
   	return out
   }
   ```

   Keep custom pattern/fragment/label helpers (`TranslateLabel`,
   `TranslateToken`, formatted fragments, etc.) in this adapter: they can call
   `Catalog(locale)` / `CatalogForScope(locale, "backend")` (or
   `CatalogKeyed(locale)` in `go_runtime`) rather than reimplementing tag
   storage. `go_runtime`'s generated `CatalogForScope` excludes unset-scope
   messages; use `message_scope: backend` on its target so frontend copy is not
   embedded at all.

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
			"message": i18n.Translate(lang, i18n.M(i18n.EN_DrFj_repay_shareholder_loan)),
		})
	})

	_ = r.Run()
}

func greet(lang, name string) string {
	text := i18n.Translate(lang, i18n.M(i18n.EN_JF34_welcome_name))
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
			"message": i18n.Translate(lang, i18n.M(i18n.EN_DrFj_repay_shareholder_loan)),
		})
	})

	_ = http.ListenAndServe(":8080", nil)
}
```

`ain check` scans `go_source_dirs` (default `backend` and `cmd`) and rejects
raw calls such as `i18n.M("Repay Shareholder Loan")` in files that import a
package whose import path is `i18n` or ends in `/i18n`. Always reference the
generated variable. Do not embed translations in Go code; edit locale JSON
through `ain set` or table import and the next build picks them up.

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
  EN_DrFj_repay_shareholder_loan,
  EN_JF34_welcome_name,
} from "./i18n/messages";
import enUS from "../../backend/i18n/locales/en-US.json";
import jaJP from "../../backend/i18n/locales/ja-JP.json";
import koKR from "../../backend/i18n/locales/ko-KR.json";
import zhCN from "../../backend/i18n/locales/zh-CN.json";

const catalogs = { "en-US": enUS, "ja-JP": jaJP, "ko-KR": koKR, "zh-CN": zhCN };

function RepayButton({ name }: { name: string }) {
  const { t } = useI18n();
  return (
    <button title={t(EN_JF34_welcome_name, { name })}>
      {t(EN_DrFj_repay_shareholder_loan)}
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
import { useI18n, EN_DrFj_repay_shareholder_loan, EN_JF34_welcome_name } from "./i18n/messages";

defineProps<{ name: string }>();
const { t } = useI18n();
</script>

<template>
  <button :title="t(EN_JF34_welcome_name, { name })">
    {{ t(EN_DrFj_repay_shareholder_loan) }}
  </button>
</template>
```

For reactive locale switching use `createReactiveI18n` +
`provideReactiveI18n` + `useReactiveI18n` instead of re-keying a plain
provider; `I18nT` accepts `keypath` as a vue-i18n-compatible alias for
`i18nKey`. Injection keys use global `Symbol.for("ai18n")` /
`Symbol.for("ai18n:reactive")`, so separately generated per-namespace Vue
modules interoperate (provider from one module, consumer from another). For
leaner chunks add a `vue_runtime` target and set `runtime_import: "./runtime.js"`
on each namespace `vue` target to re-export the shared runtime instead of
inlining it (TS/Vite also accepts extensionless `./runtime`, but raw Node ESM
needs the explicit `.js`/`.ts` extension). A mechanical `i18n.global` migration wrapper is included as
`createVueI18nCompat`:

```ts
import { createReactiveI18n, createVueI18nCompat } from "./i18n/messages";
const i18n = createVueI18nCompat(createReactiveI18n("en-US", catalogs, "en-US"));
i18n.global.locale.value;          // Ref<string>
i18n.global.t("views.expr.lineSuffix", { p0: 7 });
i18n.global.getLocaleMessage("zh-CN"); // flat tag-keyed catalog map
```

`t(key)` resolves both generated tags and semantic keys. Generated tag
constants use tag-keyed catalogs (`locale_json`); semantic-key call sites can
also use legacy/generated semantic-key-keyed catalogs (`locale_json_keyed`)
through the raw-key fallback. Per-namespace lazy chunks use a `vue` target
per `message_namespace` plus a shared `key_map` target; pass
`{ resolveKey: resolveMessageKey }` from `keyMap.ts` to
`createReactiveI18n`/`createI18n` when one runtime instance resolves keys across
chunks. Use `locale_json_keyed` to emit per-namespace semantic-key-keyed JSON
slices and `namespace_manifest` for a server authorization map with
per-namespace locale slices and hashes.

The committed Vue usage is
[`examples/vue/frontend/src/App.vue`](../examples/vue/frontend/src/App.vue) and
[`examples/vue/frontend/src/Content.vue`](../examples/vue/frontend/src/Content.vue).

### Frontend usage scanning and dynamic keys

Set `frontend_source_dirs: [frontend/src]` so `ain check` validates generated
frontend identifiers (`EN_<UNID>_<slug>`) and semantic calls (`t("key")`,
`te("key")`, `i18n.t("key")`, `messageKeys["key"]`), reports unknown keys with
`file:line`, and skips tests, generated outputs, `_pb.ts`/`_pb.js`, comments,
and ordinary strings. Exact known semantic keys that appear as ordinary string
literals (for example view metadata such as `{ key: "admin.backup.kicker" }`
resolved dynamically through `t(variable)`) are counted as
`frontend_dynamic_usages` and mark the message used, so metadata-driven pages
do not inflate `unused`. The check summary includes `frontend_usages`,
`frontend_dynamic_usages`, `frontend_used`, and `used` whenever
`frontend_source_dirs` is configured. Use `ai18n-ignore` / `ai18n-ignore-file`
or `ignore` patterns for intentionally unreferenced or special files, and
`unused_threshold` / `check --max-unused <n>` to gate dead entries.

For `ain scan`, Vue SFC bound attributes (`:title`, `v-bind:*`, `v-*`,
`@event`, `#slot`, and `.prop` modifiers) and script/style blocks are masked,
so expressions such as `:title="t('access.loading')"` or
`:title="page.title"` are not reported; static literal attributes, JSX/Vue
text nodes, dialogs/toasts, Go error strings, and Python messages still warn.

## Fully linked single source of truth

- `manifest.json` owns the seed, primary locale, and tag-to-source mapping;
  `locales/<locale>.json` owns the translations. Neither frontend nor backend
  keeps a private copy.
- Go `MessageKey` variables (`EN_*`), React/Vue/Angular lowercase constants
  (`EN_*`), and the generated modules all hold the same tag (`DrFj`,
  `JF34`) and are regenerated from the same manifest.
- `ain add`/`ain update` refresh all targets from the catalog;
  `ain check` fails if any generated file is missing or stale, if a locale is
  incomplete, if format verbs or `{placeholders}` differ, or if a Go source file
  calls `i18n.M("literal")`.
- `ain update` incrementally refreshes the SQLite variable-location index
  (`backend/i18n/locations.sqlite`: files whose size and nanosecond mtime
  match `indexed_files` reuse stored rows without reading content; otherwise
  SHA-256 keeps rows for metadata-only changes or re-parses changed/new
  files; a missing/changed semantic-key/tag/source fingerprint forces a full
  reparse), so `ain locations` can jump from a message to every `file:line`
  and 0-based `start_byte`/`end_byte` range where the backend or frontend uses
  its generated variable or recognized semantic-key literal. `ain watch` polls Go source metadata (path, size,
  nanosecond mtime) and runs the same incremental update whenever it changes.
- `ain scan` reports remaining raw `i18n.M("literal")` calls as errors and
  suspected hardcoded UI/error copy as warnings; `ain scan --strict` gates CI
  on warnings too. Reviewable artifacts (manifest, locale JSON, generated
  interfaces, tables, index) stay in one directory set for human review.
- Fix a message once in the catalog and run `ain update`; Go, React, Vue, and
  every locale stay in sync.

## Real-world integration patterns

These patterns match how production Go + React/Vue services use the catalog in
practice.

### Wrap the binary once (latest release)

Keep a repository script so every developer, CI job, and agent invokes the
latest release binary and never relies on an ambient install:

```bash
#!/usr/bin/env bash
# scripts/ain.sh — ai18n wrapper (latest release; run from the repo root)
set -euo pipefail
BIN="${AI18N_BIN:-$PWD/.tools/ain}"
if [[ ! -x "$BIN" ]]; then
  mkdir -p "$(dirname "$BIN")"
  case "$(uname -s)-$(uname -m)" in
    Linux-x86_64)   asset="ain-linux-amd64" ;;
    Linux-aarch64)  asset="ain-linux-arm64" ;;
    Linux-armv7l|Linux-armv7) asset="ain-linux-armv7" ;;
    Linux-i386|Linux-i686) asset="ain-linux-386" ;;
    Linux-loongarch64) asset="ain-linux-loong64" ;;
    Linux-ppc64le)  asset="ain-linux-ppc64le" ;;
    Linux-riscv64)  asset="ain-linux-riscv64" ;;
    Linux-s390x)    asset="ain-linux-s390x" ;;
    Darwin-arm64)   asset="ain-darwin-arm64" ;;
    Darwin-x86_64)  asset="ain-darwin-amd64" ;;
    FreeBSD-amd64)  asset="ain-freebsd-amd64" ;;
    FreeBSD-arm64)  asset="ain-freebsd-arm64" ;;
    FreeBSD-i386)   asset="ain-freebsd-386" ;;
    FreeBSD-arm|FreeBSD-armv7) asset="ain-freebsd-arm" ;;
    SunOS-i86pc|SunOS-x86_64) asset="ain-illumos-amd64" ;;
    NetBSD-amd64)   asset="ain-netbsd-amd64" ;;
    OpenBSD-amd64)  asset="ain-openbsd-amd64" ;;
    OpenBSD-arm64)  asset="ain-openbsd-arm64" ;;
    *) echo "unsupported platform; install ain from GitHub Releases or build from source with Go 1.27+" >&2; exit 1 ;;
  esac
  curl -fsSL -o "$BIN" "https://github.com/FachengG/ai18n/releases/latest/download/${asset}"
  chmod +x "$BIN"
fi
exec "$BIN" "$@"
```

Use it everywhere: `scripts/ain.sh check`, `scripts/ain.sh add ...`,
`scripts/ain.sh export translations.csv`. Add `.tools/` to `.gitignore`.

On an uncovered CPU/OS or when policy forbids downloading binaries, compile
from source with Go 1.27+:

```bash
go install github.com/FachengG/ai18n/cmd/ain@latest
# or
git clone https://github.com/FachengG/ai18n.git && cd ai18n && make build
# or cross-compile
CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go build -trimpath -o ain ./cmd/ain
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
scripts/ain.sh check
go test ./...
```

```dockerfile
# Containerfile: fail fast before building the app binary
FROM golang:1.27 AS build
WORKDIR /src
COPY . .
RUN go run github.com/FachengG/ai18n/cmd/ain@latest check && go build -o /out/app ./cmd/server
```

If you ship the binary via `curl` in CI, use the `releases/latest/download/`
URLs and verify `checksums.txt` when your pipeline policy requires it. For machine-readable
output, use `ain check --json` and `ain missing --json`.

A GitHub Actions step using the release binary:

```yaml
- name: Validate ai18n catalog
  run: |
    curl -fsSL -o ain https://github.com/FachengG/ai18n/releases/latest/download/ain-linux-amd64
    chmod +x ain
    ./ain check
```

Commit the config file, `manifest.json`, every `locales/<locale>.json`, and
all generated interfaces. The repository's own CI runs `gofmt -l .`,
`go vet ./...`, `go test -race -cover ./...`, a build, golangci-lint, and the
`make example-check` (which runs `ain check` on every example plus the Go,
Python, and Node tests).

### Translate at the backend response boundary

Go handlers should never localize inside business logic or embed translated
strings as literals. Keep generated `MessageKey` variables in domain/error
code and translate when rendering the response, choosing the locale from
`Accept-Language` or the account/user preference and falling back to the
primary locale:

```go
func LoanNotice(locale string) string {
    return i18n.Translate(locale, i18n.M(i18n.EN_DrFj_repay_shareholder_loan))
}
```

The committed Go example is
[`examples/vue/backend/server/handler.go`](../examples/vue/backend/server/handler.go).
The translator normalizes the requested locale (for example
`zh-CN,zh;q=0.9`), falls back to the primary locale, then to the source text.
For placeholder strings, localize first and substitute afterward:

```go
text := i18n.Translate(locale, i18n.M(i18n.EN_JF34_welcome_name))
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
- Vue uses `createReactiveI18n`/`provideReactiveI18n`/`useReactiveI18n` (or
  plain `createI18n` + re-key when the locale changes); generated modules use
  shared `Symbol.for` injection keys so per-namespace modules interoperate.
- Protect any locale-serving API route with your normal authentication and
  caching rules; only publish the translation maps you intend clients to read.

### Daily workflow

| Goal | Command |
| --- | --- |
| Add a canonical message + translations + regenerate every configured interface | `ain add "Invoice overdue" --translation zh-CN="发票已逾期" --translation ja-JP="請求書の期限が切れています" --translation ko-KR="청구서가 연체되었습니다"` |
| Modify one translation by source text (refreshes configured codegen targets) | `ain set fr-FR --source "Invoice overdue" --text "Facture en retard."` |
| Modify many translations (spreadsheet or AI agent) | `ain export translations.csv` → edit → `ain import translations.csv` |
| Refresh reference locations, incrementally refresh the SQLite location index, scaffold missing tags in existing locales, and regenerate all configured interfaces | `ain update` |
| Watch Go sources and run the incremental refresh automatically when metadata changes | `ain watch` (`--interval <duration>`, `--once`) |
| Regenerate all configured interfaces | `ain generate` |
| Validate everything (fail-closed) | `ain check` (or `ain check --json`) |
| Find remaining hardcoded copy (reported errors exit `1`; `--strict` fails warnings too) | `ain scan` (or `ain scan --json`) |
| Jump to every `file:line` + byte range using a message variable/source | `ain locations --source "<text>"` (or `--tag`/`--variable`/`--file`, `--json`) |

Local loop after adding code references or messages:

```bash
ain add "New message" --translation ja-JP="新しいメッセージ"   # assigns tag, scaffolds locales, refreshes generated files
# use the printed variable in source code
ain update                  # refresh manifest locations, SQLite index, and generated files
ain watch                   # optional: refresh incrementally while editing Go code
ain check                   # fail closed on any inconsistency
ain scan                    # find remaining hardcoded copy (add --strict to gate warnings)
ain locations --source "New message"   # jump to file:line + byte-offset references
```

Add or change source messages with `ain add`/`ain update`, translate with
`ain set` or export/edit/import, regenerate with `ain add`/`ain
update`/`ain generate`, and keep `ain watch` running while editing Go
sources so the index and generated files refresh incrementally (watch polls
source metadata). Commit the
catalog, locale files, and generated interfaces together. CI verifies with
`ain check`. When a release is cut, the same catalog and generated files are
part of the reviewed change set.

**Adding a language.** Run `ain new-locale es-ES` (or let
`ain add --translation es-ES="..."` create it), fill translations with
`ain set`, `ain export`/`import`, or the interactive prompt, then run
`ain update && ain check`. The locale file is scaffolded with every
manifest tag, so completeness is enforced immediately.

**Changing or adding statements.** New canonical text goes through `ain add`
so it gets a stable tag and readable variable; translations for existing
canonical text are changed with `ain set` (single) or a table round-trip
(bulk). Changing a source text means adding the new text (which gets a new tag
and variable) rather than mutating the old entry. Treat old tags as retired
once their references are removed (their manifest `locations` become empty and
`ain check` counts them under `unused_entries`).

Never edit the manifest seed, tags, or generated files by hand; edit locale
files through `ain set` or `ain import`. Use `ain check --json` and
`ain missing --json` when a script or agent needs machine-readable output.

### Multi-namespace / scoped catalogs

A single manifest can mix frontend and backend messages with semantic
`key`, `namespace`, and `scope` metadata. Generate only what each consumer
needs with target filters (`message_namespace` accepts comma-separated names
or globs, `message_scope` is strict with `shared` included):

```yaml
go_output_scope: backend
metadata_comments: duplicates
generate:
  - language: vue_runtime
    output: frontend/src/i18n/runtime.ts
  - language: vue
    output: frontend/src/i18n/admin.ts
    message_namespace: admin
    message_scope: frontend
    runtime_import: ./runtime.js
  - language: vue
    output: frontend/src/i18n/common.ts
    message_namespace: common
    message_scope: frontend
    runtime_import: ./runtime.js
  - language: key_map
    output: frontend/src/i18n/keyMap.ts
  - language: go_runtime
    output: backend/i18n/runtime_gen.go
    package: i18n
    message_scope: backend
  - language: namespace_manifest
    output: server/namespaces.json
```

For migration from legacy semantic-key catalogs, `locale_json_keyed` emits
key-keyed slices; generated tag constants use tag-keyed `locale_json` catalogs
and semantic-key call sites can use either key-keyed or tag-keyed catalogs. For upgrades from legacy `m_` tags/seeds, run
`ain convert --to i18n --layout bundle --seed <legacy-seed>
--strip-tag-prefix m_ --replace --rename-map rename-map.json`; for legacy
JSON translations use `ain migrate <legacy.json> --scope frontend
--namespace-from mapping.json --mapping-out mapping.json --json`. The migration
report includes duplicate-source collisions/translation conflicts with aligned
`tags`/`keys`/`contexts`/`namespaces`/`scopes` arrays, and both commands
produce machine-readable old-key/old-tag -> new tag/variable maps for codemods.
`.i18n` metadata comments default to `metadata_comments: duplicates` (only
duplicate-source/contextual entries) to avoid bloating large bundles;
`compact`, `all`, and `off` are available. `locale_hashes` in
`namespace_manifest` use the portable `ai18n-cjson-v1` canonical JSON defined
in [`codegen.md`](codegen.md#runtime-targets-namespaces-and-provenance).

## Reference projects

The repository ships four committed, CI-checked examples: three full-stack
pairings plus the multilingual README generator. The app examples keep their
catalogs in `backend/i18n/` and UI code in `frontend/`, use YAML config, the
default seed `ai18n`, and four locales (`en-US`, `zh-CN`, `es-ES`, `ja-JP`):

- [`examples/vue/`](../examples/vue/README.md) — Go backend + Vue 3 frontend
  (`MessageKey` variables, `createI18n`/`provideI18n`/`useI18n`).
- [`examples/react/`](../examples/react/README.md) — Python Flask backend +
  React frontend (`I18nProvider`/`useI18n`).
- [`examples/angular/`](../examples/angular/README.md) — Node.js Express
  backend + Angular frontend (`@Injectable` `I18nService`).
- [`examples/readme/`](../examples/readme/README.md) — Markdown templates
  generating the repository's five READMEs.

From the repository root:

```bash
make example-check       # generate/check all four + backend unit tests
make example-matrix      # + scan --strict, README links
make example-matrix-full # + npm/pip deps, frontend builds, full HTTP suites

ain --root examples/vue check
go test ./examples/vue/...
PYTHONPATH=examples/react/backend python3 -m unittest discover -s examples/react/backend/tests
node --test examples/angular/backend/server/test.mjs
```

App example `locations.sqlite` indexes and generated outputs are ignored and
recreated locally by `ain update`/`generate` (the `examples/readme` generated
READMEs are tracked products); run `ain --root examples/vue
update` then `ain --root examples/vue locations` to inspect `line` plus
`start_byte`/`end_byte` offsets (use `locations_db: none` to disable).

## Related documentation

- [`configuration.md`](configuration.md) — config discovery and schema.
- [`cli.md`](cli.md) — commands, flags, JSON reports, troubleshooting.
- [`codegen.md`](codegen.md) — generated interfaces and helpers.
- [`translation-tables.md`](translation-tables.md) — CSV/TSV workflow.
- [`technical.md`](technical.md) — algorithm, validation, library API,
  packaging.
- [`TUTORIAL.md`](TUTORIAL.md) — per-language walkthroughs.
- [`../README.md`](../README.md) — overview and quick start.
