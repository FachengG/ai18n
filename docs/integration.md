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
    { "language": "vue", "output": "console/src/i18n/messages.ts" }
  ]
}
```

Add or update a message once; `ain add`, `ain set`, `ain update`, and
`ain generate` refresh the Go `MessageKey` file and configured frontend
modules. `ain check` fails
if any of them is stale. Configured generated output paths (`go_output` and
every `generate[].output`) are automatically skipped by Go source discovery,
frontend usage scanning, `ain scan`, and the SQLite index/`update`/`watch`, so
they never self-scan even when placed under source directories. Add project
`ignore` patterns or `.ai18nignore` / `ai18nIgnore` files for other generated,
protocol, or vendor paths (for example an optional `frontend/src/i18n/**`
ignore for broader ad-hoc generated trees; see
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
   `Normalize`, `MessageKey`, `M`, `Text`, `Source`, `TKey`,
   `TranslateMessage`, `Translate`, `TranslateTag`, `TranslateKey`,
   `TranslateForScope`, `Catalog`, `CatalogForScope`, `CatalogKeyed`,
   `CatalogSHA256`, `CatalogForScopeSHA256`,
   `ServerContractVersion`/`ContractVersion`, `Interpolate`, and `T`. Use
   `i18n.Translate(locale, i18n.M(i18n.EN_DrFj_repay_shareholder_loan))` or
   `TranslateKey` / `TKey`; `M(...)` returns the exact stable tag so duplicate
   source texts never collide, while `Text(...)` and its alias `Source(...)`
   return the primary-language canonical source text.
   `CatalogForScope(locale, "backend")` is strict (unset scope excluded);
   `TranslateForScope(locale, "backend", value)` resolves a
   duplicate source/key/tag against backend/shared messages first.
   `ServerContractVersion("backend")` / `CatalogSHA256(locale)` provide stable
   hashes for server contract/signing checks. Generated `go_output` and
   generic `go` message comments include all locale translations after the
   source line, so hovering `i18n.EN_H3JT_deletion_time` shows the source and
   every translation at once, for example
   `// EN_H3JT_deletion_time is "Deletion Time" (H3JT) [key=deletion_time; scope=backend]. Translations: en-US="Deletion Time"; zh-CN="删除时间".`
   (locale order: primary, `locale_order`, then sorted; values single-line
   escaped). Other codegen targets that emit message comments (Python, JS/TS,
   React, Vue, Angular, Rust, PHP, Java, C#, Ruby, Kotlin) append the same
   `Translations: ...` list. Because generated comments embed translations,
   translation/locale edits refresh `go_output` and configured targets via
   `ain set`/`ain import`/`ain new-locale`, and stale comments are reported by
   `ain check`.

   **Migration note (`M` vs `Text`/`Source`):** if existing code called
   `i18n.M(...)` expecting English/source text (for example to log or compose
   the canonical source), switch those calls to `i18n.Text(...)` or
   `i18n.Source(...)`. Use `TranslateMessage`/`TKey`/`TranslateTag`/`T` when
   localized output is wanted. `Translate(locale, value)` is exact-match only
   (tag, semantic key, or unique source text; ambiguous sources return the
   input unchanged).

2. **Manual glue over `go_output` (for custom pattern/fragment/label runtimes).**
   The default `go_output` file defines typed `MessageKey{source, tag}`
   variables in `package i18n`; set `go_output_scope` / `go_output_namespace`
   in the config to emit only backend (or another filtered) subset if you do
   not want frontend variables in the Go file. `messages_gen.go` is
   self-contained when needed: it emits a minimal
   `type MessageKey struct { source string; tag string }` automatically when
   no generated `go_runtime` target in the same package directory/package and
   no other non-test `.go` file there (a handwritten runtime or an
   already-generated runtime file such as `runtime_gen.go`) already defines
   `MessageKey` (the handwritten runtime below defines it, so the generated
   fallback type is omitted and there are no duplicate declarations). Pairing `go_output` with a
   `go_runtime` target is still recommended for the helper functions
   (`M`/`Text`/`Source`/translation helpers). Keep custom translators as a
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

   // Source is an alias for Text.
   func Source(key MessageKey) string { return key.source }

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

   Keep custom pattern/fragment/label helpers (`Localize`, `TranslateLabel`,
   `TranslateToken`, formatted fragments, etc.) in this adapter: `Messages()`,
   `Catalog(locale)`, `CatalogForScope(locale, "backend")`, and
   `CatalogKeyed(locale)` are the supported extension hooks, so adapters never
   need to reimplement tag storage or patch the generated runtime. There is no
   built-in pattern/fragment helper; a small worked example over a
   `go_runtime`-generated package is:

   ```go
   // Localize translates a dynamic catalog key/tag/source; TranslateLabel
   // translates a label and interpolates params.
   func Localize(locale, key string) string {
       return i18n.TranslateKey(locale, key)
   }

   func TranslateLabel(locale, label string, params map[string]string, scope string) string {
       var text string
       if scope != "" {
           text = i18n.TranslateForScope(locale, scope, label)
       } else {
           text = i18n.Translate(locale, label)
       }
       return i18n.Interpolate(text, params)
   }

   // Pattern/fragment composition: look up fragments through the catalog maps
   // (for example CatalogForScope(locale, "backend") or CatalogKeyed(locale))
   // and assemble the final string in app code.
   func BackendCatalog(locale string) map[string]string {
       return i18n.CatalogForScope(locale, "backend")
   }
   ```

   `go_runtime`'s generated `CatalogForScope` excludes unset-scope messages;
   use `message_scope: backend` on its target so frontend copy is not embedded
   at all.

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
modules interoperate (provider from one module, consumer from another).

For tests or standalone mounts where wrapping every mount in a parent provider
is awkward, use the global fallback or Vue plugin:

```ts
import { createReactiveI18n, setGlobalI18n, clearGlobalI18n, createI18nPlugin } from "./i18n/messages";

// Process-global fallback for direct component mounts in tests:
const i18n = createReactiveI18n("en", catalogs, "en-US");
setGlobalI18n(i18n);      // accepts plain createI18n or reactive createReactiveI18n
clearGlobalI18n();        // remove the fallback when done

// App-level plugin: a reactive context provides both injection keys; a plain
// context provides the plain key. Both set $t / $i18n global properties.
const app = createApp(App);
app.use(createI18nPlugin(i18n));
```

`useI18n()`, `useReactiveI18n()`, and `I18nT` consult injected contexts first
(reactive provider, then plain provider), then a context registered with
`setGlobalI18n`, and throw
`ai18n: provideI18n() must be called in a parent component...` only when
neither is available. For leaner chunks add a `vue_runtime` target and
set `runtime_import: "./runtime.js"` on each namespace `vue` target to
re-export the shared runtime instead of inlining it (TS/Vite also accepts
extensionless `./runtime`, but raw Node ESM needs the explicit `.js`/`.ts`
extension). A mechanical `i18n.global` migration wrapper is included as
`createVueI18nCompat`:

```ts
import { createReactiveI18n, createVueI18nCompat } from "./i18n/messages";
const i18n = createVueI18nCompat(createReactiveI18n("en-US", catalogs, "en-US"));
i18n.global.locale.value;          // Ref<string>
i18n.global.t("views.expr.lineSuffix", { p0: 7 });
i18n.global.getLocaleMessage("zh-CN"); // flat tag-keyed catalog map
```

**Compat migration detail:** `getLocaleMessage(locale)` returns the **flat**
tag/semantic-key -> text catalog, not vue-i18n's nested message objects. Apps
that traversed nested objects from vue-i18n (for example timezone city maps)
must switch to `t("...")`/flat key lookups or adapt their own traversal over
the flat map.

`t(key)` resolves both generated tags and semantic keys. Generated tag
constants use tag-keyed catalogs (`locale_json`); semantic-key call sites can
also use legacy/generated semantic-key-keyed catalogs (`locale_json_keyed`)
through the raw-key fallback.

**Choosing the Vue layout:** a `vue` target emits constants plus its own
`messageKeys`/`resolveMessageKey`, and `key_map` emits the same shared map
without constants; configuring both duplicates the map. For legacy
semantic-key apps that do not import generated constants, use the leanest
layout: `vue_runtime` + `key_map` + per-namespace `locale_json_keyed` (or
`locale_json` for tag-keyed catalogs), with **no** `vue` constants target. Use
`vue` targets when call sites import generated `EN_*` constants, or
`vue_runtime` + `runtime_import` on per-namespace `vue` targets when chunks need
shared runtime code. In the semantic-key layout, pass
`{ resolveKey: resolveMessageKey }` from `keyMap.ts` to
`createReactiveI18n`/`createI18n` when one runtime instance resolves keys
across chunks. Use `namespace_manifest` for a server authorization map with
per-namespace locale slices and hashes.

**Thin adapter over the generated runtime:** the generated Vue runtime
(`createReactiveI18n`, `resolveKey`/`resolveMessageKey` from `key_map`,
`formatDate`/`formatNumber`/`formatRelativeTime`, `resolveLocale`) covers
translation and formatting. Keep app-specific contracts in a thin adapter
instead of rewriting the runtime: for example preserve `DEFAULT_LOCALE = "en"`,
`SUPPORTED_LOCALES = ["en"]`, an unknown-key throw, `install`/`useI18n`, and
the entry-reset behavior. `resolveLocale`/`normalizeLocale` match exact
catalog names first, then case-insensitively, then by base language, and fall
back to the primary/fallback locale; so `en` resolves to catalog source
`en-US` when `en-US` is the source locale. The generated Go runtime
`Normalize` does the same base-language fallback (`Accept-Language: en` →
`en-US` when the catalog primary locale is `en-US`), so both sides can keep an
existing `Accept-Language: en` contract while catalogs stay keyed by `en-US`.
Exact locale tags are always preferred; unknown locales fall back to the
primary locale.

The committed Vue usage is
[`examples/vue/frontend/src/App.vue`](../examples/vue/frontend/src/App.vue) and
[`examples/vue/frontend/src/Content.vue`](../examples/vue/frontend/src/Content.vue).

### Frontend usage scanning and dynamic keys

Set `frontend_source_dirs: [frontend/src]` so `ain check` validates generated
frontend identifiers (`EN_<UNID>_<slug>`) and semantic calls (`t("key")`,
`te("key")`, `i18n.t("key")`, `messageKeys["key"]`), reports unknown keys with
`file:line`, and skips tests, configured generated outputs, `_pb.ts`/`_pb.js`,
comments, and ordinary strings. Configured generated output paths (`go_output`
and every `generate[].output`, including Vue runtime/key_map/locale JSON or
template outputs under a source directory) are skipped automatically before
header/ignore rules, so they never self-scan; `ain check` still verifies their
freshness separately. You only need an optional `ignore` entry such as
`frontend/src/i18n/**` for broader ad-hoc generated trees not listed as
targets. Exact known frontend-visible semantic keys (`frontend`, `shared`, or
unset scope; backend-only keys are ignored) that appear as ordinary string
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
`zh-CN,zh;q=0.9`), falling back to the primary locale, then to the source text.
Base-language aliases match catalog locales: `Accept-Language: en` resolves to
catalog source `en-US` in the generated Go `Normalize` (and in the generated
Vue `resolveLocale`/`normalizeLocale`), so existing English clients keep their
contract while catalogs use `en-US`. For placeholder strings, localize first
and substitute afterward:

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

### Vite JSON-entry locale chunks

`locale_json_keyed` outputs can be Vite build entries directly, with no
wrapper TypeScript module. Emit one JSON slice per locale and namespace (use
`message_keys` when a bundle needs only a subset of a shared namespace, as in
the entry-subset example above):

```yaml
generate:
  - language: vue_runtime
    output: frontend/src/i18n/generated/runtime.ts
  - language: locale_json_keyed
    output: frontend/src/i18n/generated/locales/en-US/core.json
    locale: en-US
    message_namespace: core
    message_scope: frontend
  - language: locale_json_keyed
    output: frontend/src/i18n/generated/locales/en-US/entry.json
    locale: en-US
    message_namespace: core
    message_scope: frontend
    message_keys: "entry.*,core.login"
```

```ts
// vite.config.ts — Vite 8 / Rolldown build entries
export default defineConfig({
  build: {
    rolldownOptions: {
      input: {
        "locales/en-US/core": "src/i18n/generated/locales/en-US/core.json",
        "locales/en-US/entry": "src/i18n/generated/locales/en-US/entry.json",
      },
    },
  },
});
```

- Vite/Rolldown compiles each JSON entry into an opaque JS chunk whose default
  export is the semantic-key dictionary (`module.default`); the dev loader can
  dynamically import the same JSON and read `module.default`.
- The Vite manifest key is the **root-relative JSON path**
  (`src/i18n/generated/locales/en-US/core.json`). Map the same source paths in
  the server's Vite-manifest resolver.
- **Obfuscator caveat:** a post-bundle object-key obfuscator must skip
  generated locale chunks (treat them as catalog data), or semantic keys are
  renamed and runtime lookups stop matching.
- **Formatter/linter caveat:** exclude generated frontend outputs from
  formatters/linters that rewrite quotes, line width, or object keys
  (`frontend/src/i18n/generated/`, `internal/i18n/manifest.json`,
  `internal/i18n/locales/`, `.ai18n.yaml`). Generated Go files are
  gofmt-clean.

### Generator pipeline

Keep generation in one repository script invoked by developers, agents, and
CI. `ain update --quiet` prints only the summary line and suppresses the
per-target `generated ...` listing, keeping logs compact; use plain
`ain update` when the target list is useful. `--quiet` cannot be combined with
`--json` (passing both is a usage error, exit `2`).

```bash
#!/usr/bin/env bash
# scripts/generate-all.sh — regenerate and stage catalog outputs
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ain --root "$ROOT" update --quiet
# stage the generated paths committed by the repository
git add backend/i18n/messages_gen.go frontend/src/i18n/generated internal/i18n
```

A `--check` mode runs `ain check` and verifies the committed generated files
are unchanged (for example `git diff --exit-code` after regeneration), failing
CI when outputs drift. CI installs the released `ain` (or caches it in the
backend tool cache) and runs `ain check` before tests/builds. Keep the
incremental SQLite location index (`internal/i18n/locations.sqlite` or the
configured `locations_db`) gitignored; it is a local cache rebuilt by
`ain update`, not a committed artifact. Configured generated output paths are
automatically excluded from Go source discovery, frontend scanning, `ain scan`,
and the location index even when they live under scanned source directories;
an `ignore` entry such as `frontend/src/i18n/**` is optional and only needed
for extra ad-hoc generated trees not listed as `generate` targets. Long exact
`message_keys` allowlists can be YAML/JSON lists or a `message_keys_file`; for
one-off runs use `--message-keys` (comma-separated) or `--message-keys-file`
(mutually exclusive). A YAML/JSON list must be non-empty
(`message_keys must not be an empty list`). Because generated comments embed
all locale translations, `ain set`, `ain import`, and `ain new-locale` refresh
`go_output` and configured targets; `ain update` also backfills missing
semantic keys and rewrites shuffled output order deterministically.

If a seed or tag change rotates generated identifiers, `ain check`/`ain update`
remain fail-closed on stale `EN_<old-tag>_...` references in Go or frontend
source, but now append a concise `(did you mean EN_<new-tag>_<slug>? the catalog seed changed; generated variable names use the new tag)` candidate
hint when a manifest message shares the same locale-code prefix and slug (up to
three sorted candidates; extra matches shown as `...`); rename those references
and re-run `update`.

### Daily workflow

| Goal | Command |
| --- | --- |
| Add a canonical message + translations + regenerate every configured interface | `ain add "Invoice overdue" --translation zh-CN="发票已逾期" --translation ja-JP="請求書の期限が切れています" --translation ko-KR="청구서가 연체되었습니다"` |
| Modify one translation by source text (refreshes configured codegen targets) | `ain set fr-FR --source "Invoice overdue" --text "Facture en retard."` |
| Modify many translations (spreadsheet or AI agent) | `ain export translations.csv` → edit → `ain import translations.csv` |
| Refresh reference locations, incrementally refresh the SQLite location index, scaffold missing tags in existing locales, and regenerate all configured interfaces | `ain update` (add `--quiet` to print only the summary line) |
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
`key`, `namespace`, and `scope` metadata. Write paths (`ain add`/batch,
`ain update`, `ain convert`) deterministically backfill missing semantic keys
for unkeyed messages (source-slug keys, with an `_<8hex>` suffix when a
different source/context already uses the slug), so both frontend and backend
messages end up with keys and appear in key maps; existing keys are preserved
and source-based generated variable names stay stable. Generate only what each consumer
needs with target filters (`message_namespace` accepts comma-separated names
or globs, `message_scope` is strict with `shared` included, and
`message_keys` accepts comma-separated semantic-key/tag exact values or
`path.Match` globs as a string or YAML/JSON list; `message_keys_file` points to
a root-relative UTF-8 allowlist file with one or more comma-separated patterns
per line and `#` comments for long exact lists; all filters combine with AND):

```yaml
go_output_scope: backend
metadata_comments: compact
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
  - language: locale_json_keyed
    output: frontend/src/i18n/generated/locales/en-US/entry.json
    locale: en-US
    message_namespace: core
    message_scope: frontend
    message_keys: "entry.*,core.login"
  - language: namespace_manifest
    output: server/namespaces.json
```

The `message_keys` example emits an entry subset of the `core` namespace
without moving keys out of `core`; the full `core` slice stays available for
signed-in clients. For long exact entry allowlists, write `message_keys` as a
YAML/JSON list or move it to `message_keys_file` (one key per line, `#` comments
allowed; mutually exclusive with `message_keys`), keeping the config line
reviewable. Editing the file makes generated outputs stale until `ain update`
or `ain generate` refreshes them. For migration from legacy semantic-key catalogs,
`locale_json_keyed` emits key-keyed slices; generated tag constants use
tag-keyed `locale_json` catalogs and semantic-key call sites can use either
key-keyed or tag-keyed catalogs. For upgrades from legacy `m_` tags/seeds, run
`ain convert --to i18n --layout bundle --seed <legacy-seed>
--strip-tag-prefix m_ --replace --rename-map rename-map.json`; for legacy
JSON translations use `ain migrate <legacy.json> --scope frontend
--namespace-from mapping.json --mapping-out mapping.json --json`. The migration
report includes duplicate-source collisions/translation conflicts with aligned
`tags`/`keys`/`contexts`/`namespaces`/`scopes` arrays, and both commands
produce machine-readable old-key/old-tag -> new tag/variable maps for codemods.
Generated catalog outputs use deterministic shuffled order (SHA-256 of the
stable tag), not lexicographic or source-text order: `.i18n` entries,
`locale_json`/`locale_json_keyed` objects, `namespace_manifest` nested locale
objects, legacy JSON locale keys, and generic target rows all keep the same
relative order across every locale/language and across regenerations.
`manifest.json` and `messages_gen.go` keep manifest slot order. `.i18n`
metadata comments default to `metadata_comments: compact`, annotating every
entry that has any metadata (`key`/`context`/`namespace`/`scope`/`description`)
with one single-line comment — including backend and unique-source entries;
`duplicates` is a legacy alias for `compact`, `all` emits multi-line fields
for every metadata entry, and `off` disables them. `locale_hashes` in
`namespace_manifest` use the portable `ai18n-cjson-v1` canonical JSON defined
in [`codegen.md`](codegen.md#runtime-targets-namespaces-and-provenance)
(canonical hashes remain sorted even though displayed JSON uses shuffled
order).

## Reference projects

The repository ships four committed, CI-checked examples: three full-stack
pairings plus the multilingual README generator. The app examples keep their
catalogs in `backend/i18n/` and UI code in `frontend/`, use YAML config, the
default seed `ai18n`, and four locales (`en-US`, `zh-CN`, `es-ES`, `ja-JP`):

- [`examples/vue/`](../examples/vue/README.md) — Go backend + Vue 3 frontend
  (`MessageKey` variables, `createReactiveI18n`/`provideReactiveI18n`/`useReactiveI18n`, plus plain `createI18n`/`provideI18n`/`useI18n`).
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
