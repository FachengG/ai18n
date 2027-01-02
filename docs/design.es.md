**English** | [简体中文](design.zh-CN.md) | [日本語](design.ja.md) | [한국어](design.ko.md) | [Español](design.es.md)

# Diseño de ai18n

`ai18n` es una herramienta de catálogo de mensajes para la era de la IA. Los
agentes de programación con IA escriben y modifican código muy rápido,
incluidos textos visibles y mensajes de error, pero las personas siguen
teniendo que revisar, traducir y aprobar lo que se publica. Este documento
explica las decisiones de diseño de `ai18n`. Para firmas exactas de API,
formatos de archivo y salidas del CLI, consulta
[`technical.md`](technical.md), [`configuration.md`](configuration.md) y
[`cli.md`](cli.md).

## Objetivos y no objetivos

**Objetivos**

- **Centralizado:** cada mensaje visible y cada cadena de error vive en un
  único manifiesto con el texto canónico en el idioma primario y archivos JSON
  por locale.
- **Trazable:** cada mensaje tiene una etiqueta estable, una variable generada
  legible, interfaces generadas para frontends/backends y referencias exactas
  al código (`file:line` y desplazamientos de byte).
- **Verificable:** `ain check` falla cerrado ante traducciones faltantes,
  archivos generados obsoletos, deriva de seed/etiquetas, desajustes de
  marcadores/verbos de formato y llamadas directas `i18n.M("literal")`.
  `ain scan` encuentra texto hardcodeado que rodea el catálogo.
- **Revisable por humanos:** con abrir un repositorio, quien revisa ve el texto
  canónico, las traducciones, las interfaces generadas y todas las líneas de
  uso. «La IA genera. Las personas revisan. ai18n mantiene todo conectado.»

**No objetivos:** `ai18n` no es un servicio de traducción en tiempo de
ejecución, un motor de plurales/fechas ni un almacén de secretos. Las etiquetas
y seeds son identificadores deterministas, no tokens de autenticación. El
comportamiento de i18n en ejecución (cambio de idioma, plurales, fechas/números,
SSR/hidratación, respaldo) está en [`faq.md`](faq.md).

## Por qué se necesita este diseño

- **El texto disperso no se puede auditar.** Las cadenas incluidas en handlers
  Go, componentes React/Vue/Angular y scripts parecen código normal y escapan de
  la revisión.
- **Se arregla un lugar y se olvida otro.** Actualizar solo el inglés sin las
  traducciones correspondientes hace que los idiomas diverjan en silencio.
- **Las ediciones parciales de IA crean riesgos de cumplimiento y pérdidas
  reales.** Un agente puede actualizar solo el inglés y los clientes ven
  instrucciones antiguas o contradictorias en otros idiomas; la pérdida recae
  en los programadores, no en la IA. Un catálogo central y una verificación
  fail-closed hacen visibles esos huecos antes de publicar.
- **Las claves opacas no se pueden revisar.** `error.msg.42` no dice nada;
  `EN_DrFj_hello_world` se explica solo en el código y en los
  diffs.

## Arquitectura

```text
config (.ai18n.json / YAML) → backend/i18n/manifest.json + locales/ (JSON o fuente .i18n)
                                   │
        ┌──────────────────────────┼───────────────────────────┐
        ▼                          ▼                           ▼
 generated interfaces      SQLite location index        validation & scan
 (Go/Python/JS/TS/React/   (line + start_byte/end_byte)  (ain check / scan)
  Vue/Angular/Rust/PHP/
  Java/C#/Ruby/Kotlin/Swift)
```

- **`internal/catalog/catalog.go`**: gestor de manifiesto/locales, códec de etiquetas
  deterministas, nombres de variables, validación y escaneo AST de usos Go.
