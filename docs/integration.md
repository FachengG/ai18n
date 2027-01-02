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
   `i18n.Translate(locale, i18n.M(i18n.EN_DrFj_hello_world))` or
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
   React, Vue, Angular, Rust, PHP, Java, C#, Ruby, Kotlin, Swift) append the same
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

	r.GET("/hello", func(c *gin.Context) {
		lang := c.GetHeader("Accept-Language")
		c.JSON(http.StatusOK, gin.H{
			"message": i18n.Translate(lang, i18n.M(i18n.EN_DrFj_hello_world)),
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

	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		lang := r.Header.Get("Accept-Language")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"message": i18n.Translate(lang, i18n.M(i18n.EN_DrFj_hello_world)),
		})
	})

	_ = http.ListenAndServe(":8080", nil)
}
```

`ain check` scans `go_source_dirs` (default `backend` and `cmd`) and rejects
raw calls such as `i18n.M("Hello World")` in files that import a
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
  EN_DrFj_hello_world,
  EN_JF34_welcome_name,
} from "./i18n/messages";
import enUS from "../../backend/i18n/locales/en-US.json";
import jaJP from "../../backend/i18n/locales/ja-JP.json";
import koKR from "../../backend/i18n/locales/ko-KR.json";
import zhCN from "../../backend/i18n/locales/zh-CN.json";

const catalogs = { "en-US": enUS, "ja-JP": jaJP, "ko-KR": koKR, "zh-CN": zhCN };

function HelloButton({ name }: { name: string }) {
  const { t } = useI18n();
  return (
    <button title={t(EN_JF34_welcome_name, { name })}>
      {t(EN_DrFj_hello_world)}
    </button>
  );
}

export function App({ locale }: { locale: string }) {
  return (
    <I18nProvider locale={locale} catalogs={catalogs} fallbackLocale="en-US">
      <HelloButton name="Alice" />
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
import HelloButton from "./HelloButton.vue";

defineProps<{ locale: string }>();
</script>

<template>
  <AdminI18nProvider :key="locale" :locale="locale">
    <HelloButton name="Alice" />
  </AdminI18nProvider>
</template>
```

```vue
<!-- frontend/src/HelloButton.vue -->
<script setup lang="ts">
import { useI18n, EN_DrFj_hello_world, EN_JF34_welcome_name } from "./i18n/messages";

defineProps<{ name: string }>();
const { t } = useI18n();
</script>

<template>
  <button :title="t(EN_JF34_welcome_name, { name })">
    {{ t(EN_DrFj_hello_world) }}
  </button>
</template>
```

For reactive locale switching use `createReactiveI18n` +
`provideReactiveI18n` + `useReactiveI18n` instead of re-keying a plain
provider; `I18nT` accepts `keypath` as a vue-i18n-compatible alias for
`i18nKey`. Injection keys use global `Symbol.for("ai18n")` /
`Symbol.for("ai18n:reactive")`, so separately generated per-namespace Vue
modules interoperate (provider from one module, consumer from another).

**Module-scope `t()` freeze pitfall:** calling `t()` at module scope or storing
its result in a plain (non-computed) constant captures the locale that was
active when the module loaded. Language switching only updates reactive
consumers, so module-level `const labels = { home: t("nav.home") }` keeps
showing the initial language. Call `t()` inline in templates or inside
`computed()`/getters so the dependency is tracked and values recompute when the
locale changes:

```ts
// Good: recomputes when the reactive locale changes.
const labels = computed(() => ({ home: t("nav.home"), settings: t("nav.settings") }));
// Or a getter: const label = () => t("nav.home");
// Or read directly in the template: {{ t("nav.home") }}
// Avoid: const labels = { home: t("nav.home") }; // frozen at module load
```

The same rule applies to non-computed object/array constants built once at
module load; prefer `computed`, getters, or inline template calls.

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
gRPC `*_connect.ts`/`.js`/`.mjs`/`.cjs`, comments, and ordinary strings.
Built-in frontend skip directories are limited to test/build/vendor/output
names (`tests`, `test`, `Tests`, `__tests__`, `e2e`, `dist`, `build`,
`node_modules`, `vendor`, `coverage`, `testdata`, `__pycache__`) plus dot
directories, so application folders such as `web/src/rpc` and `web/src/db` are
scanned; add directory base names with `frontend_skip_dirs`. Doctor warns when
a configured `frontend_skip_dirs` entry matches a subdirectory containing
frontend source files. Configured generated output paths (`go_output` and every
`generate[].output`, including Vue runtime/key_map/locale JSON or template
outputs under a source directory) are skipped automatically before
header/ignore rules, so they never self-scan; `ain check` still verifies their
freshness separately. For generated trees not listed as targets (for example
`web/src/grpc/gen/**`), use `ignore` (shared by frontend scanning and `ain
scan`) or `scan_ignore` (`ain scan` only), which support trailing `/**`;
`generated_file_patterns` accepts base-name/root-relative `path.Match` globs
(`*` does not cross `/`). Exact known frontend-visible semantic keys
(`frontend`, `shared`, or unset scope; backend-only keys are ignored) that
appear as ordinary string literals (for example view metadata such as
`{ key: "admin.backup.kicker" }` resolved dynamically through `t(variable)`)
are counted as `frontend_dynamic_usages` and mark the message used, so
metadata-driven pages do not inflate `unused`. Template-interpolation
expressions are scanned recursively; Vue template expression ranges and
bounded template-literal/simple `+` concatenation dynamic key prefixes
(including parenthesized operands/groups, single-character static segments,
escaped static template segments, and helper returns) also count matching allowed keys as dynamic usage and protect
them from prune. Vue template prose, HTML comments, static text/attributes inside `<pre>`/`<code>` samples, and `v-pre`
subtrees are not executable usage and do not protect keys; executable mustache/bound expressions inside `<pre>`/`<code>` still count as usage (copy findings stay suppressed as samples), and only scripts and
template expressions supply calls/dynamic patterns (static template attributes
protect only exact known semantic-key metadata such as `I18nT keypath`). Inline
literal-union annotations, unannotated `const` literal/ternary initializers
(including multiple declarators, static template literals, and decoded escaped
strings), and literal-only ternaries narrow matches; Vue `v-for`/slot locals
shadow setup bindings only inside their element subtree and destructuring
defaults do not shadow sibling setup variables. Scanner copy rules also filter
concatenated lowercase identifier fragments (`row-`, `-suffix`), descend
interpolation-only Vue template wrappers, and filter health/fitness units and
compound ratio units (with `HR`/`Mi`/`ML` preserved); `let`/`var` initializers, non-literal
typed initializers, `defineProps`/`ref` generics, type aliases,
cross-file/optional annotations, and mixed ternaries fall back to the full
static-segment wildcard (which can retain dead keys under that prefix).
Runtime-prefix helpers such as `knownKey(prefix, value)` are opaque and protect
no keys even when call sites pass literal prefixes—refactor them to inline
bounded templates or an explicit key map.
Frontend `*.test.*`/`*.spec.*` files are skipped, so keys referenced only from
tests are reported unused unless a production call site or target
`message_keys`/`message_keys_file` selects them. The check summary includes
`frontend_usages`, `frontend_dynamic_usages`, `frontend_used`, and `used`
whenever `frontend_source_dirs` is configured. Project vocabulary can be
extended in config with `scan_mixed_units_add`/`scan_mixed_units_remove`,
`scan_copy_attributes_add`/`scan_copy_attributes_remove`, and
`frontend_key_callers_add` (for custom static key-call wrappers). Use `ai18n-ignore` /
`ai18n-ignore-file` or `ignore` patterns for intentionally unreferenced or
special files, and `unused_threshold` / `check --max-unused <n>` to gate dead
entries.

