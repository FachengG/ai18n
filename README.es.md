<p align="center">
  <a href="README.md"><img alt="English" src="https://img.shields.io/badge/English-1f6feb?style=for-the-badge"></a>
  <a href="README.zh-CN.md"><img alt="简体中文" src="https://img.shields.io/badge/%E7%AE%80%E4%BD%93%E4%B8%AD%E6%96%87-d73a4a?style=for-the-badge"></a>
  <a href="README.ja.md"><img alt="日本語" src="https://img.shields.io/badge/%E6%97%A5%E6%9C%AC%E8%AA%9E-bc4c00?style=for-the-badge"></a>
  <a href="README.ko.md"><img alt="한국어" src="https://img.shields.io/badge/%ED%95%9C%EA%B5%AD%EC%96%B4-0e8a16?style=for-the-badge"></a>
  <a href="README.es.md"><img alt="Español" src="https://img.shields.io/badge/Espa%C3%B1ol-6f42c1?style=for-the-badge"></a>
</p>

<h1 align="center">ai18n</h1>

<p align="center"><strong>i18n para la era de la IA — Centralizado · Rastreable · Verificable</strong></p>

<p align="center">
  <a href="https://github.com/FachengG/ai18n/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/FachengG/ai18n/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/FachengG/ai18n/actions/workflows/release.yml"><img alt="Release" src="https://github.com/FachengG/ai18n/actions/workflows/release.yml/badge.svg"></a>
  <a href="https://pkg.go.dev/github.com/FachengG/ai18n"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/FachengG/ai18n.svg"></a>
  <a href="https://github.com/FachengG/ai18n/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/FachengG/ai18n"></a>
  <a href="https://www.npmjs.com/package/ai18n"><img alt="npm" src="https://img.shields.io/npm/v/ai18n?label=npm&color=cb3837"></a>
  <a href="https://github.com/FachengG/ai18n/blob/main/go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/FachengG/ai18n"></a>
  <a href="https://go.dev/dl/"><img alt="Go 1.27+" src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white"></a>
  <a href="https://golangci-lint.run/"><img alt="linted with golangci-lint" src="https://img.shields.io/badge/linted%20with-golangci--lint-2ba6cb.svg"></a>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
</p>

> **Revisable por humanos por diseño.**
> Los agentes de IA pueden generar y actualizar mensajes con rapidez, pero las
> personas siguen necesitando entender, revisar y aprobar lo que se publica.
> `ai18n` mantiene conectados el texto canónico de origen, las traducciones,
> los identificadores estables, las referencias al código y las interfaces
> generadas mediante un único manifiesto auditable. Quien revisa puede seguir
> un mensaje a través de varios idiomas y del código sin rebuscar en archivos
> dispersos. Los cambios siguen siendo identificables, las referencias
> permanecen estables y la validación automatizada detecta inconsistencias
> antes de que lleguen a producción.
>
> **La IA genera. Las personas revisan. ai18n mantiene todo conectado.**

`ai18n` es un CLI y una biblioteca de Go independientes que mantiene cada
mensaje visible para el usuario en un único catálogo auditable y lo relaciona
con sus traducciones, su código y su validación: está pensado para proyectos en
los que agentes de programación con IA escriben código y las personas siguen
leyendo, revisando y traduciendo el texto que se publica. Es neutral respecto al
idioma: elige un **locale principal** con `ai18n init --source-locale <locale>`
(sirve cualquier etiqueta de estilo BCP-47: `en-US`, `zh-CN`, `ja-JP`, `fr-FR`,
`ko-KR`, `ar`, ...) y cada idioma adicional se trata de la misma manera.

```text
config -> manifest.json -> locales/<locale>.json -> generated Go/React/Vue/... + CSV/TSV tables -> ai18n check
                              |
                              +-> SQLite variable-location index (ai18n locations)
```

## Puntos de dolor

Cuando los agentes de programación con IA escriben código a toda velocidad, el
texto de interfaz y los mensajes de error codificados de forma fija se dispersan
por todo el código base:

