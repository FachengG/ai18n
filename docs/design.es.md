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
- **Verificable:** `ai18n check` falla cerrado ante traducciones faltantes,
  archivos generados obsoletos, deriva de seed/etiquetas, desajustes de
  marcadores/verbos de formato y llamadas directas `i18n.M("literal")`.
  `ai18n scan` encuentra texto hardcodeado que rodea el catálogo.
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
  `M_EN_repay_shareholder_loan__DrFj` se explica solo en el código y en los
  diffs.

## Arquitectura

```text
config (.ai18n.json / YAML) → backend/i18n/manifest.json + locales/*.json
                                   │
        ┌──────────────────────────┼───────────────────────────┐
        ▼                          ▼                           ▼
 generated interfaces      SQLite location index        validation & scan
 (Go/Python/JS/TS/React/   (line + start_byte/end_byte)  (ai18n check / scan)
  Vue/Angular/Rust/PHP/
  Java/C#/Ruby/Kotlin)
```

- **`catalog.go`**: gestor de manifiesto/locales, códec de etiquetas
  deterministas, nombres de variables, validación y escaneo AST de usos Go.
- **`tools.go`**: configuración estricta JSON/YAML (diseño predeterminado
  `backend/i18n`), recorrido CSV/TSV y generación de código para 13 destinos.
- **`scan.go`**: escáner de texto hardcodeado (errores y advertencias).
- **`ignore.go`**: comparador compartido de exclusiones estilo gitignore.
- **`locations.go` / `locations_db.go`**: índice SQLite incremental de
  ubicaciones.
- **`watch.go`**: vigilante por sondeo de metadatos.
- **`cmd/ai18n`**: CLI; **`wasm/` + `npm/`**: puente WebAssembly y canal npm;
  **`Formula/`**: canal Homebrew.
- **`internal/localeid`**: tabla integrada de subetiquetas de idioma → códigos.

## Catálogo e identificadores

- **Configuración primero:** `ai18n init --source-locale <locale>` crea la
  configuración, `manifest.json` y el archivo del locale primario. La
  configuración es JSON/YAML estricta (campos desconocidos rechazados).
  Cualquier locale BCP-47 funciona; no hay idioma destino por defecto. El
  diseño predeterminado es `backend/i18n/` y `go_source_dirs` usa `backend` y
  `cmd` por defecto; todo es configurable.
- **Etiquetas estables:** `m_` + 4–12 caracteres del alfabeto de 20 caracteres
  para escritura a mano generado por `github.com/FachengG/handyid v1.0.3`
  (alfabeto barajado + permutación Feistel de cuatro rondas, ~4,3×10¹⁵
  posiciones). La seed se guarda en `manifest.json`. La seed predeterminada es
  `ai18n`; las seeds personalizadas (`--seed` o `--random-seed` →
  `ai18n-<16 hex>`) se eligen solo en `init` y separan el espacio de nombres de
  todas las etiquetas. Cambiar o perder una seed reinicia todas las etiquetas;
  el CLI avisa y `check` falla cerrado ante deriva.
- **Variables legibles:** `<M|m>_<PRIMARY>_<meaningful_words>__<tag suffix>`
  (por ejemplo `M_EN_repay_shareholder_loan__DrFj`,
  `m_EN_repay_shareholder_loan__DrFj`, `M_CN_美好的一天__eH3P`). Si el
  compilador destino acepta Unicode se conserva el original; si no, se degrada
  a romanización/pinyin Unidecode. La tabla `localeid` cubre 88 subetiquetas de
  idioma (la tabla P.D. de referencia más abajo muestra más de 20 idiomas principales);
  subetiquetas desconocidas se pasan a mayúsculas y `locale_codes` en el
  manifiesto permite sobrescribir/extender códigos.
- **Validación:** `ai18n check` verifica integridad de manifiesto/seed/etiquetas,
  completitud de locales, regla CJK para locales `en*`, verbos `%` de Go,
  conteo/orden de marcadores `{name}`, ubicaciones de referencia, frescura de
  archivos generados y usos Go `i18n.M_*` (un `i18n.M("literal")` directo
  falla).

## Índice incremental de ubicaciones y watch