**Target-aware validation:** when web targets (`javascript`/`js`,
`typescript`/`ts`, `react`, `vue`, `angular`, `key_map`,
`locale_json`, `locale_json_keyed`, `namespace_manifest`; `vue_runtime` is
runtime-only and does not count) are configured,
static references in TS/JS/Vue files are validated against the union of messages
included by those targets after `message_scope`/`message_namespace`/
`message_keys`/`message_keys_file`/`exclude_shared` filtering; Swift files
validate against configured `swift` targets. A static reference to a visible
message excluded by every relevant target fails closed with the key or
identifier, tag, scope, category (`web`/`swift`), and target labels/filters. For
example, if `common.ok` (scope `shared`) is included by a Swift target
(`message_scope: shared`) but excluded from every web target (`vue
web/src/i18n/messages.gen.ts [message_scope=frontend, exclude_shared=true]`),
a web `t("common.ok")` fails Check while Swift usage stays valid. Dynamic-key
string literals for excluded messages do not violate and do not mark them
used, while allowed dynamic literals still count as usage. When no relevant
targets are configured for a category, the previous visible-scope behavior
applies; backend-scope messages remain unavailable.

For `ain scan`, Vue SFC bound attributes (`:title`, `v-bind:*`, `v-*`,
`@event`, `#slot`, and `.prop` modifiers) and script/style blocks are masked
for the static text/attribute patterns, so expressions such as
`:title="t('access.loading')"` or `:title="page.title"` are not reported;
literal-only rendered copy (including literal-only ternaries) in copy-like
bound attributes (`:text`, `:title`, `:aria-label`, `v-text`, ...) and
`{{ ... }}` interpolations is reported as `jsx_attribute`/`jsx_text`, while
technical `:id`/`:class`/`:key` attributes, `t(...)`, and generated constants
stay silent; static literal attributes, JSX/Vue text nodes, dialogs/toasts, Go
error strings, and Python messages still warn; in `.js` files plain assignments are
not reported as `jsx_attribute` (only JSX attributes in JSX/Vue/JSX-context
`.js`), while language-conditioned assignments are reported as
`js_language_branch`. The `js_language_ternary` scanner also
covers JS/TS/JSX/TSX/MJS/CJS/Vue files: direct hardcoded user-facing
literals in either branch of language-condition ternaries (including
nested-ternary branches; non-interpolated backtick template literals are
reported as before; interpolated template branches are reported under the same
kind with JavaScript guidance derived from simple identifier interpolations
(`${count}`, `${total}` -> `{count}`, `{total}`, reserving those names so
`${value}` stays `{value}` even when a complex expression appears earlier;
complex expressions use `value`/`value2` skipping reserved names; duplicate
expressions share one placeholder; `${...}` with `}` inside strings/objects/
nested templates is scanned correctly; escapes are decoded in finding text and
suggestions/samples, `\${literal}` -> `${literal}`, and escaped-only `\${...}`
text is treated as literal copy) suggesting `ain add "<source with {placeholder}
tokens>"` and `t("<tag-or-key>", { name: name })` (for example
`t("<tag-or-key>", { count: count, total: total })`, with no `Messages.…`
constant or Swift dictionary syntax), while interpolation-only `${name}`
templates and parenthesized single branch literals are skipped; `${...}`
interpolations inside template literals are recursively scanned; a
language-condition ternary nested inside a call is still scanned)
(for example
`lang === 'en' ? 'Sports & Health Workbench' : t('nav.workbench')`,
`effectiveLanguage.value === 'en' ? 'Copy' : t('key')`, `!==`/`==`/`!=`,
reversed `'en' === lang ? ...`, optional parentheses/keyword grouping (`return (...)`, `await (...)`, `export default (...)`), and multi-line branches)
are reported as `js_language_ternary` warnings, including Vue `<script>`,
template `{{ ... }}` interpolations, and bound attribute expressions such as
`:title="lang === 'en' ? 'Copy' : t('title')"`. Locale condition literals match
case-insensitively (`'en'`, `'EN'`, `'en-US'`, `'EN-US'`, `'ZH-CN'`, script tags
such as `'zh-Hans'`); bare 2-3 letter codes must be common language codes from
the built-in list, region/script suffix segments (2 letters, 3 digits, 4-letter
script) are accepted, and hyphenated class/copy tokens such as `Log-in`,
`Wi-Fi`, `Pre-order`, `Co-op`, and `bg-red` are not locale codes (raised or
lowered copy like `Log-in` is scanned, not skipped). Derived/alias language variables bound with simple `const`/`let`/`var` declarations (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) are recognized in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`), while non-language bindings like `other.getItem('theme')` stay silent.
Normalization/method conditions are recognized: `.toLowerCase()`/`.toUpperCase()` and no-argument
getter calls on the language chain (`lang?.toLowerCase() === 'en'`,
`lang.toUpperCase() === 'EN'`, `getLang() === 'en'`,
`getLang()?.toLowerCase() === 'en'`, `lang.trim().toLowerCase() === 'en'`),
other normalization/prefix/suffix methods anywhere on the subject or
comparison LHS or inside `.includes()`/`.startsWith()`/`.endsWith()`
arguments (`.toLocaleLowerCase()`, `.toLocaleUpperCase()`, `.trimStart()`,
`.trimEnd()`, `.slice(...)`, `.substring(...)`, `.substr(...)`, `.split(...)`,
`.replace(...)`, `.replaceAll(...)`, `.padStart(...)`, `.padEnd(...)`,
`.normalize()`, `.concat(...)`), `String(expr)`/`Number(expr)`/`Boolean(expr)`
wrappers and parenthesized fallback subjects (`(lang || 'en').toLowerCase()
=== 'zh'`, `(lang || 'en').toLocaleLowerCase() === 'zh'`), bracket indexing and optional chaining/calls (`?.(` accepted
anywhere a method call is recognized, e.g.
`navigator.languages?.[0]?.startsWith?.('zh')`,
`Intl.DateTimeFormat().resolvedOptions().locale?.startsWith?.('zh')`,
`lang?.toLowerCase?.() === 'zh'`), `.startsWith('en')`/`.endsWith('zh')`/
`.includes('en')` on language chains (`navigator.language?.toLowerCase?.()
.startsWith('zh')`, `lang.includes('en')`), Map/Set `.has()` locale checks
(`map.has(lang)`, `set.has(lang.toLowerCase())`, inline
`new Map([...]).has(String(lang))` / `new Set([...]).has(...)`, optional
`map?.has(lang)` / `map.has?.(lang)`, wrapped/normalized subjects such as
`String(lang)` or `(lang || 'en').toLowerCase()`; receiver-aware: only inline
or variable-bound Map/Set receivers whose literal entries are locale codes
are recognized, such as `new Map([['zh', 'zh'], ['en', 'en']])`,
`new Set(['zh', 'en'])`, `const map = new Map(...)` / `const set = new Set(...)`,
and parenthesized/asserted equivalents, while non-locale receivers like
`new Map([['a', 'A']])`/`new Set(['read', 'write'])` and non-language
`.has(role)` stay silent), locale-existence checks (`(lang in labels)` /
`lang in labels` with a locale-keyed object literal/binding like
`{ zh: true, en: true }`, `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`,
`Object.prototype.hasOwnProperty.call(labels, lang)`, `Object.keys(labels).includes(lang)` /
`Object.keys(labels).some((k) => k === lang)` and other array methods over `Object.keys(labels)`,
and truthy locale-map index checks like `labels[lang] ? ... : ...` (`{ zh: true, en: true }`);
non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent), regex literal checks containing
a locale code token with optional flags on language-ish subjects
(`/^zh/i.test(navigator.language)`, `navigator.language.match(/^zh/i)`,
`/^(zh|en)/i.test(String(navigator.language || ''))`,
`(navigator.language || '').match(/^zh/i)`, plus result comparisons/combinations (`!== null`, `=== true`, `&& ...`), `.exec()`, `.search(...)`, and wrapped `(/^zh/i).test(...)`), and array
literal checks (`['en', 'zh'].includes(lang)`,
`['EN-US'].includes(lang?.toLowerCase())`, `['zh-CN', 'zh-Hans',
'zh'].includes((lang || '').toLowerCase())`, variable-held locale arrays such as `const arr = ['zh', 'en']` with `.includes`/`.indexOf`/`.lastIndexOf`/`.some`/`.find`/`.every`/`.findIndex` (e.g. `arr.includes(lang)`, `arr.indexOf(lang) !== -1`, `arr.find((x) => x === lang)`, `arr.findIndex((x) => x === lang) >= 0`; non-locale arrays stay silent), `.indexOf()` comparisons to
integer literals such as `['zh', 'en'].indexOf(lang) >= 0`, `!== -1`, `> -1`,
`=== -1`, conventionally compared (`['zh', 'en'].findIndex((x) => x === lang)
>= 0`, `!== -1`, `=== -1`), and `.some()`/`.find()`/`.every()`/`.findIndex()`
callbacks such as
`['zh', 'en'].some((x) => lang.startsWith(x))`,
`['zh', 'en'].every((x) => x !== lang)`, reversed
`['zh', 'en'].some(x => x === lang)`,
multi-parameter, `function (x) { ... }`, rest/destructured, and TypeScript typed callbacks, parenthesized arrays (including TS `as const`/`satisfies` assertions) and TypeScript typed callback parameters/return types
`(['zh', 'en']).some(...)`, normalized/wrapped or extra callback arguments
such as `lang.startsWith(x.toLowerCase())` or `lang.startsWith(x, 0)`,
callback/fromIndex `indexOf` variants such as `(x) => lang.startsWith(x)`,
`indexOf(lang, 0)`, `lastIndexOf(lang, 1)`, `includes(lang, 0)`, and
`['zh', 'en'].find(x => lang === x)`); `foo(lang) === 'en'` is not treated as
a language condition, and interpolated locale-condition
literals still do not match. Branch literals nested inside
call arguments/arrays/objects/parentheses (such as `t('key')` arguments),
comments, strings/regex/HTML comments, locale-code tokens, dotted key tokens,
CSS declarations using known or hyphenated properties (`font-weight: 600`,
`color: red`; arbitrary lowercase colon copy such as `status: Active` is still
scanned), CSS-like class tokens (tokens whose first segment is a CSS utility
prefix, whose last segment is a CSS utility suffix or digits, BEM `__`/`--`
names, snake_case or mixed underscore-hyphen tokens such as `btn-primary`,
`bg-red`, `text-red-500`, `foo_bar`, `foo_bar-baz`, `btn__icon`,
`btn--primary`; arbitrary custom class tokens such as `page-title`, `dir-rtl`,
and `step-by-step` are reported), and
non-language ternaries are skipped. During
frontend migration, replace hardcoded branches with `t(...)` in both branches
(or select a catalog key/locale) rather than `ain add`-ing a single-language
literal; for interpolated template branches, use the JavaScript suggestion
(`ain add` with `{placeholder}` tokens such as `{count}`/`{total}`, then
`t("<tag-or-key>", { name: expr })`). Suppress
intentional custom class names, non-UI or remaining style literals with
`ai18n-ignore`, `scan_allowlist`, or `scan_ignore_kinds: [js_language_ternary]`.
Separately, `js_language_map` reports hardcoded user-facing string values in
object literals keyed by locale codes (>=2 locale-code keys, optional `default`/`fallback` keys, e.g.
`({ zh: '中文文案', en: 'English copy' })[lang]` or quoted keys
`{ 'zh-CN': '...', 'en-US': '...' }`), `Object.fromEntries` locale maps from a
pair array or `new Map(...)` (`[['zh', '中文 fromEntries'], ['en', 'English
fromEntries']]`, `new Map([...])`, optional `Object?.fromEntries`, trailing
commas, TS `as const`, >=2 locale-code keys, optional `default`/`fallback`
keys, same value filters including nested object-literal values with technical
keys/values filtered, interpolated templates with JavaScript placeholder
guidance; locale-code values and non-locale key arrays stay silent),
`new Map([['zh', '中文 new Map'], ['en', 'English new Map']])` maps only when
used with a language lookup (chained `.get(lang)`/`.get(locale)` (including optional chaining and wrapped/normalized subjects) or assigned
to a variable later accessed with `.get(language)`; maps without a language
lookup and non-language `.get(role)` stay silent), computed-key maps keyed by a
bare language subject (e.g. `const u = { [lang]: 'Computed key copy' }` or
`{ [(lang || 'en').toLowerCase()]: 'Copy' }`), and object literals inside
language-condition ternary branches (e.g.
`lang === 'zh' ? ({ name: '中文文案', email: '邮箱' }[field] || '') : t('k')`),
including nested locale objects and interpolated template map values with JavaScript placeholder guidance. Technical keys (HTTP/style/config keys) are skipped at field-map layers, nested locale objects are scanned, and map values suppress only known HTTP methods, ISO currency codes, timezone regions, direction tokens (`ltr`/`rtl`), locale codes, CSS/class tokens, and code-like/technical strings; plain uppercase UI copy like `OK`/`CANCEL` and slash copy `Yes/No`/`N/A` still warn, and non-language-branch objects are skipped. Add each value to the catalog and
select it via `t(...)` instead of a locale-keyed or language-branch map;
suppress with `ai18n-ignore`, `scan_allowlist`, or
`scan_ignore_kinds: [js_language_map]`.

Language-conditioned imperative/logical branches without a ternary are
reported as `js_language_branch`: logical fallbacks such as
`(lang === 'zh' && 'Logical and copy') || 'English fallback'` or
`lang === 'zh' && '...'`, `switch (lang) { case 'zh': return '中文 switch 文案';
case 'en': return 'English switch copy' }`, `if (lang === 'zh') { return
'中文 if 文案' } else { return 'English if copy' }`, assignment/declaration
branches inside `if`/`switch` blocks such as `if (lang === 'zh') { label =
'中文 assignment' } else { label = 'English assignment' }` or unbraced
single-statement assignments like `if (lang === 'zh') declared = '中文
declared assignment'; else declared = 'English declared assignment'`, or
single-line `if (lang === 'zh') return '中文 if 单行'; return 'English fallback
line'`.
Branch conditions also recognize derived/alias language variables through simple `const`/`let`/`var` bindings (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), locale Map/Set `.has(lang)` checks
(`map.has(lang)`, `set.has(lang.toLowerCase())`, inline
`new Map([...]).has(String(lang))` / `new Set([...]).has(...)`, optional
`map?.has(lang)` / `map.has?.(lang)`, wrapped/normalized subjects such as
`String(lang)` or `(lang || 'en').toLowerCase()`; receiver-aware: only
inline or variable-bound Map/Set receivers with locale-code literal entries
are recognized, so non-locale `new Map([['a', 'A']])` / `new Set(['read',
'write'])` receivers and non-language `.has(role)` stay silent), and
locale-existence checks (`(lang in labels)` / `lang in labels` with a
locale-keyed object literal/binding like `{ zh: true, en: true }`,
`Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`, `Object.prototype.hasOwnProperty.call(labels,
lang)`, `Object.keys(labels).includes(lang)` / `Object.keys(labels).some((k) => k === lang)` and other
array methods over `Object.keys(labels)`, and truthy locale-map index checks like `labels[lang]`;
non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent).
Single-letter function parameters used as language subjects are inferred for
branch conditions and switch discriminants (`function byParam(l) { if (l ===
'zh') return '中文 param copy'; return 'English param fallback' }`);
language-named parameters (`locale`, `lang`) work as before and arbitrary
non-language parameters (`action`, `role`) stay skipped. In `.js` files plain
assignments are not reported as `jsx_attribute` (JSX attributes remain reported
in JSX/Vue/JSX-context `.js`).
Add values to the catalog and call `t(...)` in every branch; template
interpolation uses `t("<tag-or-key>", { name: expr })` with an `ain add`
source sample. Suppress intentional branch copy with `ai18n-ignore`,
`scan_allowlist`, or `scan_ignore_kinds: [js_language_branch]`.

## Swift / macOS apps (AppKit and SwiftUI)

The `swift` target emits one self-contained Swift file with generated message
constants (`enum Messages` by default, rename with `class`) and a
Foundation-only `I18n` runtime that embeds the manifest and locale catalogs as
JSON, so it works inside a standalone `.app` or SwiftPM executable without
`.lproj` resources. Filter the target to native messages so web-only copy is
not embedded and unused-message diagnostics stay focused:

```yaml
generate:
  - language: swift
    output: macapp/Sources/MyApp/I18n.swift
    class: Messages
    message_namespace: "macapp,common"
    message_scope: shared
```

Filters combine with AND: omit `message_scope` (or use `frontend`) while an
existing catalog keeps all copy as `frontend`-scoped, and choose namespaces or
`message_keys` that actually exist in your manifest; otherwise the target has
nothing to emit. Migrate native strings to a `shared`/dedicated namespace when
you want the strict filter above.

Generated constant names use `<PRIMARY>_<tag>_<slug>`, where the prefix derives
from the catalog source locale (`zh-CN` → `CN_...`, `en-US` → `EN_...`;
`manifest.locale_codes` can override it). Use generated constants for
compile-time-checked tags and the runtime helpers for localization and
language switching:

```swift
button.title = I18n.t(Messages.CN_JehP_thank_you) // EN_... for an en-US source catalog
greetingLabel.stringValue = I18n.t(Messages.CN_JF34_welcome_name, ["name": "小明"])
```

For AppKit apps with their own saved language preference, persist the chosen
locale in `UserDefaults` (or SwiftUI `@AppStorage`), map that preference to
full catalog tags, call `I18n.setLocale(...)` before building windows/menus,
and observe `I18n.didChangeNotification` to re-apply controls when it changes.
AppKit controls do not refresh automatically, so reassign every title, label,
menu, alert, and running-modal string:

```swift
// Persist the user's choice (use @AppStorage("uiLanguage") in SwiftUI views).
func setAppLanguage(_ code: String) {
    UserDefaults.standard.set(code, forKey: "uiLanguage")
    // Stored "zh"/"en" -> full catalog tags; prefer full tags over short prefixes.
    I18n.setLocale(code == "zh" ? "zh-CN" : "en-US")
}

// At launch, before building windows/menus/views:
if let saved = UserDefaults.standard.string(forKey: "uiLanguage") {
    I18n.setLocale(saved == "zh" ? "zh-CN" : "en-US")
}

NotificationCenter.default.addObserver(forName: I18n.didChangeNotification, object: nil, queue: .main) { note in
    // AppKit controls do not refresh automatically: re-apply titles, labels,
    // menu items, alerts, and running-modal copy (or update @AppStorage state).
    reloadLocalizedControls()
}
```

`I18n.locale`, `I18n.setLocale`, `I18n.resetLocale`, `I18n.translate`,
`I18n.t`, `I18n.interpolate`, `I18n.catalog`, and `I18n.catalogKeyed` cover
runtime lookups by tag, semantic key, or unique source text; unknown values
are returned unchanged and missing translations fall back to the primary
locale then the source text. Locale tags from `Locale.preferredLanguages`
(such as `zh-Hans-CN`) are normalized against the catalog (`zh-CN`). The
generated code compiles with Swift 6 strict concurrency.

The generated runtime covers Swift code literals only. `Localizable.strings`
and `InfoPlist.strings` can be generated with the built-in `apple_strings`
target (see [Apple `.strings` / `InfoPlist.strings`](#apple-strings--infopliststrings));
`Info.plist` keys and localized `.lproj` resources must still be declared in
the app bundle for `InfoPlist.strings` entries to take effect.

For native UI copy, `ain scan` detects hardcoded Swift strings in AppKit/SwiftUI
constructors, modifier labels, labeled arguments (including `localizedReason`),
property assignments (including `LAContext` `localizedCancelTitle` /
`localizedFallbackTitle` and ternary branches such as
`label.stringValue = en ? "a" : "b"` across one or more lines),
`withTitles: [...]` arrays, and literal user-facing copy passed to `I18n.t`
(`swift_ui_string` / `swift_ui_property` / `swift_i18n_literal` warnings) while
masking comments and ordinary strings. It also reports NSError `userInfo`
localized keys (`NSLocalizedDescriptionKey`,
`NSLocalizedFailureReasonErrorKey`, `NSLocalizedRecoverySuggestionErrorKey`,
`NSLocalizedFailureReason`, `NSLocalizedRecoveryOptions`) as
`swift_localized_error_text`, strings returned from `LocalizedError`
`errorDescription` / `failureReason` / `recoverySuggestion` implementations,
error-named String/String?-returning helpers (`describe*`, `*errorMessage*`,
`*failureMessage*`, `*cleanMessage*`), and string literals passed as associated
values to `LocalizedError` cases (`swift_localized_error_text`).

Swift scanner heuristic boundaries:

- Same-file `String`-returning helpers with at least one `String` parameter are
  treated as localized helpers; top-level string-literal arguments passed to
  them (for example `wizardText("中文", "English")`) are reported as
  `swift_ui_string`. Dictionary keys and nested call arguments (such as
  `["brand": x]` inside `I18n.t(...)`) are not flagged. Skipped helper names:
  `log`, `debug`, `print`, `trace`, `NSLog`, `dump`, `debugPrint`, `assert`,
  `precondition`, `fatalError`, `write`, `append`, `query`, `exec`.
- All same-file `String`/`String?`-returning helper return literals with
  user-facing text are reported: error-named helpers (`describe*`,
  `*errorMessage*`, `*failureMessage*`, `*cleanMessage*`) as
  `swift_localized_error_text`, others as `swift_ui_string`. Generic helper
  return scanning skips technical helper names (suffixes `code`, `key`, `id`,
  `identifier`, `token`, `status`, `state`, `path`, `url`, `uri`, `ext`,
  `extension`, `mime`, `format`, `date`, `time`, `timestamp`, `slug`, `hash`,
  `signature`, `header`, `query`, `scheme`, `host`, `port`, `version`; names
  containing `language`, `locale`, `authorization`) and short lowercase
  technical tokens (for example `en`, `zh`, `authorized`).
- Code-like values and date/time format tokens are excluded; dictionary keys
  inside `I18n.t` parameter dictionaries or `LocalizedError` dictionaries are
  not flagged.
- `LocalizedError` interpolation keeps `swift_localized_error_text` (with the
  no-`ain add` migration guidance); non-error interpolation is reported as
  `swift_interpolated_string`.

Suppress internal non-UI helpers with `scan_ignore_kinds` (for example
`[swift_localized_error_text]`) or `ai18n-ignore` on false positives. Matched
literals containing interpolation (`\(...)`) are emitted as
`swift_interpolated_string` instead of the domain kind, with no `ain add`
suggestion, except `LocalizedError`-context strings which keep
`swift_localized_error_text` and the same interpolation guidance; convert them
to a catalog placeholder (`"…{name}"`) plus `I18n.t(..., ["name": expr])`.
Multiline Swift strings (`"""..."""`) and raw string literals (`#"..."#`) are
skipped by default; set `scan_swift_multiline: true` to report user-facing
multiline/raw strings as `swift_multiline_string` (suppressible via
`scan_ignore_kinds`). Nested quotes inside interpolation
expressions (for example `"value \(format("x"))"`) are captured in full with
accurate offsets. Custom helper functions defined in another file, helpers
with no `String` parameter, ternary expressions outside recognized UI
properties, and `LocalizedError` cases whose payload is built without a literal
string or whose conforming type is declared in another file are not detected
automatically; treat `ain scan` as advisory and review those manually. Keep catalog changes flowing through `ain add` / `ain set` and then
`ain generate` / `ain update`: hand-editing generated locale or interface files
(for example `messages.gen.ts` or generated Swift constants) leaves the
manifest stale, fails `ain check`, and is overwritten on regeneration — gate CI
with `ain check` to catch drift early. Add the app source directory to
`frontend_source_dirs` to have `ain check` count `Messages.<PRIMARY>_...` and
`I18n.t("key")` usages toward `unused` checks and reject stale generated
identifiers:

```yaml
frontend_source_dirs:
  - macapp/Sources
```

Messages used only by `apple_strings` resources (`Localizable.strings` /
`InfoPlist.strings`) do not need Swift code references: messages selected by
configured `apple_strings` targets automatically count as used and are excluded
from unused/prune checks (see the Apple `.strings` recipe below).

`frontend_source_dirs` scans TS/TSX/JS/JSX/MJS/CJS/Vue/Swift sources only
(and skips only test/build/vendor/output directories plus optional
`frontend_skip_dirs`; application folders like `web/src/rpc`/`web/src/db` are
scanned). When Swift targets are configured, static Swift references are
validated against the union of messages included by those target filters: for
example a `frontend`-scoped key referenced from Swift fails Check when the
`swift` target uses `message_scope: shared`, while a `shared` key included by
that target remains valid. `ain doctor` emits non-fatal `warnings` when a
Swift/frontend target output directory is not covered by
`frontend_source_dirs`, when a non-`apple_strings` codegen target output
directory is outside `scan_dirs`, when Go targets are not covered by
`go_source_dirs` (default `backend`, `cmd`), when `frontend_skip_dirs` hides
frontend source files, when a runtime codegen target includes `usage: resource`
messages (resource/data targets such as `apple_strings`, `markdown`,
`template`, `locale_json`, `locale_json_keyed`, `namespace_manifest`, and
`key_map` do not trigger this warning), when the manifest has `removed_slots`
tombstones with a pinned `generated_version` older than `1.2.0`, or
`identifier_slug`/schema 3 with one at or before `1.2.0`, or when unused
messages exist (excluding `usage: resource` and `apple_strings`-selected
messages).
`apple_strings` targets are excluded from `scan_dirs`/`frontend_source_dirs`
coverage warnings: generated `.strings` outputs are resources, not scan roots
with code references, so you do not need to add `macapp/Resources` to either
list; freshness is checked by `ain check`. `scan_dirs` defaults to the project
root, so omitting it yields no scan-coverage warnings.

### Strict frontend-only or native-only targets

`message_scope: frontend` normally keeps `frontend` **and** `shared` messages
(the same is true for `backend`: it keeps `backend` + `shared`). When a
catalog stores native Swift/macOS copy as `shared` (for example in `macapp` /
`common` namespaces), a web target using `message_scope: frontend` would embed
that native copy too. Add `exclude_shared: true` to keep a target strictly
frontend-only (or use a namespace/key filter to select only web messages):

```yaml
generate:
  - language: vue
    output: web/src/i18n/messages.gen.ts
    message_scope: frontend
    exclude_shared: true        # strict web-only bundle: no shared/native copy
  - language: locale_json
    output: web/src/i18n/en-US.json
    locale: en-US
    message_scope: frontend
    exclude_shared: true
  - language: swift
    output: macapp/Sources/MyApp/I18n.swift
    class: Messages
    message_scope: shared
    message_namespace: "macapp,common"
```

A filtered target that selects zero messages (for example `message_scope:
shared` on a catalog with no shared entries, or `frontend` + `exclude_shared`
with no frontend entries) fails generation and `ain check` with `target ...
filter selected 0 messages` unless you explicitly set `allow_empty: true`
(only a temporary escape hatch; prefer updating the target filter or using the
two-step migration workflow).
Target filters also drive target-aware frontend validation: static references
to visible messages excluded by every relevant web target (or Swift target)
fail Check. For example, a shared message `common.ok` included by the Swift
target but excluded by all web targets fails a web `t("common.ok")` while Swift
usage remains valid. Dynamic-key string literals for excluded messages are
ignored for both violations and usage; allowed dynamic literals count as used.
Usage counts in `ain check --json` are global across all configured
`frontend_source_dirs`/`go_source_dirs`: a `shared` message referenced from
Swift still counts toward `frontend_used`/`used` even when web targets exclude
it, and there is no per-target/per-platform-target breakdown. The
`usage_by_language` and `used_by_language` maps break static references down by
language (`go`, `ts`, `tsx`, `js`, `jsx`, `mjs`, `cjs`, `vue`, `swift`); use
separate catalogs/projects when sharing one catalog between web and native apps
requires independent unused accounting.

### Separate Go module / Wails-style shell

A Wails desktop shell in its own Go module (for example `wailsapp/`) can share
the same catalog with the main server/web project. Emit both constants
(`go_output`, a `MessageKey` file) and runtime helpers (`go_runtime`) into the
same package directory, scope both to the shell's messages, and point the
source-scanning directories at the shell's Go and Vue/Wails shell sources:

```yaml
go_output: wailsapp/i18n/messages_gen.go
go_output_scope: backend
go_output_namespace: wails          # or "wails,common" if shared messages exist
go_source_dirs:
  - wailsapp
frontend_source_dirs:
  - frontend/src                    # shared Vue app sources
  - wailsapp/frontend               # Wails shell Vue sources
generate:
  - language: go_runtime
    output: wailsapp/i18n/runtime_gen.go
    package: i18n
    message_scope: backend
    message_namespace: wails
  - language: vue
    output: frontend/src/i18n/messages.ts
    message_scope: frontend
    exclude_shared: true            # strict web-only bundle (no native/shared copy)
```

- `go_runtime` alone provides runtime helpers (`M`, `Text`, `Translate`, ...)
  but not the `EN_*` `MessageKey` constants; pair it with `go_output` in the
  same package. When the package already defines `MessageKey` (via
  `go_runtime`), `go_output` omits its fallback type declaration.
- `message_scope: backend` includes `shared` messages. If native Swift/shared
  messages share the catalog (for example namespace `macapp`/`common`), add
  `message_namespace` on the `go_runtime` target and `go_output_namespace` for
  the constants (`wails` above) so shared native copy is not compiled into the
  Wails runtime. Alternatively use a dedicated namespace for shell messages.
  Web bundles using `message_scope: frontend` also include `shared` by default;
  add `exclude_shared: true` to keep native/shared copy out of the web bundle.
- `go_source_dirs` accepts any project-relative directory, including a
  separate Go module; run `go vet`/`go test` inside that module as usual. After
  pointing `go_source_dirs` at new shell sources, run `ain update` to refresh
  manifest reference locations (and the SQLite index) before `ain check`;
  otherwise `check` reports stale locations. Keep the shell's `.strings`/front-end
  copy in sync by running `ain generate` and `ain update` / `ain check` from
  the repository root. A minimal copy-paste config is also in
  [`configuration.md`](configuration.md#wails--separate-go-module-shell);
  `ain doctor` warns when non-`apple_strings` target output directories are
  outside `scan_dirs`, `frontend_source_dirs`, or `go_source_dirs`.
- **Single canonical catalog + `ain add` order:** keep one canonical catalog
  (for example the server repo) as the source of truth. When a wrapper/Wails
  project carries its own copy, sync the canonical copy first (`ain merge
  <canonical>/backend/i18n/manifest.json --dry-run --json`, then for real),
  then add wrapper-specific messages after it with explicit semantic keys
  (`ain add ... --key wrapper.foo`). Tags are derived from `(seed, slot)`, so
  parallel divergent slot allocation shifts every later tag; merging reuses
  matching messages by key/tag/source+context and reports any retagging in
  `tag_map`/`changes` for reference updates.

### Apple `.strings` / `InfoPlist.strings`

The Swift target embeds its catalog in `I18n.swift` for Swift code literals.
Use the built-in `apple_strings` target to generate `Localizable.strings` /
`InfoPlist.strings` directly from the catalog instead of hand-writing or
scripting `.strings` files. Store Info.plist keys as per-message `strings_key`
metadata so `.strings` keys use Apple names while semantic keys stay stable:

```bash
ain add "MyApp" --key app.display_name --strings-key CFBundleDisplayName \
  --translation zh-CN="我的应用"
ain add "Used to scan QR codes" --key camera.usage_description \
  --strings-key NSCameraUsageDescription \
  --translation zh-CN="用于扫描二维码"
ain edit-source --key app.display_name --strings-key CFBundleName --json
```

```yaml
generate:
  - language: apple_strings
    output: macapp/Resources            # en.lproj/Localizable.strings, zh-Hans.lproj/Localizable.strings, ...
    class: Localizable
    message_scope: shared
    message_namespace: "macapp,common"
  - language: apple_strings
    output: macapp/Resources            # en.lproj/InfoPlist.strings, zh-Hans.lproj/InfoPlist.strings, ...
    class: InfoPlist
    # message_keys match semantic keys/tags (not strings_key)
    message_keys: "app.display_name,camera.usage_description"
  # Optional: distinguish locales whose built-in aliases collide (en-US/en-GB -> en)
  # - language: apple_strings
  #   output: macapp/Resources
  #   class: InfoPlist
  #   message_keys: "app.display_name"
  #   locale_dirs:
  #     en-US: en-GB
  #     zh-CN: zh-Hans-CN
```

**Moving InfoPlist entries to a dedicated namespace (two-step migration).**
Resource-only InfoPlist entries should not be embedded in the Swift runtime
target. Move them to a dedicated namespace such as `macapp_resources` with
`usage: resource`, point the `InfoPlist` target at that namespace, and keep the
`swift` target filtered to `macapp,common`:

```json
[
  {"tag": "DrFj", "namespace": "macapp_resources", "usage": "resource"},
  {"tag": "JF34", "namespace": "macapp_resources", "usage": "resource"}
]
```
(Use your catalog's actual tag/UNID values; `ain add --batch-file` selects
existing messages by `tag`/`unid`, or by `key` together with the matching
`source`/`context`.)

```bash
# Step 1: update metadata without rendering codegen targets.
ain add --batch-file moves.json --no-generate
# Step 2: update the apple_strings target filter in the config (YAML below),
# then regenerate every target.
ain update
```

```yaml
generate:
  - language: swift
    output: macapp/Sources/MyApp/I18n.swift
    class: Messages
    message_namespace: "macapp,common"
    message_scope: shared
  - language: apple_strings
    output: macapp/Resources
    class: InfoPlist
    message_namespace: macapp_resources
```

Batch items select existing messages by `tag`/`unid`, or by `key` with matching
`source`/`context` (use only the fields to change), and `--no-generate` skips codegen targets while still updating the
manifest, locales, and Go output. Do not run the metadata change in one batch
with codegen enabled: the old `InfoPlist` target filter (for example
`message_namespace: macapp` + `message_keys: ...`) matches zero messages after
the metadata change, and the empty-target guard rejects the whole batch
atomically. `allow_empty: true` is only a temporary escape hatch; update the
target filter in step 2 instead. After step 2, the `swift` target no longer
includes the resource entries, so `ain doctor` emits no runtime
`usage=resource` warning. If a runtime target does include them, doctor warns:
`generate target <lang> (<output>) includes N usage=resource message(s) (<tags>); resource-only messages usually belong in resource targets such as apple_strings — use a dedicated namespace or message_namespace/message_scope/message_keys filters to keep them out of runtime output`.
Resource/data targets (`apple_strings`, `markdown`, `template`,
`locale_json`, `locale_json_keyed`, `namespace_manifest`, `key_map`) do not
trigger this warning.

```bash
# One-off generation (all locales, deterministic order; --locale restricts to one)
ain generate --language apple_strings --out macapp/Resources
ain generate --language apple_strings \
  --out 'macapp/Resources/{locale_dir}.lproj/Localizable.strings' --class Localizable
ain generate --language apple_strings \
  --out 'macapp/Resources/{locale_dir}.lproj/InfoPlist.strings' --class InfoPlist --locale en-US
```

- Output is `<out>/<locale-dir>.lproj/<Class>.strings` for a directory, using
  Apple-standard locale directory aliases by default (`en-US` → `en.lproj`,
  `zh-CN`/`zh-SG` → `zh-Hans.lproj`, `zh-TW`/`zh-HK` → `zh-Hant.lproj`,
  `ja-JP` → `ja.lproj`, `ko-KR` → `ko.lproj`, `es-ES` → `es.lproj`,
  `fr-FR` → `fr.lproj`, `sr-Latn-RS` → `sr-Latn.lproj`; other locales fall back
  to the language subtag or language-script). Pattern outputs replace `{locale}` with the raw tag
  and `{locale_dir}` with the mapped directory alias. `locale_dirs` overrides
  aliases per target; if two locales resolve to the same output path
  (for example `en-US` and `en-GB`), rendering fails and asks for `locale_dirs`.
  Locales are generated in deterministic order (primary first, then
  `locale_order`, then sorted); `locale`/`--locale` restricts to one locale.
- Keys use `strings_key` when set, then the semantic key when present, else the
  generated tag (`strings_key` → `key` → `tag`); use `strings_key` for
  `CFBundleDisplayName`, `NSCameraUsageDescription`,
  `NSLocationWhenInUseUsageDescription`, etc. `strings_key` values (1–128
  characters starting with an ASCII letter or digit, then letters/digits/`_ . :
  / -`) must be unique across the manifest and follow `ain add`/batch JSON `strings_key` or
  `ain edit-source --strings-key`. `message_keys` selection still matches
  semantic keys/tags, not `strings_key`. Values are the locale translation with
  canonical source fallback when missing/empty. Duplicate keys are an error.
  Backslash, double quote, newline, CR, and tab are escaped; generated provenance
  comments are included.
- Messages selected by any configured `apple_strings` target (after
  `message_scope`/`message_namespace`/`message_keys` filters) automatically
  count as used and are excluded from `ain check` unused counts/`unused_tags`/
  `unused_keys`, `ain doctor` unused warnings, and `ain remove --prune-unused`,
  because generated `.strings` resources have no static code references.
  InfoPlist strings therefore do not need fake Swift references, and
  `remove --prune-unused` will not delete them. For other resource-only entries
  (for example manual `.strings` keys or `markdown`/`template` outputs), set
  `usage: resource` with `ain add --usage resource`, batch JSON `usage`, or
  `ain edit-source --usage resource` (empty clears); explicit resource usage is
  protected from pruning the same way. `ain doctor` warns non-fatally when a
  runtime codegen target (`go`, `go_runtime` (alias `go-runtime`), `python`, `javascript`/`js`,
  `typescript`/`ts`, `react`, `vue`, `vue_runtime` (alias `vue-runtime`), `angular`, `rust`, `php`,
  `java`, `csharp`/`cs`/`c#`, `ruby`/`rb`, `kotlin`/`kt`, `swift`, and built-in `go_output`) includes
  `usage: resource` messages:
  `generate target <lang> (<output>) includes N usage=resource message(s) (<tags>); resource-only messages usually belong in resource targets such as apple_strings — use a dedicated namespace or message_namespace/message_scope/message_keys filters to keep them out of runtime output`.
  `apple_strings` and other resource/data targets (`markdown`, `template`,
  `locale_json`, `locale_json_keyed`, `namespace_manifest`, `key_map`) do not
  trigger this warning. Use a dedicated namespace (for example
  `macapp_resources`) or target filters to keep resource-only entries out of
  runtime output; see the two-step migration above.
- `ain check` validates every generated `.strings` file for freshness;
  `ain generate --json` lists every generated path. Use the built-in
  `en.lproj`/`zh-Hans.lproj`/`zh-Hant.lproj` directories directly in Xcode; use
  `locale_dirs` only when your project needs different names.
- `InfoPlist.strings` still needs matching keys in `Info.plist` and the
  localizations declared in the app bundle (for example `CFBundleDisplayName`
  and the app's supported localizations). Keep `Localizable.strings` keys
  aligned with the semantic keys referenced by `NSLocalizedString(...)`;
  generated Swift code still uses `I18n.t(...)`.

See [`codegen.md`](codegen.md#apple-strings-apple_strings) for the full target
reference.

### Changing the catalog source locale

Switching the primary locale (for example `zh-CN` -> `en-US`) means promoting
existing translations to canonical `source` values while preserving every
tag, slot, semantic key, context, description, namespace, scope, and non-primary
translation. Use the built-in command:

```bash
# Preview validation and the rejection report without writing.
ain set-source-locale en-US --dry-run --json
# Apply and write old->new variable mappings for updating code references.
ain set-source-locale en-US --mapping-out locale-migration.json
# Or invoke the alias (no --mapping-out):
ain convert --promote-locale en-US
```

The promoted locale's translations become the new `source` messages, the old
source locale's canonical text is demoted to its translation, `manifest.json`
`source_locale` and config `source_locale` are updated, and generated outputs
are refreshed. Validation runs up front and collects every rejected message
(tag/key/source/reason): missing or blank translations in the promoted locale,
CJK characters for `en*` source locales, and placeholder/format-verb
incompatibilities with existing non-empty translations. Nothing is written if
any message is rejected; `--json` prints the full `rejected` array and includes
`old_variable_prefix`, `new_variable_prefix`, `renamed_variables`, and
`mapping_out`.

Because generated variable names embed the primary locale code (for example
`EN_<tag>_<slug>` → `CN_<tag>_<slug>`), promotion renames variables even though
tags and keys stay the same. `--mapping-out <path>` writes a mapping JSON file:

```json
{
  "schema_version": 1,
  "from": "zh-CN",
  "to": "en-US",
  "old_variable_prefix": "CN",
  "new_variable_prefix": "EN",
  "mappings": [
    { "tag": "JehP", "key": "default.thank_you", "source": "Thank you", "old_variable": "CN_JehP_thank_you", "new_variable": "EN_JehP_thank_you" }
  ]
}
```

Update code references from the mapping, then run `ain update` to refresh
manifest locations and the SQLite index, followed by `ain generate` /
`ain check`. Tags never need to be re-generated when only `source_locale` and
`source` texts change; do not reorder manifest messages or run `ain init`.
`ain convert --promote-locale <locale>` is an alias and cannot be combined with
`--to` or other conversion flags. Remember the English-primary CJK guard: when
the new source locale starts with `en`, source strings must not contain CJK
(for example use a generic English brand source `MyApp` / a `{brand}` placeholder and put `我的应用`
in the `zh-CN` translation); CJK validation errors name the offending code
point, category, and rune index. `ain check` validates complete locales,
placeholders/fmt verbs, and generated-file freshness after the migration. To
edit one source text without changing its tag, use
`ain edit-source --key <key> --source "<text>"`.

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
  (`locations_db`, default `locations.sqlite` next to the manifest, e.g.
  `backend/i18n/locations.sqlite`: files whose size and nanosecond mtime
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
func HelloNotice(locale string) string {
    return i18n.Translate(locale, i18n.M(i18n.EN_DrFj_hello_world))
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
`ain update` when the target list is useful. `--quiet --json` prints the
compact structured update report without the `generated` path array.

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
incremental SQLite location index (`locations_db`, default `locations.sqlite`
next to the manifest) at an ignored/untracked path; it is a local cache rebuilt
by `ain update`, not a committed artifact. The hint is informational when you
use `ain locations`: `ain doctor` does not parse `.gitignore`, and its hint
reads `Run ain update to build the optional SQLite location index for ain
locations, or keep locations_db on an ignored/untracked path if you do not
commit it (doctor does not parse .gitignore).` Configured generated output paths are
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
| Add a canonical message + translations + regenerate every configured interface | `ain add "Thank you" --key common.thank_you --translation zh-CN="谢谢" --translation ja-JP="ありがとう" --translation ko-KR="감사합니다"` |
| Modify one translation by source text (refreshes configured codegen targets) | `ain set fr-FR --source "Thank you" --text "Merci."` |
| Modify many translations (spreadsheet or AI agent) | `ain export translations.csv` → edit → `ain import translations.csv` |
| Refresh reference locations, incrementally refresh the SQLite location index, scaffold missing tags in existing locales, and regenerate all configured interfaces | `ain update` (add `--quiet` to print only the summary line) |
| Watch Go sources and run the incremental refresh automatically when metadata changes | `ain watch` (`--interval <duration>`, `--once`) |
| Regenerate all configured interfaces | `ain generate` |
| Validate everything (fail-closed) | `ain check` (or `ain check --json`) |
| Remove one message without retagging survivors | `ain remove <tag\|key> --keep-slots [--dry-run] [--json]` (default remove compacts slots and reports mappings; `--keep-slots` tombstones the slot in `removed_slots`) |
| Prune all unused messages safely | Review `unused_tags`/`unused_keys` in `ain check --json`, then `ain remove --prune-unused --dry-run [--json]` and rerun without `--dry-run` (stable tombstones are the default; `--compact` compacts remaining messages once; messages with `usage: resource` and `apple_strings`-selected messages are protected) |
| Find remaining hardcoded copy (reported errors exit `1`; `--strict` fails warnings too) | `ain scan` (or `ain scan --json`) |
| Jump to every `file:line` + byte range using a message variable/source | `ain locations --source "<text>"` (or `--tag`/`--variable`/`--file`, `--json`) |

Local loop after adding code references or messages:

```bash
ain add "New message" --key feature.new_message --translation ja-JP="新しいメッセージ"   # assigns tag, scaffolds locales, refreshes generated files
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
`ain check` counts them under `unused_entries`). Prune them in one batch with
`ain remove --prune-unused --dry-run --json` after reviewing `unused_tags`/
`unused_keys`; stable tombstoned slots (`removed_slots`) are the default so
surviving tags and generated constants do not churn. Use `--keep-slots` for a
single removal without retagging, or `--compact` with `--prune-unused` to
compact sequentially (reporting retag mappings). Messages with
`usage: resource` and messages selected by configured `apple_strings` targets
are excluded from unused counts and protected from pruning. Tombstones make
the manifest `schema_version: 2` (or `3` when `identifier_slug` fields are
present); without newer fields it stays/normalizes to lower versions (`--compact`
clears tombstones; schema is 1/2/3 depending on remaining
`removed_slots`/`identifier_slug`). Older ai18n binaries reject schema versions they
do not know at the header with an `unsupported manifest header` error, so
bump `generated_version` and upgrade before editing with older binaries, and
upgrade before pruning. `ain doctor` adds a non-fatal unused-message warning
pointing at this workflow, plus a warning when a tombstoned manifest's pinned
`generated_version` base semver is older than `1.2.0` or a schema-3/
`identifier_slug` manifest's is at or before `1.2.0`.

Never edit the manifest seed, tags, or generated files by hand; edit locale
files through `ain set` or `ain import`. Use `ain check --json` and
`ain missing --json` when a script or agent needs machine-readable output.

### Multi-namespace / scoped catalogs

A single manifest can mix frontend and backend messages with semantic
`key`, `namespace`, and `scope` metadata. Write paths (`ain add`/batch,
`ain update`, `ain convert`) deterministically backfill missing semantic keys
for unkeyed messages (conforming `default.<source_slug>` keys, with an `_<8hex>` suffix when a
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
entry that has any metadata (`key`/`strings_key`/`usage`/`context`/`namespace`/`scope`/`description`)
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