- **Textos dispersos que nadie puede auditar.** Las cadenas viven en controladores Go, componentes React, páginas de administración Vue y scripts. Los literales fijos pasan desapercibidos en la revisión porque parecen código normal.
- **Se arregla aquí y se olvida allá.** Actualizar un lugar deja un duplicado en otro archivo, frontend o idioma, y el producto muestra dos versiones de la misma frase.
- **Los idiomas se desincronizan.** Cada frontend y backend mantiene su propia redacción; las traducciones se quedan atrás respecto al texto principal hasta que los usuarios ven frases rotas o desactualizadas.
- **Los archivos generados y las traducciones caducan en silencio.** Se añade un marcador de posición en un lado, a un idioma le falta una etiqueta o una interfaz generada ya no coincide con el catálogo; sin una comprobación fail-closed, el defecto se publica.
- **Las claves opacas y los literales sin tratar hacen imposible revisar los cambios de la IA.** `error.msg.42` no le dice nada a quien revisa, y los cambios directos en cadenas son fáciles de pasar por alto y difíciles de verificar entre idiomas.
- **Las cadenas fijas esquivan la i18n por completo.** Sin un escáner, un agente de IA todavía puede escribir `<button>Submit</button>` o `errors.New("Payment failed")` directamente en el código.
- **Las ediciones parciales de la IA crean riesgos de cumplimiento y pérdidas reales.** Un agente de IA puede actualizar solo el texto en inglés mientras otros idiomas conservan la redacción anterior. Los clientes ven instrucciones incoherentes, confusas o directamente erróneas: un problema de cumplimiento y una pérdida real que recae en los programadores, no en la IA.

## Requisitos

- **Un catálogo gestionado centralmente** para cada mensaje y cadena de error de un backend Go, frontends React/Vue (y JS/TS) y otros stacks habituales.
- **Identificadores legibles** como `M_EN_repay_shareholder_loan__DrFj`, en lugar de claves numéricas opacas.
- **Todos los idiomas tratados por igual.** El idioma principal se elige al inicializar; los idiomas adicionales son simétricos. Nada está fijado en el código y no existe un idioma de destino predeterminado.
- **Consistencia verificable por máquina.** Las traducciones faltantes, las etiquetas desconocidas, los archivos caducados, las divergencias de verbos de formato y `{placeholder}`, y las llamadas con literales directos hacen fallar la validación en lugar de solo avisar.
- **Revisiones rastreables.** Cada mensaje se corresponde con su variable, su origen, sus traducciones y referencias exactas `file:line`, de modo que personas y agentes pueden saltar entre el código y el texto.
- **Tablas de traducción exportables** que personas u otros agentes de IA pueden editar y volver a importar, con validación atómica al reimportarlas.
- **Un único binario distribuible** disponible en GitHub Releases, `go install`, npm (CLI + API JS/TS/WASM) y Homebrew, con un flujo de trabajo basado en configuración y sin servicios en tiempo de ejecución.

## Por qué ai18n

### Centralizado · Rastreable · Verificable

- **Centralizado — todos los textos se gestionan en un solo lugar.** El manifiesto es la única fuente de verdad. Cada mensaje se registra una vez con una etiqueta estable, el texto canónico en el idioma principal y sus ubicaciones de referencia; los archivos de idioma, las interfaces generadas y la validación derivan de él, y ni el frontend ni el backend guardan una copia privada.
- **Rastreable — textos, traducciones y código interconectados.** Las etiquetas estables desacoplan el código del texto, las variables legibles documentan por sí mismas los puntos de llamada (`i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj)`), y el índice de ubicaciones SQLite (`ai18n locations`) junto con las referencias del manifiesto apuntan desde cada mensaje a sus archivos de idioma y a las líneas exactas de código. Quien revisa puede seguir una cadena desde un error del backend Go hasta la interfaz React/Vue y de vuelta, sin recorrer archivos dispersos con `grep`.
- **Verificable — consistencia garantizada mediante comprobaciones automatizadas.** `ai18n check` es fail-closed: etiquetas faltantes o desconocidas, traducciones vacías, discrepancias en el número u orden de verbos `%` y marcadores `{name}`, archivos generados caducados, deriva de la semilla, referencias sin resolver y llamadas directas `i18n.M("literal")` hacen fallar la compilación. `ai18n scan` añade un detector de mejor esfuerzo para textos de interfaz y de backend fijados en el código antes de que esquiven el catálogo.

### Otras decisiones de diseño

