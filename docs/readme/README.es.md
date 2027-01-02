[Inglés](../../README.md) | [Chino](README.zh-CN.md) | [Japonés](README.ja.md) | [Coreano](README.ko.md) | [Español](README.es.md)

<h1 align="center">ai18n</h1>

<p align="center"><strong>i18n para la era de la IA — Centralizado · Rastreable · Verificable</strong></p>

<p align="center">
  <a href="https://github.com/FachengG/ai18n/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/FachengG/ai18n/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/FachengG/ai18n/actions/workflows/release.yml"><img alt="Release" src="https://github.com/FachengG/ai18n/actions/workflows/release.yml/badge.svg"></a>
  <a href="https://pkg.go.dev/github.com/FachengG/ai18n"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/FachengG/ai18n.svg"></a>
  <a href="https://github.com/FachengG/ai18n/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/FachengG/ai18n"></a>
  <a href="https://www.npmjs.com/package/@good4everyone/ai18n"><img alt="npm" src="https://img.shields.io/npm/v/@good4everyone/ai18n?label=npm&color=cb3837"></a>
  <a href="https://github.com/FachengG/ai18n/blob/main/go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/FachengG/ai18n"></a>
  <a href="https://go.dev/dl/"><img alt="Go 1.27+" src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white"></a>
  <a href="https://golangci-lint.run/"><img alt="linted with golangci-lint" src="https://img.shields.io/badge/linted%20with%20golangci--lint-2ba6cb.svg"></a>
  <a href="../../LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
</p>

> **Revisable por humanos por diseño.** La IA genera. Las personas revisan. ai18n mantiene todo conectado.

`ai18n` reúne cada mensaje visible y cada cadena de error en un catálogo auditable, relacionado con traducciones, código y validación. Es neutral en idioma: elige cualquier locale primario en init y trata todos los demás por igual.

## ¿Por qué elegir ai18n?

- **Texto disperso que nadie puede auditar.** Las cadenas incluidas en handlers Go, componentes React/Vue/Angular y scripts parecen código normal y escapan de la revisión.
- **Se arregla un lugar y se olvida otro.** Actualizas un sitio, olvidas un duplicado u otro idioma y los usuarios ven texto obsoleto o contradictorio.
- **Las ediciones parciales de IA causan problemas de cumplimiento y pérdidas reales.** Un agente actualiza solo el inglés mientras otros idiomas conservan instrucciones viejas o erróneas: el daño recae en los programadores, no en la IA.
- **Las claves opacas no se pueden revisar.** error.msg.42 no le dice nada a quien revisa.
- **Sin una barrera, la deriva llega a producción.** Etiquetas faltantes, marcadores rotos y archivos generados obsoletos se descubren en producción.

## Funciones clave

- **Centralizado** — un manifiesto + archivos JSON por locale; ni frontend ni backend guardan una copia privada.
- **Trazable** — etiquetas deterministas estables (DrFj), variables legibles (EN_DrFj_hello_world) y ubicaciones exactas file:line + desplazamientos de byte.
- **Verificable** — ain check falla cerrado; ain scan encuentra el texto hardcodeado restante.
- **Revisable por humanos** — texto original, traducciones, interfaces generadas y líneas de uso visibles juntos en una revisión.
- **Todos los idiomas por igual** — cualquier locale BCP-47, sin idioma destino por defecto; identificadores legibles Unicode/pinyin con sobrescritura locale_codes.
- **14 destinos de lenguaje + 9 destinos de runtime/recursos** — Go, Python, JavaScript, TypeScript, React, Vue, Angular, Rust, PHP, Java, C#, Ruby, Kotlin, Swift y además `apple_strings`, `go_runtime`, `vue_runtime`, `namespace_manifest`, `key_map`, `locale_json`/`locale_json_keyed`, `markdown`/`template`, tablas CSV/TSV y plantillas para agentes.
- **Encaja en flujos reales** — config YAML/JSON, índice SQLite incremental de ubicaciones, watch portátil por sondeo de metadatos, exclusiones estilo gitignore y un único CLI estático.

