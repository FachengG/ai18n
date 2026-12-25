# ai18n documentation

Start with the project [`../README.md`](../README.md) for the problem, the
quick start, and installation. `ai18n` is human-reviewable by design: AI
agents can draft copy and translations quickly, while reviewers inspect one
linked catalog (tags, variables, translations, generated interfaces, and
`file:line` locations) behind a fail-closed check. The detailed guides live
here:

| Document | What it covers |
| --- | --- |
| [`install/README.md`](install/README.md) | Per-channel installation guides: GitHub Releases (precompiled binaries), go install, npm (JavaScript/TypeScript package), Homebrew (tap formula), and source builds; each channel has its own README/page and requirements. |
| [`design.md`](design.md) | Design rationale and technical design details in five languages ([简体中文](design.zh-CN.md) · [日本語](design.ja.md) · [한국어](design.ko.md) · [Español](design.es.md)): goals, pain points, architecture, identifiers, validation, location index/watch, scanner/codegen, distribution channels, and reviewability invariants. |
| [`configuration.md`](configuration.md) | Config auto-discovery, `ai18n init` flags, full JSON/YAML schema and field tables (including `locations_db`, `scan_dirs`, `scan_ignore`, `ignore`, `watch_interval`), gitignore-like ignore rules (`ignore`, `.ai18nignore`, `ai18nIgnore`), path-resolution rules, strict validation, manifest `locale_codes`, seed model and reset-all-tags consequences. |
| [`cli.md`](cli.md) | Complete CLI reference for every subcommand (including `scan`, `locations`, `watch`, `status`, `completion`), `add` examples, JSON reports, exit codes, shell completion, and a troubleshooting table. |
| [`technical.md`](technical.md) | Architecture and component layout, core concepts, handyid v1.0.3 seed/tag algorithm (widths 4–12 and boundary values), variable naming derivation and `locale_codes`, validation engine (format verbs and `{placeholders}`), ignore matcher and limitations, metadata-based incremental SQLite location index with byte offsets, hardcoded-copy scanner, `watch` metadata polling and incremental update loop, library API, codegen summary, and release/packaging architecture (binaries, npm/WASM, Homebrew, source). |
| [`codegen.md`](codegen.md) | Generated interfaces for all 13 targets and aliases, options, file shapes and headers, React/Vue/Angular runtime helpers, one-off and configured generation, and library `Generate` options. |
| [`integration.md`](integration.md) | Three paired full-stack flows — Go + Vue, Python + React, JavaScript/Node.js + Angular — plus multi-target configs, Go runtime glue, Gin and `net/http` handlers, React/Vue/Angular provider and consumer examples, single source of truth, wrapper scripts, CI/Containerfile gating, shared locale JSON, scanner/location workflow, and daily workflow. |
| [`frameworks.md`](frameworks.md) | Practical wiring for Gin, net/http, Echo, Fiber, Chi; Flask, FastAPI, Django; Express, Fastify, NestJS; and React, Vue, Angular, linked to the runnable examples. |
| [`translation-tables.md`](translation-tables.md) | CSV/TSV export and import workflow, columns, rules (including placeholder validation), atomicity, an AI-agent prompt, and batching large catalogs. |
| [`faq.md`](faq.md) | Runtime Q&A: language switching, interpolation, plurals, date/currency/number formatting, SSR/hydration, missing translations, and shared Go↔React errors. |

More in the repository root:

- [`../TUTORIAL.md`](../TUTORIAL.md) — complete tested walkthrough, including
  Angular, Python, Node.js, Rust, PHP, Java, C#, Ruby, and Kotlin runtime
  examples.
- [`../examples/README.md`](../examples/README.md) — three committed,
  CI-checked full-stack examples: [`vue/`](../examples/vue/README.md) (Go +
  Vue), [`react/`](../examples/react/README.md) (Python Flask/FastAPI/Django +
  React), and [`angular/`](../examples/angular/README.md) (JavaScript/Node.js +
  Angular). Each has `backend/` + `frontend/`, six locales, the default seed
  `ai18n`, and a committed `locations.sqlite` index.
- [`../CONTRIBUTING.md`](../CONTRIBUTING.md) — development environment, format
  and seed freeze rules, tests, documentation parity, and attribution.
- [`../SECURITY.md`](../SECURITY.md) — security policy and vulnerability
  reporting.
- [`../CHANGELOG.md`](../CHANGELOG.md) — release history.
- [`../npm/README.md`](../npm/README.md) — npm channel README: JavaScript/TypeScript
  package installation, Node.js CLI launcher, and JS/TS WebAssembly API
  (full guide: [`install/npm.md`](install/npm.md)).
- [`../Formula/README.md`](../Formula/README.md) — Homebrew channel README:
  tap installation, `brew trust`, upgrade/uninstall (full guide:
  [`install/homebrew.md`](install/homebrew.md)).
- [`../README.zh-CN.md`](../README.zh-CN.md), [`../README.ja.md`](../README.ja.md),
  [`../README.ko.md`](../README.ko.md), [`../README.es.md`](../README.es.md) —
  translated READMEs (简体中文, 日本語, 한국어, Español).
- [`../agents/README.md`](../agents/README.md) — agent templates and workflows (Claude Code, Cursor, Codex), scanner, `ignore` rules/`.ai18nignore`, `watch`, byte-offset location edits, batch translation.
- [`frameworks.md`](frameworks.md) — Gin, net/http, Echo, Fiber, Chi; Flask, FastAPI, Django; Express, Fastify, NestJS; React, Vue, Angular integration examples and runnable example links.