- **Índice SQLite:** `backend/i18n/locations.sqlite` guarda
  `indexed_files(file, sha256, size, mtime_ns, scanned_at)` y
  `message_locations(tag, variable, source, file, line, start_byte, end_byte)`.
  `line` empieza en 1 para humanos; `start_byte..end_byte` empieza en 0 y
  cubre exactamente el selector `i18n.VarName` para ediciones directas de IA o
  editores.
- **Actualización incremental:** `ai18n update` compara primero `size` y
  `mtime_ns` (sin cambios → reutiliza filas sin leer el archivo); si cambian
  los metadatos, SHA-256 distingue un cambio solo de metadatos (conserva filas)
  de contenido nuevo/cambiado (re-analiza) y elimina filas de archivos
  borrados. `ai18n check` sigue siendo un escaneo completo independiente. En
  v1.0.x solo se indexan referencias de código Go.
- **Reglas de exclusión:** `ignore` en la configuración más archivos
  `.ai18nignore` / `ai18nIgnore` por directorio con patrones estilo gitignore
  (`*`, `**`, `?`, `[...]`, `/` inicial, `/` final, `/**` final, negación `!`)
  aplicados al escaneo Go, al índice, a `watch` y a `scan`. `scan_ignore` es
  solo del escáner.
- **Watch (sondeo estilo air):** `ai18n watch` usa siempre sondeo portátil de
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

- **Escáner:** `ai18n scan` reporta `i18n.M("literal")` directo como error y
  texto hardcodeado de UI/errores detectado heurísticamente como advertencia;
  admite `ai18n-ignore` / `ai18n-ignore-file`, reglas de exclusión compartidas
  y `--strict`.
- **Generación de código:** 13 destinos (`go`, `python`, `javascript`/`js`,
  `typescript`/`ts`, `react`, `vue`, `angular`, `rust`, `php`, `java`, `csharp`,
  `ruby`, `kotlin`) generan constantes nativas y ayudantes de runtime
  (`MessageKey` en Go, `I18nProvider`/`useI18n` en React,
  `createI18n`/`provideI18n`/`useI18n` en Vue, `I18nService` con `@Injectable`
  en Angular, etc.). Los destinos configurados se refrescan en
  `add`/`update`/`generate` y se comprueba su frescura.
- **Tablas de traducción:** `export`/`import` CSV/TSV con validación atómica y
  conservación de etiquetas y marcadores, para hojas de cálculo o agentes de IA.

## Diseño de distribución

Cada canal tiene una página propia en [`install/`](install/README.md) y un
README de canal donde corresponde dentro del repositorio:

- **GitHub Releases** ([guía](install/github-releases.md)): binarios estáticos
  `CGO_ENABLED=0` para nueve plataformas, archivos `.tar.gz`/`.zip` y
  `checksums.txt`; los recursos de Windows se publican pero no se han probado en
  ejecución.
- **go install** ([guía](install/go-install.md)): Go module proxy con Go 1.27+;
  sin ldflags la versión se lee de la información de build de Go.
- **npm** ([guía](install/npm.md), [`npm/README.md`](../npm/README.md)):
  paquete JavaScript/TypeScript con scope `@good4everyone/ai18n` (npm rechaza el
  nombre sin scope `ai18n` por parecerse a `a-i18n`; el comando instalado sigue
  siendo `ai18n`). El lanzador CLI de Node.js descarga y verifica con SHA-256 el
  binario de la release correspondiente; el mismo paquete expone la API JS/TS
  sobre WebAssembly.
- **Homebrew** ([guía](install/homebrew.md), [`Formula/README.md`](../Formula/README.md)):
  fórmula de tap propia construida desde el código etiquetado con Go 1.27+.
  Homebrew 7+ exige `brew trust --tap FachengG/ai18n` tras el tap. Homebrew
  Core oficial es una PR aparte a `Homebrew/homebrew-core` con un archivo
  estable fijado por SHA-256; no se envía en esta release.
- **Código fuente** ([guía](install/source.md)): `make build`, compilación
  cruzada y `make dist`/`make wasm`/`make npm-pack` locales.

## Revisabilidad e invariantes

- El manifiesto es la única fuente de verdad; los archivos de locale, el código
  generado y las filas del índice derivan de él.
- Las etiquetas y el formato de manifiesto/locales están congelados en la línea
  1.0.x; no se puede cambiar la semántica de etiquetas/slots sin migración.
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

`ai18n check` valida estas entradas, y los nombres de variable y la generación
de código usan el token personalizado de forma coherente.