Diseño y detalles técnicos: [`docs/design.md`](../design.md) ([English](../design.md) · [简体中文](../design.zh-CN.md) · [日本語](../design.ja.md) · [한국어](../design.ko.md) · [Español](../design.es.md)) · [`docs/technical.md`](../technical.md).

## Instalación

Cada canal tiene una página completa en [`docs/install/`](../install/README.md) y un README de canal donde corresponde:

- **GitHub Releases (recomendado para macOS y Linux)** — [guía](../install/github-releases.md): binarios estáticos precompilados y archivos; en macOS descarga directamente con curl usando ain-darwin-arm64 (Apple Silicon) o ain-darwin-amd64 (Intel).
- **go install** — [guía](../install/go-install.md): `go install github.com/FachengG/ai18n/cmd/ain@latest` (Go 1.27+).
- **npm (paquete JavaScript/TypeScript)** — [guía](../install/npm.md) · [`npm/README.md`](../../npm/README.md): `npm install -g @good4everyone/ai18n@latest` (lanzador CLI en Node.js + API WebAssembly; el comando instalado es ain, elegido solo por ser más corto y fácil de escribir que ai18n (sin dígitos), sin otros cambios semánticos).
- **Código fuente** — [guía](../install/source.md): Go 1.27+, `make build`.

Linux y macOS están verificados; los binarios de Windows se publican, pero el comportamiento en Windows (incluido watch) aún no se ha probado.

## Inicio rápido

```bash
# ain es la abreviatura de ai18n para escribir el comando de forma rápida y sencilla.
ain init --source-locale en-US
ain add "Hello World" --key common.hello_world --translation zh-CN="你好世界"
ain check
ain update      # actualizar ubicaciones, índice SQLite y archivos generados
ain locations   # file:line exacto + desplazamientos de byte
ain generate    # regenerar interfaces configuradas
ain scan        # opcional: encontrar texto hardcodeado a migrar
ain export translations.csv   # opcional: ida y vuelta de tabla
```

Consulta estas guías: [`docs/TUTORIAL.md`](../TUTORIAL.md) · [`docs/cli.md`](../cli.md) · [`docs/configuration.md`](../configuration.md) · [`docs/codegen.md`](../codegen.md)

- **Preparado para escala y migración heredada** — claves semánticas jerárquicas con puntos (`ain add` valida estrictamente las nuevas claves explícitas y renombrados dirigidos por tag; `--allow-legacy-key`/`strict_keys: false` es solo para migración heredada; omitir `--key` genera `default.<source_slug>`; las claves heredadas siguen legibles y `ain doctor`/`check --json` informan `nonconforming_key_count`/`nonconforming_keys`), además de metadatos opcionales context/namespace/scope, alta por lotes atómica (archivo, JSON en línea o `-` por stdin), migrate de JSON heredado, diagnóstico doctor y textos originales con espacios exactos.

- **Runtimes generados listos para producción** — go_runtime con catálogo embebido y vistas filtradas por scope, runtime Swift autocontenido para apps macOS/AppKit (literales de código Swift y un destino `apple_strings` integrado para `Localizable.strings`/`InfoPlist.strings`), runtime Vue reactivo + I18nT, namespace_manifest, escaneo de uso frontend, orden de marcadores configurable y cabeceras de procedencia.

## Pilas compatibles y validación en proyectos reales

Solo marcamos una pila como validada en un proyecto real después de ejecutar ai18n sobre ella y registrar el resultado. La validación con copia temporal no modifica el proyecto original; las entradas de adopción indican proyectos que usan ai18n con su catálogo y salidas generadas reales.