- **`internal/catalog/tools.go`**: recorrido CSV/TSV y generación de código para 23 destinos (14 destinos de lenguaje más Apple strings y destinos de runtime/plantilla).
- **`internal/catalog/scan.go`**: orquestación del escáner de texto hardcodeado (errores y advertencias).
- **`internal/scan/`**: motor JS/TS/JSX/TSX/Vue basado en analizador (esbuild vendorizado en `internal/thirdparty/esbuild/` mediante el adaptador `jsparse`, divisor SFC de Vue, registro de reglas `rules.go`, corpus de fixtures y metadatos de reglas deterministas).
- **`internal/codegen/`**: registro de destinos de código y plantillas de runtime embebidas (`templates/*.tmpl`); los metadatos de destinos y las plantillas viven aquí mientras la renderización permanece en `internal/catalog`.
- **`internal/naming/`**: códec de etiquetas, identificador de locale y nombres de variables compartidos con el puente WASM.
- **`internal/config/`**: modelo de configuración estricto, validación y lectura/escritura JSON/YAML.
- **`internal/index/`**: tipos del índice de ubicaciones, consultas SQLite y validación de intervalos de watch.
- **`internal/doctor/`**: tipo de informe doctor y ayudas puras de seed/versión/destinos.
- **`internal/catalog/frontend.go`**: escáner de usos/referencias desconocidas de frontend para `frontend_source_dirs`.
- **`internal/catalog/backfill.go`**: relleno automático determinista de claves semánticas.
- **`internal/catalog/comments.go`**: formato de comentarios generados `Translations:` para todos los locales.
- **`internal/catalog/order.go`**: orden de salida barajado determinista con SHA-256.
- **`internal/catalog/retag_hint.go`**: sugerencias de recandidato para variables generadas obsoletas.
- **`internal/catalog/doctor.go`**: diagnósticos de solo lectura de `ain doctor`.
- **`internal/catalog/ignore.go`**: comparador compartido de exclusiones estilo gitignore.
- **`internal/catalog/locations.go` / `internal/catalog/locations_db.go`**: índice SQLite incremental de
  ubicaciones.
- **`internal/catalog/watch.go`**: vigilante por sondeo de metadatos.
- **`cmd/ain`**: CLI; **`cmd/ai18n-wasm/` + `npm/`**: puente WebAssembly y canal npm;
- **`internal/localeid`**: tabla integrada de subetiquetas de idioma → códigos.

## Catálogo e identificadores

- **Configuración primero:** `ain init --source-locale <locale>` crea la
  configuración, `manifest.json` y el archivo del locale primario. La
  configuración es JSON/YAML estricta (campos desconocidos rechazados).
  Cualquier locale BCP-47 funciona; no hay idioma destino por defecto. El
  diseño predeterminado es `backend/i18n/` y `go_source_dirs` usa `backend` y
  `cmd` por defecto; todo es configurable.
- **Etiquetas estables:** 4–12 caracteres (modo Basic de handyid, sin prefijo) del alfabeto de 20 caracteres
  para escritura a mano generado por `github.com/FachengG/handyid v1.0.9`
  (alfabeto barajado + permutación Feistel de cuatro rondas, ~4,3×10¹⁵
  posiciones). La seed se guarda en `manifest.json`. La seed predeterminada es
  `ai18n`; las seeds de texto plano personalizadas (`--seed` o un valor
  aleatorio `--random-seed`) se eligen solo en `init` y separan el espacio de
  nombres de todas las etiquetas. No se usan valores de seed estructurados de handyid ni
  perfiles Enhanced/checksum, modo criptográfico ni firmas. Cambiar o perder
  una seed reinicia todas las etiquetas; el CLI avisa y `check` falla cerrado
  ante deriva.
- **Variables legibles:** `<PRIMARY>_<UNID>_<slug>`
  (por ejemplo `EN_DrFj_hello_world`,
  `JP_5yjP_こんにちは`, `CN_eH3P_美好的一天`). Si el
  compilador destino acepta Unicode se conserva el original; si no, se degrada
  a romanización/pinyin Unidecode. La tabla `localeid` cubre 88 subetiquetas de
  idioma (ver la tabla P.D. de referencia más abajo);
  subetiquetas desconocidas se pasan a mayúsculas y `locale_codes` en el
  manifiesto permite sobrescribir/extender códigos.