- **Superficie de revisión legible por humanos.** Los textos del frontend y los errores del backend viven en el mismo catálogo y directorio de idiomas, enlazados por etiquetas y referencias generadas; quien revisa puede abrir un único pull request y ver el texto de origen, las traducciones, las interfaces generadas y todas las líneas de uso juntos. `README.md`, `docs/` y las plantillas de agentes mantienen el flujo de trabajo explícito.
- **Etiquetas deterministas y sembradas que no necesitan base de datos.** Las etiquetas son cortas, fáciles de escribir a mano, libres de colisiones por construcción y reversibles a su posición, sin aleatoriedad en tiempo de ejecución ni bucles de reintento. La semilla se almacena en el manifiesto; cambiarla o perderla restablece todas las etiquetas, así que se elige una sola vez al inicializar.
- **Código fuente generado y tablas que encajan con el trabajo de personas y agentes de IA.** `generate` emite código nativo; `export` emite una tabla CSV/TSV; `import` aplica los cambios de forma atómica; `check` lo verifica todo. Los agentes editan aquello para lo que son buenos mientras la herramienta se encarga de la generación y la validación.
- **Basado en configuración y en un solo binario.** Un `ai18n init` registra las rutas y el locale de origen (conservando los objetivos existentes) en JSON o YAML; los comandos posteriores lo descubren automáticamente. El CLI es un binario estático, por lo que adoptarlo en cualquier repositorio o canal de CI no requiere ningún entorno de ejecución.

Aspectos técnicos destacados: etiquetas deterministas mediante `github.com/FachengG/handyid v1.0.3` (alfabeto barajado de 20 caracteres, permutación Feistel de cuatro rondas, anchos de 4 a 12, 4.311.578.947.360.000 posiciones), identificadores que preservan Unicode con respaldo automático de romanización Unidecode, análisis estricto de configuración YAML/JSON, índice de ubicaciones SQLite y escaneo del AST de Go. Detalles: [`docs/technical.md`](docs/technical.md) · [FAQ de tiempo de ejecución](docs/faq.md).

## Características