| Arquitectura / pila | Generación compatible | Ejemplo / CI | Validación en proyecto real |
| --- | --- | --- | --- |
| **Vue 3 + Go** | `vue`, `go` | [`examples/vue/`](../../examples/vue/README.md) (CI) | **En uso en producción por dos proyectos Vue 3 + Go**: migración completa del catálogo completada con eficiencia, con runtime/codegen Vue + Go y controles `ain check`/`scan`/`update` sobre catálogos reales. |
| **React + Python** (adaptadores Flask / FastAPI / Django) | `react`, `python` | [`examples/react/`](../../examples/react/README.md) (CI) | Aún sin validar en un proyecto externo. |
| **Angular + JavaScript/Node.js** | `angular`, `javascript`, `typescript` | [`examples/angular/`](../../examples/angular/README.md) (CI) | Aún sin validar en un proyecto externo. |
| **Otras combinaciones compatibles** (backend Go + React/Vue/Angular; generación Python/JS/TS/Rust/PHP/Java/C#/Ruby/Kotlin/Swift + cualquier frontend compatible) | Los 23 destinos | Pruebas unitarias / de generación | Aún sin validar en proyectos reales, salvo una validación en copia temporal de una app Swift 6 macOS/AppKit de un proyecto real: `I18n.swift` generado compiló y funcionaron el cambio de idioma, la interpolación, `ain scan` y `frontend_source_dirs`; se agradecen informes. |

La migración de catálogos heredados encaja bien con flujos asistidos por agentes de IA: el catálogo determinista, la validación y las comprobaciones fail-closed de ai18n hacen que la migración dirigida por agentes sea rápida y fiable. Vue 3 + Go se ha migrado de extremo a extremo con buena eficiencia (dos proyectos reales); otras combinaciones de pilas aún necesitan más datos de proyectos reales antes de marcarse como validadas.

El mantenedor usa ai18n en distintas arquitecturas y amplía esta tabla a medida que se prueban proyectos reales.

¿Probaste una pila? Pide a tu agente de IA un informe de integración estructurado (arquitectura, escala, comandos, resultados, brechas y artefactos sin datos sensibles) y abre un [Informe de integración](https://github.com/FachengG/ai18n/issues/new?template=integration-report.md).

No incluyas textos propietarios, datos de clientes ni secretos; una pila se añade a la columna de validación solo tras reproducir los hallazgos. Consulta la [plantilla de informe](../../.github/ISSUE_TEMPLATE/integration-report.md) y [`docs/frameworks.md`](../frameworks.md).

## Documentación

Empieza en [`docs/README.md`](../README.md) (las guías detalladas están en inglés salvo el diseño):

- **Instalación por canal** — [`docs/install/README.md`](../install/README.md): [GitHub Releases](../install/github-releases.md) · [go install](../install/go-install.md) · [npm](../install/npm.md) · [código fuente](../install/source.md)
- **Diseño y técnica** — [`docs/design.md`](../design.md) (multilingüe) · [`docs/technical.md`](../technical.md) · [`docs/configuration.md`](../configuration.md) · [`docs/cli.md`](../cli.md) · [`docs/codegen.md`](../codegen.md)
- **Integración** — [`docs/integration.md`](../integration.md) · [`docs/frameworks.md`](../frameworks.md) · [`docs/faq.md`](../faq.md) · [`docs/TUTORIAL.md`](../TUTORIAL.md)
- **Flujos de trabajo** — [`docs/translation-tables.md`](../translation-tables.md) · [`docs/agents/README.md`](../agents/README.md) · [`examples/README.md`](../../examples/README.md)
- **README de canal** — [`npm/README.md`](../../npm/README.md)
- **Proyecto** — [`docs/CONTRIBUTING.md`](../CONTRIBUTING.md) · [`docs/SECURITY.md`](../SECURITY.md) · [`docs/CHANGELOG.md`](../CHANGELOG.md)

## Desarrollo

```bash
# ain es la abreviatura de ai18n para escribir el comando de forma rápida y sencilla.
gofmt -l . && go vet ./... && go test -race ./...
make example-check    # validar ejemplos + pruebas Go/Python/Node
make example-matrix   # matriz completa: scan --strict, enlaces README, pruebas backend
make example-matrix-full  # matriz + dependencias npm/pip + builds frontend
make npm-test         # compilar WASM y probar el paquete npm (Node 18+)
```

## Contacto

Creado y mantenido por Facheng Guo.

- LinkedIn: [linkedin.com/in/fachengguo](https://www.linkedin.com/in/fachengguo/)
- Problemas y solicitudes de nuevas funciones: [GitHub Issues](https://github.com/FachengG/ai18n/issues)
- Otras vías de contacto: consulta el [README.md](../../README.md).

## Licencia

Publicado bajo la Licencia MIT.
