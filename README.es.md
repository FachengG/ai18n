[English](README.md) | [简体中文](README.zh-CN.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | **Español**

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
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
</p>

> **Revisable por humanos por diseño.** La IA genera. Las personas revisan. ai18n mantiene todo conectado.

`ai18n` reúne cada mensaje visible y cada cadena de error en un catálogo auditable, relacionado con traducciones, código y validación. Es neutral en idioma: elige cualquier locale primario en `init` y trata todos los demás por igual.

## Puntos de dolor

- **Texto disperso que nadie puede auditar.** Las cadenas incluidas en handlers Go, componentes React/Vue/Angular y scripts parecen código normal y escapan de la revisión.
- **Se arregla un lugar y se olvida otro.** Actualizas un sitio, olvidas un duplicado u otro idioma y los usuarios ven texto obsoleto o contradictorio.
- **Las ediciones parciales de IA causan problemas de cumplimiento y pérdidas reales.** Un agente actualiza solo el inglés mientras otros idiomas conservan instrucciones viejas o erróneas: el daño recae en los programadores, no en la IA.
- **Las claves opacas no se pueden revisar.** `error.msg.42` no le dice nada a quien revisa.
- **Sin una barrera, la deriva llega a producción.** Etiquetas faltantes, marcadores rotos y archivos generados obsoletos se descubren en producción.

## Funciones clave

- **Centralizado** — un manifiesto + archivos JSON por locale; ni frontend ni backend guardan una copia privada.
- **Trazable** — etiquetas deterministas estables (`m_DrFj`), variables legibles (`M_EN_repay_shareholder_loan__DrFj`) y ubicaciones exactas `file:line` + desplazamientos de byte.
- **Verificable** — `ai18n check` falla cerrado; `ai18n scan` encuentra el texto hardcodeado restante.
- **Revisable por humanos** — texto original, traducciones, interfaces generadas y líneas de uso visibles juntos en una revisión.
- **Todos los idiomas por igual** — cualquier locale BCP-47, sin idioma destino por defecto; identificadores legibles Unicode/pinyin con sobrescritura `locale_codes`.
- **13 destinos de generación** — Go, Python, JS/TS, React, Vue, Angular, Rust, PHP, Java, C#, Ruby, Kotlin; además tablas CSV/TSV y plantillas para agentes.
- **Encaja en flujos reales** — config YAML/JSON, índice SQLite incremental de ubicaciones, `watch` portátil por sondeo de metadatos, exclusiones estilo gitignore y un único CLI estático.

Diseño y detalles técnicos: [`docs/design.es.md`](docs/design.es.md) ([English](docs/design.md) · [简体中文](docs/design.zh-CN.md) · [日本語](docs/design.ja.md) · [한국어](docs/design.ko.md)) · [`docs/technical.md`](docs/technical.md).

## Instalación

Cada canal tiene una página completa en [`docs/install/`](docs/install/README.md) y un README de canal donde corresponde:

- **GitHub Releases** — [guía](docs/install/github-releases.md): binarios estáticos precompilados y archivos.
- **go install** — [guía](docs/install/go-install.md): `go install github.com/FachengG/ai18n/cmd/ai18n@v1.0.1` (Go 1.27+).
- **npm (paquete JavaScript/TypeScript)** — [guía](docs/install/npm.md) · [`npm/README.md`](npm/README.md): `npm install -g @good4everyone/ai18n` (lanzador CLI en Node.js + API WebAssembly; el comando instalado es `ai18n`).
- **Homebrew** — [guía](docs/install/homebrew.md) · [`Formula/README.md`](Formula/README.md): `brew tap FachengG/ai18n https://github.com/FachengG/ai18n`, `brew trust --tap FachengG/ai18n` (Homebrew 7+), `brew install ai18n`.
- **Código fuente** — [guía](docs/install/source.md): Go 1.27+, `make build`.

Linux y macOS están verificados; los binarios de Windows se publican, pero el comportamiento en Windows (incluido `watch`) aún no se ha probado.

## Inicio rápido

```bash
ai18n init --source-locale en-US
ai18n add "Repay Shareholder Loan" --translation zh-CN="偿还股东借款"
ai18n check
ai18n update      # actualizar ubicaciones, índice SQLite y archivos generados
ai18n locations   # file:line exacto + desplazamientos de byte
ai18n generate    # regenerar interfaces configuradas
ai18n scan        # opcional: encontrar texto hardcodeado a migrar
ai18n export translations.csv   # opcional: ida y vuelta de tabla
```

Consulta [`TUTORIAL.md`](TUTORIAL.md), [`docs/cli.md`](docs/cli.md), [`docs/configuration.md`](docs/configuration.md) y [`docs/codegen.md`](docs/codegen.md).

## Frontends, backends y ejemplos

La generación cubre frontends `react`/`vue`/`angular` y `javascript`/`typescript` sin framework, y backends `go`/`python`/`javascript`/`typescript`/`rust`/`php`/`java`/`csharp`/`ruby`/`kotlin`. Ejemplos por parejas: [Vue + Go](examples/vue/README.md) · [React + Python](examples/react/README.md) · [Angular + JavaScript/Node.js](examples/angular/README.md). Integración con frameworks: [`docs/frameworks.md`](docs/frameworks.md).

## Documentación

Empieza en [`docs/README.md`](docs/README.md) (las guías detalladas están en inglés salvo el diseño):

- **Instalación por canal** — [`docs/install/README.md`](docs/install/README.md): [GitHub Releases](docs/install/github-releases.md) · [go install](docs/install/go-install.md) · [npm](docs/install/npm.md) · [Homebrew](docs/install/homebrew.md) · [código fuente](docs/install/source.md)
- **Diseño y técnica** — [`docs/design.es.md`](docs/design.es.md) (multilingüe) · [`docs/technical.md`](docs/technical.md) · [`docs/configuration.md`](docs/configuration.md) · [`docs/cli.md`](docs/cli.md) · [`docs/codegen.md`](docs/codegen.md)
- **Integración** — [`docs/integration.md`](docs/integration.md) · [`docs/frameworks.md`](docs/frameworks.md) · [`docs/faq.md`](docs/faq.md) · [`TUTORIAL.md`](TUTORIAL.md)
- **Flujos de trabajo** — [`docs/translation-tables.md`](docs/translation-tables.md) · [`agents/README.md`](agents/README.md) · [`examples/README.md`](examples/README.md)
- **README de canal** — [`npm/README.md`](npm/README.md) · [`Formula/README.md`](Formula/README.md)
- **Proyecto** — [`CONTRIBUTING.md`](CONTRIBUTING.md) · [`SECURITY.md`](SECURITY.md) · [`CHANGELOG.md`](CHANGELOG.md)

## Desarrollo

```bash
gofmt -l . && go vet ./... && go test -race ./...
make example-check    # validar ejemplos + pruebas Go/Python/Node
make npm-test         # compilar WASM y probar el paquete npm (Node 18+)
```

## Contacto

Creado y mantenido por **Facheng Guo**.

- Problemas y solicitudes de nuevas funciones: [GitHub Issues](https://github.com/FachengG/ai18n/issues)
- Otras vías de contacto: consulta el [README en inglés](README.md).