- **Configuración YAML o JSON por delante** — `ai18n init --source-locale <locale>` escribe `.ai18n.json` de forma predeterminada, o YAML con `--config ai18n.yaml`. Los comandos posteriores descubren automáticamente `.ai18n.yaml`, `.ai18n.yml`, `ai18n.yaml`, `ai18n.yml`, `.ai18n.json` o `ai18n.json` (gana la primera coincidencia), o usan `--config`; ambos formatos rechazan campos desconocidos.
- **Neutral respecto al idioma** — funciona cualquier locale de estilo BCP-47 (`zh-CN`, `ja-JP`, `ko-KR`, `fr-FR`, `it-IT`, `de-DE`, `es-ES`, `pt-BR`, `ar`, ...); no hay idioma de destino predeterminado. La tabla del P.D. recoge los locales formales habituales, y `locale_codes` en `manifest.json` permite añadir o sobrescribir sus propios tokens de identificador.
- **Etiquetas estables de longitud variable** — `m_` + un código de 4 a 12 caracteres asignado por posición. Semilla predeterminada incorporada `"ai18n"`; las semillas personalizadas solo se eligen al inicializar con `--seed <seed>` o `--random-seed` (`ai18n-<16 hex>`, por ejemplo `ai18n-3f9a1c2b7d4e5f60`) para crear espacios de nombres separados de forma deliberada; cambiar o perder una semilla restablece todas las etiquetas. Un segmento de 4 caracteres admite 160.000 etiquetas; después los códigos crecen de 5 a 12 caracteres.
- **Variables legibles y conscientes del idioma** — `<M|m>_<PRIMARY>_<meaningful_words>__<tag suffix>`, por ejemplo `M_EN_repay_shareholder_loan__DrFj` (Go), `m_EN_repay_shareholder_loan__DrFj` (React/Vue/Python/JS/TS), como `M_EN_REPAY_SHAREHOLDER_LOAN__DrFj` para destinos de constantes en mayúsculas, y `M_CN_美好的一天__eH3P` para orígenes en chino. Si el compilador de destino no acepta los caracteres originales, los identificadores se degradan automáticamente a palabras ASCII romanizadas/pinyin de Unidecode.
- **Archivos JSON multiidioma** — un `<locale>.json` por idioma que asigna etiqueta a texto; el archivo del locale principal asigna etiquetas a las cadenas canónicas de origen.
- **Frontends y backends** — React (`I18nProvider`/`useI18n`), Vue (`createI18n`/`provideI18n`/`useI18n`), Angular (`I18nService` con `@Injectable`, `configure`/`t`), Go (`MessageKey` o constantes), Python, JavaScript/TypeScript, Rust, PHP, Java, C#, Ruby y Kotlin.
- **Artefactos revisables por humanos** — `generate` emite archivos de código, `export` emite tablas CSV/TSV, `import` aplica los cambios de forma atómica y `check` lo verifica todo. `docs/faq.md` cubre el cambio de idioma, la interpolación, los plurales, fechas/números, SSR/hidratación, traducciones faltantes y errores compartidos entre Go y React.
- **Escáner de textos fijados en el código** — `ai18n scan` informa de **errores** en llamadas directas `i18n.M("literal")` y de **advertencias** sobre texto de interfaz o errores presuntamente fijados en el código (texto y atributos JSX, diálogos, avisos emergentes, errores y mensajes http/gin de Go, mensajes de Python), con reglas `ai18n-ignore`, `ai18n-ignore-file` y `scan_ignore`, y `--strict` para CI. Diseñado para el ciclo de los agentes: scan → añadir con `ai18n add` → verificar con `ai18n check`.
- **Reglas de exclusión (estilo gitignore)** — la configuración `ignore` (rutas relativas al proyecto, prefijos o globs) y los archivos `.ai18nignore` o `ai18nIgnore` en cualquier directorio (un patrón por línea, comentarios con `#`) excluyen directorios generados, vendor y similares del escaneo del código Go, las ubicaciones del manifiesto, el índice SQLite de ubicaciones, `watch` y `scan`. Los patrones son relativos a su directorio; los archivos anidados se superponen de la raíz hacia abajo y gana la coincidencia posterior; `!` vuelve a incluir (con la limitación de gitignore: no se pueden volver a incluir archivos bajo un directorio principal ignorado). Admite `*`, `**`, `?`, `[...]`, `/` inicial de anclaje, `/` final de directorio y `/**` final de subárbol; los patrones sin `/` coinciden con cualquier segmento de ruta. Los propios archivos ignore nunca se escanean. `scan_ignore` sigue siendo solo del escáner y los directorios omitidos integrados no cambian.
- **Índice SQLite de ubicaciones de variables + watch** — `ai18n update` mantiene `backend/i18n/locations.sqlite` (configurable con `locations_db`) y guarda de cada referencia de mensaje el archivo, la `line` basada en 1 (legible para personas) y los desplazamientos de byte `start_byte`..`end_byte` basados en 0 de la expresión selectora exacta `i18n.VarName`, para que agentes de IA y editores la modifiquen directamente. La actualización es incremental: `indexed_files` almacena el SHA-256, el tamaño y el `mtime_ns` de cada archivo Go; si el tamaño y el mtime no cambian se reutilizan las filas guardadas sin leer el contenido; si solo cambian los metadatos pero el SHA-256 es el mismo se conservan las filas y se actualizan los metadatos; si cambia el contenido o aparece un archivo nuevo se vuelve a analizar y reemplaza sus filas; y los archivos eliminados se quitan (`ai18n check` sigue siendo un análisis completo e independiente). `ai18n locations [--tag|--variable|--source|--file] [--json]` imprime `file:line<TAB>start-end<TAB>tag<TAB>variable<TAB>source` (el JSON incluye `start_byte`/`end_byte`), y `ai18n watch [--interval <duration>] [--once]` ejecuta una actualización inicial y luego sondea solo los metadatos de los archivos (ruta, tamaño, mtime en nanosegundos) a través de las reglas de exclusión —no lee el contenido de todos los archivos en cada intervalo— y ejecuta Update cuando cambian los metadatos (`--once` ejecuta una actualización y termina). El intervalo de sondeo proviene de la configuración `watch_interval` (duración Go, predeterminado `30s`, rango permitido `100ms..24h`); `--interval` lo sobrescribe y `init --watch-interval <duration>` lo guarda. Los valores no válidos o fuera de rango se rechazan. Biblioteca: `Manager.Watch`, `ValidateWatchInterval`, `DefaultWatchInterval`, `MinWatchInterval`, `MaxWatchInterval`. El sondeo de metadatos se usa en todas las plataformas (sin fsnotify/inotify), con el mismo equilibrio que `poll = true` de air, de modo que la misma ruta está pensada para Windows, Docker Desktop y WSL2; macOS y Linux están verificados, mientras que los binarios de Windows se compilan y publican pero el comportamiento en Windows (incluido `watch`) aún no se ha probado.
- **Validación fail-closed** — integridad del manifiesto, la semilla y las etiquetas, completitud de los idiomas, la regla CJK para `en*`, verbos de formato, número/orden de `{placeholder}`, ubicaciones de referencia, archivos generados y llamadas directas `i18n.M("...")`. La salida `--json` está disponible para CI y agentes.
- **Paquete npm con JS/TS + WebAssembly** — `npm install -g @good4everyone/ai18n` proporciona el lanzador del CLI `ai18n`; `import { loadAi18n } from "@good4everyone/ai18n"` proporciona ayudantes deterministas de etiquetas, nombres de variable y códigos de locale sobre un núcleo WASM compilado desde Go, con tipos de TypeScript y soporte para Node y navegador.
- **Dependencias mínimas, un solo binario estático** — `github.com/FachengG/handyid v1.0.3`, `github.com/mozillazg/go-unidecode v0.2.0`, `gopkg.in/yaml.v3 v3.0.1`, `modernc.org/sqlite` (Go puro); el CLI se instala como un único ejecutable estático.