- **Validación:** `ain check` verifica integridad de manifiesto/seed/etiquetas,
  completitud de locales, regla CJK para locales `en*`, verbos `%` de Go,
  conteo/orden de marcadores `{name}`, ubicaciones de referencia, frescura de
  archivos generados y usos Go `i18n.EN_*` (un `i18n.M("literal")` directo
  falla).

## Índice incremental de ubicaciones y watch

- **Índice SQLite:** `locations.sqlite` junto al manifiesto (por ejemplo `backend/i18n/locations.sqlite`) guarda
  `indexed_files(file, sha256, size, mtime_ns, scanned_at)` y
  `message_locations(tag, variable, source, file, line, start_byte, end_byte)`.
  `line` empieza en 1 para humanos; `start_byte..end_byte` empieza en 0 y
  cubre exactamente el selector `i18n.VarName` o el literal de clave semántica para ediciones directas de IA o
  editores.
- **Actualización incremental:** `ain update` compara primero `size` y
  `mtime_ns` (sin cambios → reutiliza filas sin leer el archivo); si cambian
  los metadatos, SHA-256 distingue un cambio solo de metadatos (conserva filas)
  de contenido nuevo/cambiado (re-analiza) y elimina filas de archivos
  borrados. `ain check` sigue siendo un escaneo completo independiente. Solo se
  indexan referencias de código Go; el uso de frontend escanea los archivos fuente directamente.
- **Reglas de exclusión:** `ignore` en la configuración más archivos
  `.ai18nignore` / `ai18nIgnore` por directorio con patrones estilo gitignore
  (`*`, `**`, `?`, `[...]`, `/` inicial, `/` final, `/**` final, negación `!`)
  aplicados al escaneo Go, al índice, a `watch` y a `scan`. `scan_ignore` es
  solo del escáner.
