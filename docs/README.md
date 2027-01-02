# ai18n documentation

Start with the project [`../README.md`](../README.md) for the problem, the
quick start, and installation. The CLI command is `ain` only because it is
shorter/easier to type than `ai18n` (no digits); nothing else changed from
`ai18n`. `ai18n` is human-reviewable by design: AI
agents can draft copy and translations quickly, while reviewers inspect one
linked catalog (tags, variables, translations, generated interfaces, and
`file:line` locations) behind a fail-closed check. The detailed guides live
here; coding agents can also fetch embedded per-stack standards directly
with `ain agent-read <topic>` (for example `ain agent-read python-standard`).

| Document | What it covers |
| --- | --- |
| [`install/README.md`](install/README.md) | Per-channel installation guides: GitHub Releases (precompiled binaries, including direct curl for macOS Apple Silicon/Intel), go install, npm (JavaScript/TypeScript package), and source builds; each channel has its own README/page and requirements. |
| [`conventions.md`](conventions.md) | Normative i18n writing and placement rules for every supported language/framework: catalog-first copy, canonical call sites, forbidden locale branching/string concatenation, placement map, per-stack rules (Go, Python, JS/TS, React, Vue, Angular, Swift/Apple, Rust, PHP, Java, C#, Ruby, Kotlin, resource targets), borrowed i18n practices/control model (single catalog, no parallel native catalogs, CI/review/exception governance), scanner boundaries, and review checklist. |
| [`coding-i18n.md`](coding-i18n.md) | Practical coding quick reference companion to `conventions.md`: semantic key naming, message writing, canonical call sites per stack with do/don’t examples, bounded dynamic keys, reactivity/SSR, Vue/React/Angular specifics, tests/CI, project vocabulary extensions (`scan_mixed_units_*`, `scan_copy_attributes_*`, `frontend_key_callers_add`), and PR checklist. |
| [`design.md`](design.md) | Design rationale and technical design details in five languages ([简体中文](design.zh-CN.md) · [日本語](design.ja.md) · [한국어](design.ko.md) · [Español](design.es.md)): goals, motivation, architecture, identifiers, validation, location index/watch, scanner/codegen, distribution channels, and reviewability invariants. |
| [`configuration.md`](configuration.md) | Config auto-discovery, `ain init` flags, full JSON/YAML schema and field tables (including `locations_db`, `scan_dirs`, `scan_ignore`, `frontend_skip_dirs`, `generated_file_patterns`, `generated_version`, `scan_allowlist`, `scan_ignore_kinds`, `scan_swift_multiline`, `scan_mixed_units_add`/`remove`, `scan_copy_attributes_add`/`remove`, `frontend_key_callers_add`, `strict_keys`, `key_max_length`, `ignore`, `watch_interval`), gitignore-like ignore rules (`ignore`, `.ai18nignore`, `ai18nIgnore`), path-resolution rules, strict validation, manifest `locale_codes`/`removed_slots`/`strings_key`/`usage`, manifest `schema_version` 1/2/3, Apple `locale_dirs` and automatic `apple_strings` usage, seed model and reset-all-tags consequences. |
| [`cli.md`](cli.md) | Complete CLI reference for every subcommand (including `agent-read` embedded agent docs, `scan`, `locations`, `watch`, `status`, `completion`, target-aware `check`, stable-slot/prune `remove`, `strings_key`/`usage` `add`/`edit-source`, strict semantic-key validation and `nonconforming` diagnostics, inline/stdin batch JSON), `add` examples, `--json` machine-readable output for every subcommand except `completion`, exit codes, agent/automation workflows, shell completion, and a troubleshooting table. |
| [`technical.md`](technical.md) | Architecture and component layout, core concepts, handyid v1.0.9 seed/tag algorithm (Basic mode only, plain string seed, widths 4–12 with boundary values), variable naming derivation and `locale_codes`, strict semantic-key validation/diagnostics and `default.<slug>` auto keys, `agent-read` embedded topic resolution/path normalization, validation engine (format verbs and `{placeholders}`), ignore matcher and limitations, metadata-based incremental SQLite location index with byte offsets, hardcoded-copy scanner (including `js_language_ternary` JS/Vue language-ternary detection with case-insensitive locale literals, wrapped/normalized method conditions including `.toLocaleLowerCase()`/`.toLocaleUpperCase()` with optional chaining/calls (`?.(`), derived/alias language variables through simple `const`/`let`/`var` bindings (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), receiver-aware Map/Set `.has(lang)` conditions (inline or variable-bound locale-literal receivers only), `in`/`Object.hasOwn`/`labels.hasOwnProperty(lang)`/`Object.prototype.hasOwnProperty.call`/`Object.keys(labels).includes`/`Object.keys(labels).some` and truthy `labels[lang]` locale-existence checks on locale-keyed objects, array `includes`/`indexOf`/`lastIndexOf`/`some`/`find`/`every`/`findIndex` checks (including variable-bound locale arrays), regex `.test`/`.match`/`.exec`/`.search` locale checks, JavaScript reserved-name/duplicate placeholder naming and escape handling + `ain add` template-interpolation guidance, and CSS/class-token skips including BEM `__`/`--` plus reporting of custom class tokens like `page-title`/`dir-rtl`; `js_language_map` detection for locale-keyed, `Object.fromEntries` array/`new Map` locale maps (including nested object-literal values and `Object?.fromEntries`/trailing-comma/TS `as const` forms), language-looked-up `new Map(...).get(lang)` maps, computed-key, and language-branch object-map copy with technical-value filtering and `t(...)` catalog guidance; and `js_language_branch` detection for language-conditioned switch/if returns, braced and unbraced single-statement assignment/declaration branches (including single-letter identifier subjects (including parameters)), and logical `&&`/`||` fallbacks, with plain `.js` assignments no longer reported as `jsx_attribute`), `watch` metadata polling and incremental update loop, library API, codegen summary, and release/packaging architecture (binaries, npm/WASM, source). |
| [`codegen.md`](codegen.md) | Generated interfaces for all targets and aliases (including Swift and Apple `.strings` locale directory aliases, `locale_dirs`, `{locale_dir}`, and `strings_key`), target-aware frontend filters, options (including `apple_strings` directory/pattern outputs, `--class`/`--locale`), file shapes and headers, React/Vue/Angular runtime helpers, one-off and configured generation, doctor output-coverage warnings (excluding `apple_strings` resources), resource usage handling, and library `Generate` options. |
| [`integration.md`](integration.md) | Three paired full-stack flows — Go + Vue, Python + React, JavaScript/Node.js + Angular — plus multi-target configs, target-aware frontend validation, Go runtime glue, Gin and `net/http` handlers, React/Vue/Angular provider and consumer examples, single source of truth, wrapper scripts, CI/Containerfile gating, shared locale JSON, Apple `.strings`/InfoPlist recipe with `strings_key`, scanner/location workflow, and daily workflow. |
| [`frameworks.md`](frameworks.md) | Practical wiring for Gin, net/http, Echo, Fiber, Chi; Flask, FastAPI, Django; Express, Fastify, NestJS; and React, Vue, Angular, linked to the runnable examples. |
| [`translation-tables.md`](translation-tables.md) | CSV/TSV export and import workflow, columns, rules (including placeholder validation), atomicity, an AI-agent prompt, and batching large catalogs. |
| [`faq.md`](faq.md) | Runtime Q&A: language switching, interpolation, plurals, date/currency/number formatting, SSR/hydration, missing translations, and shared Go↔React errors. |

More in the repository root:

- [`TUTORIAL.md`](TUTORIAL.md) — complete tested walkthrough, including
  Angular, Python, Node.js, Rust, PHP, Java, C#, Ruby, Kotlin, and Swift runtime
  examples.
- [`../examples/README.md`](../examples/README.md) — four committed,
  CI-checked examples: three full-stack pairings ([`vue/`](../examples/vue/README.md)
  Go + Vue, [`react/`](../examples/react/README.md) Python Flask + React,
  [`angular/`](../examples/angular/README.md) Node.js Express + Angular) and
  [`readme/`](../examples/readme/README.md) for the multilingual README
  generator. The app examples use four locales and the default seed `ai18n`;
  generated outputs and `locations.sqlite` indexes are ignored and refreshed
  locally by `ain generate`/`update`.
- [`CONTRIBUTING.md`](CONTRIBUTING.md) — development environment, format
  and seed freeze rules, tests, documentation parity, and attribution.
- [`SECURITY.md`](SECURITY.md) — security policy and vulnerability
  reporting.
- [`CHANGELOG.md`](CHANGELOG.md) — release history.
- [`../npm/README.md`](../npm/README.md) — npm channel README: JavaScript/TypeScript
  package installation, Node.js CLI launcher, and JS/TS WebAssembly API
  (full guide: [`install/npm.md`](install/npm.md)).
- [`readme/README.zh-CN.md`](readme/README.zh-CN.md), [`readme/README.ja.md`](readme/README.ja.md),
  [`readme/README.ko.md`](readme/README.ko.md), [`readme/README.es.md`](readme/README.es.md) —
  translated READMEs (简体中文, 日本語, 한국어, Español).
- [`agents/README.md`](agents/README.md) — agent templates and workflows (Claude Code, Cursor, Codex), scanner, frontend skip/`frontend_skip_dirs` and target-aware checks, `ignore` rules/`.ai18nignore`, unused-message pruning (`--prune-unused`/`--keep-slots`) with `usage: resource`/`apple_strings` protections, `watch`, byte-offset location edits, batch translation.