## Instalación

### GitHub Releases (binarios y archivos precompilados)

Los binarios estáticos precompilados (`CGO_ENABLED=0`) se publican en
[GitHub Releases](https://github.com/FachengG/ai18n/releases/latest). Cada
recurso sin empaquetar es un ejecutable autónomo para su plataforma: descárgalo,
hazlo ejecutable y colócalo en el `PATH`.

| Plataforma | Binario sin empaquetar | Archivo |
| --- | --- | --- |
| Linux x86-64 | `ai18n-linux-amd64` | `ai18n-linux-amd64.tar.gz` |
| Linux ARM64 | `ai18n-linux-arm64` | `ai18n-linux-arm64.tar.gz` |
| Linux ARMv7 | `ai18n-linux-armv7` | `ai18n-linux-armv7.tar.gz` |
| Linux x86 (32 bits) | `ai18n-linux-386` | `ai18n-linux-386.tar.gz` |
| macOS Intel | `ai18n-darwin-amd64` | `ai18n-darwin-amd64.tar.gz` |
| macOS Apple Silicon | `ai18n-darwin-arm64` | `ai18n-darwin-arm64.tar.gz` |
| Windows x86-64 | `ai18n-windows-amd64.exe` | `ai18n-windows-amd64.zip` |
| Windows ARM64 | `ai18n-windows-arm64.exe` | `ai18n-windows-arm64.zip` |
| FreeBSD x86-64 | `ai18n-freebsd-amd64` | `ai18n-freebsd-amd64.tar.gz` |
| Sumas de verificación (todos los recursos) | `checksums.txt` | |

Cada archivo contiene `ai18n`/`ai18n.exe`, `LICENSE` y `README.md`;
`checksums.txt` cubre tanto los binarios sin empaquetar como los archivos.

> **Windows aún no está probado.** Los binarios de Windows se compilan y publican,
> y la ruta de `watch` con sondeo de metadatos está diseñada para funcionar de
> forma nativa y en Docker Desktop/WSL2, pero los mantenedores todavía no la han
> probado en Windows. Linux y macOS están verificados; informa de cualquier
> problema en Windows. En WSL2, prefiere proyectos en ext4 nativo (`~/project`)
> en lugar de `/mnt/c`.

```bash
# Linux x86-64
curl -fsSL -o ai18n https://github.com/FachengG/ai18n/releases/latest/download/ai18n-linux-amd64
chmod +x ai18n && sudo mv ai18n /usr/local/bin/ && ai18n version

# macOS Apple Silicon
curl -fsSL -o ai18n https://github.com/FachengG/ai18n/releases/latest/download/ai18n-darwin-arm64
chmod +x ai18n && sudo mv ai18n /usr/local/bin/ && ai18n version

# Windows x86-64 (save as ai18n.exe and add its directory to PATH)
curl.exe -fsSL -o ai18n.exe https://github.com/FachengG/ai18n/releases/latest/download/ai18n-windows-amd64.exe
.\ai18n.exe version
```

Sustituye el nombre del recurso de la tabla para Linux ARM64/ARMv7/386, macOS
Intel, Windows ARM64 o FreeBSD. Para verificar una descarga, guarda el recurso
con el nombre del recurso y ejecuta `sha256sum -c checksums.txt --ignore-missing`
con el `checksums.txt` de la misma versión.

### go install

```bash
go install github.com/FachengG/ai18n/cmd/ai18n@latest
```

Requiere Go 1.27+ (la versión de `go.mod`). `ai18n` también es una biblioteca
de Go: `import ai18n "github.com/FachengG/ai18n"`.

### npm (lanzador del CLI + API JavaScript/TypeScript sobre WebAssembly)

```bash
npm install -g @good4everyone/ai18n        # CLI launcher
npx @good4everyone/ai18n@latest --help     # or without installing
```

El lanzador de npm descarga el binario correspondiente de la versión en la
primera ejecución, verifica `checksums.txt`, lo almacena en caché y lo ejecuta.
El mismo paquete expone una API de JS/TS sobre un núcleo WebAssembly compilado
desde Go con tipos de TypeScript:

```js
import { loadAi18n } from "@good4everyone/ai18n";
const ai18n = await loadAi18n();
ai18n.tagForSlot("ai18n", 1);                         // "m_DrFj"
ai18n.messageVarName("zh-CN", "美好的一天", "m_eH3P"); // "M_CN_美好的一天__eH3P"
ai18n.localeCode("ja-JP");                            // "JP"
```

Consulta [`npm/README.md`](npm/README.md) para ver la API completa, las notas
sobre navegadores y las opciones `AI18N_BINARY` / `AI18N_CACHE_DIR`. Se requiere
Node.js 18+.

El paquete npm se publica como `@good4everyone/ai18n` porque npm rechaza `ai18n` sin scope por ser demasiado parecido al paquete existente `a-i18n`; el comando instalado sigue siendo `ai18n`.

### Homebrew

```bash
brew tap FachengG/ai18n https://github.com/FachengG/ai18n
brew trust --tap FachengG/ai18n   # Homebrew 7+: trust the third-party tap
brew install ai18n
```

El tap compila el CLI a partir del código fuente etiquetado con Go 1.27+ y
ejecuta `ai18n version` / `ai18n help` como prueba. Homebrew 7+ exige confiar
en el tap de terceros (`brew trust --tap FachengG/ai18n`). Desde un checkout
también puedes ejecutar `brew install --build-from-source ./Formula/ai18n.rb`.

### Compilar desde el código fuente (cualquier CPU/SO)

**El código fuente está disponible.** Si tu CPU/SO no está cubierto por los
recursos precompilados de la versión, compílalo tú mismo con Go 1.27+:

```bash
git clone https://github.com/FachengG/ai18n.git && cd ai18n && make build
# cross-compile for any Go-supported OS/arch:
CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go build -trimpath -o ai18n ./cmd/ai18n
# build the full nine-platform release matrix, archives, WASM and checksums locally:
make dist
make wasm
```

## Inicio rápido

Ejecuta estos comandos desde la raíz de tu proyecto. `ai18n init` requiere
`--source-locale`; no hay un idioma principal predeterminado incorporado. Las
etiquetas siguientes provienen de la semilla predeterminada estable incorporada
`ai18n`, por lo que son reproducibles para cualquier proyecto que use la
predeterminada (una `--seed` personalizada o `--random-seed` las cambia).

```bash
ai18n init --source-locale en-US          # 1. configure + choose primary language
ai18n new-locale zh-CN                    # 2. optional: scaffold locales up front
ai18n new-locale ja-JP
ai18n add "Repay Shareholder Loan" \      # 3. add canonical message + translations
  --translation zh-CN="偿还股东借款" \
  --translation ja-JP="株主ローンを返済する"
ai18n add "Welcome, {name}" \
  --translation zh-CN="欢迎，{name}" \
  --translation ja-JP="ようこそ、{name}さん"
ai18n update                              # 4. refresh locations, SQLite index + generated files
ai18n check                               # 5. fail-closed validation
ai18n scan                                # 6. find remaining hardcoded copy
ai18n locations --source "Welcome"        # 7. jump to file:line references
# ai18n watch --interval 5s               # optional: keep the index fresh while editing (Ctrl-C to stop)
ai18n generate                            # regenerate Go output + configured targets
ai18n export translations.csv             # 8. optional table round-trip
# edit CSV/TSV (keep tag/source), then:
ai18n import translations.csv && ai18n check
```

`ai18n add` imprime la etiqueta, el nombre de la variable y su uso en Go:

```text
$ ai18n add "Repay Shareholder Loan" --translation ja-JP="株主ローンを返済する"
ai18n: added message m_DrFj "Repay Shareholder Loan" variable=M_EN_repay_shareholder_loan__DrFj
  Go usage: i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj)
ai18n: set ja-JP translation for m_DrFj
```

`ai18n init` crea el archivo de configuración, el manifiesto y el archivo del
locale principal; el archivo de `MessageKey` de Go y el índice de ubicaciones
SQLite los escriben `update`/`add`/`generate` (desactiva la salida de Go con
`go_output: "none"`):

```text
.ai18n.json                   # project config (or YAML via --config ai18n.yaml)
backend/i18n/
  manifest.json               # seed, primary locale, tags/messages, optional locale_codes
  locales/en-US.json          # primary locale: tag -> canonical source text
  locales/zh-CN.json          # tag -> translation (additional locales)
  messages_gen.go             # Go MessageKey variables (on add/update/generate)
  locations.sqlite            # SQLite variable-location index (updated by ai18n update)
```

Cualquier locale que se pase a `--translation <locale>=<text>` se crea
automáticamente; `new-locale` solo hace falta para preparar locales de antemano
o añadir una columna a la tabla. `ai18n missing` enumera las entradas sin
traducir; `ai18n set <locale> --source "<Source>" --text "<translation>"` rellena
una sin tocar las etiquetas ni el código generado. Consulta
[`docs/cli.md`](docs/cli.md), [`docs/configuration.md`](docs/configuration.md)
y [`docs/translation-tables.md`](docs/translation-tables.md).

## Frontends y backends compatibles

- **Frontends:** `react` (constantes + `I18nProvider`/`useI18n`), `vue`
  (constantes + `createI18n`/`provideI18n`/`useI18n`), `angular` (constantes +
  `I18nService` con `@Injectable`, `configure`/`t`), `javascript` sin
  framework (`js`) y `typescript` (`ts`).
- **Backends:** `go` (modo `MessageKey` y constantes genéricas), `python`,
  `javascript` (`js`), `typescript` (`ts`), `rust`, `php`, `java`, `csharp`
  (`cs`, `c#`), `ruby` (`rb`) y `kotlin` (`kt`).

Selecciona destinos con `ai18n generate --language <lang> --out <path>` o con
una lista `generate` en la configuración. Opciones: `package` (Go/Java/Kotlin),
`namespace` (PHP/C#), `class` (PHP/Java/C#/Kotlin). Todos los destinos excepto
PHP emiten un comentario de cabecera `Code generated by ai18n ... DO NOT EDIT.`.
Consulta [`docs/codegen.md`](docs/codegen.md) para ver las formas, los alias y
los ayudantes de tiempo de ejecución.

## Documentación

Empieza por [`docs/README.md`](docs/README.md).

| Documento | Qué cubre |
| --- | --- |
| [`docs/configuration.md`](docs/configuration.md) | Descubrimiento de configuración, opciones de `init`, esquema JSON/YAML, `table_output`, `locations_db`, `watch_interval`, `scan_dirs`, `scan_ignore`, `ignore`, reglas de rutas, modelo de semilla |
| [`docs/cli.md`](docs/cli.md) | Referencia completa del CLI (incluidos `scan`, `locations`, `watch`, `status`, `completion`), comportamiento de las reglas de exclusión, ejemplos, informes JSON, códigos de salida, solución de problemas |
| [`docs/codegen.md`](docs/codegen.md) | Los 13 destinos, formas y cabeceras generadas, ayudantes de React/Vue/Angular, generación puntual y mediante biblioteca |
| [`docs/integration.md`](docs/integration.md) | Go + Vue, Python + React, JavaScript/Node.js + Angular de extremo a extremo, pegamento de tiempo de ejecución, Gin/`net/http`, scripts envoltorio, puertas de CI/Containerfile |
| [`docs/translation-tables.md`](docs/translation-tables.md) | Exportación e importación de CSV/TSV, prompt para agentes de IA, procesamiento por lotes |
| [`docs/technical.md`](docs/technical.md) | Arquitectura, algoritmo de semilla/etiquetas, nomenclatura, motor de validación, índice SQLite, API de biblioteca, empaquetado de versiones |
| [`docs/faq.md`](docs/faq.md) | Preguntas y respuestas de tiempo de ejecución: cambio de idioma, interpolación, plurales, fechas/números, SSR/hidratación, traducciones faltantes, errores compartidos Go↔React |
| [`docs/frameworks.md`](docs/frameworks.md) | Integración con Gin, net/http, Echo, Fiber, Chi; Flask, FastAPI, Django; Express, Fastify, NestJS; React, Vue, Angular |
| [`agents/README.md`](agents/README.md) | Plantillas de agentes para Claude Code / Cursor / Codex, ciclo de triaje del escáner, flujos de auto-add y traducción por lotes |
| [`TUTORIAL.md`](TUTORIAL.md) | Recorrido probado, incluidos ejemplos de Python, Node.js, Rust, PHP, Java, C#, Ruby y Kotlin |
| [`examples/README.md`](examples/README.md) | Tres ejemplos full-stack versionados y verificados en CI: Vue + Go, React + Python (Flask/FastAPI/Django), Angular + JavaScript/Node.js (`backend/` + `frontend/`, seis idiomas) |
| [`npm/README.md`](npm/README.md) | Documentación del lanzador CLI de npm y de la API JS/TS sobre WebAssembly |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | Desarrollo, pruebas, congelación de semilla/formato, paridad de documentación, política de no atribución de IA |
| [`SECURITY.md`](SECURITY.md) | Política de seguridad, notificación privada, modelo de seguridad y compromisos |
| [`CHANGELOG.md`](CHANGELOG.md) | Historial de versiones |
| [`README.zh-CN.md`](README.zh-CN.md) · [`README.ja.md`](README.ja.md) · [`README.ko.md`](README.ko.md) · [`README.es.md`](README.es.md) | Traducciones del README |

## Contribuir y seguridad

Las contribuciones son bienvenidas. Consulta [`CONTRIBUTING.md`](CONTRIBUTING.md)
para ver el entorno de desarrollo, las reglas de congelación de semilla/formato,
las pruebas, el estilo de código, la paridad de documentación y la política de
atribución (sin atribución de IA). Para problemas de seguridad, sigue
[`SECURITY.md`](SECURITY.md) y notifícalos en privado mediante la notificación
privada de vulnerabilidades de GitHub; no abras un issue público.

## Desarrollo

```bash
git clone https://github.com/FachengG/ai18n.git
cd ai18n
gofmt -l . && go vet ./... && go test ./...
make example-check      # validate all three examples + run Go/Python/Node tests
make npm-test           # build wasm + run JS/TS package tests (Node 18+)
make wasm && make npm-pack
go build -o bin/ai18n ./cmd/ai18n
```

`catalog.go` contiene el gestor de manifiesto/locales, el códec de etiquetas, la
salida de `MessageKey` de Go, la validación y el escaneo de código fuente;
`scan.go` contiene el escáner de textos fijados en el código; `tools.go` contiene
la configuración, la importación/exportación de tablas y la generación de código;
`locations_db.go` mantiene el índice SQLite; `internal/localeid` asigna
subetiquetas de idioma a tokens de identificador; `cmd/ai18n/main.go` es el CLI;
`wasm/` es el puente WebAssembly compilado desde Go; `npm/` es el paquete npm.
Las versiones se compilan de forma cruzada con `make dist` (estáticas,
`CGO_ENABLED=0`).

## Contacto

Creado y mantenido por **Facheng Guo**.

- Problemas y solicitudes de nuevas funciones: [GitHub Issues](https://github.com/FachengG/ai18n/issues)
- Otras vías de contacto: consulta el [README en inglés](README.md).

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