- **Watch (sondeo estilo air):** `ain watch` usa siempre sondeo portátil de
  metadatos (ruta, tamaño, mtime en nanosegundos) en lugar de eventos
  fsnotify/inotify, el mismo compromiso que `poll = true` / `poll_interval` de
  air. La propagación de eventos nativos no es fiable en Docker Desktop, WSL2
  y `/mnt/c` (9P). El intervalo es de 30s por defecto y configurable de 100ms a
  24h (`watch_interval`, `--interval`). Limitación: una edición que conserva
  tamaño y mtime en nanosegundos no se detecta hasta que cambian los metadatos.
  macOS y Linux están verificados; los binarios de Windows se publican pero
  `watch` en Windows **aún no está probado** (ver
  [`configuration.md#watch-platform-behavior`](configuration.md#watch-platform-behavior)).

## Escáner y generación de código

- **Escáner:** `ain scan` reporta `i18n.M("literal")` directo como error y
  texto hardcodeado de UI/errores detectado mediante reglas como advertencia
  (reglas AST basadas en analizador para JS/TS/JSX/TSX/Vue; reglas heurísticas
  de regex/lexer para Go/Python/Swift); admite `ai18n-ignore` / `ai18n-ignore-file`, reglas de exclusión compartidas
  y `--strict`. Se enmascara el texto interior de `<code>`/`<pre>` en HTML/JSX,
  se omiten archivos Go con la cabecera estándar `// Code generated ... DO NOT
  EDIT.` antes de la cláusula `package`, y no se reportan tokens de
  fecha/hora de marcador en texto o atributos de cadena de JSX/Vue.
- **Generación de código:** 14 destinos de lenguaje (`go`, `python`,
  `javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `angular`, `rust`, `php`,
  `java`, `csharp`, `ruby`, `kotlin`, `swift`) más destinos de runtime/recursos
  (`apple_strings`, `go_runtime`, `namespace_manifest`, `key_map`, `locale_json`,
  `locale_json_keyed`, `vue_runtime`, `markdown`/`template`) generan
  constantes nativas y ayudantes de runtime (`MessageKey` en Go,
  `I18nProvider`/`useI18n` en React, `createI18n`/`createReactiveI18n`/`provideI18n`/`useI18n` en Vue,
  `I18nService` con `@Injectable` en Angular, etc.). Los filtros
  `message_namespace`/`message_scope`/`message_keys`/`message_keys_file`
  seleccionan mensajes; los destinos configurados se refrescan en
  `add`/`set`/`update`/`generate` y se comprueba su frescura. Los comentarios
  de mensajes generados incluyen listas `Translations:` de todos los locales,
  los comentarios de metadatos `.i18n` usan `compact` por defecto (una línea
  para cada entrada con metadatos; `duplicates` es un alias heredado de
  `compact`) y las salidas derivadas del catálogo usan un orden barajado
  determinista SHA-256 compartido entre locales y destinos.
- **Tablas de traducción:** `export`/`import` CSV/TSV con validación atómica y
  conservación de etiquetas y marcadores, para hojas de cálculo o agentes de IA.

## Metadatos semánticos, migración por lotes y diagnóstico

- **Metadatos opcionales:** los mensajes admiten `key` (identificador semántico único), `context` (distingue textos fuente idénticos), `description`, `namespace` y `scope` (`frontend`, `backend`, `shared`). Las rutas de escritura rellenan automáticamente claves semánticas deterministas para mensajes sin clave (las existentes se conservan), de modo que los mapas de claves y los comentarios de metadatos siempre están disponibles; sin otros metadatos el contenido restante no cambia. Al igual que `msgctxt` de gettext o los IDs de Fluent, el mismo texto inglés puede tener traducciones distintas según el contexto sin modificar la fuente.
- **Identificadores y mapas de claves:** los mensajes con clave derivan el slug del identificador desde la clave (`sync.readiness.title` → `EN_DrFj_sync_readiness_title`). Los catálogos con claves emiten mapas semánticos (`MessageKeys` en Go, `messageKeys` en JS/TS/React/Vue/Angular, `MESSAGE_KEYS` en Python); el runtime generado de frontend resuelve tanto tags como claves semánticas.
- **Espacios exactos:** `Add` / `AddMessage` / `SetTranslation` conservan los espacios del texto fuente y de la traducción; la entrada CLI desde archivo/stdin elimina solo un salto de línea final salvo con `--exact`.
- **Lotes y migración:** `ain add --batch-file` (array JSON o NDJSON) y `ain migrate` (JSON heredado anidado) validan todas las entradas de forma atómica y escriben manifiesto/locales/generados una sola vez (coste lineal), con `--dry-run`, `--no-generate` y `--json`. Las entradas con misma clave+fuente se reutilizan, por lo que reejecutar es idempotente.
- **Diagnóstico:** `ain doctor [--json]` realiza comprobaciones de solo lectura y ofrece sugerencias accionables; `locations_db: none` desactiva el índice SQLite opcional mientras el escaneo Go sigue actualizando las ubicaciones del manifiesto. Las referencias obsoletas `EN_<old-tag>_<slug>` añaden sugerencias ordenadas `(did you mean EN_...? ...)` cuando existe un mensaje del manifiesto con el mismo prefijo locale-code y slug.
- **Referencias:** gettext (`msgctxt`/`msgmerge`), Fluent (IDs separados de valores), vue-i18n/i18next (claves, namespaces, runtime), Lingui (IDs explícitos y catálogos), goi18n (flujos de fusión) y extractores de frontend. Los elementos anteriores del plan (runtime Go generado, runtime Vue reactivo, chunks perezosos por namespace, escáner de uso frontend, cabeceras de versión y orden de marcadores) ya están implementados; véanse los añadidos de runtime y flujo abajo.

- **Añadidos de runtime y flujo:** `go_runtime` generado incrusta manifest/locales y expone catálogos filtrados por scope y helpers de traducción; `namespace_manifest` emite metadatos legibles por servidor (namespace/key/tag/scope); el runtime Vue añade locale reactivo, formato Intl, `te` e interpolación por slots con `I18nT`; `frontend_source_dirs` añade comprobaciones de uso/referencias desconocidas en frontend; `placeholder_order: any` permite reordenar marcadores con nombre manteniendo recuento estricto; las cabeceras generadas incluyen procedencia schema/seed/version; `go_output` es autocontenido (tipo mínimo condicional `MessageKey`) y `go_runtime` exporta `Source`/`Text`; el runtime Vue añade respaldo global y `createI18nPlugin`.

## Diseño de distribución

Cada canal tiene una página propia en [`install/`](install/README.md) y un
README de canal donde corresponde dentro del repositorio:

- **GitHub Releases** ([guía](install/github-releases.md)): binarios estáticos
  `CGO_ENABLED=0` para 16 plataformas modernas de 64 bits (se excluyen los
  objetivos heredados de 32 bits x86/ARM; todos compatibles con SQLite en Go
  puro), archivos `.tar.gz`/`.zip` y
  `checksums.txt`; los recursos de Windows se publican pero no se han probado en
  ejecución.
- **go install** ([guía](install/go-install.md)): Go module proxy con Go 1.27+;
  sin ldflags la versión se lee de la información de build de Go.
- **npm** ([guía](install/npm.md), [`npm/README.md`](../npm/README.md)):
  paquete JavaScript/TypeScript con scope `@good4everyone/ai18n` (npm rechaza el
  nombre sin scope `ai18n` por parecerse a `a-i18n`; el comando instalado es
  `ain`). El lanzador CLI de Node.js descarga y verifica con SHA-256 el
  binario de la release correspondiente; el mismo paquete expone la API JS/TS
  sobre WebAssembly.
- **Código fuente** ([guía](install/source.md)): `make build`, compilación
  cruzada y `make dist`/`make wasm`/`make npm-pack` locales.

## Revisabilidad e invariantes

- El manifiesto es la única fuente de verdad; los archivos de locale, el código
  generado y las filas del índice derivan de él.
- Las etiquetas y el formato de manifiesto/locales están congelados en la línea
  1.1.x; no se puede cambiar la semántica de etiquetas/slots sin migración.
- Mantén la simetría entre idioma primario y adicionales; no hardcodees un
  idioma destino por defecto en código ni en fixtures.
- Mantén la seed predeterminada `ai18n` salvo que el proyecto elija
  explícitamente una seed personalizada en `init`; cambiar la seed reinicia
  todas las etiquetas.
- Mantén el repositorio sin atribución de autoría de IA; commits y releases se
  atribuyen solo al mantenedor humano.

### Ejemplos de locales formales

Etiquetas formales habituales de estilo BCP-47 (idioma + región) como referencia:

| Ejemplo de locale formal | Subetiqueta | Código | Ejemplo de locale formal | Subetiqueta | Código |
| --- | --- | --- | --- | --- | --- |
| `ar-SA` | `ar` | `AR` | `bg-BG` | `bg` | `BG` |
| `bn-BD` | `bn` | `BD` | `cs-CZ` | `cs` | `CZ` |
| `da-DK` | `da` | `DK` | `de-DE` | `de` | `DE` |
| `el-GR` | `el` | `GR` | `en-US` | `en` | `EN` |
| `es-ES` | `es` | `ES` | `et-EE` | `et` | `EE` |
| `fa-IR` | `fa` | `IR` | `fi-FI` | `fi` | `FI` |
| `fr-FR` | `fr` | `FR` | `he-IL` | `he` | `HE` |
| `hi-IN` | `hi` | `HI` | `hr-HR` | `hr` | `HR` |
| `hu-HU` | `hu` | `HU` | `id-ID` | `id` | `ID` |
| `it-IT` | `it` | `IT` | `ja-JP` | `ja` | `JP` |
| `ko-KR` | `ko` | `KR` | `lt-LT` | `lt` | `LT` |
| `lv-LV` | `lv` | `LV` | `ms-MY` | `ms` | `MY` |
| `nl-NL` | `nl` | `NL` | `no-NO` | `no` | `NO` |
| `pl-PL` | `pl` | `PL` | `pt-BR` | `pt` | `PT` |
| `ro-RO` | `ro` | `RO` | `ru-RU` | `ru` | `RU` |
| `sk-SK` | `sk` | `SK` | `sl-SI` | `sl` | `SI` |
| `sr-RS` | `sr` | `RS` | `sv-SE` | `sv` | `SV` |
| `sw-KE` | `sw` | `KE` | `ta-IN` | `ta` | `IN` |
| `th-TH` | `th` | `TH` | `tl-PH` | `tl` | `PH` |
| `tr-TR` | `tr` | `TR` | `uk-UA` | `uk` | `UA` |
| `ur-PK` | `ur` | `PK` | `vi-VN` | `vi` | `VI` |
| `zh-CN` | `zh` | `CN` |  |  |  |

## P.D. Códigos de identificador de locale comunes (referencia)

`ai18n` acepta cualquier etiqueta de locale válida de estilo BCP-47; esta tabla
es una referencia de subetiquetas de idioma comunes y del `Code` de
identificador que producen para los nombres de variable generados. Es una
comodidad, no una lista cerrada.

| Subetiqueta de idioma | Código | Subetiqueta de idioma | Código |
| --- | --- | --- | --- |
| `af` | `AF` | `am` | `AM` |
| `ar` | `AR` | `az` | `AZ` |
| `bg` | `BG` | `bn` | `BD` |
| `bs` | `BA` | `ca` | `CA` |
| `cs` | `CZ` | `cy` | `CY` |
| `da` | `DK` | `de` | `DE` |
| `el` | `GR` | `en` | `EN` |
| `es` | `ES` | `et` | `EE` |
| `eu` | `EU` | `fa` | `IR` |
| `fi` | `FI` | `fr` | `FR` |
| `ga` | `GA` | `gd` | `GD` |
| `gl` | `GL` | `gu` | `GU` |
| `ha` | `HA` | `he` | `HE` |
| `hi` | `HI` | `hr` | `HR` |
| `hu` | `HU` | `hy` | `HY` |
| `id` | `ID` | `ig` | `IG` |
| `is` | `IS` | `it` | `IT` |
| `ja` | `JP` | `jv` | `JV` |
| `ka` | `GE` | `kk` | `KZ` |
| `km` | `KH` | `kn` | `KN` |
| `ko` | `KR` | `ku` | `KU` |
| `ky` | `KG` | `lo` | `LA` |
| `lt` | `LT` | `lv` | `LV` |
| `mk` | `MK` | `ml` | `ML` |
| `mn` | `MN` | `mr` | `MR` |
| `ms` | `MY` | `my` | `MM` |
| `ne` | `NP` | `nl` | `NL` |
| `no` | `NO` | `or` | `OR` |
| `pa` | `PA` | `pl` | `PL` |
| `ps` | `PS` | `pt` | `PT` |
| `ro` | `RO` | `ru` | `RU` |
| `rw` | `RW` | `si` | `LK` |
| `sk` | `SK` | `sl` | `SI` |
| `sn` | `ZW` | `so` | `SO` |
| `sq` | `AL` | `sr` | `RS` |
| `sv` | `SV` | `sw` | `KE` |
| `ta` | `IN` | `te` | `TE` |
| `tg` | `TJ` | `th` | `TH` |
| `tl` | `PH` | `tr` | `TR` |
| `uk` | `UA` | `ur` | `PK` |
| `uz` | `UZ` | `vi` | `VI` |
| `wuu` | `WU` | `xh` | `ZA` |
| `yo` | `YO` | `yue` | `HK` |
| `zh` | `CN` | `zu` | `ZA` |

Las etiquetas de locale formales habituales usan idioma + región, por ejemplo
`en-US`, `zh-CN`, `ja-JP`, `ko-KR`, `fr-FR`, `de-DE`, `es-ES`, `pt-BR`, `hi-IN`,
`ar-SA`, `bn-BD`, `ru-RU`, `ur-PK`, `id-ID`, `sw-KE`, `ta-IN`, `te-IN`, `mr-IN`,
`pa-IN`, `jv-ID`. Puedes usar etiquetas oficiales `ll-CC`/`ll-Script-CC` o las
convenciones de tu propio proyecto; las etiquetas solo de idioma como `en`,
`zh`, `ja` también funcionan. La columna `Code` del identificador se deriva solo
de la **subetiqueta de idioma**, así que las variantes que comparten idioma
comparten código (`zh-CN`/`zh-TW` → `CN`, `pt-BR`/`pt-PT` → `PT`,
`en-US`/`en-GB` → `EN`). Los idiomas menos comunes no listados arriba también
funcionan: una subetiqueta de idioma no listada se pasa a mayúsculas tal cual
(por ejemplo `is-IS` → `IS`), y una subetiqueta vacía recurre a `XX`.

**¿Necesitas un código personalizado?** Añade `locale_codes` a `manifest.json`
para asignar una subetiqueta de idioma o un locale completo a tu propio token de
identificador (de 1 a 16 letras/dígitos ASCII, que empiece por una letra), por
ejemplo:

```json
{ "locale_codes": { "tlh": "KLI", "sr": "SRB" } }
```

`ain check` valida estas entradas, y los nombres de variable y la generación
de código usan el token personalizado de forma coherente.

## Pilas de ejemplo probadas (última versión estable)

Los tres ejemplos de aplicación se probaron en cuatro idiomas (`en-US`, `zh-CN`, `es-ES`, `ja-JP`) y el ejemplo README en cinco (`en-US`, `zh-CN`, `ja-JP`, `ko-KR`, `es-ES`). Las dependencias se instalaron solo durante las pruebas y se eliminaron; quedan fuentes, con lockfiles/salidas generadas ignoradas salvo los README generados de `examples/readme` que se versionan.

| Example | Runtime / libraries actually tested | Language / version tested |
| --- | --- | --- |
| Vue 3 + Go | Vue 3.5.48, Vite 8.4.6, @vitejs/plugin-vue 6.1.2, TypeScript 6.0.3, vue-tsc 3.4.5; Go 1.27.5, Gin 1.13.0; Node.js 26.15.1 / npm 11.21.3 | Go, Python-independent JS/TS toolchain; `en-US`, `zh-CN`, `es-ES`, `ja-JP`; `npm run build` + Go tests/API tests |
| React + Python | React 19.3.1, React DOM 19.3.1, Vite 8.4.6, @vitejs/plugin-react 6.4.0, TypeScript 7.1.2; Python 3.14.3, Flask 3.1.3 (Werkzeug 3.1.9, Jinja2 3.1.6) | Python 3.14, JS/TS; `en-US`, `zh-CN`, `es-ES`, `ja-JP`; `npm run build` + Flask HTTP tests |
| Angular + Node.js | Angular 22.3.4 (core/common/compiler/platform-browser/forms), @angular/build 22.3.2, @angular/cli 22.3.2, @angular/compiler-cli 22.3.4, TypeScript 6.0.3, RxJS 7.8.2, tslib 2.9.1, Express 5.3.0 | TypeScript/JavaScript, Node.js 26.15.1 / npm 11.21.3; `en-US`, `zh-CN`, `es-ES`, `ja-JP`; `ng build` + Express HTTP tests |
